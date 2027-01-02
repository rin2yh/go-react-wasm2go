package p155

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p154"
	"math"
	"unsafe"
)

func Fn2225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cv, b, cw, cx, au, c, h, cy, i, N, cz, av, aw, ax, cA, cB int32
	var cC, cD, cE, cF, ay, j, cG, k, O, cH, az, aA, aB, cI, cJ, cK int32
	var cL, cM, aC, aD, aE, cN, cO, aF, aG, aH, aI, aJ, aK, l, cP, n int32
	var P, cQ, aL, aM, aN, cR, cS, cT, aO, o, cU, p, Q, cV, aP, aQ int32
	var aR, cW, cX, aS, q, cY, r, R, cZ, aT, aU, aV, c0, c1, c2, aW int32
	var s, c3, t, S, c4, aX, aY, aZ, c5, c6, a0, u, c7, v, T, c8 int32
	var a1, a2, a3, c9, da, a4, w, db, x, U, dc, a5, a6, a7, dd, de int32
	var a8, y, df, z, V, dg, a9, ba, bb, dh, di, dj, bc, A, dk, B int32
	var W, dl, bd, be, bf, dm, bg, C, dn, D, X, do, bh, bi, bj, dp int32
	var dq, dr, ds, dt, bk, E, du, F, Y, dv, bl, bm, bn, dw, dx, dy int32
	var bo, G, dz, H, Z, dA, bp, bq, br, dB, dC, dD, bs, I, dE, J int32
	var aa, dF, bt, bu, bv, dG, dH, bw, K, dI, L, ab, dJ, bx, by, bz int32
	var dK, dL, dM, dN, dO, dP int32
	var d, dQ, dR, dS, dT, ac, ad, bA, bB, bC, bD, dU, dV, bE, bF, dW int64
	var dX, bG, bH, dY, dZ, bI, d0, d1, d2, d3, d4, d5, bJ, bK, d6, d7 int64
	var d8, d9, ae, ea, bL, eb, ec, bM, ed, ee, bN, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, af, ag, ah, ai, er, es, et, eu, ev int64
	var ew, ex, ey, ez, eA, aj, ak, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	var eK, bO, bP, bQ, bR, bS, eL, eM, eN, eO, eP, eQ, bT, eR, bU, bV int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, al, am, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, fb, fc, fd, bW, fe, bX, bY, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, an, ao, bZ, b0, fp, fq, fr, fs, b1, ft int64
	var fu, fv, fw, fx, fy, b2, b3, fz, fA, fB, fC, b4, b5, b6, b7, fD int64
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, b8, b9, ca, cb, fN, fO, fP int64
	var fQ, fR, fS, cc, cd, ce, cf, fT, fU, fV, fW, fX, fY, cg, fZ, f0 int64
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ap, aq, ch, ci, ga, gb, gc int64
	var gd int64
	var ge, gf, cj, ck, gg, gh, e, cl, ar, cm, f, cn, as, co, g, cp float64
	var at, cq, gi, gj, gk, gl, gm, gn, cr, cs, gp, gq, gr, gs, gt, gu float64
	var gv, gw, ct, cu, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI float64
	cv = m.G0
	b = cv - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1440) {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cw-(b+1440)) < 131073 {
		goto e
	}
	Fn8678(m, b+1440)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	au = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ge = *(*float64)(unsafe.Add(a, uint32(l2)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dQ == 7 {
		goto y
	}
	h = au
z:
	if h == 0 {
		i = au
		goto A
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = cy
A:
	if i == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[2])))
	if int32(uint32(N)>>16) != i {
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	av = c + cz
	aw = N & 65535
	ax = aw << 3
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dR
	gf = *(*float64)(unsafe.Add(a, uint32(av+ax+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = gf
B:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	Fn10157(m, b+1392, b+1136, 214544, 3351408)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bA = 4647767592004485120
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bA
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bC
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dV
	Fn9870(m, b+1360, b+1120, b+1104, b+1088)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bE
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bF
	dW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bF
	Fn2220(m, b+1360, b+1072, b+1056)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bG
	bH = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bH
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bG
	Fn9906(m, b+1344, b+1040, b+1024)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(bI+-1) {
		goto C
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		goto b
	}
g:
	aK = 0
	gi = *(*float64)(unsafe.Add(a, uint32(l2)))
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if en == 7 {
		goto D
	}
	l = aK
E:
	if l == 0 {
		n = aK
		goto F
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = cP
F:
	if n == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[3])))
	if int32(uint32(P)>>16) != n {
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aL = c + cQ
	aM = P & 65535
	aN = aM << 3
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eo
	gj = *(*float64)(unsafe.Add(a, uint32(aL+aN+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gj
G:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = af
	Fn10157(m, b+1248, b+816, 214544, 3351696)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ah
	er = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eu
	Fn9870(m, b+1248, b+800, b+784, b+768)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ew
	aO = 0
	gk = *(*float64)(unsafe.Add(a, uint32(l2)))
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ex == 7 {
		goto H
	}
	o = aO
I:
	if o == 0 {
		p = aO
		goto J
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cU
J:
	if p == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[4])))
	if int32(uint32(Q)>>16) != p {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aP = c + cV
	aQ = Q & 65535
	aR = aQ << 3
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ey
	gl = *(*float64)(unsafe.Add(a, uint32(aP+aR+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gl
K:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ak
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eG
	Fn9876(m, b+1248, b+736, b+720, b+704, b+688)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aS = 0
	gm = *(*float64)(unsafe.Add(a, uint32(l2)))
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eH == 7 {
		goto L
	}
	q = aS
M:
	if q == 0 {
		r = aS
		goto N
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cY
N:
	if r == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[5])))
	if int32(uint32(R)>>16) != r {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aT = c + cZ
	aU = R & 65535
	aV = aU << 3
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eI
	gn = *(*float64)(unsafe.Add(a, uint32(aT+aV+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gn
O:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bO
	Fn10157(m, b+1248, b+656, 263368, 3351912)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bQ
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bS+-1) {
		goto P
	}
	cr = *(*float64)(unsafe.Add(a, uint32(l4)))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto k
	}
c:
	a4 = 0
	gt = *(*float64)(unsafe.Add(a, uint32(l2)))
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fa == 7 {
		goto Q
	}
	w = a4
R:
	if w == 0 {
		x = a4
		goto S
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = db
S:
	if x == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[6])))
	if int32(uint32(U)>>16) != x {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	a5 = c + dc
	a6 = U & 65535
	a7 = a6 << 3
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fb
	gu = *(*float64)(unsafe.Add(a, uint32(a5+a7+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gu
T:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bW
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fe
	if base.I32_wrap_i64(bW) == 0 {
		goto U
	}
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bX
	bY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bY
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bY
	Fn9166(m, b+1248, b+464, 263368, b+448, 3352272, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fk
	a8 = 0
	gv = *(*float64)(unsafe.Add(a, uint32(l2)))
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fl == 7 {
		goto V
	}
	y = a8
W:
	if y == 0 {
		z = a8
		goto X
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = df
X:
	if z == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[7])))
	if int32(uint32(V)>>16) != z {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	a9 = c + dg
	ba = V & 65535
	bb = ba << 3
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fm
	gw = *(*float64)(unsafe.Add(a, uint32(a9+bb+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gw
Y:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = an
	bZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bZ
	b0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ao
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	Fn9876(m, b+1248, b+416, b+400, b+384, b+368)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(b1+-1) {
		goto Z
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) == 1 {
		goto n
	}
d:
	bk = 0
	gB = *(*float64)(unsafe.Add(a, uint32(l2)))
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fJ == 7 {
		goto aa
	}
	E = bk
ab:
	if E == 0 {
		F = bk
		goto ac
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = du
ac:
	if F == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[8])))
	if int32(uint32(Y)>>16) != F {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bl = c + dv
	bm = Y & 65535
	bn = bm << 3
	fK = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fK
	gC = *(*float64)(unsafe.Add(a, uint32(bl+bn+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gC
ad:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	Fn10157(m, b+1248, b+224, 214584, 3352848)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ca
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fO
	Fn9881(m, b+1248, b+208, b+192)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bo = 0
	gD = *(*float64)(unsafe.Add(a, uint32(l2)))
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fP == 7 {
		goto ae
	}
	G = bo
af:
	if G == 0 {
		H = bo
		goto ag
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = dz
ag:
	if H == 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[9])))
	if int32(uint32(Z)>>16) != H {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bp = c + dA
	bq = Z & 65535
	br = bq << 3
	fQ = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fQ
	gE = *(*float64)(unsafe.Add(a, uint32(bp+br+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gE
ah:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cc
	Fn10157(m, b+1248, b+160, 214584, 3352992)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fU
	Fn9881(m, b+1248, b+144, b+128)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bs = 0
	gF = *(*float64)(unsafe.Add(a, uint32(l2)))
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fV == 7 {
		goto ai
	}
	I = bs
aj:
	if I == 0 {
		J = bs
		goto ak
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = dE
ak:
	if J == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[10])))
	if int32(uint32(aa)>>16) != J {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bt = c + dF
	bu = aa & 65535
	bv = bu << 3
	fW = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fW
	gG = *(*float64)(unsafe.Add(a, uint32(bt+bv+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gG
al:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cg
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fZ
	if base.I32_wrap_i64(cg) == 0 {
		goto am
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f3
	Fn9166(m, b+1248, b+96, 263368, b+80, 3353136, 1)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f5
	bw = 0
	gH = *(*float64)(unsafe.Add(a, uint32(l2)))
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f6 == 7 {
		goto an
	}
	K = bw
ao:
	if K == 0 {
		L = bw
		goto ap
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = dI
ap:
	if L == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[11])))
	if int32(uint32(ab)>>16) != L {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bx = c + dJ
	by = ab & 65535
	bz = by << 3
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(bx+by+bz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f7
	gI = *(*float64)(unsafe.Add(a, uint32(bx+bz+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gI
s:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aq
	ch = 4681460476570238976
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ch
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gd
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ci
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	dL = m.ExcPending
	if dL == 0 {
		m.G0 = b + 3488
		return
	}
a:
	return
y:
	h = base.I32_trunc_sat_f64_u(ge)
	goto z
f:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dT
	Fn9162(m, b+1360, b+1152, 268120, 3351336)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto B
b:
	ay = 0
	gg = *(*float64)(unsafe.Add(a, uint32(l2)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d2 == 7 {
		goto aq
	}
	j = ay
ar:
	if j == 0 {
		k = ay
		goto as
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = cG
as:
	if k == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[12])))
	if int32(uint32(O)>>16) != k {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	az = c + cH
	aA = O & 65535
	aB = aA << 3
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d3
	gh = *(*float64)(unsafe.Add(a, uint32(az+aB+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gh
at:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bJ
	Fn10157(m, b+1408, b+976, 267608, 3351552)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d9
	Fn9881(m, b+1248, b+960, b+944)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ae
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ea
	if base.I32_wrap_i64(ae) != 4 {
		goto au
	}
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bL
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ec
	bM = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bL
	Fn9070(m, b+1376, 6, b+912, b+896)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
av:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if base.I32_wrap_i64(bN) != 4 {
		goto aw
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ei
	Fn9070(m, b+1328, 7, b+864, b+848)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
ax:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = em
	goto g
C:
	if bI == 0 {
		goto b
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d1
	cF = Fn10003(m, b+1008)
	a = m.M
	if cF != 0 {
		goto g
	}
	goto b
aq:
	j = base.I32_trunc_sat_f64_u(gg)
	goto ar
t:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d5
	Fn9162(m, b+1248, b+992, 268136, 3351480)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto at
au:
	if ae == 1 {
		aC = b + 1392
		goto ay
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ee
	Fn9067(m, b+1248, b+928)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aC = b + 1248
ay:
	e = *(*float64)(unsafe.Add(a, uint32(aC)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto az
	}
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(aE & 24)
	goto av
az:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		aD = 0
		goto aB
	}
	cl = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), cl)), e)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto aC
	}
	cm = ar
aD:
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cm))
aB:
	aE = aD
	goto aA
aC:
	cm = base.F64_add(ar, cl)
	goto aD
aw:
	if bN == 1 {
		aF = b + 1360
		goto aE
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ek
	Fn9067(m, b+1248, b+880)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aF = b + 1248
aE:
	f = *(*float64)(unsafe.Add(a, uint32(aF)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aG:
	g = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_s(aJ | aH)
	goto ax
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aG = 0
		goto aJ
	}
	cn = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), cn)), f)
	if base.F64_lt(as, float64(0)) != 0 {
		goto aK
	}
	co = as
aL:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(co))
aJ:
	aH = aG
	goto aG
aK:
	co = base.F64_add(as, cn)
	goto aL
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		aI = 0
		goto aM
	}
	cp = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), cp)), g)
	if base.F64_lt(at, float64(0)) != 0 {
		goto aN
	}
	cq = at
aO:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cq))
aM:
	aJ = aI
	goto aI
aN:
	cq = base.F64_add(at, cp)
	goto aO
D:
	l = base.I32_trunc_sat_f64_u(gi)
	goto E
h:
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eq
	Fn9162(m, b+1248, b+832, 268136, 3351624)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto G
H:
	o = base.I32_trunc_sat_f64_u(gk)
	goto I
i:
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eA
	Fn9162(m, b+1248, b+752, 244592, 3351768)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto K
L:
	q = base.I32_trunc_sat_f64_u(gm)
	goto M
j:
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eK
	Fn9162(m, b+1248, b+672, 245536, 3351840)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto O
am:
	Fn10017(m, 42, 96824)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn10017(m, 42, 96824)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 42, 96824)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn10017(m, 42, 96824)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aW = 0
	gp = *(*float64)(unsafe.Add(a, uint32(l2)))
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eN == 7 {
		goto aR
	}
	s = aW
aS:
	if s == 0 {
		t = aW
		goto aT
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = c3
aT:
	if t == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[13])))
	if int32(uint32(S)>>16) != t {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aX = c + c4
	aY = S & 65535
	aZ = aY << 3
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eO
	gq = *(*float64)(unsafe.Add(a, uint32(aX+aZ+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gq
aU:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bT
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eR
	if base.I32_wrap_i64(bT) == 0 {
		goto aQ
	}
	bU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bU
	bV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bV
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bV
	Fn9166(m, b+1248, b+608, 263368, b+592, 3352056, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eX
	a0 = 0
	gr = *(*float64)(unsafe.Add(a, uint32(l2)))
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eY == 7 {
		goto aV
	}
	u = a0
aW:
	if u == 0 {
		v = a0
		goto aX
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = c7
aX:
	if v == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[14])))
	if int32(uint32(T)>>16) != v {
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	a1 = c + c8
	a2 = T & 65535
	a3 = a2 << 3
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eZ
	gs = *(*float64)(unsafe.Add(a, uint32(a1+a3+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gs
aY:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = am
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e9
	Fn9933(m, b+1248, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto c
P:
	if bS == 0 {
		goto c
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eM
	c2 = Fn10003(m, b+640)
	a = m.M
	if c2 == 0 {
		goto c
	}
	goto k
aR:
	s = base.I32_trunc_sat_f64_u(gp)
	goto aS
u:
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eQ
	Fn9162(m, b+1248, b+624, 245536, 3351984)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto aU
aV:
	u = base.I32_trunc_sat_f64_u(gr)
	goto aW
v:
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e1
	Fn9162(m, b+1248, b+576, 281024, 3352128)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aY
Q:
	w = base.I32_trunc_sat_f64_u(gt)
	goto R
l:
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fd
	Fn9162(m, b+1248, b+480, 245536, 3352200)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto T
V:
	y = base.I32_trunc_sat_f64_u(gv)
	goto W
m:
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fo
	Fn9162(m, b+1248, b+432, 244920, 3352344)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto Y
n:
	bc = 0
	gx = *(*float64)(unsafe.Add(a, uint32(l2)))
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fv == 7 {
		goto aZ
	}
	A = bc
a0:
	if A == 0 {
		B = bc
		goto a1
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dk
a1:
	if B == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[15])))
	if int32(uint32(W)>>16) != B {
		goto w
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bd = c + dl
	be = W & 65535
	bf = be << 3
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fw
	gy = *(*float64)(unsafe.Add(a, uint32(bd+bf+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gy
a2:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b2
	bg = 0
	gz = *(*float64)(unsafe.Add(a, uint32(l2)))
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fz == 7 {
		goto a3
	}
	C = bg
a4:
	if C == 0 {
		D = bg
		goto a5
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dn
a5:
	if D == 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[16])))
	if int32(uint32(X)>>16) != D {
		goto x
	}
	do = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bh = c + do
	bi = X & 65535
	bj = bi << 3
	fA = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fA
	gA = *(*float64)(unsafe.Add(a, uint32(bh+bj+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gA
a6:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b4
	Fn10157(m, b+1248, b+304, 245768, 3352560)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b6
	Fn10157(m, b+1248, b+288, 45288, 3352632)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fE
	ds = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	if ds == 0 {
		goto aP
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fI
	Fn9166(m, b+1248, b+272, 263088, b+256, 3352704, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto d
Z:
	if b1 == 0 {
		goto d
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fu
	dj = Fn10003(m, b+352)
	a = m.M
	if dj == 0 {
		goto d
	}
	goto n
aZ:
	A = base.I32_trunc_sat_f64_u(gx)
	goto a0
w:
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fy
	Fn9162(m, b+1248, b+336, 245536, 3352416)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto a2
a3:
	C = base.I32_trunc_sat_f64_u(gz)
	goto a4
x:
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fC
	Fn9162(m, b+1248, b+320, 245536, 3352488)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a6
aa:
	E = base.I32_trunc_sat_f64_u(gB)
	goto ab
o:
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fM
	Fn9162(m, b+1248, b+240, 268136, 3352776)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto ad
ae:
	G = base.I32_trunc_sat_f64_u(gD)
	goto af
p:
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fS
	Fn9162(m, b+1248, b+176, 268120, 3352920)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto ah
ai:
	I = base.I32_trunc_sat_f64_u(gF)
	goto aj
q:
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fY
	Fn9162(m, b+1248, b+112, 245536, 3353064)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto al
an:
	K = base.I32_trunc_sat_f64_u(gH)
	goto ao
r:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f9
	Fn9162(m, b+1248, b+64, 245008, 3353208)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn3666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a8, b, a9, ba, e, d, bb, bc, bd, A, be, J, i, bf, bg, K int32
	var bh, bi, L, j, bj, bk, N, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, O, B, bF, f, P int32
	var bG, bH, Q, bI, C, bJ, bK, bL, R, S, bM, bN, bO, T, o, bP int32
	var p, D, bQ, U, V, W, bR, bS, bT, n, h, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, X, b4, b5, b6, q, r, Y, Z, b7, b8, b9 int32
	var c, aa, ab, ca, cb, cc, cd, ce, cf, ac, cg, ch, ci, cj, ck, ad int64
	var cl, cm, ae, af, cn, ag, co, cp, cq, cr, cs, ah, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, s, E, ai, cH, t, cI int64
	var cJ, cK, aj, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, u, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, v, F, ak, df, w, dg, dh, di, al, dj, dk, dl, am, an int64
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, ao, ap, dy, dz int64
	var dA, dB, x, dC, dD, dE, dF, dG, dH, dI, dJ, aq, ar, dK, as, dL int64
	var dM, dN, dO, k, dP, dQ, dR, dS, l, at, au, dT, dU, dV, dW, dX int64
	var av, dY, dZ, d0, d1, d2, d3, aw, ax, d4, d5, d6, d7, ay, az, aA int64
	var d8, aB, d9, ea, eb, G, H, aC, aD, aE, y, ec, ed, ee, ef, eg int64
	var aF, eh, ei, ej, aG, ek, el, aH, aI, aJ, em, en, eo, ep, eq, er int64
	var es, et, eu, aK, aL, aM, aN, ev, ew, ex, ey, ez, eA, eB, eC, aO int64
	var aP, eD, eE, eF, eG, eH, eI, eJ, eK, aQ, eL, eM, aR, aS, z, eN int64
	var eO, eP, eQ, aT, aU, I, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var aV, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int64
	var fc, g, fd, fe, ff, aW, fg, fh, aX, fi, fj, aY, fk, fl, fm, aZ float64
	var fn, fo, fp, fq, a0, a1, fr, a2, a3, fs, ft, fu, fv, fw, a4, a5 float64
	var fx, a6, a7, fy, fz, fA float64
	a8 = m.G0
	b = a8 - 4144
	m.G0 = b
	if 33030144 <= uint32(b+2096) {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a9-(b+2096)) < 131073 {
		goto j
	}
	Fn8678(m, b+2096)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	fc = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = fc
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 37
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[17]))))
	fd = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aa
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cb
	Fn9876(m, b+2000, b+1520, b+1504, b+1488, b+1472)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cf
	Fn10157(m, b+1984, b+1456, 3152, 6128592)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1120)))
	fe = *(*float64)(unsafe.Add(a, uint32(d)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = g
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ac
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ci
	Fn10157(m, b+2032, b+1440, 487464, 6128664)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ck
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if base.B2i32(ad == 0) == 0 {
		goto o
	}
	aW = float64(0)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = aW
	A = Fn10106(m, 0, 2)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cm
	Fn10157(m, b+1728, b+1424, 128032, 6128736)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ae
	J = 3
	Fn9120(m, b+1952, J)
	a = m.M
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	i = e + base.I32_trunc_sat_f64_u(fg)
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cn)
	bf = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bf)
	bg = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(bg)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4688354277037441024
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = fh
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if K != 0 {
		goto q
	}
	bh = Fn10115(m, 896792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(bh)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ag
	co = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cq
	Fn9394(m, b+1728, b+1408, 2614848, b+1392)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
r:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cs
	Fn10112(m, A, 0, b+1376)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+A))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 72
	aX = base.F64_convert_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = aX
	L = 3
	Fn9120(m, b+1920, L)
	a = m.M
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	j = e + base.I32_trunc_sat_f64_u(fi)
	bj = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(bj)
	bk = 18439
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(bk)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695950115678978048
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = aX
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if N != 0 {
		goto s
	}
	bl = Fn10115(m, 896832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(bl)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ah
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cv
	Fn9394(m, b+1728, b+1360, 2614920, b+1344)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
t:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cD
	Fn9876(m, b+1728, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cE
	fj = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = fj
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cG
	s = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = g
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	aY = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = s
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	fk = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ai
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cH
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = t
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = E
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cK
	Fn9876(m, b+1728, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aj
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cL
	if base.I32_wrap_i64(aj) != 72 {
		goto u
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bp = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fl))+12))
	if bp == 0 {
		goto v
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cN
	Fn10157(m, b+1872, b+1152, 212544, 6128808)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cR
	Fn9881(m, b+1888, b+1136, b+1120)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
w:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cX
x:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = u
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = u
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = db
	Fn9933(m, b+1728, b+1088, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dc
	fm = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = fm
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = de
	v = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = g
	F = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[17]))))
	aZ = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = v
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	fn = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ak
	df = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = df
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = w
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = F
	di = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = di
	Fn9876(m, b+1728, b+1008, b+992, b+976, b+960)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = al
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dj
	if base.I32_wrap_i64(al) != 72 {
		goto y
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bx = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fo))+12))
	if bx == 0 {
		goto z
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dl
	Fn10157(m, b+1728, b+896, 212544, 6128880)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = am
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dn
	Fn9881(m, b+1728, b+880, b+864)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dp
A:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dv
B:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = x
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = x
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dJ
	Fn9933(m, b+1728, b+832, b+816, b+800, b+784, b+768)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ar
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dK
	as = ar & 4294967295
	if as == 72 {
		goto C
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dM
	Fn9115(m, b+2048, b+752)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dO
	Fn10116(m, b+736)
	a = m.M
C:
	fp = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	O = base.I32_trunc_sat_f64_u(fp)
	B = e + O
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	f = 0
b:
	if as != 72 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if P <= f {
		goto c
	}
	if uint32(P) <= uint32(f) {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bG) <= uint32(f) {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bH+f<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = k
e:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aA
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d8
	if base.I32_wrap_i64(aA) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(O)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d9
	Fn9424(m, b+1728, b+592, f)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eb
F:
	n = b + 2000
	h = f + 1
f:
	G = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = G
	H = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = g
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aC
	fu = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = fu
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	fv = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = G
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	fw = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aC
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = y
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	Fn9933(m, b+1728, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aF
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eh
	if base.I32_wrap_i64(aF) != 6 {
		goto G
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ej
	Fn8778(m, b+1568, b+416)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(aG+-1) {
		goto H
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto k
	}
l:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eD
	Fn9870(m, b+1728, b+304, b+288, b+272)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eI
I:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eK
J:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if 1 < uint64(aQ+-1) {
		goto K
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) != 1 {
		f = h
		goto b
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = g
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aR
	fy = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = fy
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aS
	fz = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fz
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eQ
	Fn9876(m, b+1728, b+240, b+224, b+208, b+192)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	Fn10157(m, b+1792, b+176, 3152, 6129024)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if I == 0 {
		f = h
		goto b
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	X = base.I32_trunc_sat_f64_u(fA)
	if I != 7 {
		goto M
	}
	if X == 0 {
		f = h
		goto b
	}
M:
	if base.I32_wrap_i64(I) != 72 {
		goto N
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e+X)+12))
	if b4 == 0 {
		goto O
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eS
	Fn10157(m, b+1776, b+96, 111680, 6129096)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eY
	Fn9870(m, b+1728, b+80, b+64, b+48)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		f = h
		goto b
	}
a:
	return
o:
	ff = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	aW = base.F64_convert_i32_u(base.B2i32(ad != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ff) != 0))
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(K)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(N)
	goto t
u:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cZ
	Fn10157(m, b+1840, b+1200, 212544, 6325080)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c3
	Fn9881(m, b+1904, b+1184, b+1168)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto x
v:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cT
	Fn8734(m, b+1728, b+1104)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cV
	goto w
y:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dx
	Fn10157(m, b+1728, b+944, 212544, 6325152)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ao
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dz
	Fn9881(m, b+1728, b+928, b+912)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dB
	goto B
z:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dr
	Fn8734(m, b+1728, b+848)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dt
	goto A
d:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = az
	goto e
c:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if dV != 0 {
		goto P
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	if base.I32_trunc_sat_f64_u(fr) == 0 {
		goto Q
	}
P:
	Fn10117(m)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dX
	Fn9116(m, b+1728, b+688)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
Q:
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(av+-1) {
		goto R
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) != 1 {
		goto g
	}
m:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	m.G0 = b + 4144
	return
D:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dQ
	Fn9207(m, b+1728, b+720)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dS
	fq = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	C = e + base.I32_trunc_sat_f64_u(fq)
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bJ) < 3 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bK) <= 2 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+bL)+16))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = l
i:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(au+-1) {
		goto T
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) != 1 {
		n = b + 1840
		h = f
		goto f
	}
	goto c
E:
	if k&4398046511104 != 0 {
		Q = b + 1728
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
h:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = at
	goto i
S:
	if l&4398046511104 != 0 {
		R = b + 1600
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
T:
	S = b + 1840
	if au == 0 {
		n = S
		h = f
		goto f
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dU
	bM = Fn10003(m, b+704)
	a = m.M
	if bM == 0 {
		n = S
		h = f
		goto f
	}
	goto c
g:
	T = 0
	fs = *(*float64)(unsafe.Add(a, uint32(l2)))
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d0 == 7 {
		goto U
	}
	o = T
V:
	if o == 0 {
		p = T
		goto W
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(e+o)+6)))
	p = bP
W:
	if p == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+p<<2&28)+uint32(_consts[30])))
	if int32(uint32(D)>>16) != p {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e+o)+12))
	U = e + bQ
	V = D & 65535
	W = V << 3
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d1
	ft = *(*float64)(unsafe.Add(a, uint32(U+W+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = ft
X:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aw
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d4
	Fn9901(m, b+1728, b+640, b+624, b+608)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto m
R:
	if av == 0 {
		goto g
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dZ
	bO = Fn10003(m, b+672)
	a = m.M
	if bO != 0 {
		goto m
	}
	goto g
U:
	o = base.I32_trunc_sat_f64_u(fs)
	goto V
n:
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d3
	Fn9162(m, b+1728, b+656, 626448, 6129168)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto X
G:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	Fn10157(m, b+1808, b+496, 96720, 6325224)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aN
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eA
	Fn9876(m, b+1728, b+480, b+464, b+448, b+432)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eC
	goto J
k:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aH
	Fn10157(m, b+1728, b+384, 96720, 6128952)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fx
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	em = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = es
	Fn9876(m, b+1728, b+368, b+352, b+336, b+320)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eu
	goto I
H:
	if aG == 0 {
		goto l
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = el
	bV = Fn10003(m, b+400)
	a = m.M
	if bV == 0 {
		goto l
	}
	goto k
K:
	if aQ == 0 {
		f = h
		goto b
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eM
	b1 = Fn10003(m, b+256)
	a = m.M
	if b1 == 0 {
		f = h
		goto b
	}
	goto L
N:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e5
	Fn10157(m, b+1760, b+160, 111680, 6325296)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fb
	Fn9870(m, b+1728, b+144, b+128, b+112)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	f = h
	goto b
O:
	q = Fn10049(m, bF, 72)
	a = m.M
	r = e + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + Y
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e0
	Fn10109(m, q, Z, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(q)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b))) = e3
	Fn9301(m, b+1728, b+Y, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	f = h
	goto b
}
func Fn5132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cn, b, co, cp, ay, c, i, cq, j, R, cr, az, aA, aB, cs, ct int32
	var aC, k, cu, l, S, cv, aD, aE, aF, cw, cx, cy, n, g, cz, e int32
	var aG, cA, T, aH, U, aI, cB, cC, cD, f, aJ, o, cE, p, V, cF int32
	var aK, aL, aM, cG, cH, aN, q, cI, r, W, cJ, aO, aP, aQ, cK, cL int32
	var aR, s, cM, t, X, cN, aS, aT, aU, cO, cP, aV, u, cQ, v, Y int32
	var cR, aW, aX, aY, cS, cT, aZ, w, cU, x, Z, cV, a0, a1, a2, cW int32
	var cX, a3, y, cY, z, aa, cZ, a4, a5, a6, c0, c1, a7, A, c2, B int32
	var ab, c3, a8, a9, ba, c4, c5, c6, C, c7, c8, c9, da, db, dc, dd int32
	var de, df, bb, D, dg, E, ac, dh, bc, bd, be, di, bf, dj, dk, bg int32
	var bh, F, dl, G, ad, dm, bi, bj, bk, dn, do, bl, H, dp, I, ae int32
	var dq, bm, bn, bo, dr, ds, dt, bp, J, du, K, af, dv, bq, br, bs int32
	var dw, bt, dx, dy, dz, dA, dB, dC, dD, L, dE, bu, N, dF, O, ag int32
	var dG, bv, bw, bx, dH, by, dI, dJ int32
	var d, dK, dL, dM, dN, dO, dP, ah, ai, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, bz, bA, dY, dZ, d0, d1, bB, bC, bD, h, d2, d3, d4, bE, d5 int64
	var d6, d7, d8, d9, ea, aj, ak, bF, bG, eb, ec, ed, ee, ef, eg, eh int64
	var ei, al, am, bH, bI, bJ, bK, ej, ek, el, em, en, eo, bL, bM, ep int64
	var eq, er, es, et, eu, ev, ew, an, ao, bN, bO, ex, ey, ez, eA, eB int64
	var eC, bP, bQ, eD, eE, eF, eG, eH, eI, eJ, eK, ap, aq, bR, bS, bT int64
	var bU, eL, eM, eN, eO, eP, eQ, eR, eS, ar, as, bV, bW, eT, eU, eV int64
	var eW, bX, bY, bZ, b0, eX, eY, eZ, e0, e1, e2, b1, b2, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, at, fb, fc, fd, fe, ff, fg, fh, b3, b4, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, P, b5, fs, ft, fu, fv, fw int64
	var fx, fy, fz, fA, fB, fC, fD, fE, au, fF, fG, fH, fI, fJ, fK, b6 int64
	var b7, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, b8, b9, ca, fV, fW int64
	var fX, fY, fZ, f0, f1, cb, f2, f3, f4, f5, f6, av, f7, f8, f9, ga int64
	var gb, cc, cd, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, aw, gn int64
	var gp, gq, gr, gs, gt, gu, gv, gw, ce int64
	var gx, gy, gz, gA, cf, cg, Q, ch, gB, gC, gD, gE, gF, gG, gH, gI float64
	var gJ, gK, gL, gM, gN, gO, gP, ci, cj, ck, gQ, gR, gS, gT, gU, gV float64
	var gW, gX, gY, gZ, cl, cm, g0, g1, g2, g3, ax, g4, g5, g6 float64
	_ = cA
	cn = m.G0
	b = cn - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1552) {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(co-(b+1552)) < 131073 {
		goto g
	}
	Fn8678(m, b+1552)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dL
	ay = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	gx = *(*float64)(unsafe.Add(a, uint32(l3)))
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dM == 7 {
		goto F
	}
	i = ay
G:
	if i == 0 {
		j = ay
		goto H
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = cq
H:
	if j == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[31])))
	if int32(uint32(R)>>16) != j {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	az = c + cr
	aA = R & 65535
	aB = aA << 3
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dN
	gy = *(*float64)(unsafe.Add(a, uint32(az+aB+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gy
I:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ai
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dT
	Fn9870(m, b+1536, b+1200, b+1184, b+1168)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aC = 0
	gz = *(*float64)(unsafe.Add(a, uint32(l3)))
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dU == 7 {
		goto J
	}
	k = aC
K:
	if k == 0 {
		l = aC
		goto L
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cu
L:
	if l == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[32])))
	if int32(uint32(S)>>16) != l {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aD = c + cv
	aE = S & 65535
	aF = aE << 3
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dV
	gA = *(*float64)(unsafe.Add(a, uint32(aD+aF+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gA
M:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bz
	Fn10157(m, b+1504, b+1136, 447736, 3908904)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d1
	Fn10157(m, b+1520, b+1120, 3152, 3908976)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bB
	n = b + 3600
	g = b + 1104
	cz = m.G0
	e = cz - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	if bD == 1 {
		goto N
	}
	cf = float64(0)
O:
	*(*float64)(unsafe.Add(a, uint32(n))) = cf
	if bD != 1 {
		goto P
	}
	cg = *(*float64)(unsafe.Add(a, uint32(g)))
	h = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	d2 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = d4
	aG = Fn10151(m, e+16, e)
	a = m.M
	if aG != 2 {
		f = aG
		goto b
	}
	cA = base.B2i32(base.I32_wrap_i64(h) == 2)
	if base.I32_wrap_i64(h) == 2 {
		goto Q
	}
	Q = cg
R:
	if base.I32_wrap_i64(h) == 2 {
		goto S
	}
	bE = h
T:
	T = base.I32_wrap_i64(bE)
	aH = T & -129
	if aH != 67 {
		goto j
	}
	if T != 1 {
		goto j
	}
	if base.F64_eq(Q, float64(0)) != 0 {
		goto k
	}
	f = 0
b:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	if f != 0 {
		goto U
	}
	ch = float64(1)
V:
	*(*float64)(unsafe.Add(a, uint32(n))) = ch
P:
	m.G0 = e + 32
	gB = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	if base.F64_eq(gB, float64(0)) != 0 {
		goto W
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d6
	aJ = 0
	gC = *(*float64)(unsafe.Add(a, uint32(l3)))
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d7 == 7 {
		goto X
	}
	o = aJ
Y:
	if o == 0 {
		p = aJ
		goto Z
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cE
Z:
	if p == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[33])))
	if int32(uint32(V)>>16) != p {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aK = c + cF
	aL = V & 65535
	aM = aL << 3
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = d8
	gD = *(*float64)(unsafe.Add(a, uint32(aK+aM+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gD
aa:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aj
	bF = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bF
	Fn9870(m, b+3600, b+416, b+400, b+384)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ee
	aN = 0
	gE = *(*float64)(unsafe.Add(a, uint32(l3)))
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ef == 7 {
		goto ab
	}
	q = aN
ac:
	if q == 0 {
		r = aN
		goto ad
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cI
ad:
	if r == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[34])))
	if int32(uint32(W)>>16) != r {
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aO = c + cJ
	aP = W & 65535
	aQ = aP << 3
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eg
	gF = *(*float64)(unsafe.Add(a, uint32(aO+aQ+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gF
ae:
	al = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = al
	bH = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bI
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bJ
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	Fn9876(m, b+3600, b+352, b+336, b+320, b+304)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aR = 0
	gG = *(*float64)(unsafe.Add(a, uint32(l3)))
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if el == 7 {
		goto af
	}
	s = aR
ag:
	if s == 0 {
		t = aR
		goto ah
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cM
ah:
	if t == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[35])))
	if int32(uint32(X)>>16) != t {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aS = c + cN
	aT = X & 65535
	aU = aT << 3
	em = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = em
	gH = *(*float64)(unsafe.Add(a, uint32(aS+aU+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gH
ai:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bL
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eq
	Fn9881(m, b+3600, b+272, b+256)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = es
	aV = 0
	gI = *(*float64)(unsafe.Add(a, uint32(l3)))
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if et == 7 {
		goto aj
	}
	u = aV
ak:
	if u == 0 {
		v = aV
		goto al
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cQ
al:
	if v == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[36])))
	if int32(uint32(Y)>>16) != v {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aW = c + cR
	aX = Y & 65535
	aY = aX << 3
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eu
	gJ = *(*float64)(unsafe.Add(a, uint32(aW+aY+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gJ
am:
	an = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = an
	bN = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bN
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bN
	Fn9870(m, b+3600, b+224, b+208, b+192)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aZ = 0
	gK = *(*float64)(unsafe.Add(a, uint32(l3)))
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ez == 7 {
		goto an
	}
	w = aZ
ao:
	if w == 0 {
		x = aZ
		goto ap
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cU
ap:
	if x == 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[37])))
	if int32(uint32(Z)>>16) != x {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	a0 = c + cV
	a1 = Z & 65535
	a2 = a1 << 3
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eA
	gL = *(*float64)(unsafe.Add(a, uint32(a0+a2+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gL
aq:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eE
	Fn9881(m, b+3600, b+160, b+144)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eG
	a3 = 0
	gM = *(*float64)(unsafe.Add(a, uint32(l3)))
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eH == 7 {
		goto ar
	}
	y = a3
as:
	if y == 0 {
		z = a3
		goto at
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cY
at:
	if z == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[38])))
	if int32(uint32(aa)>>16) != z {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	a4 = c + cZ
	a5 = aa & 65535
	a6 = a5 << 3
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eI
	gN = *(*float64)(unsafe.Add(a, uint32(a4+a6+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gN
au:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ap
	bR = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bR
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bS
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bT
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	Fn9876(m, b+3600, b+112, b+96, b+80, b+64)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eO
	a7 = 0
	gO = *(*float64)(unsafe.Add(a, uint32(l3)))
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eP == 7 {
		goto av
	}
	A = a7
aw:
	if A == 0 {
		B = a7
		goto ax
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = c2
ax:
	if B == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[39])))
	if int32(uint32(ab)>>16) != B {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a8 = c + c3
	a9 = ab & 65535
	ba = a9 << 3
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eQ
	gP = *(*float64)(unsafe.Add(a, uint32(a8+ba+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gP
ay:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ar
	bV = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bV
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	Fn9870(m, b+3600, b+32, b+16, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c6 == 0 {
		goto az
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eW
e:
	m.G0 = b + 3616
	return
a:
	return
F:
	i = base.I32_trunc_sat_f64_u(gx)
	goto G
h:
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dP
	Fn9162(m, b+3600, b+1216, 447672, 3908760)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto I
J:
	k = base.I32_trunc_sat_f64_u(gz)
	goto K
i:
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dX
	Fn9162(m, b+3600, b+1152, 444352, 3908832)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto M
N:
	cf = float64(1)
	goto O
Q:
	Q = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cg))
	goto R
k:
	aI = base.I32_trunc_sat_f64_u(Q)
	if aI != 0 {
		goto aA
	}
	f = 1
	goto b
j:
	U = 0
	if T != 1 {
		f = U
		goto b
	}
	if aH != 67 {
		f = U
		goto b
	}
	if base.F64_ne(Q, float64(0)) != 0 {
		f = U
		goto b
	}
	goto k
S:
	bE = 1
	goto T
aA:
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+aI)))
	f = base.B2i32(cD == cB)
	goto b
U:
	ch = float64(0)
	goto V
W:
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if bY == 1 {
		goto aB
	}
	C = base.I32_wrap_i64(bY)
	if C == 1 {
		goto s
	}
	if C < 6 {
		goto d
	}
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ci) == 0) != 0 {
		goto d
	}
	if C|128 == 195 {
		goto d
	}
	bZ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b0
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b0
	Fn9293(m, b+3600, b+1088, b+1072)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e0
aC:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b1
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b2
	Fn9233(m, b+3600, b+1056, b+1040)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e6
aD:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fa
	Fn10157(m, b+3600, b+1024, 446696, 3909552)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = at
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fb
	if 1 < uint64(at+-1) {
		goto aE
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto t
	}
c:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if au == 0 {
		goto aF
	}
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bg = base.I32_trunc_sat_f64_u(gV)
	if au != 7 {
		goto u
	}
	if bg != 0 {
		goto u
	}
aF:
	fF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fG
	bh = 0
	gW = *(*float64)(unsafe.Add(a, uint32(l3)))
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fH == 7 {
		goto aG
	}
	F = bh
aH:
	if F == 0 {
		G = bh
		goto aI
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = dl
aI:
	if G == 0 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[40])))
	if int32(uint32(ad)>>16) != G {
		goto v
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bi = c + dm
	bj = ad & 65535
	bk = bj << 3
	fI = int64(*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fI
	gX = *(*float64)(unsafe.Add(a, uint32(bi+bk+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gX
aJ:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b6
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fL
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fQ
	Fn9876(m, b+3600, b+496, b+480, b+464, b+448)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
f:
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dJ == 0 {
		goto aK
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gw
	goto e
X:
	o = base.I32_trunc_sat_f64_u(gC)
	goto Y
l:
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ea
	Fn9162(m, b+3600, b+432, 444056, 3909048)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto aa
ab:
	q = base.I32_trunc_sat_f64_u(gE)
	goto ac
m:
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ei
	Fn9162(m, b+3600, b+368, 216, 3909120)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto ae
af:
	s = base.I32_trunc_sat_f64_u(gG)
	goto ag
n:
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eo
	Fn9162(m, b+3600, b+288, 444040, 3909192)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto ai
aj:
	u = base.I32_trunc_sat_f64_u(gI)
	goto ak
o:
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ew
	Fn9162(m, b+3600, b+240, 444056, 3909264)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto am
an:
	w = base.I32_trunc_sat_f64_u(gK)
	goto ao
p:
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eC
	Fn9162(m, b+3600, b+176, 444040, 3909336)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aq
ar:
	y = base.I32_trunc_sat_f64_u(gM)
	goto as
q:
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eK
	Fn9162(m, b+3600, b+128, 216, 3909408)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto au
av:
	A = base.I32_trunc_sat_f64_u(gO)
	goto aw
r:
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eS
	Fn9162(m, b+3600, b+48, 444056, 3909480)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto ay
az:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto e
d:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e2
	goto aC
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = 4691435933252190208
	goto aD
aB:
	if base.F64_ne(ci, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d
	}
	goto s
t:
	db = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if db != 1 {
		goto c
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ff
	Fn8709(m, b+3600, b+992)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	if base.F64_eq(gQ, float64(0)) != 0 {
		goto c
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fh
	Fn10157(m, b+3600, b+976, 446696, 3909624)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b3
	de = Fn10129(m, b+960, 244216, 7)
	a = m.M
	if de != 0 {
		goto aL
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fj
	Fn8863(m, b+3600, b+944)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gR = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	if base.F64_eq(gR, float64(0)) != 0 {
		goto c
	}
aL:
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fl
	bb = 0
	gS = *(*float64)(unsafe.Add(a, uint32(l3)))
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fm == 7 {
		goto aM
	}
	D = bb
aN:
	if D == 0 {
		E = bb
		goto aO
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = dg
aO:
	if E == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[41])))
	if int32(uint32(ac)>>16) != E {
		goto w
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bc = c + dh
	bd = ac & 65535
	be = bd << 3
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fn
	gT = *(*float64)(unsafe.Add(a, uint32(bc+be+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gT
aP:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fr
	bf = c + l1
	gU = *(*float64)(unsafe.Add(a, uint32(bf)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gU
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = P
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fw
	Fn9876(m, b+1408, b+912, b+896, b+880, b+864)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fA = *(*int64)(unsafe.Add(a, uint32(l3)))
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fz
	Fn9876(m, b+3600, b+848, b+832, b+816, b+800)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto f
aE:
	if at == 0 {
		goto c
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fd
	da = Fn10003(m, b+1008)
	a = m.M
	if da == 0 {
		goto c
	}
	goto t
aM:
	D = base.I32_trunc_sat_f64_u(gS)
	goto aN
w:
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fp
	Fn9162(m, b+3600, b+928, 216, 3909696)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aP
u:
	bl = 0
	gY = *(*float64)(unsafe.Add(a, uint32(l3)))
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fR == 7 {
		goto aQ
	}
	H = bl
aR:
	if H == 0 {
		I = bl
		goto aS
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = dp
aS:
	if I == 0 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[42])))
	if int32(uint32(ae)>>16) != I {
		goto x
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bm = c + dq
	bn = ae & 65535
	bo = bn << 3
	fS = int64(*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fS
	gZ = *(*float64)(unsafe.Add(a, uint32(bm+bo+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gZ
aT:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b8
	Fn10157(m, b+1488, b+768, 444368, 3909912)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(ca+-1) {
		goto aU
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto y
	}
z:
	bu = 0
	g5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gi == 7 {
		goto aV
	}
	N = bu
aW:
	if N == 0 {
		O = bu
		goto aX
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = dF
aX:
	if O == 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[43])))
	if int32(uint32(ag)>>16) != O {
		goto A
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bv = c + dG
	bw = ag & 65535
	bx = bw << 3
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	by = bv + bx + ag&65528 + 8
	aw = gj
aY:
	g6 = *(*float64)(unsafe.Add(a, uint32(by)))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aw
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gq = *(*int64)(unsafe.Add(a, uint32(l3)))
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gp
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gu
	Fn9876(m, b+3600, b+576, b+560, b+544, b+528)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto f
aG:
	F = base.I32_trunc_sat_f64_u(gW)
	goto aH
v:
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fK
	Fn9162(m, b+3600, b+512, 216, 3909768)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto aJ
aQ:
	H = base.I32_trunc_sat_f64_u(gY)
	goto aR
x:
	fT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fU
	Fn9162(m, b+3600, b+784, 444352, 3909840)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aT
y:
	bp = 0
	g0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fX == 7 {
		goto aZ
	}
	J = bp
a0:
	if J == 0 {
		K = bp
		goto a1
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = du
a1:
	if K == 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[44])))
	if int32(uint32(af)>>16) != K {
		goto B
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bq = c + dv
	br = af & 65535
	bs = br << 3
	fY = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	bt = bq + bs + af&65528 + 8
	cb = fY
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cb
	g1 = *(*float64)(unsafe.Add(a, uint32(bt)))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = g1
	if base.I32_wrap_i64(au) != 72 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	dx = *(*int32)(unsafe.Add(a, uint32(c+bg)))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(dx)
a4:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if dz != 72 {
		goto a5
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	dA = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(g2))))
	av = 1
	ax = base.F64_convert_i32_u(dA)
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = ax
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if f7 != 1 {
		goto C
	}
	if av != 1 {
		goto C
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.F64_lt(g4, ax) == 0 {
		goto D
	}
	L = b + 1536
E:
	cc = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cd
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ge
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gh
	Fn9876(m, b+3600, b+656, b+640, b+624, b+608)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto f
aU:
	if ca == 0 {
		goto z
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fW
	dt = Fn10003(m, b+752)
	a = m.M
	if dt == 0 {
		goto z
	}
	goto y
aZ:
	J = base.I32_trunc_sat_f64_u(g0)
	goto a0
B:
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f0
	Fn9162(m, b+3600, b+736, 216, 3909984)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	bt = b + 3600
	cb = f1
	goto a2
a3:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f3
	Fn9872(m, b+1408, b+720)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto a4
a5:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f5
	Fn9872(m, b+3600, b+704)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	av = f6
	ax = g3
	goto a6
D:
	L = b + 1440
	goto E
C:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gb
	dC = Fn10149(m, b+688, b+672)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC != -1 {
		goto D
	}
	L = b + 1536
	goto E
aV:
	N = base.I32_trunc_sat_f64_u(g5)
	goto aW
A:
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gl
	Fn9162(m, b+3600, b+592, 216, 3910056)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	by = b + 3600
	aw = gm
	goto aY
aK:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	goto e
}
func Fn5142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var dS, b, dT, dU, dV, c, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, C, D, E, F, G, H, ee, I int32
	var J, K, L, N, O, ef int32
	var P, aS, eg, eh, ei, aT, ej, ek, el, aU, aV, aW, aX, aY, aZ, a0 int64
	var em, en, eo, a1, ep, eq, a2, Q, a3, a4, a5, er, ai, a6, a7, a8 int64
	var es, aj, a9, ba, bb, et, ak, bc, bd, be, eu, al, bf, bg, bh, ev int64
	var am, bi, bj, bk, ew, an, ex, ey, ez, eA, eB, eC, bl, eD, eE, eF int64
	var bm, eG, eH, R, eI, bn, bo, bp, bq, eJ, ao, br, bs, bt, bu, eK int64
	var ap, bv, bw, bx, by, eL, aq, bz, bA, bB, bC, eM, ar, bD, bE, bF int64
	var bG, eN, as, bH, bI, bJ, bK, eO, at, eP, eQ, eR, eS, eT, eU, bL int64
	var eV, eW, eX, bM, eY, eZ, e0, bN, bO, bP, bQ, bR, bS, bT, e1, e2 int64
	var e3, bU, e4, e5, bV, S, bW, bX, bY, e6, au, bZ, b0, b1, e7, av int64
	var b2, b3, b4, e8, aw, b5, b6, b7, e9, ax, b8, b9, ca, fa, ay, cb int64
	var cc, cd, fb, az, fc, fd, fe, ff, fg, fh, ce, fi, fj, fk, cf, fl int64
	var fm, T, fn, cg, ch, ci, cj, fo, aA, ck, cl, cm, cn, fp, aB, co int64
	var cp, cq, cr, fq, aC, cs, ct, cu, cv, fr, aD, cw, cx, cy, cz, fs int64
	var aE, cA, cB, cC, cD, ft, aF, fu, fv, fw, fx, fy, fz, cE, fA, fB int64
	var fC, cF, fD, fE, U, fF, fG, fH, cG, cH, cI, cJ, fI, aG, fJ, fK int64
	var cK, cL, cM, cN, fL, aH, fM, fN, cO, cP, cQ, cR, fO, aI, fP, fQ int64
	var cS, cT, cU, cV, fR, aJ, fS, fT, cW, cX, cY, cZ, fU, aK, fV, fW int64
	var c0, c1, c2, c3, fX, aL, fY, fZ, f0, f1, f2, f3, V, f4, f5, f6 int64
	var c4, c5, c6, c7, f7, aM, f8, f9, c8, c9, da, db, ga, aN, gb, gc int64
	var dc, dd, de, df, gd, aO, ge, gf, dg, dh, di, dj, gg, aP, gh, gi int64
	var dk, dl, dm, dn, gj, aQ, gk, gl, do, dp, dq, dr, gm, aR, gn, gp int64
	var gq, gr, gs, gt int64
	var gu, ds, dt, gv, d, e, f, g, h, i, gw, du, dv, gx, dw, dx float64
	var gy, j, k, l, n, o, p, gz, dy, dz, gA, q, r, s, t, u float64
	var v, gB, dA, dB, gC, dC, dD, gD, w, x, y, z, A, B, gE, dE float64
	var dF, gF, W, gG, dG, X, gH, dH, Y, gI, dI, Z, gJ, dJ, aa, gK float64
	var dK, ab, gL, dL, gM, ac, gN, dM, ad, gO, dN, ae, gP, dO, af, gQ float64
	var dP, ag, gR, dQ, ah, gS, dR float64
	dS = m.G0
	b = dS - 3536
	m.G0 = b
	if 33030144 <= uint32(b+1488) {
		goto C
	}
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dT-(b+1488)) < 131073 {
		goto C
	}
	Fn8678(m, b+1488)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
C:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = P
	dV = *(*int32)(unsafe.Add(a, _consts[0]))
	c = dV + l1
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aS
	gu = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gu
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ei
	Fn9878(m, b+1424, b+800, b+784)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(aT+-1) {
		goto aV
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) == 1 {
		goto D
	}
E:
	gx = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gx
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bl
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eD
	Fn9878(m, b+1304, b+656, b+640)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	if 1 < uint64(bm+-1) {
		goto aW
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1304))
	dx = float64(0)
	if base.F64_gt(dw, dx)|base.F64_lt(dw, dx) == 1 {
		goto F
	}
G:
	gz = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gz
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bL
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eV
	Fn9878(m, b+1200, b+560, b+544)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(bM+-1) {
		goto aX
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	dz = float64(0)
	if base.F64_gt(dy, dz)|base.F64_lt(dy, dz) == 1 {
		goto H
	}
I:
	gC = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gC
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ce
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fi
	Fn9878(m, b+1080, b+416, b+400)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	if 1 < uint64(cf+-1) {
		goto aY
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1080))
	dD = float64(0)
	if base.F64_gt(dC, dD)|base.F64_lt(dC, dD) == 1 {
		goto J
	}
K:
	gE = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gE
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cE
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fA
	Fn9878(m, b+976, b+320, b+304)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(cF+-1) {
		goto aZ
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+976))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) == 1 {
		goto L
	}
M:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = V
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = f4
	gM = *(*float64)(unsafe.Add(a, uint32(c)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gM
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f6
	I = b + 128
	c4 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	c5 = c4 + -1
	if 3 < uint64(c5) {
		goto N
	}
	switch base.I32_wrap_i64(c5) {
	default:
	case 1, 2:
		goto N
	case 3:
		goto a0
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(I)))
	if 18444492273895866367 < uint64(c6) {
		goto a1
	}
	c7 = c6
a2:
	aM = c7
O:
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aM
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f9
	J = b + 112
	c8 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	c9 = c8 + -1
	if 3 < uint64(c9) {
		goto P
	}
	switch base.I32_wrap_i64(c9) {
	default:
	case 1, 2:
		goto P
	case 3:
		goto a3
	}
	da = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18444492273895866367 < uint64(da) {
		goto a4
	}
	db = da
a5:
	aN = db
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aN
	gb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gc
	K = b + 96
	dc = *(*int64)(unsafe.Add(a, uint32(K)+8))
	dd = dc + -1
	if 3 < uint64(dd) {
		goto R
	}
	switch base.I32_wrap_i64(dd) {
	default:
	case 1, 2:
		goto R
	case 3:
		goto a6
	}
	de = *(*int64)(unsafe.Add(a, uint32(K)))
	if 18444492273895866367 < uint64(de) {
		goto a7
	}
	df = de
a8:
	aO = df
S:
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aO
	ge = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gf
	L = b + 80
	dg = *(*int64)(unsafe.Add(a, uint32(L)+8))
	dh = dg + -1
	if 3 < uint64(dh) {
		goto T
	}
	switch base.I32_wrap_i64(dh) {
	default:
	case 1, 2:
		goto T
	case 3:
		goto a9
	}
	di = *(*int64)(unsafe.Add(a, uint32(L)))
	if 18444492273895866367 < uint64(di) {
		goto ba
	}
	dj = di
bb:
	aP = dj
U:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aP
	gh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gi
	N = b + 64
	dk = *(*int64)(unsafe.Add(a, uint32(N)+8))
	dl = dk + -1
	if 3 < uint64(dl) {
		goto V
	}
	switch base.I32_wrap_i64(dl) {
	default:
	case 1, 2:
		goto V
	case 3:
		goto bc
	}
	dm = *(*int64)(unsafe.Add(a, uint32(N)))
	if 18444492273895866367 < uint64(dm) {
		goto bd
	}
	dn = dm
be:
	aQ = dn
W:
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aQ
	gk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gl
	O = b + 48
	do = *(*int64)(unsafe.Add(a, uint32(O)+8))
	dp = do + -1
	if 3 < uint64(dp) {
		goto X
	}
	switch base.I32_wrap_i64(dp) {
	default:
	case 1, 2:
		goto X
	case 3:
		goto bf
	}
	dq = *(*int64)(unsafe.Add(a, uint32(O)))
	if 18444492273895866367 < uint64(dq) {
		goto bg
	}
	dr = dq
bh:
	aR = dr
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aR
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gt
	Fn9895(m, l0, b+32, b+16, b, 6, b+816)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
b:
	m.G0 = b + 3536
	return
a:
	return
D:
	el = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = el
	gv = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gv
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	aY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	gw = *(*float64)(unsafe.Add(a, uint32(c)+152))
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gw
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a0
	Fn9878(m, b+1408, b+752, b+736)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(a1+-1) {
		goto bi
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) != 1 {
		goto c
	}
bj:
	a2 = -536561673766424
bk:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = Q
	a3 = aU + -1
	if 3 < uint64(a3) {
		goto d
	}
	switch base.I32_wrap_i64(a3) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto bl
	}
	a4 = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(a4) {
		goto bm
	}
	a5 = a4
bn:
	ai = a5
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ai
	a6 = aV + -1
	if 3 < uint64(a6) {
		goto e
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto bo
	}
	a7 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(a7) {
		goto bp
	}
	a8 = a7
bq:
	aj = a8
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aj
	a9 = aW + -1
	if 3 < uint64(a9) {
		goto f
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto br
	}
	ba = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ba) {
		goto bs
	}
	bb = ba
bt:
	ak = bb
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ak
	bc = aX + -1
	if 3 < uint64(bc) {
		goto g
	}
	switch base.I32_wrap_i64(bc) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto bu
	}
	bd = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bd) {
		goto bv
	}
	be = bd
bw:
	al = be
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = al
	bf = aY + -1
	if 3 < uint64(bf) {
		goto h
	}
	switch base.I32_wrap_i64(bf) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto bx
	}
	bg = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bg) {
		goto by
	}
	bh = bg
bz:
	am = bh
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = am
	bi = aZ + -1
	if 3 < uint64(bi) {
		goto i
	}
	switch base.I32_wrap_i64(bi) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bA
	}
	bj = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bj) {
		goto bB
	}
	bk = bj
bC:
	an = bk
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = an
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eC
	Fn9895(m, l0, b+704, b+688, b+672, 7, b+1320)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto b
aV:
	if aT == 0 {
		goto E
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ek
	dX = Fn10003(m, b+768)
	a = m.M
	if dX == 0 {
		goto E
	}
	goto D
c:
	a2 = -536561674306432
	goto bk
bi:
	if a1 == 0 {
		goto c
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eq
	dZ = Fn10003(m, b+720)
	a = m.M
	if dZ != 0 {
		goto bj
	}
	goto c
d:
	ai = aU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto Z
bl:
	if base.F64_ge(d, float64(0)) == 0 {
		goto bD
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
bD:
	er = Fn9997(m, d)
	a = m.M
	ai = er
	goto Z
bm:
	a5 = 9221120237041090560
	goto bn
e:
	aj = aV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto aa
bo:
	if base.F64_ge(e, float64(0)) == 0 {
		goto bE
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
bE:
	es = Fn9997(m, e)
	a = m.M
	aj = es
	goto aa
bp:
	a8 = 9221120237041090560
	goto bq
f:
	ak = aW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto ab
br:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bF
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
bF:
	et = Fn9997(m, f)
	a = m.M
	ak = et
	goto ab
bs:
	bb = 9221120237041090560
	goto bt
g:
	al = aX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto ac
bu:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bG
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
bG:
	eu = Fn9997(m, g)
	a = m.M
	al = eu
	goto ac
bv:
	be = 9221120237041090560
	goto bw
h:
	am = aY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto ad
bx:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bH
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
bH:
	ev = Fn9997(m, h)
	a = m.M
	am = ev
	goto ad
by:
	bh = 9221120237041090560
	goto bz
i:
	an = aZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto ae
bA:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bI
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
bI:
	ew = Fn9997(m, i)
	a = m.M
	an = ew
	goto ae
bB:
	bk = 9221120237041090560
	goto bC
F:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = R
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eI
	gy = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gy
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bo = bn + -1
	if 3 < uint64(bo) {
		goto j
	}
	switch base.I32_wrap_i64(bo) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bJ
	}
	bp = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bp) {
		goto bK
	}
	bq = bp
bL:
	ao = bq
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ao
	k = *(*float64)(unsafe.Add(a, uint32(l3)))
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bs = br + -1
	if 3 < uint64(bs) {
		goto k
	}
	switch base.I32_wrap_i64(bs) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bM
	}
	bt = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bt) {
		goto bN
	}
	bu = bt
bO:
	ap = bu
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ap
	l = *(*float64)(unsafe.Add(a, uint32(l4)))
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bw = bv + -1
	if 3 < uint64(bw) {
		goto l
	}
	switch base.I32_wrap_i64(bw) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bP
	}
	bx = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bx) {
		goto bQ
	}
	by = bx
bR:
	aq = by
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aq
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto m
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bS
	}
	bB = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bB) {
		goto bT
	}
	bC = bB
bU:
	ar = bC
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ar
	o = *(*float64)(unsafe.Add(a, uint32(l6)))
	bD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bE = bD + -1
	if 3 < uint64(bE) {
		goto n
	}
	switch base.I32_wrap_i64(bE) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bV
	}
	bF = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(bF) {
		goto bW
	}
	bG = bF
bX:
	as = bG
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = as
	p = *(*float64)(unsafe.Add(a, uint32(l7)))
	bH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	bI = bH + -1
	if 3 < uint64(bI) {
		goto o
	}
	switch base.I32_wrap_i64(bI) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bY
	}
	bJ = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(bJ) {
		goto bZ
	}
	bK = bJ
b0:
	at = bK
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = -536561673766408
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = at
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eU
	Fn9895(m, l0, b+608, b+592, b+576, 7, b+1216)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto b
aW:
	if bm == 0 {
		goto G
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eH
	d2 = Fn10003(m, b+624)
	a = m.M
	if d2 == 0 {
		goto G
	}
	goto F
j:
	ao = bn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto af
bJ:
	if base.F64_ge(j, float64(0)) == 0 {
		goto b1
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto j
	}
b1:
	eJ = Fn9997(m, j)
	a = m.M
	ao = eJ
	goto af
bK:
	bq = 9221120237041090560
	goto bL
k:
	ap = br<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto ag
bM:
	if base.F64_ge(k, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto k
	}
b2:
	eK = Fn9997(m, k)
	a = m.M
	ap = eK
	goto ag
bN:
	bu = 9221120237041090560
	goto bO
l:
	aq = bv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto ah
bP:
	if base.F64_ge(l, float64(0)) == 0 {
		goto b3
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto l
	}
b3:
	eL = Fn9997(m, l)
	a = m.M
	aq = eL
	goto ah
bQ:
	by = 9221120237041090560
	goto bR
m:
	ar = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto ai
bS:
	if base.F64_ge(n, float64(0)) == 0 {
		goto b4
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto m
	}
b4:
	eM = Fn9997(m, n)
	a = m.M
	ar = eM
	goto ai
bT:
	bC = 9221120237041090560
	goto bU
n:
	as = bD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto aj
bV:
	if base.F64_ge(o, float64(0)) == 0 {
		goto b5
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto n
	}
b5:
	eN = Fn9997(m, o)
	a = m.M
	as = eN
	goto aj
bW:
	bG = 9221120237041090560
	goto bX
o:
	at = bH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto ak
bY:
	if base.F64_ge(p, float64(0)) == 0 {
		goto b6
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto o
	}
b6:
	eO = Fn9997(m, p)
	a = m.M
	at = eO
	goto ak
bZ:
	bK = 9221120237041090560
	goto b0
H:
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e0
	gA = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gA
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = *(*float64)(unsafe.Add(a, uint32(l5)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	u = *(*float64)(unsafe.Add(a, uint32(l6)))
	bR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	v = *(*float64)(unsafe.Add(a, uint32(l7)))
	bS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	gB = *(*float64)(unsafe.Add(a, uint32(c)+152))
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bT
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gB
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bT
	Fn9878(m, b+1184, b+512, b+496)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(bU+-1) {
		goto b7
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) != 1 {
		goto p
	}
b8:
	bV = -536561673766400
b9:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = S
	bW = bN + -1
	if 3 < uint64(bW) {
		goto q
	}
	switch base.I32_wrap_i64(bW) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto ca
	}
	bX = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(bX) {
		goto cb
	}
	bY = bX
cc:
	au = bY
al:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = au
	bZ = bO + -1
	if 3 < uint64(bZ) {
		goto r
	}
	switch base.I32_wrap_i64(bZ) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto cd
	}
	b0 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(b0) {
		goto ce
	}
	b1 = b0
cf:
	av = b1
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = av
	b2 = bP + -1
	if 3 < uint64(b2) {
		goto s
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto cg
	}
	b3 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(b3) {
		goto ch
	}
	b4 = b3
ci:
	aw = b4
an:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aw
	b5 = bQ + -1
	if 3 < uint64(b5) {
		goto t
	}
	switch base.I32_wrap_i64(b5) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto cj
	}
	b6 = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(b6) {
		goto ck
	}
	b7 = b6
cl:
	ax = b7
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ax
	b8 = bR + -1
	if 3 < uint64(b8) {
		goto u
	}
	switch base.I32_wrap_i64(b8) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto cm
	}
	b9 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(b9) {
		goto cn
	}
	ca = b9
co:
	ay = ca
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ay
	cb = bS + -1
	if 3 < uint64(cb) {
		goto v
	}
	switch base.I32_wrap_i64(cb) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto cp
	}
	cc = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(cc) {
		goto cq
	}
	cd = cc
cr:
	az = cd
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = az
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fh
	Fn9895(m, l0, b+464, b+448, b+432, 7, b+1096)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto b
aX:
	if bM == 0 {
		goto I
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eZ
	d5 = Fn10003(m, b+528)
	a = m.M
	if d5 == 0 {
		goto I
	}
	goto H
p:
	bV = -536561674306424
	goto b9
b7:
	if bU == 0 {
		goto p
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e5
	d7 = Fn10003(m, b+480)
	a = m.M
	if d7 != 0 {
		goto b8
	}
	goto p
q:
	au = bN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto al
ca:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cs
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto q
	}
cs:
	e6 = Fn9997(m, q)
	a = m.M
	au = e6
	goto al
cb:
	bY = 9221120237041090560
	goto cc
r:
	av = bO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto am
cd:
	if base.F64_ge(r, float64(0)) == 0 {
		goto ct
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto r
	}
ct:
	e7 = Fn9997(m, r)
	a = m.M
	av = e7
	goto am
ce:
	b1 = 9221120237041090560
	goto cf
s:
	aw = bP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto an
cg:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cu
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto s
	}
cu:
	e8 = Fn9997(m, s)
	a = m.M
	aw = e8
	goto an
ch:
	b4 = 9221120237041090560
	goto ci
t:
	ax = bQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto ao
cj:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cv
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto t
	}
cv:
	e9 = Fn9997(m, t)
	a = m.M
	ax = e9
	goto ao
ck:
	b7 = 9221120237041090560
	goto cl
u:
	ay = bR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto ap
cm:
	if base.F64_ge(u, float64(0)) == 0 {
		goto cw
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto u
	}
cw:
	fa = Fn9997(m, u)
	a = m.M
	ay = fa
	goto ap
cn:
	ca = 9221120237041090560
	goto co
v:
	az = bS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto aq
cp:
	if base.F64_ge(v, float64(0)) == 0 {
		goto cx
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto v
	}
cx:
	fb = Fn9997(m, v)
	a = m.M
	az = fb
	goto aq
cq:
	cd = 9221120237041090560
	goto cr
J:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = T
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fn
	gD = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gD
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ch = cg + -1
	if 3 < uint64(ch) {
		goto w
	}
	switch base.I32_wrap_i64(ch) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto cy
	}
	ci = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(ci) {
		goto cz
	}
	cj = ci
cA:
	aA = cj
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aA
	x = *(*float64)(unsafe.Add(a, uint32(l3)))
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cl = ck + -1
	if 3 < uint64(cl) {
		goto x
	}
	switch base.I32_wrap_i64(cl) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto cB
	}
	cm = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(cm) {
		goto cC
	}
	cn = cm
cD:
	aB = cn
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aB
	y = *(*float64)(unsafe.Add(a, uint32(l4)))
	co = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cp = co + -1
	if 3 < uint64(cp) {
		goto y
	}
	switch base.I32_wrap_i64(cp) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto cE
	}
	cq = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(cq) {
		goto cF
	}
	cr = cq
cG:
	aC = cr
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aC
	z = *(*float64)(unsafe.Add(a, uint32(l5)))
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ct = cs + -1
	if 3 < uint64(ct) {
		goto z
	}
	switch base.I32_wrap_i64(ct) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto cH
	}
	cu = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(cu) {
		goto cI
	}
	cv = cu
cJ:
	aD = cv
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aD
	A = *(*float64)(unsafe.Add(a, uint32(l6)))
	cw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cx = cw + -1
	if 3 < uint64(cx) {
		goto A
	}
	switch base.I32_wrap_i64(cx) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto cK
	}
	cy = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(cy) {
		goto cL
	}
	cz = cy
cM:
	aE = cz
av:
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aE
	B = *(*float64)(unsafe.Add(a, uint32(l7)))
	cA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	cB = cA + -1
	if 3 < uint64(cB) {
		goto B
	}
	switch base.I32_wrap_i64(cB) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto cN
	}
	cC = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(cC) {
		goto cO
	}
	cD = cC
cP:
	aF = cD
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = -536561673766384
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aF
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fz
	Fn9895(m, l0, b+368, b+352, b+336, 7, b+992)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto b
aY:
	if cf == 0 {
		goto K
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fm
	ea = Fn10003(m, b+384)
	a = m.M
	if ea == 0 {
		goto K
	}
	goto J
w:
	aA = cg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto ar
cy:
	if base.F64_ge(w, float64(0)) == 0 {
		goto cQ
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto w
	}
cQ:
	fo = Fn9997(m, w)
	a = m.M
	aA = fo
	goto ar
cz:
	cj = 9221120237041090560
	goto cA
x:
	aB = ck<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto as
cB:
	if base.F64_ge(x, float64(0)) == 0 {
		goto cR
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto x
	}
cR:
	fp = Fn9997(m, x)
	a = m.M
	aB = fp
	goto as
cC:
	cn = 9221120237041090560
	goto cD
y:
	aC = co<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto at
cE:
	if base.F64_ge(y, float64(0)) == 0 {
		goto cS
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto y
	}
cS:
	fq = Fn9997(m, y)
	a = m.M
	aC = fq
	goto at
cF:
	cr = 9221120237041090560
	goto cG
z:
	aD = cs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto au
cH:
	if base.F64_ge(z, float64(0)) == 0 {
		goto cT
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto z
	}
cT:
	fr = Fn9997(m, z)
	a = m.M
	aD = fr
	goto au
cI:
	cv = 9221120237041090560
	goto cJ
A:
	aE = cw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto av
cK:
	if base.F64_ge(A, float64(0)) == 0 {
		goto cU
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto A
	}
cU:
	fs = Fn9997(m, A)
	a = m.M
	aE = fs
	goto av
cL:
	cz = 9221120237041090560
	goto cM
B:
	aF = cA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto aw
cN:
	if base.F64_ge(B, float64(0)) == 0 {
		goto cV
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto B
	}
cV:
	ft = Fn9997(m, B)
	a = m.M
	aF = ft
	goto aw
cO:
	cD = 9221120237041090560
	goto cP
L:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = U
	fF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fF
	gF = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fH
	C = b + 272
	cG = *(*int64)(unsafe.Add(a, uint32(C)+8))
	cH = cG + -1
	if 3 < uint64(cH) {
		goto ax
	}
	switch base.I32_wrap_i64(cH) {
	default:
	case 1, 2:
		goto ax
	case 3:
		goto cW
	}
	cI = *(*int64)(unsafe.Add(a, uint32(C)))
	if 18444492273895866367 < uint64(cI) {
		goto cX
	}
	cJ = cI
cY:
	aG = cJ
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aG
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fK
	D = b + 256
	cK = *(*int64)(unsafe.Add(a, uint32(D)+8))
	cL = cK + -1
	if 3 < uint64(cL) {
		goto az
	}
	switch base.I32_wrap_i64(cL) {
	default:
	case 1, 2:
		goto az
	case 3:
		goto cZ
	}
	cM = *(*int64)(unsafe.Add(a, uint32(D)))
	if 18444492273895866367 < uint64(cM) {
		goto c0
	}
	cN = cM
c1:
	aH = cN
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aH
	fM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fN
	E = b + 240
	cO = *(*int64)(unsafe.Add(a, uint32(E)+8))
	cP = cO + -1
	if 3 < uint64(cP) {
		goto aB
	}
	switch base.I32_wrap_i64(cP) {
	default:
	case 1, 2:
		goto aB
	case 3:
		goto c2
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(E)))
	if 18444492273895866367 < uint64(cQ) {
		goto c3
	}
	cR = cQ
c4:
	aI = cR
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aI
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fQ
	F = b + 224
	cS = *(*int64)(unsafe.Add(a, uint32(F)+8))
	cT = cS + -1
	if 3 < uint64(cT) {
		goto aD
	}
	switch base.I32_wrap_i64(cT) {
	default:
	case 1, 2:
		goto aD
	case 3:
		goto c5
	}
	cU = *(*int64)(unsafe.Add(a, uint32(F)))
	if 18444492273895866367 < uint64(cU) {
		goto c6
	}
	cV = cU
c7:
	aJ = cV
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aJ
	fS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fT
	G = b + 208
	cW = *(*int64)(unsafe.Add(a, uint32(G)+8))
	cX = cW + -1
	if 3 < uint64(cX) {
		goto aF
	}
	switch base.I32_wrap_i64(cX) {
	default:
	case 1, 2:
		goto aF
	case 3:
		goto c8
	}
	cY = *(*int64)(unsafe.Add(a, uint32(G)))
	if 18444492273895866367 < uint64(cY) {
		goto c9
	}
	cZ = cY
da:
	aK = cZ
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aK
	fV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fW
	H = b + 192
	c0 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	c1 = c0 + -1
	if 3 < uint64(c1) {
		goto aH
	}
	switch base.I32_wrap_i64(c1) {
	default:
	case 1, 2:
		goto aH
	case 3:
		goto db
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(H)))
	if 18444492273895866367 < uint64(c2) {
		goto dc
	}
	c3 = c2
dd:
	aL = c3
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aL
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f3
	Fn9895(m, l0, b+176, b+160, b+144, 6, b+896)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
aZ:
	if cF == 0 {
		goto M
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fE
	ed = Fn10003(m, b+288)
	a = m.M
	if ed == 0 {
		goto M
	}
	goto L
aJ:
	aG = cG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dG)) | -2251799813685248
	goto ay
ax:
	gG = *(*float64)(unsafe.Add(a, uint32(C)))
	dG = gG
	goto aJ
cW:
	W = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_ge(W, float64(0)) == 0 {
		goto de
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		dG = W
		goto aJ
	}
de:
	fI = Fn9997(m, W)
	a = m.M
	aG = fI
	goto ay
cX:
	cJ = 9221120237041090560
	goto cY
aK:
	aH = cK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dH)) | -2251799813685248
	goto aA
az:
	gH = *(*float64)(unsafe.Add(a, uint32(D)))
	dH = gH
	goto aK
cZ:
	X = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_ge(X, float64(0)) == 0 {
		goto df
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		dH = X
		goto aK
	}
df:
	fL = Fn9997(m, X)
	a = m.M
	aH = fL
	goto aA
c0:
	cN = 9221120237041090560
	goto c1
aL:
	aI = cO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dI)) | -2251799813685248
	goto aC
aB:
	gI = *(*float64)(unsafe.Add(a, uint32(E)))
	dI = gI
	goto aL
c2:
	Y = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_ge(Y, float64(0)) == 0 {
		goto dg
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		dI = Y
		goto aL
	}
dg:
	fO = Fn9997(m, Y)
	a = m.M
	aI = fO
	goto aC
c3:
	cR = 9221120237041090560
	goto c4
aM:
	aJ = cS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dJ)) | -2251799813685248
	goto aE
aD:
	gJ = *(*float64)(unsafe.Add(a, uint32(F)))
	dJ = gJ
	goto aM
c5:
	Z = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_ge(Z, float64(0)) == 0 {
		goto dh
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		dJ = Z
		goto aM
	}
dh:
	fR = Fn9997(m, Z)
	a = m.M
	aJ = fR
	goto aE
c6:
	cV = 9221120237041090560
	goto c7
aN:
	aK = cW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dK)) | -2251799813685248
	goto aG
aF:
	gK = *(*float64)(unsafe.Add(a, uint32(G)))
	dK = gK
	goto aN
c8:
	aa = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_ge(aa, float64(0)) == 0 {
		goto di
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		dK = aa
		goto aN
	}
di:
	fU = Fn9997(m, aa)
	a = m.M
	aK = fU
	goto aG
c9:
	cZ = 9221120237041090560
	goto da
aO:
	aL = c0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dL)) | -2251799813685248
	goto aI
aH:
	gL = *(*float64)(unsafe.Add(a, uint32(H)))
	dL = gL
	goto aO
db:
	ab = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_ge(ab, float64(0)) == 0 {
		goto dj
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		dL = ab
		goto aO
	}
dj:
	fX = Fn9997(m, ab)
	a = m.M
	aL = fX
	goto aI
dc:
	c3 = 9221120237041090560
	goto dd
aP:
	aM = c4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dM)) | -2251799813685248
	goto O
N:
	gN = *(*float64)(unsafe.Add(a, uint32(I)))
	dM = gN
	goto aP
a0:
	ac = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.F64_ge(ac, float64(0)) == 0 {
		goto dk
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		dM = ac
		goto aP
	}
dk:
	f7 = Fn9997(m, ac)
	a = m.M
	aM = f7
	goto O
a1:
	c7 = 9221120237041090560
	goto a2
aQ:
	aN = c8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dN)) | -2251799813685248
	goto Q
P:
	gO = *(*float64)(unsafe.Add(a, uint32(J)))
	dN = gO
	goto aQ
a3:
	ad = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_ge(ad, float64(0)) == 0 {
		goto dl
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) != 0 {
		dN = ad
		goto aQ
	}
dl:
	ga = Fn9997(m, ad)
	a = m.M
	aN = ga
	goto Q
a4:
	db = 9221120237041090560
	goto a5
aR:
	aO = dc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dO)) | -2251799813685248
	goto S
R:
	gP = *(*float64)(unsafe.Add(a, uint32(K)))
	dO = gP
	goto aR
a6:
	ae = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_ge(ae, float64(0)) == 0 {
		goto dm
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) != 0 {
		dO = ae
		goto aR
	}
dm:
	gd = Fn9997(m, ae)
	a = m.M
	aO = gd
	goto S
a7:
	df = 9221120237041090560
	goto a8
aS:
	aP = dg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dP)) | -2251799813685248
	goto U
T:
	gQ = *(*float64)(unsafe.Add(a, uint32(L)))
	dP = gQ
	goto aS
a9:
	af = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_ge(af, float64(0)) == 0 {
		goto dn
	}
	if base.F64_lt(af, float64(4.294967296e+09)) != 0 {
		dP = af
		goto aS
	}
dn:
	gg = Fn9997(m, af)
	a = m.M
	aP = gg
	goto U
ba:
	dj = 9221120237041090560
	goto bb
aT:
	aQ = dk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dQ)) | -2251799813685248
	goto W
V:
	gR = *(*float64)(unsafe.Add(a, uint32(N)))
	dQ = gR
	goto aT
bc:
	ag = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.F64_ge(ag, float64(0)) == 0 {
		goto do
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) != 0 {
		dQ = ag
		goto aT
	}
do:
	gj = Fn9997(m, ag)
	a = m.M
	aQ = gj
	goto W
bd:
	dn = 9221120237041090560
	goto be
aU:
	aR = do<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dR)) | -2251799813685248
	goto Y
X:
	gS = *(*float64)(unsafe.Add(a, uint32(O)))
	dR = gS
	goto aU
bf:
	ah = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_ge(ah, float64(0)) == 0 {
		goto dp
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) != 0 {
		dR = ah
		goto aU
	}
dp:
	gm = Fn9997(m, ah)
	a = m.M
	aR = gm
	goto Y
bg:
	dr = 9221120237041090560
	goto bh
}
func Fn5519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bm, a, bn, bo, bp, d, K, l, bq, L, t, N, O, P, Q, e int32
	var R, br, bs, bt, u, bu, bv, bw, S, bx, by, bz, bA, bB, v, o int32
	var bC, T, bD, bE, bF, bG, bH, bI, bJ, bK, n, f, bL, U, V, w int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, W, x, bU, bV, bW, bX, bY, bZ int32
	var X, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, p, q, Y int32
	var cc, Z, k, cd, ce, cf, cg, ch, ci, cj, ck int32
	var c, cl, cm, aa, ab, cn, co, cp, cq, g, cr, cs, ct, cu, h, ac int64
	var ad, cv, cw, cx, cy, cz, ae, af, ag, ah, ai, aj, cA, cB, cC, cD int64
	var ak, cE, cF, cG, al, am, an, ao, ap, aq, cH, cI, cJ, cK, cL, cM int64
	var ar, as, cN, cO, cP, cQ, at, au, av, aw, ax, ay, cR, cS, cT, cU int64
	var cV, cW, az, aA, cX, cY, cZ, c0, c1, c2, aB, aC, c3, aD, c4, aE int64
	var y, z, aF, c5, c6, aG, aH, A, aI, r, i, B, aJ, c7, c8, aK int64
	var aL, aM, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, aN, aO int64
	var dl, aP, dm, dn, do, C, aQ, aR, j, dp, D, aS, dq, dr, E, aT int64
	var aU, ds, dt, du, dv, aV, aW, dw, dx, dy, dz, dA, dB, aX, dC, dD int64
	var dE, dF, dG, dH, aY, aZ, dI, dJ, dK, a0, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, dV, dW, dX, a1, a2, dY, dZ, F, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, a3, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, en, G, eo, ep, a4, eq, er, es, H, a5, a6, a7 int64
	var et, s, eu, ev, ew, ex, ey, ez, a8, eA, eB, eC, eD, a9, ba, eE int64
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, bb, bc, eQ, eR, eS int64
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, bd, be, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd int64
	var fe, I, ff, bf, bg, fg, bh, fh, fi, bi, fj, J, fk, fl, fm, fn float64
	var fo, fp, fq, bj, fr, bk, bl float64
	bm = m.G0
	a = bm - 4256
	m.G0 = a
	if 33030144 <= uint32(a+2192) {
		goto m
	}
	bn = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bn-(a+2192)) < 131073 {
		goto m
	}
	Fn8678(m, a+2192)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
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
	bp = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	K = Fn10106(m, bp, 2)
	b = m.M
	l = d + K
	*(*int32)(unsafe.Add(b, uint32(l))) = 1
	*(*int64)(unsafe.Add(b, uint32(l)+16)) = -536561673458232
	cl = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cm
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(K)
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	aa = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aa
	ab = int64(*(*uint32)(unsafe.Add(b, uint32(l0)+8)))
	if ab == aa {
		goto v
	}
	cn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = co
	Fn9115(m, a+2160, a+1312)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cq
	Fn10116(m, a+1296)
	b = m.M
v:
	fe = *(*float64)(unsafe.Add(b, uint32(l0)))
	L = base.I32_trunc_sat_f64_u(fe)
	t = d + L
	N = int32(*(*uint8)(unsafe.Add(b, _consts[23])))
	O = a + 1584
	P = a + 1696
	Q = a + 1664
	I = base.F64_convert_i32_u(l1)
	e = 0
n:
	if ab != 72 {
		goto w
	}
	R = *(*int32)(unsafe.Add(b, uint32(t)))
	if R <= e {
		goto c
	}
	if uint32(R) <= uint32(e) {
		goto d
	}
	br = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if uint32(br) <= uint32(e) {
		goto d
	}
	bs = *(*int32)(unsafe.Add(b, uint32(t)+4))
	g = *(*int64)(unsafe.Add(b, uint32(d+bs+e<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = g
e:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aC
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c3
	if base.I32_wrap_i64(aC) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = base.F64_convert_i32_u(L)
	aD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aD
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c4
	Fn9424(m, a+2112, a+896, e)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
y:
	n = e + 1
f:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aE
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = z
	bh = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	f = base.I32_wrap_i64(z)
	if uint32(f+-80) < 12 {
		B = y
		goto o
	}
	aF = 0
	if f == 72 {
		r = aF
		goto p
	}
	if f == 195 {
		r = aF
		goto p
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c6
	Fn9115(m, a+4240, a+880)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aG
	Fn10116(m, a+864)
	b = m.M
	fh = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	U = base.I32_trunc_sat_f64_u(fh)
	A = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	aI = A & 4294967295
	if aI != 0 {
		goto q
	}
	if U != 0 {
		goto q
	}
	r = A
p:
	if f != 72 {
		B = r
		goto o
	}
	V = base.I32_trunc_sat_f64_u(bh)
	w = d + V
	bM = *(*int32)(unsafe.Add(b, uint32(w)))
	if bM == 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(b, uint32(w)+8))
	if bN == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(b, uint32(w)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+bO)))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = i
h:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aO
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dl
	if base.I32_wrap_i64(aO) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_u(V)
	aP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aP
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dm
	Fn9424(m, a+2048, a+848, 0)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
A:
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = do
	C = r
r:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aQ
	if f != 72 {
		goto B
	}
	W = base.I32_trunc_sat_f64_u(bh)
	x = d + W
	bU = *(*int32)(unsafe.Add(b, uint32(x)))
	if uint32(bU) < 2 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if uint32(bV) < 2 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(b, uint32(x)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bW)+8))
	if j == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(j) {
		goto C
	}
	E = 1
	J = base.F64_reinterpret_i64(j)
s:
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = E
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = J
t:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dB
	X = 0
	aX = C
D:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = dD
	if aX != 0 {
		goto E
	}
	if X == 0 {
		goto F
	}
E:
	Fn10117(m)
	b = m.M
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dF
	Fn9116(m, a+4240, a+656)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
F:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = dH
	fk = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	b1 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(fk))+12))
	if b1 == 0 {
		goto G
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aY
	Fn10157(m, a+4240, a+640, 111680, 6127584)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = I
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dI
	fl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = fl
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dK
	Fn5507(m, a+4240, a, a+624)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	fm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = a0
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = fm
	if a0&4294967167 != 67 {
		goto H
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dM
I:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dS
	Fn10157(m, a+1952, a+592, 896072, 6127656)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	if dT&4294967167 != 67 {
		goto J
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = dV
K:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = a2
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(Q))) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(Q)+8)) = dZ
	*(*int64)(unsafe.Add(b, uint32(P))) = a2
	*(*int64)(unsafe.Add(b, uint32(P)+8)) = a1
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = 4687606746569506816
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = 4693603826584780800
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = F
	Fn10143(m, a+1920, 5, a+1648)
	b = m.M
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = d5
	Fn9870(m, a+4240, a+560, a+544, a+528)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
L:
	H = 37
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = H
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = I
	Z = *(*int32)(unsafe.Add(b, uint32(d+l1)))
	k = d + Z
	a5 = int64(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[24]))))
	a6 = int64(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = H
	fp = *(*float64)(unsafe.Add(b, uint32(k)+uint32(_consts[25])))
	fq = *(*float64)(unsafe.Add(b, uint32(k)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = fq
	bj = base.F64_convert_i32_u(Z)
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = H
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = bj
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = fp
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = a5
	a7 = int64(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[49]))))
	fr = *(*float64)(unsafe.Add(b, uint32(k)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a5
	et = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = et
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = s
	eu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a7
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ex
	Fn9933(m, a+1936, a+400, a+384, a+368, a+352, a+336)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(b, uint32(a)+1944))
	if ce != 6 {
		goto M
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ez
	Fn8778(m, a+1520, a+208)
	b = m.M
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	if 1 < uint64(a8+-1) {
		goto N
	}
	bk = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto i
	}
u:
	bd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bd
	be = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = be
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	e5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e4
	*(*int64)(unsafe.Add(b, uint32(a))) = be
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bd
	Fn9933(m, a+4240, a+64, a+48, a+32, a+16, a)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = fb
O:
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fd
	e = n
	goto n
a:
	return
d:
	aB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = aB
	goto e
c:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if cx != 0 {
		goto P
	}
	fg = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if base.I32_trunc_sat_f64_u(fg) == 0 {
		goto Q
	}
P:
	Fn10117(m)
	b = m.M
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cz
	Fn9116(m, a+4240, a+1248)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
Q:
	bz = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if bz == 0 {
		goto R
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = af
	ag = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ag
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ah
	Fn9303(m, a+2144, a+1232, a+1216, -378767545)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ai
	aj = 4672774884466622464
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ai
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cD
	Fn9870(m, l0, a+1200, a+1184, a+1168)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
S:
	T = *(*int32)(unsafe.Add(b, uint32(l)+12))
	bD = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(bD) < 3 {
		goto T
	}
	if T == 0 {
		goto U
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = am
	an = 4681420344395825152
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ao
	Fn9303(m, a+2128, a+1008, a+992, -2121884290)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ap = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aq
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cK
	Fn9870(m, a+4240, a+976, a+960, a+944)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = cM
j:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(l0))) = c2
	m.G0 = a + 4256
	return
w:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cs
	Fn9207(m, a+4240, a+1280)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = cu
	ff = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	u = d + base.I32_trunc_sat_f64_u(ff)
	bu = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(bu) < 3 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(bv) <= 2 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(b, uint32(u)+4))
	h = *(*int64)(unsafe.Add(b, uint32(d+bw)+16))
	if h == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(h) {
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = h
l:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if 1 < uint64(ad+-1) {
		goto W
	}
	bf = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		n = e
		goto f
	}
	goto c
x:
	if g&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
k:
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ac
	goto l
V:
	if h&4398046511104 != 0 {
		S = a + 1840
		*(*int64)(unsafe.Add(b, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto l
W:
	if ad == 0 {
		n = e
		goto f
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cw
	bx = Fn10003(m, a+1264)
	b = m.M
	if bx == 0 {
		n = e
		goto f
	}
	goto c
R:
	v = Fn10049(m, N, 72)
	b = m.M
	o = d + v
	*(*int64)(unsafe.Add(b, uint32(o)+16)) = -536561674329056
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = v + 16
	*(*int32)(unsafe.Add(b, uint32(o))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(v)
	ak = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ak
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cG
	Fn9301(m, l0, a+1152, a+1136)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto S
T:
	if T == 0 {
		goto X
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = au
	av = 4681420344395825152
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aw
	Fn9303(m, a+2128, a+1120, a+1104, -2121884290)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ay
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cU
	Fn9870(m, a+4240, a+1088, a+1072, a+1056)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = cW
	goto j
U:
	ar = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = as
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = as
	Fn9192(m, a+4240, a+928, a+912)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = cQ
	goto j
X:
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aA
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aA
	Fn9192(m, a+4240, a+1040, a+1024)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c0
	goto j
g:
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = aN
	goto h
q:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = de
	Fn9207(m, a+2080, a+832)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = di
	Fn9207(m, a+4240, a+816)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dk
	X = base.B2i32(aI == 0) | base.B2i32(U != 0)
	aX = A
	goto D
o:
	if f&-129 != 67 {
		goto Y
	}
	aJ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aJ
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c8
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aJ
	Fn9060(m, a+2064, a+768, a+752)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	C = B
	goto r
z:
	if i&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
Y:
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aL
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aM
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aM
	Fn9878(m, a+4240, a+800, a+784)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dc
	C = B
	goto r
B:
	if f&-129 != 67 {
		goto Z
	}
	aT = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aT
	aU = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aU
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aU
	Fn9060(m, a+4240, a+704, a+688)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dv
	goto t
b:
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(W)
	aS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aS
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dq
	Fn9424(m, a+4240, a+672, 1)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	fj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	E = dr
	J = fj
	goto s
C:
	if j&4398046511104 == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	fi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	D = dp
	bi = fi
ab:
	if base.I32_wrap_i64(D) != 0 {
		E = D
		J = bi
		goto s
	}
	goto b
aa:
	D = int64(uint64(j)>>43) & 255
	bi = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto ab
Z:
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aV
	aW = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aW
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aW
	Fn9878(m, a+4240, a+736, a+720)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dz
	goto t
G:
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = I
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d7
	Fn5507(m, a+4240, a, a+512)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	fn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = a3
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = fn
	if a3&4294967167 != 67 {
		goto ac
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = d9
ad:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ef
	Fn10157(m, a+1984, a+480, 896072, 6127728)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	if eg&4294967167 != 67 {
		goto ae
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = ei
af:
	fo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	em = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(O))) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(O)+8)) = en
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = 4693603826584780800
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = el
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = 4687606746569506816
	Fn10143(m, a+1968, 5, a+1568)
	b = m.M
	p = Fn10049(m, N, 72)
	b = m.M
	q = d + p
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = p + 16
	Y = 0
	*(*int32)(unsafe.Add(b, uint32(q))) = Y
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ep
	Fn10109(m, p, Y, a+448)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(q))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_u(p)
	a4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a4
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = es
	Fn9301(m, a+4240, a+432, a+416)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto L
H:
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dO
	Fn9072(m, a+1728, a+608)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto I
J:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dX
	Fn9072(m, a+4240, a+576)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto K
ac:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eb
	Fn9072(m, a+1728, a+496)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto ad
ae:
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ek
	Fn9072(m, a+4240, a+464)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto af
M:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eP
	Fn10157(m, a+1872, a+320, 96720, 6324720)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = bb
	bc = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = bc
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	eV = *(*int64)(unsafe.Add(b, uint32(l2)))
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eV
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eU
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bc
	Fn9924(m, a+4240, a+304, a+288, a+272, a+256, a+240, a+224)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = e1
	e = n
	goto n
i:
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eD
	Fn10157(m, a+1888, a+176, 96720, 6127800)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a9 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = a9
	ba = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ba
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	eJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eI
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ba
	Fn9924(m, a+1904, a+160, a+144, a+128, a+112, a+96, a+80)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto O
N:
	if a8 == 0 {
		goto u
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eB
	cf = Fn10003(m, a+192)
	b = m.M
	if cf == 0 {
		goto u
	}
	goto i
	goto i
}
func Fn5732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bq, a, br, bs, bt, bu, bv, bw, bx, R, e, S, x, d, T, by int32
	var bz, U, bA, y, bB, bC, bD, V, bE, bF, bG, o, p, bH, W, bI int32
	var bJ, X, z, bK, bL, bM, Y, bN, bO, bP, A, bQ, bR, bS, Z, B int32
	var f, aa, bT, bU, ab, bV, C, bW, bX, bY, ac, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, D, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var c, ad, ae, af, cJ, cK, cL, cM, ag, ah, cN, cO, cP, cQ, g, cR int64
	var cS, cT, cU, h, ai, aj, cV, cW, cX, cY, cZ, ak, al, c0, am, c1 int64
	var c2, E, an, ao, c3, c4, ap, aq, F, ar, c5, c6, c7, c8, c9, s int64
	var i, as, at, au, da, db, av, aw, dc, dd, de, ax, G, df, ay, dg int64
	var dh, az, H, I, di, dj, dk, dl, aA, aB, aC, dm, dn, do, dp, j int64
	var dq, dr, ds, dt, k, aD, aE, du, dv, dw, dx, dy, dz, dA, dB, l int64
	var aF, aG, aH, aI, dC, J, dD, dE, dF, dG, dH, dI, aJ, aK, aL, aM int64
	var t, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, K, dT, L, dU, dV int64
	var dW, dX, dY, aN, dZ, d0, d1, d2, aO, aP, d3, d4, d5, d6, d7, d8 int64
	var aQ, aR, aS, aT, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, aU, aV int64
	var ej, ek, el, em, u, en, eo, ep, eq, er, aW, N, es, aX, et, eu int64
	var aY, O, n, aZ, a0, a1, ev, P, ew, ex, ey, ez, eA, eB, a2, a3 int64
	var eC, eD, v, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, a4, a5, a6 int64
	var eO, eP, eQ, eR, a7, eS, eT, a8, a9, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, ba, bb, fc, fd, fe int64
	var ff, w, fg, fh, fi, fj, fk int64
	var fl, fm, bc, bd, fn, fo, fp, fq, fr, fs, Q, be, ft, bf, bg, fu float64
	var q, fv, fw, bh, bi, bj, bk, bl, fx, r, bm, bn, bo, bp, fy float64
	bq = m.G0
	a = bq - 4096
	m.G0 = a
	if 33030144 <= uint32(a+2048) {
		goto v
	}
	br = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(br-(a+2048)) < 131073 {
		goto v
	}
	Fn8678(m, a+2048)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
v:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ad
	ae = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ae
	af = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	Fn8869(m, l0, a+1344, a+1328, a+1312)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cK
	Fn10157(m, a+2032, a+1296, 127048, 5217072)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cM
	Fn10157(m, a+2016, a+1280, 622128, 5217144)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ag
	fl = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	ah = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2024)))
	if ah == 72 {
		goto H
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cO
	Fn9115(m, a+2000, a+1264)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cQ
	Fn10116(m, a+1248)
	b = m.M
H:
	bx = 0
	R = *(*int32)(unsafe.Add(b, _consts[51]))
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	S = base.I32_trunc_sat_f64_u(fl)
	x = e + S
	d = bx
w:
	if ah != 72 {
		goto I
	}
	T = *(*int32)(unsafe.Add(b, uint32(x)))
	if T <= d {
		goto e
	}
	if uint32(T) <= uint32(d) {
		goto f
	}
	by = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if uint32(by) <= uint32(d) {
		goto f
	}
	bz = *(*int32)(unsafe.Add(b, uint32(x)+4))
	g = *(*int64)(unsafe.Add(b, uint32(e+bz+d<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = g
g:
	al = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = al
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c0
	if base.I32_wrap_i64(al) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(S)
	am = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = am
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c1
	Fn9424(m, a+1968, a+1184, d)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
K:
	o = d + 1
h:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c2
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = E
	an = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = an
	p = base.I32_wrap_i64(an)
	if uint32(p+-80) < 12 {
		as = E
		goto x
	}
	fo = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	ao = 0
	if p == 72 {
		s = ao
		goto i
	}
	if p == 195 {
		s = ao
		goto i
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c4
	Fn9115(m, a+1680, a+1168)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ap
	Fn10116(m, a+1152)
	b = m.M
	fp = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	W = base.I32_trunc_sat_f64_u(fp)
	F = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	ar = F & 4294967295
	if ar != 0 {
		goto L
	}
	if W == 0 {
		s = F
		goto i
	}
L:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c6
	Fn8912(m, a+1680, a+1120)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c8
	Fn9207(m, a+1680, a+1104)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	fq = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	A = base.B2i32(ar == 0) | base.B2i32(W != 0)
	Q = fq
	H = c9
	I = F
y:
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = H
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = Q
	if I != 0 {
		goto M
	}
	if A == 0 {
		goto N
	}
M:
	Fn10117(m)
	b = m.M
	di = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dj
	Fn9116(m, a+1680, a+1024)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
N:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dl
	Fn10157(m, a+1680, a+1008, 622176, 5217216)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aB
	be = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = be
	aC = aB & 4294967295
	if aC == 72 {
		goto O
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dn
	Fn9115(m, a+1920, a+992)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = dp
	Fn10116(m, a+976)
	b = m.M
O:
	Z = base.I32_trunc_sat_f64_u(be)
	B = e + Z
	f = 0
z:
	if aC != 72 {
		goto P
	}
	aa = *(*int32)(unsafe.Add(b, uint32(B)))
	if aa <= f {
		goto j
	}
	if uint32(aa) <= uint32(f) {
		goto k
	}
	bT = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(bT) <= uint32(f) {
		goto k
	}
	bU = *(*int32)(unsafe.Add(b, uint32(B)+4))
	j = *(*int64)(unsafe.Add(b, uint32(e+bU+f<<3)))
	if j == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(j) {
		goto Q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = j
l:
	N = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = N
	es = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = es
	if base.I32_wrap_i64(N) != 0 {
		aY = N
		goto R
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(Z)
	aX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aX
	et = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = et
	Fn9424(m, a+1904, a+448, f)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	aY = eu
R:
	D = f + 1
	O = aY
S:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = n
	r = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	aZ = O + -1
	if 3 < uint64(aZ) {
		goto m
	}
	switch base.I32_wrap_i64(aZ) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto T
	}
	a0 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(a0) {
		goto U
	}
	a1 = a0
V:
	P = a1
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = P
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eB
	Fn9927(m, a+1680, 2, R+7351, a+432, l1, a+416, a+400, 1, a+1512)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a2
	Fn9115(m, a+1888, a+384)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eD
	Fn10116(m, a+368)
	b = m.M
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = v
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = eF
	cq = Fn9956(m, a+352, a+336, 0)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto W
	}
X:
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eH
	Fn9957(m, a+1856, a+320)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eJ
	ct = Fn9958(m, a+304)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		goto Y
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = eL
	Fn9477(m, a+1680, a+288)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = eN
Y:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a4
	Fn10157(m, a+1840, a+272, 593160, 5217288)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if 1 < uint64(a6+-1) {
		goto Z
	}
	bm = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		goto B
	}
b:
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = w
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	cG = Fn9956(m, a+32, a+16, 0)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto X
	}
W:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	if fi != 0 {
		goto aa
	}
	fy = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	if base.I32_trunc_sat_f64_u(fy) == 0 {
		f = D
		goto z
	}
aa:
	Fn10117(m)
	b = m.M
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a))) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fk
	Fn9116(m, a+1680, a)
	b = m.M
	cI = m.ExcPending
	if cI == 0 {
		f = D
		goto z
	}
a:
	return
f:
	ak = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ak
	goto g
e:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	if cX != 0 {
		goto ab
	}
	fn = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	if base.I32_trunc_sat_f64_u(fn) == 0 {
		goto ac
	}
ab:
	Fn10117(m)
	b = m.M
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cZ
	Fn9116(m, a+1680, a+1200)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
ac:
	m.G0 = a + 4096
	return
I:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cS
	Fn9207(m, a+1680, a+1232)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = cU
	fm = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	y = e + base.I32_trunc_sat_f64_u(fm)
	bB = *(*int32)(unsafe.Add(b, uint32(y)))
	if uint32(bB) < 3 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if uint32(bC) <= 2 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(b, uint32(y)+4))
	h = *(*int64)(unsafe.Add(b, uint32(e+bD)+16))
	if h == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(h) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = h
o:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if 1 < uint64(aj+-1) {
		goto ae
	}
	bc = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) != 1 {
		o = d
		goto h
	}
	goto e
J:
	if g&4398046511104 != 0 {
		U = a + 1680
		*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
n:
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ai
	goto o
ad:
	if h&4398046511104 != 0 {
		V = a + 1648
		*(*int64)(unsafe.Add(b, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto o
ae:
	if aj == 0 {
		o = d
		goto h
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cW
	bE = Fn10003(m, a+1216)
	b = m.M
	if bE == 0 {
		o = d
		goto h
	}
	goto e
c:
	G = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = G
	df = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = df
	if base.I32_wrap_i64(G) != 0 {
		az = G
		goto af
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = base.F64_convert_i32_u(X)
	ay = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ay
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dg
	Fn9424(m, a+1936, a+1136, 1)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	az = dh
af:
	fs = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	A = 0
	Q = fs
	H = az
	I = s
	goto y
p:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ax
	goto c
x:
	if p&-129 != 67 {
		goto ag
	}
	at = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = at
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = au
	da = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = au
	Fn9060(m, a+1680, a+1056, a+1040)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
ah:
	de = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	fr = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	A = 0
	Q = fr
	H = de
	I = as
	goto y
i:
	if p != 72 {
		as = s
		goto x
	}
	X = base.I32_trunc_sat_f64_u(fo)
	z = e + X
	bK = *(*int32)(unsafe.Add(b, uint32(z)))
	if uint32(bK) < 2 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if uint32(bL) <= 1 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(b, uint32(z)+4))
	i = *(*int64)(unsafe.Add(b, uint32(e+bM)+8))
	if i == 0 {
		goto p
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+1680)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Y = a + 1680
		*(*int64)(unsafe.Add(b, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
ag:
	av = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = av
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aw
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aw
	Fn9878(m, a+1680, a+1088, a+1072)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ah
k:
	aW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aW
	goto l
j:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	if dx != 0 {
		goto ai
	}
	fu = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	if base.I32_trunc_sat_f64_u(fu) == 0 {
		goto aj
	}
ai:
	Fn10117(m)
	b = m.M
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dz
	Fn9116(m, a+1680, a+928)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
aj:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dB
	Fn10157(m, a+1680, a+912, 622144, 5217648)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = l
	q = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	aG = aF + -1
	if 3 < uint64(aG) {
		goto q
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto ak
	}
	aH = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(aH) {
		goto al
	}
	aI = aH
am:
	J = aI
C:
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = J
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dI
	Fn9927(m, a+1680, 2, R+7374, a+896, l1, a+880, a+864, 1, a+1408)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aJ
	Fn9115(m, a+1680, a+848)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aL
	Fn10116(m, a+832)
	b = m.M
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = t
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dK
	b4 = Fn9956(m, a+816, a+800, 0)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto an
	}
ao:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dM
	Fn9957(m, a+1680, a+784)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	fv = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	b7 = Fn9958(m, a+768)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		bh = fv
		K = dP
		goto ap
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dR
	Fn9477(m, a+1680, a+752)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	fw = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	bh = fw
	K = dS
ap:
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = K
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dT
	Fn10157(m, a+1680, a+736, 593160, 5217720)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = L
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dU
	if 1 < uint64(L+-1) {
		goto aq
	}
	bi = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		goto D
	}
d:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = u
	en = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = u
	ck = Fn9956(m, a+496, a+480, 0)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto ao
	}
an:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	if ep != 0 {
		goto ar
	}
	fx = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	if base.I32_trunc_sat_f64_u(fx) == 0 {
		d = o
		goto w
	}
ar:
	Fn10117(m)
	b = m.M
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = er
	Fn9116(m, a+1680, a+464)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d = o
	goto w
P:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = dr
	Fn9207(m, a+1680, a+960)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dt
	ft = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	C = e + base.I32_trunc_sat_f64_u(ft)
	bW = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(bW) < 3 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(bX) <= 2 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(b, uint32(C)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+bY)+16))
	if k == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(k) {
		goto as
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = k
s:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if 1 < uint64(aE+-1) {
		goto at
	}
	bf = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		goto t
	}
	goto j
Q:
	if j&4398046511104 != 0 {
		ab = a + 1680
		*(*int64)(unsafe.Add(b, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto l
r:
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aD
	goto s
as:
	if k&4398046511104 != 0 {
		ac = a + 1568
		*(*int64)(unsafe.Add(b, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto s
t:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	D = f
	O = dw
	goto S
at:
	if aE == 0 {
		goto t
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dv
	bZ = Fn10003(m, a+944)
	b = m.M
	if bZ != 0 {
		goto j
	}
	goto t
q:
	J = aF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto C
ak:
	if base.F64_ge(q, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto q
	}
au:
	dC = Fn9997(m, q)
	b = m.M
	J = dC
	goto C
al:
	aI = 9221120237041090560
	goto am
D:
	dX = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dY
	Fn8778(m, a+1376, a+704)
	b = m.M
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	if 1 < uint64(aN+-1) {
		goto av
	}
	bk = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto E
	}
F:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = eg
	Fn10157(m, a+1872, a+560, 183536, 5217936)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ei
	Fn10157(m, a+1680, a+544, 111736, 5218008)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aV
	ej = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aU
	Fn8871(m, a+1680, a+528, a+512)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = em
	goto d
aq:
	if L == 0 {
		goto d
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dW
	cb = Fn10003(m, a+720)
	b = m.M
	if cb == 0 {
		goto d
	}
	goto D
E:
	d1 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = d2
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aO
	aP = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aP
	d3 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	d4 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = d3
	Fn9303(m, a+1680, a+672, a+656, -130334799)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = d8
	Fn10157(m, a+1680, a+640, 183536, 5217792)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aQ
	Fn10157(m, a+1680, a+624, 111736, 5217864)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aT
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	ec = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = eb
	Fn9870(m, a+1680, a+608, a+592, a+576)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ee
	goto d
av:
	if aN == 0 {
		goto F
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = d0
	cc = Fn10003(m, a+688)
	b = m.M
	if cc == 0 {
		goto F
	}
	goto E
m:
	P = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto A
T:
	if base.F64_ge(r, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto m
	}
aw:
	ev = Fn9997(m, r)
	b = m.M
	P = ev
	goto A
U:
	a1 = 9221120237041090560
	goto V
B:
	eQ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eR
	Fn8778(m, a+1480, a+240)
	b = m.M
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	if 1 < uint64(a7+-1) {
		goto ax
	}
	bo = *(*float64)(unsafe.Add(b, uint32(a)+1480))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto u
	}
G:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e9
	Fn10157(m, a+1808, a+96, 183536, 5217504)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fb
	Fn10157(m, a+1680, a+80, 111736, 5217576)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bb
	fc = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fd
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ba
	Fn8871(m, a+1680, a+64, a+48)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ff
	goto b
Z:
	if a6 == 0 {
		goto b
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eP
	cx = Fn10003(m, a+256)
	b = m.M
	if cx == 0 {
		goto b
	}
	goto B
u:
	a8 = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = a9
	eU = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a9
	Fn9303(m, a+1792, a+208, a+192, -130334799)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eZ
	Fn10157(m, a+1776, a+176, 183536, 5217360)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e1
	Fn10157(m, a+1760, a+160, 111736, 5217432)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	e5 = *(*int64)(unsafe.Add(b, uint32(l0)))
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e4
	Fn9870(m, a+1824, a+144, a+128, a+112)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
ax:
	if a7 == 0 {
		goto G
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eT
	cy = Fn10003(m, a+224)
	b = m.M
	if cy == 0 {
		goto G
	}
	goto u
	goto u
}
func Fn5853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aF, a, aG, aH, aI, aJ, aK, h, e, d, aL, aM, aN, l, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, n, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var o, a5, a6, a7, a8, a9, ba, bb, bc, p, bd, be, q, bf, bg, bh int32
	var bi, bj, bk, bl, r, f, s, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, t, g, u, bC, bD, bE, bF, bG, bH int32
	var v, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var c, w, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, x, ck, y, cl int64
	var cm, z, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, A, cD, cE, B, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, C, c3 int64
	var c4, D, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var E, F, dj, dk, G, dl, dm, i, H, dn, do, dp, dq, I, J, K int64
	var L, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, N, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, O int64
	var P, Q, R, dU, dV, S, T, dW, dX, dY, dZ, d0, d1, U, V, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, W int64
	var ei, ej, ek, el, em, en, eo, ep, eq, X, Y, Z, aa, er, es, et int64
	var eu, j, ev, ew, ex, ey, ez, eA, eB, eC, ab, eD, eE, ac, ad, ae int64
	var af, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, k, eR, eS int64
	var eT, eU, eV, eW, ag, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, ah int64
	var ai, e7, e8, aj, ak, e9, fa, fb, fc, fd, fe, ff, fg, al, am, fh int64
	var fi, fj, fk, fl, fm, an, ao, ap, aq, fn, fo, ar, as, fp, fq, fr int64
	var fs, at, ft, fu, fv, fw, fx, fy, au, av, aw, ax, fz, fA, fB, fC int64
	var ay int64
	var fD, fE, fF, az, aA, fG, fH, fI, fJ, fK, fL, fM, aB, aC, aD, aE float64
	var fN float64
	aF = m.G0
	a = aF - 4240
	m.G0 = a
	if 33030144 <= uint32(a+2192) {
		goto f
	}
	aG = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aG-(a+2192)) < 131073 {
		goto f
	}
	Fn8678(m, a+2192)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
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
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if w == c {
		goto g
	}
	if w != 7 {
		goto n
	}
	fD = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(fD) == 0 {
		goto g
	}
n:
	ca = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = cb
	Fn10157(m, a+2160, a+1712, 3152, 4740648)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cf
	Fn10157(m, a+2128, a+1696, 594632, 4740720)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cj
	Fn10157(m, a+1888, a+1680, 139696, 4740792)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = x
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ck
	h = base.I32_wrap_i64(x)
	if h|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	fE = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	d = e + base.I32_trunc_sat_f64_u(fE)
	aL = *(*int32)(unsafe.Add(b, uint32(d)))
	switch aL + -10 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	case 5:
		goto q
	case 8:
		goto r
	}
b:
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fg
	Fn10157(m, a+1888, a+224, 631640, 4745472)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = al
	fh = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fi
	Fn10157(m, a+1888, a+208, 631680, 4745544)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fm
	Fn10157(m, a+1888, a+192, 183536, 4745616)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = an
	Fn10157(m, a+1888, a+176, 111736, 4745688)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aq
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ap
	Fn9886(m, a+1888, a+160, a+144)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = as
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ar
	Fn5852(m, a+1904, l1, a+128, a+112, a+96)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	if at == 0 {
		goto h
	}
	if at != 7 {
		goto s
	}
	fN = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	if base.I32_trunc_sat_f64_u(fN) == 0 {
		goto h
	}
s:
	ft = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fu
	Fn10157(m, a+1888, a+80, 631640, 4745760)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fy
	Fn10157(m, a+1888, a+64, 183536, 4745832)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = au
	Fn10157(m, a+1888, a+48, 111736, 4745904)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = ax
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aw
	fB = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a))) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fC
	Fn9901(m, a+1888, a+32, a+16, a)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
h:
	ay = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(b, uint32(l0))) = ay
	m.G0 = a + 4240
	return
a:
	return
c:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if 1 < uint64(ag+-1) {
		goto t
	}
	aD = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto d
	}
	goto b
i:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eW
	goto c
e:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = k
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = k
	Fn9051(m, a+2048, a+1520, a+1504, a+1488)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto i
g:
	Fn10017(m, 42, 96968)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bF = 0
	bG = *(*int32)(unsafe.Add(b, _consts[51]))
	bH = Fn10113(m, bG+8137, bF)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(bH)
	v = base.I32_wrap_i64(i)
	if v == 81 {
		goto u
	}
	if v != 72 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(b, uint32(e+q)+12))
	if bI == 0 {
		goto w
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = X
	Fn10157(m, a+1968, a+1472, 269488, 4742880)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = Z
	er = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = eu
	Fn9870(m, a+2048, a+1456, a+1440, a+1424)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
x:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eA
	goto c
k:
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = d1
	Fn10157(m, a+2048, a+1008, 111688, 4742376)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = U
	bw = Fn10129(m, a+992, 630424, 7)
	b = m.M
	if bw != 0 {
		goto y
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = d3
	bx = Fn10129(m, a+976, 633536, 11)
	b = m.M
	if bx == 0 {
		goto b
	}
y:
	d4 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = d5
	Fn10157(m, a+1888, a+960, 631624, 4742448)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = d9
	Fn10157(m, a+2032, a+944, 594632, 4742520)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eb
	Fn10157(m, a+1968, a+928, 183536, 4742592)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ed
	Fn10157(m, a+1952, a+912, 111736, 4742664)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ef
	fK = *(*float64)(unsafe.Add(b, uint32(l2)))
	eg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	t = 2
	Fn9120(m, a+1920, t)
	b = m.M
	fL = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	g = e + base.I32_trunc_sat_f64_u(fL)
	fM = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	*(*float64)(unsafe.Add(b, uint32(g)+24)) = fM
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(eh)
	*(*uint8)(unsafe.Add(b, uint32(g)+17)) = uint8(eg)
	*(*float64)(unsafe.Add(b, uint32(g)+32)) = fK
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(t)
	u = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[52])))
	if u != 0 {
		goto z
	}
	bC = Fn10115(m, 633584)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(bC)
	W = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = W
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ek
	Fn9394(m, a+1888, a+896, 2385312, a+880)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
A:
	el = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = eq
	Fn9901(m, a+1888, a+864, a+848, a+832)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
B:
	if E == 0 {
		goto b
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dZ
	bu = Fn10003(m, a+1024)
	b = m.M
	if bu == 0 {
		goto b
	}
	goto k
l:
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dq
	Fn10157(m, a+1888, a+640, 594632, 4741584)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = I
	Fn10157(m, a+1888, a+624, 183536, 4741656)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = K
	Fn10157(m, a+2096, a+608, 111736, 4741728)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = du
	bj = Fn10129(m, a+592, 630424, 7)
	b = m.M
	if bj != 0 {
		goto C
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dw
	bk = Fn10129(m, a+576, 633536, 11)
	b = m.M
	if bk == 0 {
		goto D
	}
C:
	dx = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dy
	Fn10157(m, a+1888, a+560, 631624, 4741800)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dB
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = dD
	dF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dG
	r = 2
	Fn9120(m, a+2048, r)
	b = m.M
	fH = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	f = e + base.I32_trunc_sat_f64_u(fH)
	fI = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = fI
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(dH)
	fJ = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	*(*float64)(unsafe.Add(b, uint32(f)+32)) = fJ
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*uint8)(unsafe.Add(b, uint32(f)+17)) = uint8(dI)
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(r)
	s = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[53])))
	if s != 0 {
		goto E
	}
	bm = Fn10115(m, 633552)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = base.F64_convert_i32_u(bm)
	N = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = N
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dL
	Fn9394(m, a+1888, a+544, 2385240, a+528)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
F:
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dR
	Fn9901(m, a+1888, a+512, a+496, a+480)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
G:
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = 0
	goto l
q:
	if h != 195 {
		goto H
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	p = bb
I:
	if p != 65 {
		goto b
	}
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = F
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dk
	G = 4681450031209775104
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = F
	bd = Fn10130(m, a+1664, a+1648)
	b = m.M
	if bd == 0 {
		goto b
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dm
	Fn10157(m, a+1888, a+1632, 130952, 4742736)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = i
	H = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = H
	if i == 0 {
		goto J
	}
	fG = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	q = base.I32_trunc_sat_f64_u(fG)
	if i != 7 {
		goto j
	}
	if q != 0 {
		goto j
	}
J:
	Fn10017(m, 42, 97192)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if h != 195 {
		goto K
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	o = a3
L:
	if o != 80 {
		goto b
	}
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = C
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c4
	D = 4693390796206899200
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = C
	a5 = Fn10130(m, a+1152, a+1136)
	b = m.M
	if a5 == 0 {
		goto b
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c6
	Fn10157(m, a+1888, a+1120, 216696, 4742088)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = da
	Fn10157(m, a+2112, a+1104, 111656, 4742160)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dc
	Fn10157(m, a+2096, a+1088, 183536, 4742232)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = de
	Fn10157(m, a+2080, a+1072, 111736, 4742304)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = di
	Fn9886(m, a+1792, a+1056, a+1040)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	if 1 < uint64(E+-1) {
		goto B
	}
	az = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto k
	}
	goto b
o:
	if h != 195 {
		goto M
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	n = aU
N:
	if n != 76 {
		goto b
	}
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = A
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cE
	B = 4693365232561553408
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = A
	aW = Fn10130(m, a+816, a+800)
	b = m.M
	if aW == 0 {
		goto b
	}
	cF = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cI
	Fn10157(m, a+2112, a+784, 633472, 4741152)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cM
	Fn10157(m, a+2080, a+768, 430200, 4741224)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cQ
	Fn10157(m, a+2032, a+752, 128032, 4741296)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	cU = *(*int64)(unsafe.Add(b, uint32(l3)))
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cT
	Fn9876(m, a+2064, a+736, a+720, a+704, a+688)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(a)+2072))
	if a1 != 7 {
		goto O
	}
	fF = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.I32_trunc_sat_f64_u(fF) == 0 {
		goto G
	}
O:
	cZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c2
	Fn5846(m, a+2128, a+672, a+656)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto l
r:
	if h != 195 {
		goto P
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	l = aM
Q:
	if l != 70 {
		goto b
	}
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = y
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cm
	z = 4681508855081861120
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = y
	aO = Fn10130(m, a+368, a+352)
	b = m.M
	if aO == 0 {
		goto b
	}
	cn = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = co
	Fn10157(m, a+1888, a+336, 631608, 4740864)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cs
	Fn10157(m, a+2112, a+320, 594632, 4740936)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cu
	Fn10157(m, a+2096, a+304, 183536, 4741008)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cw
	Fn10157(m, a+2080, a+288, 111736, 4741080)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cC
	Fn9901(m, a+1888, a+272, a+256, a+240)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
P:
	aN = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	l = aN
	goto Q
M:
	aV = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	n = aV
	goto N
K:
	a4 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	o = a4
	goto L
H:
	bc = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	p = bc
	goto I
D:
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dT
	Fn10157(m, a+1888, a+464, 430200, 4741872)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = O
	Fn10157(m, a+1888, a+448, 368, 4741944)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = Q
	br = Fn10129(m, a+432, 630440, 5)
	b = m.M
	if br == 0 {
		goto b
	}
	dU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dV
	Fn10157(m, a+1888, a+416, 216696, 4742016)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = S
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dX
	Fn9887(m, a+1888, a+400, a+384)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
E:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(s)
	goto F
z:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(u)
	goto A
v:
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = eK
	Fn10157(m, a+1936, a+1360, 269488, 6271656)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = eQ
	Fn9870(m, a+2080, a+1344, a+1328, a+1312)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto c
u:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eC
	Fn8778(m, a+1744, a+1616)
	b = m.M
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	if 1 < uint64(ab+-1) {
		goto R
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto m
	}
	goto e
w:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = j
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = j
	Fn9187(m, a+2048, a+1408, a+1392, a+1376)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto x
m:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ac
	Fn10157(m, a+1968, a+1584, 269488, 4742952)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ae
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eI
	Fn9870(m, a+2048, a+1568, a+1552, a+1536)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto i
R:
	if ab == 0 {
		goto e
	}
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eE
	bM = Fn10003(m, a+1600)
	b = m.M
	if bM == 0 {
		goto e
	}
	goto m
d:
	eZ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = e0
	Fn10157(m, a+1888, a+1280, 631656, 4743024)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = e4
	Fn10157(m, a+2032, a+1264, 594632, 4743096)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = e6
	Fn10157(m, a+1888, a+1248, 183536, 4743168)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ah
	Fn10157(m, a+1952, a+1232, 111736, 4743240)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = e8
	Fn10157(m, a+1888, a+1216, 130952, 4743312)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ak
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aj
	Fn9901(m, a+1888, a+1200, a+1184, a+1168)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
t:
	if ag == 0 {
		goto b
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = eY
	bT = Fn10003(m, a+1296)
	b = m.M
	if bT == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var br, b, bs, bt, d, t, q, u, bu, f, L, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, N, w, g, O, bF, bG, P, bH, x, bI, bJ int32
	var bK, Q, bL, bM, bN, bO, bP, r, s, bQ, R, bR, bS, S, y, bT int32
	var bU, bV, T, bW, bX, bY, z, bZ, b0, b1, U, A, e, V, b2, b3 int32
	var W, b4, B, b5, b6, b7, X, b8, b9, ca, h, cb, cc, cd, ce, Y int32
	var cf, cg, Z, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, C, cv, cw, aa, i, cx, cy, ab, cz, cA, cB, cC, cD, ac, j int32
	var ad, ae, cE, cF, cG, cH, cI int32
	var c, af, cJ, cK, cL, cM, cN, ag, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var ah, ai, cW, cX, cY, cZ, c0, c1, aj, ak, c2, al, c3, c4, am, an int64
	var k, c5, c6, c7, c8, l, ao, ap, c9, da, db, dc, dd, de, df, aq int64
	var ar, dg, dh, as, at, di, au, dj, dk, D, av, aw, dl, dm, ax, ay int64
	var E, az, dn, do, dp, dq, dr, v, n, aA, aB, aC, ds, dt, aD, aE int64
	var du, dv, dw, aF, F, dx, aG, dy, dz, aH, G, H, dA, dB, dC, dD int64
	var aI, aJ, aK, dE, dF, dG, dH, o, dI, dJ, dK, dL, p, aL, aM, dM int64
	var dN, dO, dP, dQ, aN, aO, dR, aP, dS, aQ, aR, I, J, aS, aT, dT int64
	var dU, aU, aV, dV, dW, aW, dX, dY, aX, dZ, d0, aY, aZ, d1, d2, d3 int64
	var d4, d5, d6, a0, a1, d7, d8, a2, a3, d9, ea, a4, a5, eb, ec, ed int64
	var ee, a6, ef, eg, a7, eh, a8, a9, ei, ej, ba, ek, el, em, en, eo int64
	var bb, ep, eq, er, es, et, eu, ev, bc, ew, bd, be, ex, ey, ez, eA int64
	var eB, eC, bf, bg, eD, eE, eF, bh, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, eQ, eR, eS, eT, bi, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8 int64
	var bj, e9, fa, bk, bl, fb, fc, bm, bn, fd, fe, ff, fg, fh, fi, K float64
	var bo, fj, bp, bq, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu float64
	br = m.G0
	b = br - 4064
	m.G0 = b
	if 33030144 <= uint32(b+2016) {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bs-(b+2016)) < 131073 {
		goto s
	}
	Fn8678(m, b+2016)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
s:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	bj = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	t = d + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1120)))
	e9 = *(*float64)(unsafe.Add(a, uint32(t)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = af
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cJ
	q = b + 1536
	u = b + 1240
	bu = m.G0
	f = bu - 48
	m.G0 = f
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if L == 6 {
		goto A
	}
	if L != 33 {
		goto B
	}
	cK = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cL
	Fn8721(m, f+32, f+16)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = cN
	Fn8779(m, q, f)
	a = m.M
t:
	m.G0 = f + 48
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(ag+-1) {
		goto C
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto u
	}
v:
	Fn10017(m, 42, 243456)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
A:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	fa = *(*float64)(unsafe.Add(a, uint32(u)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+base.I32_trunc_sat_f64_u(fa))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[54]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(bx)>>4) & 1)
	goto t
B:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto t
u:
	Fn9120(m, b+1952, 4)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cR
	Fn10157(m, b+1936, b+1208, 376, 5073000)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cV
	Fn9306(m, b+1520, b+1192, b+1176)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = -2251799813685248
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ai
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ai
	Fn9895(m, b+2000, b+1160, b+1144, b+1128, 0, b+1512)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cZ
	Fn10157(m, b+1984, b+1112, 127048, 5073072)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c1
	Fn10157(m, b+1968, b+1096, 622128, 5073144)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ak
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c2
	al = ak & 4294967295
	if al == 72 {
		goto D
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c4
	Fn9115(m, b+1520, b+1080)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = am
	Fn10116(m, b+1064)
	a = m.M
D:
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	N = base.I32_trunc_sat_f64_u(fb)
	w = d + N
	g = 0
w:
	if al != 72 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if O <= g {
		goto e
	}
	if uint32(O) <= uint32(g) {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bF) <= uint32(g) {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bG+g<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = k
g:
	at = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = at
	di = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = di
	if base.I32_wrap_i64(at) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1496)) = base.F64_convert_i32_u(N)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = au
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dj
	Fn9424(m, b+1904, b+952, g)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
G:
	r = g + 1
h:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dk
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = D
	av = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = av
	s = base.I32_wrap_i64(av)
	if uint32(s+-80) < 12 {
		aA = D
		goto x
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	aw = 0
	if s == 72 {
		v = aw
		goto i
	}
	if s == 195 {
		v = aw
		goto i
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dm
	Fn9115(m, b+1520, b+936)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ax
	Fn10116(m, b+920)
	a = m.M
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	R = base.I32_trunc_sat_f64_u(ff)
	E = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	az = E & 4294967295
	if az != 0 {
		goto H
	}
	if R == 0 {
		v = E
		goto i
	}
H:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = do
	Fn8912(m, b+1520, b+888)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dq
	Fn9207(m, b+1520, b+872)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	z = base.B2i32(az == 0) | base.B2i32(R != 0)
	G = dr
	K = fg
	H = E
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = K
	if H != 0 {
		goto I
	}
	if z == 0 {
		goto J
	}
I:
	Fn10117(m)
	a = m.M
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dB
	Fn9116(m, b+1520, b+792)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
J:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dD
	Fn10157(m, b+1520, b+776, 622176, 5073216)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aJ
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = bo
	aK = aJ & 4294967295
	if aK == 72 {
		goto K
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dF
	Fn9115(m, b+1856, b+760)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dH
	Fn10116(m, b+744)
	a = m.M
K:
	U = base.I32_trunc_sat_f64_u(bo)
	A = d + U
	e = 0
b:
	if aK != 72 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V <= e {
		goto j
	}
	if uint32(V) <= uint32(e) {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(b2) <= uint32(e) {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+b3+e<<3)))
	if o == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(o) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = o
l:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aO
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dR
	if base.I32_wrap_i64(aO) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = base.F64_convert_i32_u(U)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aP
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dS
	Fn9424(m, b+1824, b+680, e)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
N:
	h = e + 1
m:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aQ
	Fn10157(m, b+1520, b+664, 3152, 5073288)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = I
	Fn10157(m, b+1520, b+648, 139696, 5073360)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aS
	cd = Fn10129(m, b+632, 599464, 10)
	a = m.M
	if cd != 0 {
		goto O
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dU
	Fn10157(m, b+1792, b+616, 139696, 5073432)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aU
	aV = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dW
	Y = Fn10151(m, b+600, b+584)
	a = m.M
	if Y != 2 {
		Z = Y
		goto P
	}
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dY
	aX = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aW
	cf = Fn9093(m, b+568, b+552)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Z = cf
P:
	if Z == 0 {
		e = h
		goto b
	}
O:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d0
	Fn10157(m, b+1520, b+536, 139696, 5073504)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aY
	ci = Fn10129(m, b+520, 599464, 10)
	a = m.M
	if ci == 0 {
		goto Q
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d2
	Fn10157(m, b+1744, b+504, 111688, 5073576)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
R:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a0
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d8
	Fn10157(m, b+1520, b+472, 316048, 5073720)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a2
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ea
	Fn10157(m, b+1520, b+456, 183536, 5073792)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	Fn10157(m, b+1712, b+440, 97528, 5073864)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ee
	Fn5867(m, b+1728, b+424, b+408)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if a6 == 0 {
		e = h
		goto b
	}
	if a6 != 7 {
		goto S
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.I32_trunc_sat_f64_u(fl) == 0 {
		e = h
		goto b
	}
S:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eg
	Fn10157(m, b+1520, b+392, 656496, 5073936)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a7
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eh
	if base.I32_wrap_i64(a7) != 2 {
		e = h
		goto b
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.I32_trunc_sat_f64_u(fm) != 1 {
		e = h
		goto b
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a8
	Fn10157(m, b+1760, b+376, 593312, 5074008)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = bj
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	fn = *(*float64)(unsafe.Add(a, uint32(t)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = fn
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ba
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ek
	Fn10157(m, b+1680, b+360, 465008, 5074080)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eo
	Fn10157(m, b+1520, b+344, 656616, 5074152)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if bb == 0 {
		goto z
	}
	if bb != 7 {
		goto T
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.I32_trunc_sat_f64_u(fo) == 0 {
		goto z
	}
T:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eq
	Fn10157(m, b+1632, b+328, 656616, 5074224)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if er&4294967167 != 67 {
		goto U
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = et
V:
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 4693887706743177216
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ew
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*float64)(unsafe.Add(a, uint32(b)+1336)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 4681425292198150144
	Fn10143(m, b+1648, 3, b+1320)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if C < 6 {
		goto c
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fq) == 0) != 0 {
		goto c
	}
	if C|128 == 195 {
		goto c
	}
	bd = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = be
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	Fn9293(m, b+1520, b+296, b+280)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eA
W:
	bf = 4693887981621084160
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bg
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bg
	Fn9233(m, b+1520, b+264, b+248)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	aa = 4
	Fn9120(m, b+1616, aa)
	a = m.M
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	i = d + base.I32_trunc_sat_f64_u(fs)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(eF)
	cx = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(cx)
	cy = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(cy)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4693887088267886592
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693886950828933120
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = fr
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if ab != 0 {
		goto X
	}
	cz = Fn10115(m, 672344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1272)) = base.F64_convert_i32_u(cz)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eI
	Fn9394(m, b+1520, b+232, 2427936, b+216)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
Y:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eO
	Fn9870(m, b+1600, b+200, b+184, b+168)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eQ
	Fn10157(m, b+1584, b+152, 593496, 5074296)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eS
	Fn10157(m, b+1520, b+136, 128032, 5074368)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	ac = 3
	Fn9120(m, b+1568, ac)
	a = m.M
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	j = d + base.I32_trunc_sat_f64_u(fu)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(eT)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = ft
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 4693890386802769920
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ac)
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if ae != 0 {
		goto Z
	}
	cE = Fn10115(m, 672392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = base.F64_convert_i32_u(cE)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eW
	Fn9394(m, b+1520, b+120, 2428008, b+104)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
aa:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e2
	Fn9870(m, b+1552, b+88, b+72, b+56)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e8
	Fn9870(m, b+1520, b+40, b+24, b+8)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e = h
	goto b
C:
	if ag == 0 {
		goto v
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cP
	by = Fn10003(m, b+1224)
	a = m.M
	if by == 0 {
		goto v
	}
	goto u
f:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = as
	goto g
e:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if db != 0 {
		goto ab
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(fd) == 0 {
		goto ac
	}
ab:
	Fn10117(m)
	a = m.M
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dd
	Fn9116(m, b+1520, b+1016)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
ac:
	de = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = df
	Fn10157(m, b+1520, b+1000, 631168, 5074440)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aq
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dh
	Fn9881(m, l0, b+984, b+968)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.G0 = b + 4064
	return
E:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c6
	Fn9207(m, b+1520, b+1048)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c8
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	x = d + base.I32_trunc_sat_f64_u(fc)
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bI) < 3 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bJ) <= 2 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bK)+16))
	if l == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(l) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = l
o:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	if 1 < uint64(ap+-1) {
		goto ae
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1480))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		r = g
		goto h
	}
	goto e
F:
	if k&4398046511104 != 0 {
		P = b + 1520
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
n:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ao
	goto o
ad:
	if l&4398046511104 != 0 {
		Q = b + 1480
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto o
ae:
	if ap == 0 {
		r = g
		goto h
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = da
	bL = Fn10003(m, b+1032)
	a = m.M
	if bL == 0 {
		r = g
		goto h
	}
	goto e
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = F
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dx
	if base.I32_wrap_i64(F) != 0 {
		aH = F
		goto af
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1464)) = base.F64_convert_i32_u(S)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aG
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dy
	Fn9424(m, b+1872, b+904, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	aH = dz
af:
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	z = 0
	G = aH
	K = fi
	H = v
	goto y
p:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aF
	goto d
x:
	if s&-129 != 67 {
		goto ag
	}
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aC
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aC
	Fn9060(m, b+1520, b+824, b+808)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
ah:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	z = 0
	G = dw
	K = fh
	H = aA
	goto y
i:
	if s != 72 {
		aA = v
		goto x
	}
	S = base.I32_trunc_sat_f64_u(fe)
	y = d + S
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bT) < 2 {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bU) <= 1 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+bV)+8))
	if n == 0 {
		goto p
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1520)) = n
		goto d
	}
	if n&4398046511104 != 0 {
		T = b + 1520
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto d
ag:
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aD
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aE
	du = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aE
	Fn9878(m, b+1520, b+856, b+840)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto ah
k:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aN
	goto l
j:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if dO != 0 {
		goto ai
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.I32_trunc_sat_f64_u(fk) == 0 {
		g = r
		goto w
	}
ai:
	Fn10117(m)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dQ
	Fn9116(m, b+1520, b+696)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	g = r
	goto w
L:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dJ
	Fn9207(m, b+1520, b+728)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dL
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	B = d + base.I32_trunc_sat_f64_u(fj)
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(b5) < 3 {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(b6) <= 2 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+b7)+16))
	if p == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(p) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = p
r:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	if 1 < uint64(aM+-1) {
		goto ak
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1400))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) != 1 {
		h = e
		goto m
	}
	goto j
M:
	if o&4398046511104 != 0 {
		W = b + 1520
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto l
q:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aL
	goto r
aj:
	if p&4398046511104 != 0 {
		X = b + 1400
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto r
ak:
	if aM == 0 {
		h = e
		goto m
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dN
	b8 = Fn10003(m, b+712)
	a = m.M
	if b8 == 0 {
		h = e
		goto m
	}
	goto j
Q:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d4
	Fn10157(m, b+1520, b+488, 129200, 5073648)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d6
	goto R
c:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eC
	goto W
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = 0
	goto c
U:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ev
	Fn9072(m, b+1520, b+312)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto V
X:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ab)
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ae)
	goto aa
}
func Fn7818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cc, b, cd, ce, cf, cg, ay, c, d, ch, j, G, ci, az, aA, aB int32
	var cj, ck, cl, k, H, cm, aC, aD, aE, cn, co, cp, l, I, cq, aF int32
	var aG, aH, cr, cs, ct, n, J, cu, aI, aJ, aK, cv, cw, cx, o, K int32
	var cy, aL, aM, aN, cz, cA, cB, p, L, cC, aO, aP, aQ, cD, cE, cF int32
	var q, N, cG, aR, aS, aT, cH, cI, cJ, r, O, cK, aU, aV, aW, cL int32
	var cM, cN, s, P, cO, aX, aY, aZ, cP, cQ, cR, t, Q, cS, a0, a1 int32
	var a2, cT, cU, a3, g, cV, u, R, cW, a4, a5, a6, a7, cX, cY, cZ int32
	var v, S, c0, a8, a9, ba, bb, c1, c2, c3, T, c4, w, U, c5, bc int32
	var bd, be, c6, c7, c8, c9, V, da, x, W, db, bf, bg, bh, dc, dd int32
	var de, df, X, dg, y, Y, dh, bi, bj, bk, di, dj, dk, dl, Z, dm int32
	var z, aa, dn, bl, bm, bn, do, dp, dq, dr, ab, ds, A, ac, dt, bo int32
	var bp, bq, du, dv, dw, dx, ad, dy, B, ae, dz, br, bs, bt, dA, dB int32
	var dC, dD, af, dE, C, ag, dF, bu, bv, bw, dG, dH, dI, dJ, dK, D int32
	var ah, dL, bx, by, bz, bA, dM, bB, h, dN, E, ai, dO, bC, bD, bE int32
	var dP, dQ, dR, dS int32
	var bF, dT, dU, dV, e, bG, dW, dX, dY, dZ, bH, d0, d1, d2, d3, bI int64
	var d4, d5, d6, d7, bJ, d8, d9, ea, eb, bK, ec, ed, ee, ef, bL, eg int64
	var eh, ei, ej, bM, ek, el, em, en, bN, eo, ep, eq, er, bO, es, et int64
	var eu, ev, bP, ew, ex, ey, ez, eA, bQ, eB, eC, eD, eE, eF, eG, aj int64
	var eH, eI, eJ, eK, eL, eM, ak, eN, eO, eP, eQ, eR, eS, eT, eU, al int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, am, e3, e4, e5, e6, e7, e8, e9 int64
	var fa, an, fb, fc, fd, fe, ff, fg, fh, fi, ao, fj, fk, fl, fm, fn int64
	var fo, fp, fq, ap, fr, fs, ft, fu, fv, fw, fx, fy, aq, fz, fA, fB int64
	var fC, fD, fE, fF, fG, bR, bS, fH, fI, fJ, i, fK, fL, fM, fN, bT int64
	var fO, fP, fQ, fR, fS, fT, fU int64
	var bU, bV, fV, f, fW, fX, bW, ar, bX, bY, as, bZ, b0, at, b1, b2 float64
	var au, b3, b4, av, b5, b6, aw, b7, b8, ax, b9, ca, cb, fY, fZ, F float64
	var f0 float64
	cc = m.G0
	b = cc - 3056
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cd-(b+960)) < 131073 {
		goto b
	}
	Fn8678(m, b+960)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
b:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bF+-1) {
		goto L
	}
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto c
	}
d:
	Fn10017(m, 42, 246216)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	cg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cg != 0 {
		goto M
	}
	Fn9120(m, b+3040, 2)
	a = m.M
	fV = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dV
	*(*float64)(unsafe.Add(a, uint32(l4))) = fV
M:
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(e) == 0 {
		goto N
	}
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	ay = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if e == 7 {
		goto O
	}
	d = ay
P:
	if d == 0 {
		j = ay
		goto Q
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = ch
Q:
	if j == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[57])))
	if int32(uint32(G)>>16) != j {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	az = c + ci
	aA = G & 65535
	aB = aA << 3
	*(*int64)(unsafe.Add(a, uint32(az+aB+G&65528)+8)) = 0
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))) = uint8(cj)
R:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bH
	if d != 0 {
		goto S
	}
	k = 0
T:
	if k == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[58])))
	if int32(uint32(H)>>16) != k {
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aC = c + cm
	aD = H & 65535
	aE = aD << 3
	*(*int64)(unsafe.Add(a, uint32(aC+aE+H&65528)+8)) = 0
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))) = uint8(cn)
U:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bI
	if d != 0 {
		goto V
	}
	l = 0
W:
	if l == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[59])))
	if int32(uint32(I)>>16) != l {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aF = c + cq
	aG = I & 65535
	aH = aG << 3
	*(*int64)(unsafe.Add(a, uint32(aF+aH+I&65528)+8)) = 0
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))) = uint8(cr)
X:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bJ
	if d != 0 {
		goto Y
	}
	n = 0
Z:
	if n == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[60])))
	if int32(uint32(J)>>16) != n {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aI = c + cu
	aJ = J & 65535
	aK = aJ << 3
	*(*int64)(unsafe.Add(a, uint32(aI+aK+J&65528)+8)) = 0
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))) = uint8(cv)
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bK
	if d != 0 {
		goto ab
	}
	o = 0
ac:
	if o == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[61])))
	if int32(uint32(K)>>16) != o {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aL = c + cy
	aM = K & 65535
	aN = aM << 3
	*(*int64)(unsafe.Add(a, uint32(aL+aN+K&65528)+8)) = 0
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))) = uint8(cz)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bL
	if d != 0 {
		goto ae
	}
	p = 0
af:
	if p == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[62])))
	if int32(uint32(L)>>16) != p {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aO = c + cC
	aP = L & 65535
	aQ = aP << 3
	*(*int64)(unsafe.Add(a, uint32(aO+aQ+L&65528)+8)) = 0
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))) = uint8(cD)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bM
	if d != 0 {
		goto ah
	}
	q = 0
ai:
	if q == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[63])))
	if int32(uint32(N)>>16) != q {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aR = c + cG
	aS = N & 65535
	aT = aS << 3
	*(*int64)(unsafe.Add(a, uint32(aR+aT+N&65528)+8)) = 0
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))) = uint8(cH)
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bN
	if d != 0 {
		goto ak
	}
	r = 0
al:
	if r == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[64])))
	if int32(uint32(O)>>16) != r {
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aU = c + cK
	aV = O & 65535
	aW = aV << 3
	*(*int64)(unsafe.Add(a, uint32(aU+aW+O&65528)+8)) = 0
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))) = uint8(cL)
am:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bO
	if d != 0 {
		goto an
	}
	s = 0
ao:
	if s == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[65])))
	if int32(uint32(P)>>16) != s {
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aX = c + cO
	aY = P & 65535
	aZ = aY << 3
	*(*int64)(unsafe.Add(a, uint32(aX+aZ+P&65528)+8)) = 0
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))) = uint8(cP)
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bP
	if d != 0 {
		goto aq
	}
	t = 0
ar:
	if t == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[66])))
	if int32(uint32(Q)>>16) != t {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	a0 = c + cS
	a1 = Q & 65535
	a2 = a1 << 3
	*(*int64)(unsafe.Add(a, uint32(a0+a2+Q&65528)+8)) = 0
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))) = uint8(cT)
as:
	a3 = 0
	fW = *(*float64)(unsafe.Add(a, uint32(l2)))
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eA == 7 {
		goto at
	}
	g = a3
au:
	if g == 0 {
		u = a3
		goto av
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	u = cV
av:
	if u == 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[67])))
	if int32(uint32(R)>>16) != u {
		goto o
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	a4 = c + cW
	a5 = R & 65535
	a6 = 3
	a7 = a5 << (uint(a6) % 32)
	fX = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(a4+a7+R&65528)+8)) = fX
	*(*uint8)(unsafe.Add(a, uint32(a4+a5+a7&524224))) = uint8(bQ)
	if uint32(base.I32_wrap_i64(bQ)) < uint32(a6) {
		goto p
	}
	Fn10056(m, g)
	a = m.M
p:
	eF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eG
	Fn10157(m, b+3040, b+576, 124536, 2976576)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = bW
	if d != 0 {
		goto aw
	}
	v = 0
ax:
	if v == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[68])))
	if int32(uint32(S)>>16) != v {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	a8 = c + c0
	a9 = S & 65535
	ba = 3
	bb = a9 << (uint(ba) % 32)
	*(*float64)(unsafe.Add(a, uint32(a8+bb+S&65528)+8)) = bW
	*(*uint8)(unsafe.Add(a, uint32(a8+a9+bb&524224))) = uint8(aj)
	if uint32(base.I32_wrap_i64(aj)) < uint32(ba) {
		goto r
	}
	Fn10056(m, d)
	a = m.M
r:
	eL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eM
	Fn10157(m, b+3040, b+528, 246088, 2976720)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = ar
	if 1 < uint64(ak+-1) {
		goto ay
	}
	bX = float64(0)
	T = base.F64_gt(ar, bX) | base.F64_lt(ar, bX)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	bY = base.F64_convert_i32_s(T)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = bY
	if d != 0 {
		goto az
	}
	w = 0
aA:
	if w == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[69])))
	if int32(uint32(U)>>16) != w {
		goto t
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bc = c + c5
	bd = U & 65535
	be = bd << 3
	*(*float64)(unsafe.Add(a, uint32(bc+be+U&65528)+8)) = bY
	c6 = 2
	*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))) = uint8(c6)
aB:
	eT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eU
	Fn10157(m, b+3040, b+464, 246104, 2976864)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	al = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = as
	if 1 < uint64(al+-1) {
		goto aC
	}
	bZ = float64(0)
	V = base.F64_gt(as, bZ) | base.F64_lt(as, bZ)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	b0 = base.F64_convert_i32_s(V)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = b0
	if d != 0 {
		goto aD
	}
	x = 0
aE:
	if x == 0 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[70])))
	if int32(uint32(W)>>16) != x {
		goto v
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bf = c + db
	bg = W & 65535
	bh = bg << 3
	*(*float64)(unsafe.Add(a, uint32(bf+bh+W&65528)+8)) = b0
	dc = 2
	*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))) = uint8(dc)
aF:
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e2
	Fn10157(m, b+3040, b+400, 246120, 2977008)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	am = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = at
	if 1 < uint64(am+-1) {
		goto aG
	}
	b1 = float64(0)
	X = base.F64_gt(at, b1) | base.F64_lt(at, b1)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	b2 = base.F64_convert_i32_s(X)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = b2
	if d != 0 {
		goto aH
	}
	y = 0
aI:
	if y == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[71])))
	if int32(uint32(Y)>>16) != y {
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bi = c + dh
	bj = Y & 65535
	bk = bj << 3
	*(*float64)(unsafe.Add(a, uint32(bi+bk+Y&65528)+8)) = b2
	di = 2
	*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))) = uint8(di)
aJ:
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fa
	Fn10157(m, b+3040, b+336, 105600, 2977152)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	an = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = au
	if 1 < uint64(an+-1) {
		goto aK
	}
	b3 = float64(0)
	Z = base.F64_gt(au, b3) | base.F64_lt(au, b3)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	b4 = base.F64_convert_i32_s(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = b4
	if d != 0 {
		goto aL
	}
	z = 0
aM:
	if z == 0 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[72])))
	if int32(uint32(aa)>>16) != z {
		goto z
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bl = c + dn
	bm = aa & 65535
	bn = bm << 3
	*(*float64)(unsafe.Add(a, uint32(bl+bn+aa&65528)+8)) = b4
	do = 2
	*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))) = uint8(do)
aN:
	fh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fi
	Fn10157(m, b+3040, b+272, 246144, 2977296)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = av
	if 1 < uint64(ao+-1) {
		goto aO
	}
	b5 = float64(0)
	ab = base.F64_gt(av, b5) | base.F64_lt(av, b5)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	b6 = base.F64_convert_i32_s(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = b6
	if d != 0 {
		goto aP
	}
	A = 0
aQ:
	if A == 0 {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[73])))
	if int32(uint32(ac)>>16) != A {
		goto B
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bo = c + dt
	bp = ac & 65535
	bq = bp << 3
	*(*float64)(unsafe.Add(a, uint32(bo+bq+ac&65528)+8)) = b6
	du = 2
	*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))) = uint8(du)
aR:
	fp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fq
	Fn10157(m, b+3040, b+208, 142880, 2977440)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = aw
	if 1 < uint64(ap+-1) {
		goto aS
	}
	b7 = float64(0)
	ad = base.F64_gt(aw, b7) | base.F64_lt(aw, b7)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	b8 = base.F64_convert_i32_s(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = b8
	if d != 0 {
		goto aT
	}
	B = 0
aU:
	if B == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[74])))
	if int32(uint32(ae)>>16) != B {
		goto D
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	br = c + dz
	bs = ae & 65535
	bt = bs << 3
	*(*float64)(unsafe.Add(a, uint32(br+bt+ae&65528)+8)) = b8
	dA = 2
	*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))) = uint8(dA)
aV:
	fx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fy
	Fn10157(m, b+3040, b+144, 246160, 2977584)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = ax
	if 1 < uint64(aq+-1) {
		goto aW
	}
	b9 = float64(0)
	af = base.F64_gt(ax, b9) | base.F64_lt(ax, b9)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	ca = base.F64_convert_i32_s(af)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ca
	if d != 0 {
		goto aX
	}
	C = 0
aY:
	if C == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[75])))
	if int32(uint32(ag)>>16) != C {
		goto F
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bu = c + dF
	bv = ag & 65535
	bw = bv << 3
	*(*float64)(unsafe.Add(a, uint32(bu+bw+ag&65528)+8)) = ca
	dG = 2
	*(*uint8)(unsafe.Add(a, uint32(bu+bv+bw&524224))) = uint8(dG)
aZ:
	fF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fG
	Fn10157(m, b+3040, b+80, 246176, 2977728)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	cb = float64(0)
	bR = 7
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if bS == 0 {
		i = bR
		F = cb
		goto G
	}
	if bS != 7 {
		goto a0
	}
	fY = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.I32_trunc_sat_f64_u(fY) == 0 {
		i = bR
		F = cb
		goto G
	}
a0:
	fH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fI
	Fn10157(m, b+3040, b+64, 246176, 2977800)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	i = fJ
	F = fZ
G:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = F
	if d != 0 {
		goto a1
	}
	D = 0
a2:
	if D == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[76])))
	if int32(uint32(ah)>>16) != D {
		goto H
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bx = c + dL
	by = ah & 65535
	bz = 3
	bA = by << (uint(bz) % 32)
	*(*float64)(unsafe.Add(a, uint32(bx+bA+ah&65528)+8)) = F
	*(*uint8)(unsafe.Add(a, uint32(bx+by+bA&524224))) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < uint32(bz) {
		goto I
	}
	Fn10056(m, d)
	a = m.M
I:
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = 0
	bT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bT
	bB = 0
	f0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fO == bT {
		goto a3
	}
	h = bB
a4:
	if h == 0 {
		E = bB
		goto a5
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	E = dN
a5:
	if E == 0 {
		goto J
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[77])))
	if int32(uint32(ai)>>16) != E {
		goto J
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	bC = c + dO
	bD = ai & 65535
	bE = bD << 3
	*(*int64)(unsafe.Add(a, uint32(bC+bE+ai&65528)+8)) = 0
	dP = 7
	*(*uint8)(unsafe.Add(a, uint32(bC+bD+bE&524224))) = uint8(dP)
	Fn10056(m, h)
	a = m.M
K:
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fU
	m.G0 = b + 3056
	return
L:
	if bF == 0 {
		goto d
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dU
	cf = Fn10003(m, b+944)
	a = m.M
	if cf == 0 {
		goto d
	}
	goto c
N:
	Fn10017(m, 42, 96824)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	d = base.I32_trunc_sat_f64_u(f)
	goto P
e:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dZ
	Fn9166(m, b+3040, b+928, 132312, b+912, 2975784, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto R
S:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = cl
	goto T
f:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d3
	Fn9166(m, b+3040, b+896, 124536, b+880, 2975856, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto U
V:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	l = cp
	goto W
g:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d7
	Fn9166(m, b+3040, b+864, 246088, b+848, 2975928, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto X
Y:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	n = ct
	goto Z
h:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eb
	Fn9166(m, b+3040, b+832, 246104, b+816, 2976000, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto aa
ab:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	o = cx
	goto ac
i:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ef
	Fn9166(m, b+3040, b+800, 246120, b+784, 2976072, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto ad
ae:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	p = cB
	goto af
j:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ej
	Fn9166(m, b+3040, b+768, 105600, b+752, 2976144, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto ag
ah:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	q = cF
	goto ai
k:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = en
	Fn9166(m, b+3040, b+736, 246144, b+720, 2976216, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto aj
ak:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	r = cJ
	goto al
l:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = er
	Fn9166(m, b+3040, b+704, 142880, b+688, 2976288, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto am
an:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	s = cN
	goto ao
m:
	es = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ev
	Fn9166(m, b+3040, b+672, 246160, b+656, 2976360, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto ap
aq:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	t = cR
	goto ar
n:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ez
	Fn9166(m, b+3040, b+640, 246176, b+624, 2976432, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto as
at:
	g = base.I32_trunc_sat_f64_u(fW)
	goto au
o:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eE
	Fn9166(m, b+3040, b+608, 132312, b+592, 2976504, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto p
aw:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	v = cZ
	goto ax
q:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eK
	Fn9166(m, b+3040, b+560, 124536, b+544, 2976648, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto r
ay:
	if base.B2i32(ak == 0) != 0 {
		T = 0
		goto s
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eO
	c3 = Fn10003(m, b+512)
	a = m.M
	T = c3
	goto s
az:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = c4
	goto aA
t:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eS
	Fn9166(m, b+3040, b+496, 246088, b+480, 2976792, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto aB
aC:
	if base.B2i32(al == 0) != 0 {
		V = 0
		goto u
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eW
	c9 = Fn10003(m, b+448)
	a = m.M
	V = c9
	goto u
aD:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	x = da
	goto aE
v:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e0
	Fn9166(m, b+3040, b+432, 246104, b+416, 2976936, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto aF
aG:
	if base.B2i32(am == 0) != 0 {
		X = 0
		goto w
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e4
	df = Fn10003(m, b+384)
	a = m.M
	X = df
	goto w
aH:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	y = dg
	goto aI
x:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e8
	Fn9166(m, b+3040, b+368, 246120, b+352, 2977080, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto aJ
aK:
	if base.B2i32(an == 0) != 0 {
		Z = 0
		goto y
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fc
	dl = Fn10003(m, b+320)
	a = m.M
	Z = dl
	goto y
aL:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	z = dm
	goto aM
z:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fg
	Fn9166(m, b+3040, b+304, 105600, b+288, 2977224, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto aN
aO:
	if base.B2i32(ao == 0) != 0 {
		ab = 0
		goto A
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fk
	dr = Fn10003(m, b+256)
	a = m.M
	ab = dr
	goto A
aP:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	A = ds
	goto aQ
B:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fo
	Fn9166(m, b+3040, b+240, 246144, b+224, 2977368, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aR
aS:
	if base.B2i32(ap == 0) != 0 {
		ad = 0
		goto C
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fs
	dx = Fn10003(m, b+192)
	a = m.M
	ad = dx
	goto C
aT:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	B = dy
	goto aU
D:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fw
	Fn9166(m, b+3040, b+176, 142880, b+160, 2977512, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aV
aW:
	if base.B2i32(aq == 0) != 0 {
		af = 0
		goto E
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fA
	dD = Fn10003(m, b+128)
	a = m.M
	af = dD
	goto E
aX:
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	C = dE
	goto aY
F:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fE
	Fn9166(m, b+3040, b+112, 246160, b+96, 2977656, 1)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto aZ
a1:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	D = dK
	goto a2
H:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fN
	Fn9166(m, b+3040, b+48, 246176, b+32, 2977872, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto I
a3:
	h = base.I32_trunc_sat_f64_u(f0)
	goto a4
J:
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fS
	Fn9166(m, b+3040, b+16, 246192, b, 2977944, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto K
	goto K
}
func Fn9211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, bs, bt, ao, ap, aq, bu, bv, bw, bx, by, bz, bA, bB, bC, ar int64
	var as, bD, bE, bF, bG, bH, V, i, bI, bJ, bK, bL, bM, o, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, at, bV, bW, bX, W, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, au, ca, cb, cc, j, av, cd, ce, cf int64
	var cg, ch, aw, ci, cj, ck, cl, cm, X, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, ax, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, b, ay, az, aA, Y, cV, cW, p, aB, q, cX, y, k, cY, aC int32
	var cZ, aD, aE, aF, aG, aH, c0, aI, F, c1, G, H, aJ, z, aK, aL int32
	var A, Z, c2, aa, ab, c3, aM, aN, aO, r, c4, c5, c6, aP, c7, c8 int32
	var c9, da, aQ, aR, db, aS, I, aT, aU, dc, aV, J, dd, K, L, aW int32
	var B, aX, aY, C, ac, de, ad, ae, df, aZ, a0, dg, dh, di, a1, a2 int32
	var N, a3, dj, af, a4, a5, ag, s, f, d, dk, dl, dm, a6, t, dn int32
	var do, dp, a7, dq, dr, a8, ds, a9, ba, bb, dt, bc, bd, O, be, du int32
	var bf, bg, P, ah, dv, D, bh, ai, Q, dw int32
	var E, dx, l, bi, dy, bj, bk, c, bl, u, aj, n, R, dz, S, g float64
	var ak, dA, v, dB, bm, bn, T, dC, U, h, al, dD, bo, dE, bp, w float64
	var am, bq, x, an, dF, dG, br float64
	e = 0
	cU = m.G0
	b = cU - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(E, float64(65536)) != 0 {
		l = float64(4)
		goto J
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bt
	dx = *(*float64)(unsafe.Add(a, uint32(b)+656))
	l = dx
J:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aA = base.I32_trunc_sat_f64_s(l)
K:
	Y = 0
	cV = Fn10106(m, Y, aA)
	a = m.M
	bi = base.F64_convert_i32_u(cV)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bi
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ao
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if ap == ao {
		goto L
	}
	if base.F64_gt(E, float64(0)) == 0 {
		Q = Y
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cW = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = base.I32_trunc_sat_f64_u(dy)
	q = p + aB
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	bj = *(*float64)(unsafe.Add(a, uint32(l4)))
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	bk = base.F64_convert_i32_u(aB)
	y = base.I32_wrap_i64(ap)
	k = cW
	c = float64(0)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	if 3 <= uint64(aq) {
		goto N
	}
	bl = float64(0)
	aC = base.B2i32(1 < uint64(aq+-1)) | (base.F64_gt(bj, bl) | base.F64_lt(bj, bl) ^ 1)
O:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bA
	Fn9189(m, b+688, b+496, b+480)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aF = base.I32_trunc_sat_f64_s(u)
P:
	if aF|aC == 0 {
		af = k
		goto Q
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bC
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = c
	aj = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aj
	if 80 < y {
		goto R
	}
	if y == 67 {
		goto o
	}
	if base.B2i32(y == 72) == 0 {
		goto p
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto q
	}
	r = base.I32_trunc_sat_f64_u(c)
S:
	if 2147483646 < uint32(r) {
		goto r
	}
	if base.F64_ne(c, base.F64_convert_i32_u(r)) != 0 {
		goto r
	}
	ak = float64(0)
	V = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(c4) <= uint32(r) {
		o = V
		v = ak
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(c5) <= uint32(r) {
		o = V
		v = ak
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = *(*int64)(unsafe.Add(a, uint32(p+c6+r<<3)))
	if i == 0 {
		o = V
		v = ak
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto T
	}
	o = 1
	v = base.F64_reinterpret_i64(i)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = v
f:
	a1 = k + 1
	dD = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if -1 < k {
		N = k
		goto U
	}
	if base.F64_gt(aj, float64(0)) != 0 {
		goto V
	}
	a2 = 0
W:
	N = a2
U:
	if a1 < k {
		goto X
	}
	a3 = a1
Y:
	if 2147483646 < uint32(N) {
		goto s
	}
	if base.F64_ne(aj, base.F64_convert_i32_u(N)) != 0 {
		goto s
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	Fn10112(m, base.I32_trunc_sat_f64_u(dD), N, b+272)
	a = m.M
Z:
	af = a3
Q:
	bo = base.F64_add(c, float64(1))
	if base.F64_lt(bo, E) != 0 {
		k = af
		c = bo
		goto M
	}
	Q = af
e:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cT
	Fn9007(m, b+576, b+16, Q, b)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = bi
	m.G0 = b + 704
	return
m:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aa
	}
	ay = 2147483647
ab:
	if base.F64_ne(l, l) != 0 {
		goto ac
	}
	az = ay
ad:
	aA = az
	goto K
aa:
	ay = -2147483648
	goto ab
ac:
	az = 0
	goto ad
L:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 72
	dE = *(*float64)(unsafe.Add(a, uint32(l1)))
	a4 = base.I32_trunc_sat_f64_u(dE)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(a4)
	if base.F64_gt(E, float64(0)) == 0 {
		Q = Y
		goto e
	}
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a5 = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	s = ag + a4
	bp = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = a5
	d = a5
	w = float64(0)
ae:
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(dk) <= uint32(f) {
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(dl) <= uint32(f) {
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ca = *(*int64)(unsafe.Add(a, uint32(ag+dm+f<<3)))
	if ca == 0 {
		goto g
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	am = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = am
	if -1 < f {
		t = f
		goto af
	}
	if base.F64_gt(w, float64(0)) != 0 {
		goto ag
	}
	a6 = 0
ah:
	t = a6
af:
	if 2147483646 < uint32(t) {
		goto t
	}
	if base.F64_ne(w, base.F64_convert_i32_u(t)) != 0 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(dn) <= uint32(t) {
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(do) <= uint32(t) {
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = *(*int64)(unsafe.Add(a, uint32(ag+dp+t<<3)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j
i:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cF
aj:
	bf = d + 1
	dG = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if -1 < d {
		P = d
		goto ak
	}
	if base.F64_gt(am, float64(0)) != 0 {
		goto al
	}
	bg = 0
am:
	P = bg
ak:
	if bf < d {
		goto an
	}
	ah = bf
ao:
	if 2147483646 < uint32(P) {
		goto u
	}
	if base.F64_ne(am, base.F64_convert_i32_u(P)) != 0 {
		goto u
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	Fn10112(m, base.I32_trunc_sat_f64_u(dG), P, b+176)
	a = m.M
	cI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cJ
	D = ah
j:
	bh = f + 1
	if bh < f {
		goto ap
	}
	ai = bh
aq:
	br = base.F64_convert_i32_s(ai)
	if base.F64_gt(E, br) != 0 {
		f = ai
		d = D
		w = br
		goto ae
	}
	Q = D
	goto e
N:
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bw
	cY = Fn10003(m, b+512)
	a = m.M
	aC = base.B2i32(cY == 0)
	goto O
a:
	return
n:
	if base.F64_lt(u, float64(0)) != 0 {
		goto ar
	}
	aD = 2147483647
as:
	if base.F64_ne(u, u) != 0 {
		goto at
	}
	aE = aD
au:
	aF = aE
	goto P
ar:
	aD = -2147483648
	goto as
at:
	aE = 0
	goto au
p:
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b1
	Fn9290(m, b+592, b+352, b+336)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto f
av:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto v
	}
	I = base.I32_trunc_sat_f64_u(c)
aw:
	bn = float64(0)
	at = 0
	if base.F64_ne(c, base.F64_convert_i32_u(I)) != 0 {
		W = at
		al = bn
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if aT != -1 {
		a0 = aT
		goto ax
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bW
	aU = b + 464
	T = float64(0)
	dc = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = *(*float64)(unsafe.Add(a, uint32(aU)))
	J = aV + base.I32_trunc_sat_f64_u(dC)
	dd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	L = *(*int32)(unsafe.Add(a, uint32(aV+(dd-K)+-4)))
	if L < dc {
		h = T
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if -1 < aW {
		ae = aW
		goto x
	}
	bX = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	B = base.I32_wrap_i64(bX)
	if 83 <= B {
		goto ay
	}
	C = 1
k:
	ac = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if -1 < ac {
		goto az
	}
	if L < K {
		h = T
		goto c
	}
	U = base.F64_floor(base.F64_div(base.F64_convert_i32_s(L-K), base.F64_convert_i32_u(C)))
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto y
	}
	ad = base.I32_trunc_sat_f64_s(U)
aA:
	if ad < 0 {
		h = T
		goto c
	}
	ae = ad
x:
	h = base.F64_convert_i32_u(ae)
c:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aZ = base.I32_trunc_sat_f64_s(h)
aB:
	a0 = aZ
ax:
	if uint32(a0) <= uint32(I) {
		W = at
		al = bn
		goto w
	}
	dg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(p+dg+I)+4)))
	W = 1
	al = base.F64_convert_i32_u(dh)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = al
	goto f
A:
	if (base.F64_lt(n, float64(0))|base.F64_ge(n, base.F64_convert_i32_s(aN))^-1)&base.F64_eq(base.F64_trunc(bm), n) != 0 {
		goto aC
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bS
	Fn9290(m, b+688, b+416, b+400)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
B:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bU
	goto f
C:
	dB = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bm = dB
	goto A
aD:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	Fn9062(m, b+688, b+432)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto C
q:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aE
	}
	aO = 0
aF:
	r = aO
	goto S
o:
	as = *(*int64)(unsafe.Add(a, uint32(b)+616))
	n = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if aG != -1 {
		aN = aG
		goto aG
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bE
	aH = b + 448
	R = float64(0)
	c0 = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	dz = *(*float64)(unsafe.Add(a, uint32(aH)))
	F = aI + base.I32_trunc_sat_f64_u(dz)
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(aI+(c1-G)+-4)))
	if H < c0 {
		g = R
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if -1 < aJ {
		ab = aJ
		goto D
	}
	bF = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	z = base.I32_wrap_i64(bF)
	if 83 <= z {
		goto aH
	}
	A = 1
l:
	Z = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if -1 < Z {
		goto aI
	}
	if H < G {
		g = R
		goto d
	}
	S = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(A)))
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto E
	}
	aa = base.I32_trunc_sat_f64_s(S)
aJ:
	if aa < 0 {
		g = R
		goto d
	}
	ab = aa
D:
	g = base.F64_convert_i32_u(ab)
d:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto F
	}
	aM = base.I32_trunc_sat_f64_s(g)
aK:
	aN = aM
aG:
	if as == 1 {
		bm = n
		goto A
	}
	if base.I32_wrap_i64(as) != 1 {
		goto aD
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	goto C
R:
	if y == 81 {
		goto av
	}
	if base.B2i32(y == 195) == 0 {
		goto p
	}
	goto o
aH:
	if !(85 <= uint32(z)) {
		A = 2
		goto l
	}
	if !(87 <= uint32(z)) {
		A = 4
		goto l
	}
	if z == 90 {
		goto aL
	}
	aK = 8
aM:
	if z == 89 {
		goto aN
	}
	aL = aK
aO:
	A = aL
	goto l
aL:
	aK = 4
	goto aM
aN:
	aL = 2
	goto aO
E:
	c2 = Fn10005(m, S)
	a = m.M
	aa = c2
	goto aJ
aI:
	if Z*A+G <= H {
		ab = Z
		goto D
	}
	g = R
	goto d
F:
	c3 = Fn10005(m, g)
	a = m.M
	aM = c3
	goto aK
aE:
	aO = -1
	goto aF
G:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+688))
	o = bM
	v = dA
	goto b
r:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bL
	Fn9290(m, b+688, b+384, b+368)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto G
T:
	if i&4398046511104 != 0 {
		aP = b + 688
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto G
	}
	o = int64(uint64(i)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto b
aC:
	if bu == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
		da = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(base.F64_add(n, bk)))+4)))
		*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(da<<3 + 704)
		goto B
	}
	aQ = Fn10049(m, cX, 67)
	a = m.M
	aR = p + aQ
	*(*int32)(unsafe.Add(a, uint32(aR))) = 1
	db = int32(*(*uint16)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(n, n), bk)))+4)))
	*(*uint16)(unsafe.Add(a, uint32(aR)+4)) = uint16(db)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aQ)
	goto B
v:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aP
	}
	aS = 0
aQ:
	I = aS
	goto aw
aP:
	aS = -1
	goto aQ
ay:
	if !(85 <= uint32(B)) {
		C = 2
		goto k
	}
	if !(87 <= uint32(B)) {
		C = 4
		goto k
	}
	if B == 90 {
		goto aR
	}
	aX = 8
aS:
	if B == 89 {
		goto aT
	}
	aY = aX
aU:
	C = aY
	goto k
aR:
	aX = 4
	goto aS
aT:
	aY = 2
	goto aU
y:
	de = Fn10005(m, U)
	a = m.M
	ad = de
	goto aA
az:
	if ac*C+K <= L {
		ae = ac
		goto x
	}
	h = T
	goto c
z:
	df = Fn10005(m, h)
	a = m.M
	aZ = df
	goto aB
V:
	a2 = -1
	goto W
X:
	a3 = 2147483647
	goto Y
s:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b9
	Fn9292(m, b+688, b+320, b+304, b+288)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto Z
h:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	goto i
g:
	if 3 <= uint64(au) {
		goto aV
	}
	bq = float64(0)
	a8 = base.B2i32(1 < uint64(au+-1)) | (base.F64_gt(bp, bq) | base.F64_lt(bp, bq) ^ 1)
aW:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = w
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	ci = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ck = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	Fn9189(m, b+576, b+144, b+128)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto H
	}
	bb = base.I32_trunc_sat_f64_s(x)
aX:
	if bb|a8 == 0 {
		D = d
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = w
	cl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cm
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	an = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	cn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	cp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	Fn9290(m, b+576, b+112, b+96)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cr
	bc = d + 1
	dF = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if -1 < d {
		O = d
		goto aY
	}
	if base.F64_gt(an, float64(0)) != 0 {
		goto aZ
	}
	bd = 0
a0:
	O = bd
aY:
	if bc < d {
		goto a1
	}
	be = bc
a2:
	if 2147483646 < uint32(O) {
		goto I
	}
	if base.F64_ne(an, base.F64_convert_i32_u(O)) != 0 {
		goto I
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	Fn10112(m, base.I32_trunc_sat_f64_u(dF), O, b+32)
	a = m.M
	cu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cv
a3:
	D = be
	goto j
ag:
	a6 = -1
	goto ah
t:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = w
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	cd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	cf = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cf
	Fn9290(m, b+624, b+256, b+240)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto aj
ai:
	if j&4398046511104 != 0 {
		a7 = b + 576
		*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
aV:
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ch
	dr = Fn10003(m, b+160)
	a = m.M
	a8 = base.B2i32(dr == 0)
	goto aW
H:
	if base.F64_lt(x, float64(0)) != 0 {
		goto a4
	}
	a9 = 2147483647
a5:
	if base.F64_ne(x, x) != 0 {
		goto a6
	}
	ba = a9
a7:
	bb = ba
	goto aX
a4:
	a9 = -2147483648
	goto a5
a6:
	ba = 0
	goto a7
aZ:
	bd = -1
	goto a0
a1:
	be = 2147483647
	goto a2
I:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	Fn9292(m, b+576, b+80, b+64, b+48)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cD
	goto a3
al:
	bg = -1
	goto am
an:
	ah = 2147483647
	goto ao
u:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cP
	Fn9292(m, b+608, b+224, b+208, b+192)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	D = ah
	goto j
ap:
	ai = 2147483647
	goto aq
}
