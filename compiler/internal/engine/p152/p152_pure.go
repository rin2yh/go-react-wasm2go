package p152

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p151"
	"unsafe"
)

func Fn356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, bQ, b, ak, q, r, al, bR, bS, bT, g, f, bU, am, s, bV int32
	var t, N, bW, an, ao, ap, bX, bY, bZ, u, b0, b1, aq, b2, b3, ar int32
	var as, v, b4, w, O, b5, at, au, av, b6, b7, b8, aw, ax, b9, ca int32
	var ay, P, Q, l, az, cb, cc, aA, cd, aB, ce, aC, aD, d, c, aE int32
	var cf, cg, ch, aF, x, ci, y, R, cj, aG, aH, aI, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, aJ, z, cu, A, S, cv, aK, aL, aM, cw int32
	var aN, cx, cy, aO, n, cz, B, T, cA, aP, aQ, aR, aS, cB, aT, C int32
	var cC, D, U, cD, aU, aV, aW, cE, aX, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, aY, h, cN, aZ, cO, cP, cQ, cR, a0, cS, E, cT, F, V, cU int32
	var a1, a2, a3, cV, cW, cX, a4, o, cY, G, W, cZ, a5, a6, a7, a8 int32
	var c0, a9, H, c1, I, X, c2, ba, bb, bc, c3, c4, c5, c6, c7, c8 int32
	var bd, i, c9, da, be, db, dc, bf, Y, dd, de, df, dg, bg, j, dh int32
	var di, bh, dj, dk, p, bi, k, bj, dl, dm, dn, bk, bl, Z, bm, bn int32
	var do, aa, dp, dq, dr, ds, dt int32
	var e, du, dv, dw, dx, bo, bp, dy, dz, dA, dB, bq, dC, dD, dE, dF int64
	var ab, dG, dH, dI, dJ, br, bs, dK, dL, dM, dN, bt, J, dO, dP, dQ int64
	var dR, ac, dS, dT, dU, bu, bv, bw, dV, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, ad, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ae, ef, bx int64
	var eg, eh, ei, ej, ek, el, em, en, eo, af, ep, eq, er, es, et, eu int64
	var ev, ew, ex, ey, by, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, bz int64
	var bA, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, bB, bC, eU, bD int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, ag, ah, e5, e6, e7, e8 int64
	var e9, fa, bE, fb, fc, fd, fe, ff, fg, fh, bF, fi, fj, bG, fk, fl int64
	var fm, bH, bI, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, bJ, fG, bK, fH, fI, fJ, fK, fL, fM, fN int64
	var K, bL, fO, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, ai, f1, f2, f3, f4, aj, f5, f6, bM float64
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, bN, gk, gl float64
	var gm, gn, bO, bP, gp, gq, gr, gs float64
	_, _, _, _, _ = b8, ca, cb, cQ, ds
	L = 0
	bQ = m.G0
	b = bQ - 3696
	m.G0 = b
	ak = -1
	q = L
	r = L
	al = L
y:
	if ak == 1 {
		d = q
		c = r
		aE = al
		goto g
	}
	if 33030144 <= uint32(b+1584) {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bR-(b+1584)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = r
	Fn8678(m, b+1584)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e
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
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = q
	bT = 0
	g = Fn10114(m, bT, 1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bU != 0 {
		goto z
	}
	am = 0
	fU = *(*float64)(unsafe.Add(a, uint32(l1)))
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if du == 7 {
		goto A
	}
	s = am
B:
	if s == 0 {
		t = am
		goto C
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(f+s)+6)))
	t = bV
C:
	if t == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+t<<2&28)+uint32(_consts[2])))
	if int32(uint32(N)>>16) != t {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f+s)+12))
	an = f + bW
	ao = N & 65535
	ap = ao << 3
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dv
	fV = *(*float64)(unsafe.Add(a, uint32(an+ap+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = fV
D:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bp
	Fn10157(m, b+1552, b+840, 216864, 3084504)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = f
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dB
	Fn9881(m, l3, b+824, b+808)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = f
	Fn9120(m, b+1568, 2)
	a = m.M
	fW = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	u = f + base.I32_trunc_sat_f64_u(fW)
	b0 = 7
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(b0)
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 0
	b1 = 1
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(b1)
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	if aq != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = f
	b2 = Fn10115(m, 268352)
	a = m.M
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(b2)
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = g
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bq
	Fn9394(m, b+1312, b+792, 2213592, b+776)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
F:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	ar = f + g
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(ar)+16)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dF
	fX = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(ar)+8)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ab
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = f
	Fn10056(m, g)
	a = m.M
G:
	as = 0
	fY = *(*float64)(unsafe.Add(a, uint32(l1)))
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dG == 7 {
		goto H
	}
	v = as
I:
	if v == 0 {
		w = as
		goto J
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(f+v)+6)))
	w = b4
J:
	if w == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(f+w<<2&28)+uint32(_consts[4])))
	if int32(uint32(O)>>16) != w {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f+v)+12))
	at = f + b5
	au = O & 65535
	av = au << 3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dH
	fZ = *(*float64)(unsafe.Add(a, uint32(at+av+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = fZ
K:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bs
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dL
	Fn9881(m, b+1520, b+744, b+728)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 0
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = aw + 1
	*(*int32)(unsafe.Add(a, _consts[5])) = ax
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if aw < b9 {
		aB = ax
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = f
	ca = 0
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	if ay <= P {
		az = P
		goto L
	}
	Q = P
M:
	if Q != 0 {
		goto N
	}
	l = 8
O:
	if l < ay {
		Q = l
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = l
	az = l
L:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[7]))
	aA = Fn8674(m, cc, az*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[7])) = aA
	if aA != 0 {
		goto P
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 3696
	return
l:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fT
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = dt + -1
	goto e
Q:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bj)
	goto l
a:
	dn = int32(m.ExcTag)
	fR = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dn == 0 {
		goto R
	}
	m.ExcPending = 1
S:
	return
g:
	if aE != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dN
	cf = *(*int32)(unsafe.Add(a, _consts[8]))
	cg = Fn10113(m, cf+1650, d)
	a = m.M
	bt = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(cg)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	Fn9870(m, b+1280, b+408, b+392, b+376)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aF = 0
	f0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dR == 7 {
		goto U
	}
	x = aF
V:
	if x == 0 {
		y = aF
		goto W
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = ci
W:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if y == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[9])))
	if int32(uint32(R)>>16) != y {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aG = c + cj
	aH = R & 65535
	aI = aH << 3
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dS
	f1 = *(*float64)(unsafe.Add(a, uint32(aG+aI+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = f1
X:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	Fn10157(m, b+1232, b+344, 262976, 3084792)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bw
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dV
	if base.I32_wrap_i64(bw) != 72 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	cm = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f2))))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(cm)
Z:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d1
	Fn10157(m, b+1472, b+312, 262976, 3084864)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+1480))
	if cp != 72 {
		goto aa
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	cq = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f3))))
	ad = 1
	aj = base.F64_convert_i32_u(cq)
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+3640)) = aj
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if d5 != 1 {
		goto n
	}
	if ad != 1 {
		goto n
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_gt(f5, aj) != 0 {
		goto o
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	bi = 5
	Fn9120(m, b+1088, bi)
	a = m.M
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fN
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	k = c + base.I32_trunc_sat_f64_u(gs)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(k)+17)) = 117572103
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = ai
	K = 0
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = K
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if bj != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	dl = Fn10115(m, 268496)
	a = m.M
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(dl)
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	Fn9394(m, b+1056, b+248, 2213736, b+232)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto l
A:
	s = base.I32_trunc_sat_f64_u(fU)
	goto B
i:
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = f
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dx
	Fn9162(m, b+1344, b+856, 245536, 3084432)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(aq)
	goto F
H:
	v = base.I32_trunc_sat_f64_u(fY)
	goto I
j:
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = f
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dJ
	Fn9162(m, b+1296, b+760, 268096, 3084576)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto K
k:
	ce = *(*int32)(unsafe.Add(a, _consts[7]))
	aC = ce + aB*164 + -164
	aD = b + 876
	if aD == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	d = g
	c = f
	aE = 0
	goto g
P:
	cd = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = cd
	goto k
N:
	l = Q << 1
	goto O
ad:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a0 = 0
	cS = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = cS + -1
	eO = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eO
	eP = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eP
	ge = *(*float64)(unsafe.Add(a, uint32(l1)))
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eQ == 7 {
		goto ae
	}
	E = a0
af:
	if E == 0 {
		F = a0
		goto ag
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = cT
ag:
	if F == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[13])))
	if int32(uint32(V)>>16) != F {
		goto p
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	a1 = c + cU
	a2 = V & 65535
	a3 = a2 << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eR
	gf = *(*float64)(unsafe.Add(a, uint32(a1+a3+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = gf
ah:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bB
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cW != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto c
U:
	x = base.I32_trunc_sat_f64_u(f0)
	goto V
m:
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dU
	Fn9162(m, b+1248, b+360, 245536, 3084720)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dX
	Fn9872(m, b+1504, b+328)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d3
	Fn9872(m, b+1216, b+296)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	ad = d4
	aj = f4
	goto ab
o:
	aJ = 0
	f6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ea == 7 {
		goto aj
	}
	z = aJ
ak:
	if z == 0 {
		A = aJ
		goto al
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cu
al:
	if A == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[14])))
	if int32(uint32(S)>>16) != A {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aK = c + cv
	aL = S & 65535
	aM = aL << 3
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	aN = aK + aM + S&65528 + 8
	ae = eb
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ae
	bM = *(*float64)(unsafe.Add(a, uint32(aN)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = bM
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cx != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d9
	cs = Fn10149(m, b+280, b+264)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 1 {
		goto ac
	}
	goto o
aj:
	z = base.I32_trunc_sat_f64_u(f6)
	goto ak
q:
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ed
	Fn9162(m, b+1200, b+216, 245536, 3084936)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	aN = b + 1200
	ae = ee
	goto am
an:
	aO = 0
	f7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ef == 7 {
		goto ao
	}
	n = aO
ap:
	if n == 0 {
		B = aO
		goto aq
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	B = cz
aq:
	if B == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[15])))
	if int32(uint32(T)>>16) != B {
		goto r
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aP = c + cA
	aQ = T & 65535
	aR = 3
	aS = aQ << (uint(aR) % 32)
	f8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(aP+aS+T&65528)+8)) = f8
	*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aS&524224))) = uint8(bx)
	if uint32(base.I32_wrap_i64(bx)) < uint32(aR) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	Fn10056(m, n)
	a = m.M
s:
	aT = 0
	f9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ek == 7 {
		goto ar
	}
	C = aT
as:
	if C == 0 {
		D = aT
		goto at
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cC
at:
	if D == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[16])))
	if int32(uint32(U)>>16) != D {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	aU = c + cD
	aV = U & 65535
	aW = aV << 3
	el = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	aX = aU + aW + U&65528 + 8
	af = el
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	ga = *(*float64)(unsafe.Add(a, uint32(aX)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ga
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eq
	Fn10157(m, b+1424, b+152, 263304, 3085152)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if base.I32_wrap_i64(af) != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto c
ao:
	n = base.I32_trunc_sat_f64_u(f7)
	goto ap
r:
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	eg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ej
	Fn9166(m, b+3656, b+200, 245536, b+184, 3085008, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto s
ar:
	C = base.I32_trunc_sat_f64_u(f9)
	goto as
t:
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = en
	Fn9162(m, b+1184, b+168, 245536, 3085080)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	aX = b + 1184
	af = eo
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	er = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eu
	Fn9166(m, b+1408, b+136, 263304, b+120, 3085224, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ew
	Fn10157(m, b+1440, b+104, 262976, 3085296)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	Fn10157(m, b+1168, b+88, 262976, 3085368)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = by
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ez
	if base.I32_wrap_i64(by) != 72 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	cK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gb))))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(cK)
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eH
	Fn9878(m, b+1136, b+56, b+40)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aY = 5
	Fn9120(m, b+1392, aY)
	a = m.M
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	h = c + base.I32_trunc_sat_f64_u(gd)
	cN = 514
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(cN)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(eI)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = gc
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = ai
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bz
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bz
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = bM
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if aZ != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	cO = Fn10115(m, 268440)
	a = m.M
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(cO)
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	Fn9394(m, b+1104, b+24, 2213664, b+8)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
az:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eN
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = cR + -1
	goto e
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
	Fn9872(m, b+1152, b+72)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eD
	goto ax
ay:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aZ)
	goto az
ae:
	E = base.I32_trunc_sat_f64_u(ge)
	goto af
p:
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eT
	Fn9162(m, b+1040, b+712, 245536, 3085440)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto ah
ai:
	a4 = 0
	gg = *(*float64)(unsafe.Add(a, uint32(l1)))
	eU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eU == 7 {
		goto aA
	}
	o = a4
aB:
	if o == 0 {
		G = a4
		goto aC
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	G = cY
aC:
	if G == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[18])))
	if int32(uint32(W)>>16) != G {
		goto u
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	a5 = c + cZ
	a6 = W & 65535
	a7 = 3
	a8 = a6 << (uint(a7) % 32)
	gh = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(a5+a8+W&65528)+8)) = gh
	*(*uint8)(unsafe.Add(a, uint32(a5+a6+a8&524224))) = uint8(bD)
	if uint32(base.I32_wrap_i64(bD)) < uint32(a7) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	Fn10056(m, o)
	a = m.M
v:
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e0
	a9 = 0
	gi = *(*float64)(unsafe.Add(a, uint32(l1)))
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e1 == 7 {
		goto aD
	}
	H = a9
aE:
	if H == 0 {
		I = a9
		goto aF
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = c1
aF:
	if I == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[19])))
	if int32(uint32(X)>>16) != I {
		goto w
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	ba = c + c2
	bb = X & 65535
	bc = bb << 3
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e2
	gj = *(*float64)(unsafe.Add(a, uint32(ba+bc+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = gj
aG:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e5
	Fn9870(m, b+1008, b+648, b+632, b+616)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fa
	c5 = *(*int32)(unsafe.Add(a, _consts[20]))
	if c5 != 0 {
		bN = float64(87896)
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	c6 = Fn9380(m)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bN = base.F64_convert_i32_u(c6)
aH:
	bE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bE
	Fn9164(m, b+992, b+600, b+584)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_eq(gk, float64(0)) != 0 {
		goto aI
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	bd = 5
	Fn9120(m, b+1488, bd)
	a = m.M
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	i = c + base.I32_trunc_sat_f64_u(gl)
	c9 = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(c9)
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bF
	gm = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = gm
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 4607182418800017408
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(fi)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bF
	da = 514
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(da)
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = gn
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(fj)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bd)
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if be != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	db = Fn10115(m, 268552)
	a = m.M
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(db)
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bG
	Fn9394(m, b+944, b+440, 2213808, b+424)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	p = b + 1488
f:
	fK = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fL
	goto e
aA:
	o = base.I32_trunc_sat_f64_u(gg)
	goto aB
u:
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eY
	Fn9166(m, b+3672, b+696, 245536, b+680, 3085512, 1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto v
aD:
	H = base.I32_trunc_sat_f64_u(gi)
	goto aE
w:
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e4
	Fn9162(m, b+1024, b+664, 268312, 3085584)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto aG
d:
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fy
	Fn10157(m, b+928, b+504, 214592, 2213880)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	bg = 5
	Fn9120(m, b+912, bg)
	a = m.M
	fD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fE
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	j = c + base.I32_trunc_sat_f64_u(gp)
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = gq
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(fF)
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bJ
	dh = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(dh)
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 4607182418800017408
	di = 514
	*(*uint16)(unsafe.Add(a, uint32(j)+18)) = uint16(di)
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = gr
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(fG)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if bh != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	dj = Fn10115(m, 268608)
	a = m.M
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(dj)
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	Fn9394(m, b+880, b+488, 2213952, b+472)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	p = b + 1504
	goto f
aJ:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(be)
	p = b + 1488
	goto f
aI:
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if bI != 1 {
		goto aL
	}
	if bH != 1 {
		goto b
	}
	if base.F64_eq(bO, bP) != 0 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fw
	Fn10015(m, b+456)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto c
aL:
	bf = base.I32_wrap_i64(bH)
	Y = base.I32_wrap_i64(bI)
	if Y&-129 != 67 {
		goto aM
	}
	if bf&-129 == 67 {
		goto aN
	}
aM:
	if Y != bf {
		goto b
	}
	if Y != 4 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fq
	dd = Fn10146(m, b+568, b+552)
	a = m.M
	if dd == 0 {
		goto d
	}
	goto b
aO:
	if base.I32_trunc_sat_f64_u(bO) == base.I32_trunc_sat_f64_u(bP) {
		goto d
	}
	goto b
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3688)) = c
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fu
	de = Fn10130(m, b+536, b+520)
	a = m.M
	if de == 0 {
		goto b
	}
	goto d
aK:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bh)
	p = b + 1504
	goto f
R:
	bk = int32(fR)
	m.G0 = b
	bl = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = b + 876
	bn = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if bn == 0 {
		goto x
	}
	if bm == 0 {
		goto x
	}
	do = *(*int32)(unsafe.Add(a, uint32(Z)))
	if do == bm {
		goto aP
	}
	aa = 0
aQ:
	if aa != 0 {
		dp = *(*int32)(unsafe.Add(a, uint32(b)+3692))
		dq = *(*int32)(unsafe.Add(a, uint32(b)+3688))
		ak = aa
		q = dp
		r = dq
		al = bl
		goto y
	}
	Fn66(m, Z, bl)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	aa = bn
	goto aQ
}
func Fn506(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aW, b, aX, aY, aZ, l, d, f, s, a0, a1, t, a2, a3, a4, u int32
	var a5, a6, a7, v, a8, a9, ba, w, bb, bc, bd, be, bf, bg, bh, x int32
	var bi, bj, bk, y, z, bl, bm, bn, bo, bp, bq, br, A, i, B, bs int32
	var bt, bu, bv, bw, bx, by, C, h, bz, D, bA, bB, bC, bD, bE, bF int32
	var E, j, bG, F, bH, bI, bJ, bK, bL, G, bM, H, bN, bO, I, bP int32
	var J, n, bQ, K, bR, bS, bT, L, k, bU, N, bV, bW, bX, bY, O int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, P, cc, Q int32
	var e, cd, ce, R, cf, cg, ch, ci, S, cj, ck, cl, cm, T, o, U int32
	var cn, co, cp, cq, cr, g int32
	var c, cs, ct, V, cu, cv, W, X, cw, cx, Y, Z, cy, cz, aa, ab int64
	var cA, cB, ac, ad, cC, cD, ae, cE, cF, cG, cH, cI, cJ, af, ag, cK int64
	var cL, p, ah, ai, cM, cN, aj, ak, cO, cP, al, cQ, cR, cS, cT, cU int64
	var cV, am, an, cW, cX, ao, ap, cY, cZ, c0, c1, c2, c3, c4, aq, c5 int64
	var c6, c7, ar, c8, c9, as, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, dl, dm, dn, do, dp, dq, at, dr, ds, dt, au, du, dv, av, dw int64
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, aw, dI, dJ, dK, ax int64
	var dL, dM, ay, dN, dO, dP, dQ, dR, dS, az, dT, aA, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, aB, d5, d6, d7, aC, aD, aE, d8, d9 int64
	var ea, eb, ec, q, ed, ee, ef, eg, eh, ei, ej, ek, aF, el, em, aG int64
	var aH, aI, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, r int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aJ, aK, eK, eL, eM, eN int64
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, aL int64
	var e3, e4, e5, aM, e6, e7, aN, e8, e9, fa, fb, fc, fd, aO, aP, fe int64
	var ff, fg, fh, aQ, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int64
	var aR, aS, aT, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP float64
	var fQ, fR, fS, fT, aU, aV, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 float64
	var f4 float64
	aW = m.G0
	b = aW - 4224
	m.G0 = b
	if 33030144 <= uint32(b+2176) {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aX-(b+2176)) < 131073 {
		goto g
	}
	Fn8678(m, b+2176)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
g:
	c = 0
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
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ct
	Fn10157(m, b+2160, b+1424, 139696, 5864496)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if l|128 != 195 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	fA = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	f = d + base.I32_trunc_sat_f64_u(fA)
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	switch s + -5 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3, 4, 6, 7, 8, 9, 10:
		goto b
	case 5:
		goto p
	case 11:
		goto q
	default:
	}
	if s == 29 {
		goto r
	}
b:
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fo
	Fn10157(m, b+2096, b+48, 139696, 5866152)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if fp&4294967167 != 67 {
		goto s
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fr
h:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = 4693884683086200832
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4687006138342834176
	Fn10143(m, b+2064, 3, b+1440)
	a = m.M
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fx
	Fn504(m, b, b+16, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	fy = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fz
	m.G0 = b + 4224
	return
i:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e9
	Fn10157(m, b+2128, b+912, 3152, 5864856)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fb
	Fn3154(m, b+2032, l1, b+896)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fd
	Fn10157(m, b+1648, b+880, 139696, 5864928)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aO
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ff
	T = 2
	Fn9120(m, b+2064, T)
	a = m.M
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	o = d + base.I32_trunc_sat_f64_u(f2)
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = f3
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(fg)
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = f4
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(fh)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if U != 0 {
		goto t
	}
	cn = Fn10115(m, 844888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(cn)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aQ
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fk
	Fn9394(m, b+1648, b+864, 2541336, b+848)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	g = b + 2064
	goto c
r:
	if l != 195 {
		goto u
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	S = ch
v:
	if S != 77 {
		goto b
	}
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aM
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e7
	aN = 4693609255423442944
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aM
	cj = Fn10130(m, b+1408, b+1392)
	a = m.M
	if cj == 0 {
		goto b
	}
	goto i
e:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eJ
	Fn10157(m, b+1648, b+336, 624312, 5866008)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	Fn3154(m, b+1840, l1, b+320)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eP
	Fn10157(m, b+2080, b+304, 646912, 5866080)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eV
	P = d + l1
	fV = *(*float64)(unsafe.Add(a, uint32(P)+40))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(P)+48)))
	Q = 8
	Fn9120(m, b+1648, Q)
	a = m.M
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eX
	fW = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	e = d + base.I32_trunc_sat_f64_u(fW)
	cd = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cd)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693607881033908224
	fX = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = fX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(eY)
	fY = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = fY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(eZ)
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = fZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(e0)
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = f0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(e1)
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = f1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(e2)
	ce = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(ce)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = fV
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if R != 0 {
		goto w
	}
	cf = Fn10115(m, 845152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(cf)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e5
	Fn9394(m, b+1648, b+288, 2541768, b+272)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	g = b + 1936
	goto c
j:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eF
	goto e
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = r
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	Fn9106(m, b+2048, b+560, b+544, b+528)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto j
x:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(B)
	g = b + 2048
	goto c
k:
	bX = *(*int32)(unsafe.Add(a, _consts[8]))
	bY = Fn10113(m, bX+7444, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(bY)
	O = base.I32_wrap_i64(p)
	if O == 81 {
		goto y
	}
	if O != 72 {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d+x)+12))
	if bZ == 0 {
		goto A
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	Fn10157(m, b+1648, b+512, 97256, 5865864)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	fT = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = fT
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ec
	Fn9870(m, b+2048, b+496, b+480, b+464)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
B:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ei
	goto e
C:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ax
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dM
	ay = 4693607468717047808
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ax
	bJ = Fn10130(m, b+1376, b+1360)
	a = m.M
	if bJ == 0 {
		goto b
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dO
	Fn10157(m, b+2128, b+1344, 594416, 5865360)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dQ
	Fn3154(m, b+1968, l1, b+1328)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(l1)
	G = d + l1
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	H = d + bM
	az = int64(*(*uint8)(unsafe.Add(a, uint32(H)+1120)))
	fN = *(*float64)(unsafe.Add(a, uint32(H)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = az
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dT
	Fn10157(m, b+2048, b+1312, 592584, 5865432)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	I = d + bO
	fO = *(*float64)(unsafe.Add(a, uint32(I)+uint32(_consts[25])))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[26]))))
	J = 2
	Fn9120(m, b+1920, J)
	a = m.M
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	n = d + base.I32_trunc_sat_f64_u(fP)
	bQ = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(bP)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = fO
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4695505775542403072
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if K != 0 {
		goto D
	}
	bR = Fn10115(m, 845048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(bR)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aA
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dW
	Fn9394(m, b+1648, b+1296, 2541552, b+1280)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
E:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d2
	Fn9870(m, b+1648, b+1264, b+1248, b+1232)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	L = 3
	Fn9120(m, b+1904, L)
	a = m.M
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	k = d + base.I32_trunc_sat_f64_u(fR)
	bU = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bU)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4693607468717047808
	fS = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = fS
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(d4)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(d3)
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = fQ
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if N != 0 {
		goto F
	}
	bV = Fn10115(m, 845080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(bV)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aB
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d7
	Fn9394(m, b+1648, b+1216, 2541624, b+1200)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	g = b + 1904
	goto c
G:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = au
	du = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dv
	av = 4693607193839140864
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = au
	bC = Fn10130(m, b+1184, b+1168)
	a = m.M
	if bC == 0 {
		goto b
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dx
	Fn10157(m, b+2128, b+1152, 3152, 5865216)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dz
	Fn3154(m, b+1984, l1, b+1136)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dD
	Fn10157(m, b+2096, b+1120, 592328, 5865288)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dF
	E = 3
	Fn9120(m, b+2064, E)
	a = m.M
	fK = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	j = d + base.I32_trunc_sat_f64_u(fK)
	bG = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(bG)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693607193839140864
	fL = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = fL
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(dG)
	fM = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = fM
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(dH)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if F != 0 {
		goto H
	}
	bH = Fn10115(m, 844968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(bH)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aw
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dK
	Fn9394(m, b+1648, b+1104, 2541480, b+1088)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	g = b + 2064
	goto c
I:
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ar
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c9
	as = 4693607056400187392
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ar
	bu = Fn10130(m, b+1072, b+1056)
	a = m.M
	if bu == 0 {
		goto b
	}
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = db
	Fn10157(m, b+2128, b+1040, 624312, 5865000)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dd
	Fn3154(m, b+2016, l1, b+1024)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dh
	Fn10157(m, b+2096, b+1008, 592328, 5865072)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dl
	Fn10157(m, b+2064, b+992, 3152, 5865144)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dn
	C = 4
	Fn9120(m, b+2000, C)
	a = m.M
	fG = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	h = d + base.I32_trunc_sat_f64_u(fG)
	bz = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bz)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693607056400187392
	fH = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fH
	do = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(do)
	fI = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = fI
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(dp)
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = fJ
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(dq)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if D != 0 {
		goto J
	}
	bA = Fn10115(m, 844920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(bA)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = at
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dt
	Fn9394(m, b+1648, b+976, 2541408, b+960)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	g = b + 2000
	goto c
d:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cR
	Fn10157(m, b+2128, b+160, 248384, 5864640)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cT
	Fn3154(m, b+2144, l1, b+144)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cV
	Fn10157(m, b+1648, b+128, 624312, 5864712)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn3154(m, b+2112, l1, b+112)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cX
	Fn10157(m, b+1648, b+96, 139696, 5864784)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ao
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c1
	A = 3
	Fn9120(m, b+2048, A)
	a = m.M
	fC = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	i = d + base.I32_trunc_sat_f64_u(fC)
	fD = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = fD
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(c2)
	fE = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = fE
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(c3)
	fF = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = fF
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(c4)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if B != 0 {
		goto x
	}
	bs = Fn10115(m, 844848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(bs)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c7
	Fn9394(m, b+1648, b+80, 2541264, b+64)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	g = b + 2048
	goto c
n:
	if l != 195 {
		goto K
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	y = bj
L:
	z = y & 65535
	switch z + -65 {
	case 0:
		goto M
	case 1, 3, 4, 6, 7:
		goto b
	case 2:
		goto I
	case 5:
		goto G
	case 8:
		goto C
	default:
	}
	if z != 77 {
		goto b
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ai
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cN
	aj = 4693607331278094336
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ai
	bl = Fn10130(m, b+944, b+928)
	a = m.M
	if bl != 0 {
		goto i
	}
	goto b
m:
	if l != 195 {
		goto N
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	w = a9
O:
	if w != 65 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ab
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cB
	ac = 4693607743594954752
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ab
	bb = Fn10130(m, b+800, b+784)
	a = m.M
	if bb != 0 {
		goto d
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ad
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cD
	ae = 4693607881033908224
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ad
	bc = Fn10130(m, b+768, b+752)
	a = m.M
	if bc == 0 {
		goto b
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cF
	Fn10157(m, b+2128, b+736, 599480, 5865504)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cH
	Fn3154(m, b+1888, l1, b+720)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cJ
	Fn10157(m, b+1648, b+704, 96600, 5865576)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = af
	Fn3154(m, b+1872, l1, b+688)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cL
	Fn10157(m, b+1648, b+672, 459608, 5865648)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ah
	if p == 0 {
		goto P
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	x = base.I32_trunc_sat_f64_u(fB)
	if p != 7 {
		goto k
	}
	if x != 0 {
		goto k
	}
P:
	Fn10017(m, 42, 97192)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if l != 195 {
		goto Q
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	v = a6
R:
	if v != 67 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = Z
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cz
	aa = 4693608293350768640
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	a8 = Fn10130(m, b+256, b+240)
	a = m.M
	if a8 != 0 {
		goto d
	}
	goto b
p:
	if l != 195 {
		goto S
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	u = a3
T:
	if u != 67 {
		goto b
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = X
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cx
	Y = 4693608155911815168
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	a5 = Fn10130(m, b+224, b+208)
	a = m.M
	if a5 != 0 {
		goto d
	}
	goto b
q:
	if l != 195 {
		goto U
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	t = a0
V:
	if t != 73 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = V
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cv
	W = 4693608430789722112
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	a2 = Fn10130(m, b+192, b+176)
	a = m.M
	if a2 != 0 {
		goto d
	}
	goto b
U:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	t = a1
	goto V
S:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	u = a4
	goto T
Q:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	v = a7
	goto R
N:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	w = ba
	goto O
K:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	y = bk
	goto L
M:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ak
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cP
	al = 4693606918961233920
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ak
	bm = Fn10130(m, b+832, b+816)
	a = m.M
	if bm == 0 {
		goto b
	}
	goto d
J:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(D)
	g = b + 2000
	goto c
H:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(F)
	g = b + 2064
	goto c
D:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(K)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(N)
	g = b + 1904
	goto c
z:
	es = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = et
	Fn10157(m, b+1936, b+400, 97256, 6313920)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ez
	Fn9870(m, b+2064, b+384, b+368, b+352)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto e
y:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ek
	Fn8778(m, b+1520, b+656)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(aF+-1) {
		goto W
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto l
	}
	goto f
A:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = q
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	Fn8733(m, b+2048, b+448, b+432, b+416)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto B
l:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aG
	Fn10157(m, b+1648, b+624, 97256, 5865936)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	fU = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = fU
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aI
	en = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = er
	Fn9870(m, b+2048, b+608, b+592, b+576)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto j
W:
	if aF == 0 {
		goto f
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = em
	b3 = Fn10003(m, b+640)
	a = m.M
	if b3 == 0 {
		goto f
	}
	goto l
w:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(R)
	g = b + 1936
	goto c
u:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	S = ci
	goto v
t:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(U)
	g = b + 2064
	goto c
s:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ft
	Fn9072(m, b+1648, b+32)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bC, b, bD, bE, bF, c, g, bG, P, p, bH, q, D, bI, Q, R int32
	var S, bJ, l, r, bK, f, T, bL, bM, bN, bO, bP, bQ, bR, s, bS int32
	var t, E, bT, U, V, W, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var X, u, b4, v, F, b5, Y, Z, aa, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, ab, w, cg, x, G, ch, ac, ad, ae, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, af, y, cr, z, H, cs, ag, ah, ai, ct, aj int32
	var ak, h, al, I, cu, cv, cw, am, cx, cy, cz, cA, cB, an, ao, i int32
	var ap, J, cC, cD, cE, aq, cF, cG, cH, cI, cJ, cK, cL, cM, ar, K int32
	var cN, cO, cP, cQ, cR, cS int32
	var d, cT, cU, as, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, at, dd, de, df, dg, dh, di, dj, dk, au int64
	var av, aw, ax, dl, L, ay, az, aA, aB, dm, N, aC, aD, dn, do, dp int64
	var dq, dr, ds, aE, dt, du, dv, aF, dw, dx, dy, dz, dA, dB, aG, dC int64
	var dD, aH, aI, dE, dF, dG, dH, dI, dJ, aJ, dK, dL, dM, dN, dO, aK int64
	var dP, dQ, dR, dS, dT, dU, aL, dV, dW, aM, aN, dX, dY, dZ, d0, d1 int64
	var d2, aO, d3, d4, d5, d6, d7, aP, d8, d9, ea, eb, aQ, ec, ed, ee int64
	var ef, eg, aR, eh, ei, aS, aT, ej, ek, el, em, en, eo, aU, ep, j int64
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, aV, aW, eI, aX, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, k int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, aY, aZ, fa, a0, fb, fc, fd, fe, ff, a1, a2, a3, A, a4 int64
	var a5, a6, fg, fh, fi, fj, a7, fk, a8, fl, a9, ba, fm, fn, bb, fo int64
	var bc, bd, fp, fq, be, fr, bf, bg, fs, ft, bh, bi, fu, fv, fw, fx int64
	var fy, fz, fA, fB, fC, fD, bj, bk, B, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, fP, fQ int64
	var C, fR, fS, fT, fU, fV, fW, bl, bm, n, o, fX, fY, fZ, bn, bo float64
	var f0, bp, bq, f1, f2, f3, br, bs, f4, bt, bu, f5, f6, f7, bv, bw float64
	var f8, bx, by, e, f9, ga, gb, gc, gd, ge, gf, gg, gh, bz, bA, O float64
	var bB, gi float64
	bC = m.G0
	b = bC - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1568) {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bD-(b+1568)) < 131073 {
		goto r
	}
	Fn8678(m, b+1568)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
r:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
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
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 37
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = C
	bF = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	g = c + l1
	as = int64(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	fR = *(*float64)(unsafe.Add(a, uint32(g)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = as
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	Fn9164(m, b+1392, b+1152, b+1136)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.F64_ne(fS, float64(0)) != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = C
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cY
	fT = *(*float64)(unsafe.Add(a, uint32(g)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = fT
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c0
	P = 0
	fU = *(*float64)(unsafe.Add(a, uint32(l3)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c1 == 7 {
		goto N
	}
	p = P
O:
	if p == 0 {
		q = P
		goto P
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bH
P:
	if q == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[32])))
	if int32(uint32(D)>>16) != q {
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	Q = c + bI
	R = D & 65535
	S = R << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c2
	fV = *(*float64)(unsafe.Add(a, uint32(Q+S+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = fV
Q:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c8
	l = b + 1360
	r = b + 1104
	bK = m.G0
	f = bK - 48
	m.G0 = f
	T = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if T == 6 {
		goto R
	}
	if T != 33 {
		goto S
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = da
	Fn8721(m, f+32, f+16)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = dc
	Fn8779(m, l, f)
	a = m.M
u:
	m.G0 = f + 48
	at = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(at+-1) {
		goto T
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto v
	}
w:
	Fn10017(m, 42, 243456)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	fX = *(*float64)(unsafe.Add(a, uint32(l3)))
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dp == 7 {
		goto U
	}
	s = 0
V:
	if s == 0 {
		t = bF
		goto W
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bS
W:
	if t == 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[33])))
	if int32(uint32(E)>>16) != t {
		goto x
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	U = c + bT
	V = E & 65535
	W = V << 3
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dq
	fY = *(*float64)(unsafe.Add(a, uint32(U+W+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = fY
X:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aE
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dt
	if base.I32_wrap_i64(aE) != 72 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bV = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(fZ))))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(bV)
Z:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(aF+-1) {
		goto aa
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto y
	}
d:
	X = 0
	f1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dG == 7 {
		goto ab
	}
	u = X
ac:
	if u == 0 {
		v = X
		goto ad
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = b4
ad:
	if v == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[34])))
	if int32(uint32(F)>>16) != v {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	Y = c + b5
	Z = F & 65535
	aa = Z << 3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dH
	f2 = *(*float64)(unsafe.Add(a, uint32(Y+aa+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = f2
ae:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dK
	if base.I32_wrap_i64(aJ) != 72 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f3))))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(b7)
ag:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(aK+-1) {
		goto ah
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		goto h
	}
e:
	ab = 0
	f5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dZ == 7 {
		goto ai
	}
	w = ab
aj:
	if w == 0 {
		x = ab
		goto ak
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cg
ak:
	if x == 0 {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[35])))
	if int32(uint32(G)>>16) != x {
		goto A
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	ac = c + ch
	ad = G & 65535
	ae = ad << 3
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d0
	f6 = *(*float64)(unsafe.Add(a, uint32(ac+ae+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = f6
al:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aO
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d3
	if base.I32_wrap_i64(aO) != 72 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 1
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	cj = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f7))))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(cj)
an:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(aP+-1) {
		goto ao
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto f
	}
B:
	ea = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eb
	Fn10157(m, b+1392, b+672, 466568, 4210152)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aQ
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ec
	if base.I32_wrap_i64(aQ) != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	cn = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f8))))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(cn)
aq:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(aR+-1) {
		goto ar
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto f
	}
C:
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cq == 0 {
		goto as
	}
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aS
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ek
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 3616
	return
N:
	p = base.I32_trunc_sat_f64_u(fU)
	goto O
t:
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c4
	Fn9162(m, b+1392, b+1120, 149184, 4209648)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	fW = *(*float64)(unsafe.Add(a, uint32(r)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+base.I32_trunc_sat_f64_u(fW))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[36]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(bN)>>4) & 1)
	goto u
S:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto u
v:
	Fn9120(m, b+1456, 8)
	a = m.M
	df = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dg
	Fn10157(m, b+1440, b+1072, 376, 4209720)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dk
	Fn9306(m, b+1392, b+1056, b+1040)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	au = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	av = au + -1
	if 3 < uint64(av) {
		goto i
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto at
	}
	aw = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aw) {
		goto au
	}
	ax = aw
av:
	L = ax
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = L
	o = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	az = ay + -1
	if 3 < uint64(az) {
		goto j
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aw
	}
	aA = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(aA) {
		goto ax
	}
	aB = aA
ay:
	N = aB
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = N
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aD
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aD
	Fn9895(m, l4, b+1024, b+1008, b+992, 2, b+1344)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto s
T:
	if at == 0 {
		goto w
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = de
	bO = Fn10003(m, b+1088)
	a = m.M
	if bO == 0 {
		goto w
	}
	goto v
i:
	L = au<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto D
at:
	if base.F64_ge(n, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto i
	}
az:
	dl = Fn9997(m, n)
	a = m.M
	L = dl
	goto D
au:
	ax = 9221120237041090560
	goto av
j:
	N = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto E
aw:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto j
	}
aA:
	dm = Fn9997(m, o)
	a = m.M
	N = dm
	goto E
ax:
	aB = 9221120237041090560
	goto ay
U:
	s = base.I32_trunc_sat_f64_u(fX)
	goto V
x:
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ds
	Fn9162(m, b+1392, b+976, 466568, 4209792)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto X
Y:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dv
	Fn9872(m, b+1536, b+960)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto Z
y:
	dy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dz
	Fn10157(m, b+1520, b+928, 466568, 4209864)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if bZ != 72 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	b0 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f0))))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(b0)
aC:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(aG+-1) {
		goto aD
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto d
	}
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b3 == 0 {
		goto aE
	}
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aH
	aI = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aH
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dF
	Fn10004(m, l0, b+880, b+864)
	a = m.M
	goto b
aa:
	if aF == 0 {
		goto d
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dx
	bX = Fn10003(m, b+944)
	a = m.M
	if bX == 0 {
		goto d
	}
	goto y
aB:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dB
	Fn9872(m, b+1504, b+912)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto aC
aD:
	if aG == 0 {
		goto F
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dD
	b2 = Fn10003(m, b+896)
	a = m.M
	if b2 != 0 {
		goto d
	}
	goto F
aE:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto b
ab:
	u = base.I32_trunc_sat_f64_u(f1)
	goto ac
z:
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dJ
	Fn9162(m, b+1392, b+848, 466568, 4209936)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ae
af:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dM
	Fn9872(m, b+1392, b+832)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dO
	goto ag
h:
	dR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dS
	Fn10157(m, b+1488, b+800, 466568, 4210008)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if cb != 72 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 1
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	cc = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f4))))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(cc)
aG:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(aL+-1) {
		goto aH
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto e
	}
aI:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cf == 0 {
		goto aJ
	}
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aM
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aM
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dY
	Fn10004(m, l0, b+752, b+736)
	a = m.M
	goto b
ah:
	if aK == 0 {
		goto h
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dQ
	b9 = Fn10003(m, b+816)
	a = m.M
	if b9 != 0 {
		goto e
	}
	goto h
aF:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dU
	Fn9872(m, b+1472, b+784)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto aG
aH:
	if aL == 0 {
		goto e
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dW
	ce = Fn10003(m, b+768)
	a = m.M
	if ce == 0 {
		goto e
	}
	goto aI
aJ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
ai:
	w = base.I32_trunc_sat_f64_u(f5)
	goto aj
A:
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d2
	Fn9162(m, b+1392, b+720, 466568, 4210080)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto al
am:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d5
	Fn9872(m, b+1392, b+704)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d7
	goto an
f:
	e = float64(0)
aK:
	af = 0
	f9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if el == 7 {
		goto aL
	}
	y = af
aM:
	if y == 0 {
		z = af
		goto aN
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cr
aN:
	if z == 0 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4210224+z<<2&28)))
	if int32(uint32(H)>>16) != z {
		goto G
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	ag = c + cs
	ah = H & 65535
	ai = ah << 3
	em = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = em
	ga = *(*float64)(unsafe.Add(a, uint32(ag+ai+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = ga
aO:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aU
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = e
	aj = base.I32_wrap_i64(aU)
	if aj != 72 {
		goto aP
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto H
	}
	h = base.I32_trunc_sat_f64_u(e)
aQ:
	if 2147483646 < uint32(h) {
		goto I
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto I
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	al = base.I32_trunc_sat_f64_u(gb)
	I = c + al
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(cu) <= uint32(h) {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(cv) <= uint32(h) {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+cw+h<<3)))
	if j == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(j) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = j
l:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aW
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eI
	if base.I32_wrap_i64(aW) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(al)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eJ
	Fn9424(m, b+1392, b+512, h)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eL
aS:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eN
m:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eR
	Fn10157(m, b+1552, b+496, 466568, 4210296)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = e
	an = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if an != 72 {
		goto aT
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto J
	}
	i = base.I32_trunc_sat_f64_u(e)
aU:
	if 2147483646 < uint32(i) {
		goto K
	}
	if base.F64_ne(e, base.F64_convert_i32_u(i)) != 0 {
		goto K
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	ap = base.I32_trunc_sat_f64_u(gc)
	J = c + ap
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cC) <= uint32(i) {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(cD) <= uint32(i) {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+cE+i<<3)))
	if k == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(k) {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = k
o:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aZ
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fa
	if base.I32_wrap_i64(aZ) != 0 {
		goto aW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(ap)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fb
	Fn9424(m, b+1392, b+384, i)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fd
aW:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ff
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = C
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+128)))
	gd = *(*float64)(unsafe.Add(a, uint32(g)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = gd
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a3
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = A
	a4 = 4691786540022497280
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a1
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a1
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	Fn9924(m, b+1392, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a7
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fk
	if base.I32_wrap_i64(a7) != 0 {
		goto g
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.I32_trunc_sat_f64_u(ge) != 0 {
		goto g
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a8
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fl
	if base.I32_wrap_i64(a8) != 0 {
		goto g
	}
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.I32_trunc_sat_f64_u(gf) != 0 {
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cK == 0 {
		goto aX
	}
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a9
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fn
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
ao:
	if aP == 0 {
		goto B
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d9
	cl = Fn10003(m, b+688)
	a = m.M
	if cl != 0 {
		goto f
	}
	goto B
ap:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ee
	Fn9872(m, b+1392, b+656)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eg
	goto aq
ar:
	if aR == 0 {
		goto C
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ei
	cp = Fn10003(m, b+640)
	a = m.M
	if cp != 0 {
		goto f
	}
	goto C
as:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = C
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(g)+160)))
	gi = *(*float64)(unsafe.Add(a, uint32(g)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bk
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fI
	Fn9876(m, b+1392, b+208, b+192, b+176, b+160)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fK
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cR == 0 {
		goto aY
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fO
	Fn10004(m, l0, b+144, b+128)
	a = m.M
	goto b
aZ:
	cP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cP == 0 {
		goto a0
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fD
	goto b
aL:
	y = base.I32_trunc_sat_f64_u(f9)
	goto aM
G:
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eo
	Fn9162(m, b+1392, b+624, 466568, 4210224)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto aO
k:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aV
	goto l
aP:
	if aj&-129 != 67 {
		goto a1
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ez
	Fn9060(m, b+1392, b+576, b+560)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eB
	goto m
H:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a2
	}
	ak = 0
a3:
	h = ak
	goto aQ
a2:
	ak = -1
	goto a3
I:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = et
	Fn9878(m, b+1392, b+544, b+528)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ev
	goto m
aR:
	if j&4398046511104 != 0 {
		am = b + 1392
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto l
a1:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eF
	Fn9878(m, b+1392, b+608, b+592)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eH
	goto m
n:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aY
	goto o
aT:
	if an&-129 != 67 {
		goto a4
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e1
	Fn9060(m, b+1392, b+448, b+432)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e3
	goto p
J:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a5
	}
	ao = 0
a6:
	i = ao
	goto aU
a5:
	ao = -1
	goto a6
K:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eV
	Fn9878(m, b+1392, b+416, b+400)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eX
	goto p
aV:
	if k&4398046511104 != 0 {
		aq = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto o
a4:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e7
	Fn9878(m, b+1392, b+480, b+464)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e9
	goto p
g:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bb
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fo
	if base.I32_wrap_i64(bb) != 0 {
		goto L
	}
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.I32_trunc_sat_f64_u(gg) != 0 {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cL == 0 {
		goto a7
	}
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bc
	bd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fq
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
aX:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
L:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = be
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fr
	if base.I32_wrap_i64(be) != 0 {
		goto M
	}
	gh = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.I32_trunc_sat_f64_u(gh) != 0 {
		goto M
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cM == 0 {
		goto a8
	}
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bf
	bg = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ft
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
a7:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
M:
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if bi != 1 {
		goto a9
	}
	if bh != 1 {
		goto c
	}
	if base.F64_ne(bz, bA) != 0 {
		goto c
	}
q:
	O = base.F64_add(e, float64(1))
	bB = float64(0)
	if base.F64_gt(O, bB)|base.F64_lt(O, bB) != 0 {
		e = O
		goto aK
	}
	goto aZ
a8:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto b
a9:
	ar = base.I32_wrap_i64(bh)
	K = base.I32_wrap_i64(bi)
	if K&-129 != 67 {
		goto ba
	}
	if ar&-129 == 67 {
		goto bb
	}
ba:
	if K != ar {
		goto c
	}
	if K != 4 {
		goto bc
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fx
	cN = Fn10146(m, b+272, b+256)
	a = m.M
	if cN != 0 {
		goto c
	}
	goto q
bc:
	if base.I32_trunc_sat_f64_u(bz) != base.I32_trunc_sat_f64_u(bA) {
		goto c
	}
	goto q
bb:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fB
	cO = Fn10130(m, b+240, b+224)
	a = m.M
	if cO != 0 {
		goto q
	}
	goto c
a0:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	goto b
aY:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fQ
	goto b
}
func Fn3886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var A, a, B, C, D, E, c, h, F, i, G, H, g, I, J, K int32
	var L, N, O, P, Q, R, d, e, j, k, S, T, U, V, W, X int32
	var l, n, o, Y, Z, p, q, aa, ab, r, f, ac, ad, ae, s, t int64
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, u, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, v, aH, aI int64
	var w, x, y, aJ, aK, aL, aM, aN int64
	var aO, z, aP, aQ, aR float64
	A = m.G0
	a = A - 2720
	m.G0 = a
	if 33030144 <= uint32(a+672) {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(B-(a+672)) < 131073 {
		goto c
	}
	Fn8678(m, a+672)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	l = 4684309586075713536
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = n
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = o
	Y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = n
	Fn9900(m, a+656, a+416, a+400)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = p
	q = 4683933553099014144
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = q
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = p
	Fn9900(m, a+640, a+384, a+368)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[1]))
	h = c + l1
	F = *(*int32)(unsafe.Add(b, uint32(h)))
	i = c + F
	r = int64(*(*uint8)(unsafe.Add(b, uint32(i)+80)))
	aO = *(*float64)(unsafe.Add(b, uint32(i)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = aO
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	ac = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ae
	Fn9870(m, a+624, a+352, a+336, a+320)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 37
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = s
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = s
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = z
	H = *(*int32)(unsafe.Add(b, uint32(h)))
	g = c + H
	t = int64(*(*uint8)(unsafe.Add(b, uint32(g)+96)))
	aP = *(*float64)(unsafe.Add(b, uint32(g)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = t
	I = *(*int32)(unsafe.Add(b, uint32(g)))
	af = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = t
	ah = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ah
	Fn3881(m, a+576, I, a+304, a+288)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aj
	K = Fn10129(m, a+272, 96784, 10)
	b = m.M
	if K != 0 {
		goto d
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = al
	Fn10157(m, a+608, a+176, 261248, 4290504)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(a)+616))
	if N != 72 {
		goto e
	}
	aQ = *(*float64)(unsafe.Add(b, uint32(a)+608))
	O = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(aQ))+12))
	if O == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = an
	Fn10157(m, a+560, a+96, 111680, 4290576)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = at
	Fn9870(m, a+592, a+80, a+64, a+48)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(l0))) = v
	m.G0 = a + 2720
	return
a:
	return
d:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aI
	Fn10157(m, a+480, a+256, 454800, 4290432)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(b, uint32(a)+480))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = aR
	w = 4691876425098067968
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aL
	Fn9870(m, a+464, a+240, a+224, a+208)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aN
	Fn10015(m, a+192)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aA
	Fn10157(m, a+544, a+160, 111680, 6242568)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aG
	Fn9870(m, a+480, a+144, a+128, a+112)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	R = int32(*(*uint8)(unsafe.Add(b, _consts[37])))
	d = Fn10049(m, R, 72)
	b = m.M
	e = c + d
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 2
	j = 16
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = d + j
	k = 0
	*(*int32)(unsafe.Add(b, uint32(e))) = k
	au = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	Fn10109(m, d, k, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = base.F64_convert_i32_u(d)
	u = 72
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	aw = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a))) = ay
	Fn9301(m, a+592, a+j, a)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.M
	var bA, a, bB, bC, bD, bE, bF, bG, bH, bI, bJ, l, bK, bL, bM, X int32
	var Y, x, bN, bO, bP, Z, bQ, bR, bS, aa, bT, ab, bU, ac, bV, ad int32
	var bW, bX, bY, ae, af, y, bZ, b0, b1, ag, b2, b3, b4, b5, b6, ah int32
	var b7, ai, b8, b9, ca, cb, cc, cd, z, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, n, cn, aj, co int32
	var c, ak, al, A, am, cp, cq, cr, cs, an, ct, cu, cv, cw, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, ao int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, B, cW, cX, cY, cZ, c0, c1, c2 int64
	var h, ap, c3, c4, aq, ar, as, c5, c6, c7, c8, at, au, c9, av, da int64
	var db, dc, o, aw, ax, ay, az, dd, C, D, p, aA, aB, de, E, q int64
	var r, aC, aD, df, F, G, s, aE, aF, dg, H, I, t, aG, aH, dh int64
	var J, di, dj, dk, dl, dm, dn, do, dp, dq, dr, aI, ds, i, aJ, aK int64
	var dt, du, dv, dw, aL, aM, dx, dy, dz, dA, aN, aO, dB, aP, dC, dD int64
	var dE, dF, dG, u, aQ, aR, aS, aT, dH, K, aU, aV, dI, L, aW, aX int64
	var dJ, N, aY, aZ, dK, O, a0, a1, dL, P, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, a2, dX, a3, dY, dZ, d0, d1, a4, d2, d3, a5 int64
	var d4, d5, d6, d7, a6, d8, Q, a7, d9, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei, ej, ek, el, em, en, eo, a8, a9, R, ep, eq, er, es, et int64
	var ba, eu, bb, bc, ev, ew, ex, ey, ez, eA, bd, be, eB, eC, S, eD int64
	var bf, eE, eF, eG, eH, eI, eJ, eK, eL, eM, bg, eN, eO, T, eP, eQ int64
	var eR, eS, bh, bi, eT, eU, eV, eW, bj, bk, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, bl, e5, e6, bm, e7, e8, e9, fa, bn, fb, U, bo, fc, fd int64
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, v, V, bp, fp, fq int64
	var fr, fs, ft, fu int64
	var W, bq, fv, fw, br, bs, fx, j, e, d, f, g, fy, k, fz, fA float64
	var fB, fC, fD, fE, fF, bt, bu, fG, fH, fI, fJ, bv, bw, bx, fK, fL float64
	var fM, fN, by, w, bz float64
	_, _, _, _ = bT, bU, bV, bW
	bA = m.G0
	a = bA - 3632
	m.G0 = a
	if 33030144 <= uint32(a+1584) {
		goto w
	}
	bB = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bB-(a+1584)) < 131073 {
		goto w
	}
	Fn8678(m, a+1584)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
w:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	ak = *(*int64)(unsafe.Add(b, uint32(l9)+8))
	if base.I32_wrap_i64(ak) != 0 {
		A = ak
		goto S
	}
	al = 195
	*(*int64)(unsafe.Add(b, uint32(l9)+8)) = al
	*(*int64)(unsafe.Add(b, uint32(l9))) = 4691705451039948800
	A = al
S:
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = 0
	cp = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cq
	Fn9907(m, a+1552, a+1072)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cs
	Fn10157(m, a+1536, a+1056, 5512, 4501176)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if 1 < uint64(an+-1) {
		goto T
	}
	W = float64(0)
	bq = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	if base.F64_gt(bq, W)|base.F64_lt(bq, W) == 1 {
		V = am
		w = W
		goto x
	}
y:
	cv = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cw
	Fn10157(m, a+1520, a+1024, 585360, 4501248)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	if cx&4294967167 != 67 {
		goto U
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cB
	Fn10122(m, a+1504, a+976, a+960)
	b = m.M
V:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cN
	Fn10157(m, a+1392, a+944, 444304, 4501320)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ao
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	if cP != 1 {
		goto z
	}
	if ao != 1 {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 1
	fv = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	fw = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_add(fv, fw)
W:
	l = *(*int32)(unsafe.Add(b, _consts[1]))
b:
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cV
	Fn10157(m, a+1392, a+896, 5512, 4501392)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = B
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cW
	if 1 < uint64(B+-1) {
		goto X
	}
	br = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		goto c
	}
Y:
	e3 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = e4
	Fn10157(m, a+1392, a+864, 585360, 4501824)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bl
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = e5
	if bl != 1 {
		goto A
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if e6 != 1 {
		goto A
	}
	bm = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bm
	fK = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	fL = *(*float64)(unsafe.Add(b, uint32(l5)))
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_add(fK, fL)
	U = bm
Z:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if bo&4294967167 != 67 {
		goto aa
	}
	if U&4294967167 != 67 {
		goto d
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ff
	Fn10122(m, a+1392, a+784, a+768)
	b = m.M
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = fh
B:
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fo
	v = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = v
	by = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	if v&-129 != 67 {
		bp = v
		bz = by
		goto ab
	}
	V = v
	w = by
x:
	n = -32
ac:
	cn = *(*int32)(unsafe.Add(b, uint32(n)+uint32(_consts[38])))
	if cn != base.I32_trunc_sat_f64_u(w) {
		goto ad
	}
	*(*int32)(unsafe.Add(b, uint32(n)+uint32(_consts[39]))) = 0
ad:
	aj = n + 4
	if aj != 0 {
		n = aj
		goto ac
	}
	bp = V
	bz = w
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bp
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = bz
	co = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if co == 0 {
		goto ae
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fs
	Fn10004(m, l0, a+752, a+736)
	b = m.M
af:
	m.G0 = a + 3632
	return
a:
	return
T:
	if an == 0 {
		goto y
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cu
	bF = Fn10003(m, a+1040)
	b = m.M
	if bF == 0 {
		goto y
	}
	V = 195
	w = float64(0)
	goto x
U:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cF
	Fn9559(m, a+1392, a+1008, a+992)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cH
	goto V
z:
	cQ = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cT
	Fn9558(m, a+1488, a+928, a+912)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto W
c:
	cZ = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c2
	Fn10157(m, a+1456, a+720, 3152, 4501464)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(a)+1464))
	if X != 72 {
		goto ag
	}
	fx = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	Y = base.I32_trunc_sat_f64_u(fx)
	x = l + Y
	bN = *(*int32)(unsafe.Add(b, uint32(x)))
	if bN == 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if bO == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(b, uint32(x)+4))
	h = *(*int64)(unsafe.Add(b, uint32(l+bP)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto ah
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = h
f:
	au = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = au
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c9
	if base.I32_wrap_i64(au) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(Y)
	av = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = av
	da = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = da
	Fn9424(m, a+1424, a+640, 0)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
ai:
	db = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dc
C:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = o
	j = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	ax = aw + -1
	if 3 < uint64(ax) {
		goto g
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aj
	}
	ay = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ay) {
		goto ak
	}
	az = ay
al:
	C = az
D:
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	p = D + -1
	aa = base.I32_wrap_i64(p)
	e = *(*float64)(unsafe.Add(b, uint32(l4)))
	bT = base.B2i32(3 < uint64(p))
	if 3 < uint64(p) {
		goto h
	}
	switch aa {
	default:
	case 1, 2:
		goto h
	case 3:
		goto am
	}
	aA = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aA) {
		goto an
	}
	aB = aA
ao:
	E = aB
E:
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = E
	q = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	r = q + -1
	ab = base.I32_wrap_i64(r)
	d = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	bU = base.B2i32(3 < uint64(r))
	if 3 < uint64(r) {
		goto i
	}
	switch ab {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ap
	}
	aC = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aC) {
		goto aq
	}
	aD = aC
ar:
	F = aD
F:
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	s = G + -1
	ac = base.I32_wrap_i64(s)
	f = *(*float64)(unsafe.Add(b, uint32(l6)))
	bV = base.B2i32(3 < uint64(s))
	if 3 < uint64(s) {
		goto j
	}
	switch ac {
	default:
	case 1, 2:
		goto j
	case 3:
		goto as
	}
	aE = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aE) {
		goto at
	}
	aF = aE
au:
	H = aF
G:
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	t = I + -1
	ad = base.I32_wrap_i64(t)
	g = *(*float64)(unsafe.Add(b, uint32(l7)))
	bW = base.B2i32(3 < uint64(t))
	if 3 < uint64(t) {
		goto k
	}
	switch ad {
	default:
	case 1, 2:
		goto k
	case 3:
		goto av
	}
	aG = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aG) {
		goto aw
	}
	aH = aG
ax:
	J = aH
H:
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = J
	di = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dn
	Fn9895(m, a+1472, a+624, a+608, a+592, 5, a+1272)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dr
	Fn10157(m, a+1392, a+576, 3152, 4501536)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aI
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ds
	ae = base.I32_wrap_i64(aI)
	if ae != 72 {
		goto ay
	}
	fy = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	af = base.I32_trunc_sat_f64_u(fy)
	y = l + af
	bZ = *(*int32)(unsafe.Add(b, uint32(y)))
	if uint32(bZ) < 2 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if uint32(b0) <= 1 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(y)+4))
	i = *(*int64)(unsafe.Add(b, uint32(l+b1)+8))
	if i == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(i) {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = i
m:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aO
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dB
	if base.I32_wrap_i64(aO) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1256)) = base.F64_convert_i32_u(af)
	aP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aP
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dC
	Fn9424(m, a+1392, a+496, 1)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dE
aA:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dG
I:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = u
	k = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	aR = aQ + -1
	if 3 < uint64(aR) {
		goto n
	}
	switch base.I32_wrap_i64(aR) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aB
	}
	aS = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aS) {
		goto aC
	}
	aT = aS
aD:
	K = aT
J:
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = K
	if 3 < uint64(p) {
		goto o
	}
	switch aa {
	default:
	case 1, 2:
		goto o
	case 3:
		goto aE
	}
	aU = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aU) {
		goto aF
	}
	aV = aU
aG:
	L = aV
K:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = L
	if 3 < uint64(r) {
		goto p
	}
	switch ab {
	default:
	case 1, 2:
		goto p
	case 3:
		goto aH
	}
	aW = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aW) {
		goto aI
	}
	aX = aW
aJ:
	N = aX
L:
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = N
	if 3 < uint64(s) {
		goto q
	}
	switch ac {
	default:
	case 1, 2:
		goto q
	case 3:
		goto aK
	}
	aY = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aY) {
		goto aL
	}
	aZ = aY
aM:
	O = aZ
M:
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = O
	if 3 < uint64(t) {
		goto r
	}
	switch ad {
	default:
	case 1, 2:
		goto r
	case 3:
		goto aN
	}
	a0 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a0) {
		goto aO
	}
	a1 = a0
aP:
	P = a1
N:
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = P
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dR
	Fn9895(m, a+1408, a+480, a+464, a+448, 5, a+1152)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if q != 1 {
		goto O
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	if dS != 1 {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = 1
	fz = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_add(d, fz)
	ah = base.B2i32(A == 1)
aQ:
	if ah == 0 {
		goto aR
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	fA = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	fB = *(*float64)(unsafe.Add(b, uint32(l9)))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_add(fA, fB)
	ai = 1
aS:
	if ai == 0 {
		goto P
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	if d3 != 1 {
		goto P
	}
	a5 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = a5
	fC = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	fD = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_add(fC, fD)
	Q = a5
aT:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if a7&4294967167 != 67 {
		goto aU
	}
	if Q&4294967167 != 67 {
		goto s
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ec
	Fn10122(m, a+1392, a+304, a+288)
	b = m.M
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ee
Q:
	el = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = em
	en = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eo
	Fn9907(m, a+1392, a+272)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a8
	Fn10157(m, a+1392, a+256, 5512, 4501608)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = R
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ep
	if 1 < uint64(R+-1) {
		goto aV
	}
	bt = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto t
	}
aW:
	eN = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eO
	Fn10157(m, a+1392, a+224, 56584, 4501752)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = T
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = eP
	if 1 < uint64(T+-1) {
		goto aX
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto b
	}
R:
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if eS&4294967167 != 67 {
		goto aY
	}
	bh = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bi
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bi
	Fn10122(m, a+1392, a+160, a+144)
	b = m.M
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = eW
aZ:
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = e2
	goto b
X:
	if B == 0 {
		goto c
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cY
	bL = Fn10003(m, a+880)
	b = m.M
	if bL != 0 {
		goto Y
	}
	goto c
e:
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = at
	goto f
ag:
	if X&-129 != 67 {
		goto a0
	}
	ap = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ap
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c4
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ap
	Fn9060(m, a+1440, a+672, a+656)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto C
ah:
	if h&4398046511104 != 0 {
		Z = a + 1392
		*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
a0:
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ar
	as = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = as
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = as
	Fn9878(m, a+1392, a+704, a+688)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c8
	goto C
g:
	C = aw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto D
aj:
	if base.F64_ge(j, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
a1:
	dd = Fn9997(m, j)
	b = m.M
	C = dd
	goto D
ak:
	az = 9221120237041090560
	goto al
h:
	E = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto E
am:
	if base.F64_ge(e, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto h
	}
a2:
	de = Fn9997(m, e)
	b = m.M
	E = de
	goto E
an:
	aB = 9221120237041090560
	goto ao
i:
	F = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto F
ap:
	if base.F64_ge(d, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto i
	}
a3:
	df = Fn9997(m, d)
	b = m.M
	F = df
	goto F
aq:
	aD = 9221120237041090560
	goto ar
j:
	H = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto G
as:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
a4:
	dg = Fn9997(m, f)
	b = m.M
	H = dg
	goto G
at:
	aF = 9221120237041090560
	goto au
k:
	J = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto H
av:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
a5:
	dh = Fn9997(m, g)
	b = m.M
	J = dh
	goto H
aw:
	aH = 9221120237041090560
	goto ax
l:
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aN
	goto m
ay:
	if ae&-129 != 67 {
		goto a6
	}
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aK
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aK
	Fn9060(m, a+1392, a+528, a+512)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dw
	goto I
az:
	if i&4398046511104 != 0 {
		ag = a + 1392
		*(*int64)(unsafe.Add(b, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto m
a6:
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aL
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aM
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aM
	Fn9878(m, a+1392, a+560, a+544)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dA
	goto I
n:
	K = aQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto J
aB:
	if base.F64_ge(k, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto n
	}
a7:
	dH = Fn9997(m, k)
	b = m.M
	K = dH
	goto J
aC:
	aT = 9221120237041090560
	goto aD
o:
	L = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto K
aE:
	if base.F64_ge(e, float64(0)) == 0 {
		goto a8
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto o
	}
a8:
	dI = Fn9997(m, e)
	b = m.M
	L = dI
	goto K
aF:
	aV = 9221120237041090560
	goto aG
p:
	N = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto L
aH:
	if base.F64_ge(d, float64(0)) == 0 {
		goto a9
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto p
	}
a9:
	dJ = Fn9997(m, d)
	b = m.M
	N = dJ
	goto L
aI:
	aX = 9221120237041090560
	goto aJ
q:
	O = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto M
aK:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto q
	}
ba:
	dK = Fn9997(m, f)
	b = m.M
	O = dK
	goto M
aL:
	aZ = 9221120237041090560
	goto aM
r:
	P = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto N
aN:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto r
	}
bb:
	dL = Fn9997(m, g)
	b = m.M
	P = dL
	goto N
aO:
	a1 = 9221120237041090560
	goto aP
O:
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dW
	Fn9558(m, a+1392, a+432, a+416)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = a2
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dX
	a3 = 1
	ah = base.B2i32(a2 == a3) & base.B2i32(A == a3)
	goto aQ
aR:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(l9)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(l9)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d1
	Fn9558(m, a+1392, a+400, a+384)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = a4
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = d2
	ai = base.B2i32(a4 == 1)
	goto aS
P:
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d7
	Fn9558(m, a+1392, a+368, a+352)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = a6
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = d8
	Q = a6
	goto aT
s:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ei
	Fn9559(m, a+1392, a+336, a+320)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ek
	goto Q
aU:
	if a7 != 1 {
		goto s
	}
	if Q != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 1
	fE = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	fF = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_add(fE, fF)
	goto Q
t:
	es = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = et
	Fn10157(m, a+1392, a+128, 585376, 4501680)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ba
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = eu
	z = base.I32_wrap_i64(ba)
	if z < 6 {
		goto u
	}
	fG = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fG) == 0) != 0 {
		goto u
	}
	if z|128 == 195 {
		goto u
	}
	bb = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bb
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bc
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bc
	Fn9293(m, a+1392, a+112, a+96)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ey
bc:
	bd = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bd
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = be
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eC
	Fn9233(m, a+1392, a+80, a+64)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = S
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = eD
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if bf&4294967167 != 67 {
		goto bd
	}
	if S&4294967167 != 67 {
		goto v
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a))) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eH
	Fn10122(m, a+1392, a+16, a)
	b = m.M
be:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	fJ = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	bg = eM
	bv = fJ
bf:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bg
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = bv
	goto b
aV:
	if R == 0 {
		goto t
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = er
	cc = Fn10003(m, a+240)
	b = m.M
	if cc != 0 {
		goto aW
	}
	goto t
u:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = eA
	goto bc
v:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eL
	Fn9559(m, a+1392, a+48, a+32)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto be
bd:
	if bf != 1 {
		goto v
	}
	if S != 1 {
		goto v
	}
	fH = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	fI = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	bg = 1
	bv = base.F64_add(fH, fI)
	goto bf
aX:
	if T == 0 {
		goto R
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eR
	ci = Fn10003(m, a+208)
	b = m.M
	if ci != 0 {
		goto b
	}
	goto R
aY:
	bj = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bj
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bk
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bk
	Fn9559(m, a+1392, a+192, a+176)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = e0
	goto aZ
A:
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fa
	Fn9558(m, a+1392, a+848, a+832)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bn
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = fb
	U = bn
	goto Z
d:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fl
	Fn9559(m, a+1392, a+816, a+800)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = fn
	goto B
aa:
	if bo != 1 {
		goto d
	}
	if U != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	fM = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	fN = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_add(fM, fN)
	goto B
ae:
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fu
	goto af
}
func Fn4532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bm, b, bn, bo, bp, bq, br, bs, bt, L, f, N, g, O, bu, bv int32
	var bw, bx, by, bz, bA, o, p, P, bB, bC, bD, bE, bF, bG, q, r int32
	var Q, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, d int32
	var R, s, bV, S, bW, bX, bY, bZ, T, h, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, B, co, cp, cq, U, i, cr, cs, ct, cu, cv, cw, cx, V int32
	var C, cy, cz, cA, cB int32
	var c, cC, cD, W, cE, cF, X, Y, cG, cH, cI, cJ, cK, Z, aa, cL int64
	var cM, cN, t, cO, cP, cQ, cR, ab, cS, cT, ac, ad, ae, af, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, ag, c6, c7, c8, c9, da int64
	var D, db, dc, ah, ai, dd, de, aj, ak, al, am, an, ao, df, dg, dh int64
	var di, dj, dk, ap, dl, dm, dn, E, do, dp, dq, dr, aq, ds, dt, du int64
	var dv, dw, ar, as, dx, dy, at, dz, dA, dB, dC, dD, dE, au, dF, dG int64
	var dH, dI, dJ, av, aw, dK, dL, dM, dN, dO, dP, ax, dQ, dR, dS, dT int64
	var dU, j, dV, F, ay, dW, dX, G, dY, dZ, d0, d1, d2, d3, az, d4 int64
	var d5, d6, u, aA, d7, d8, d9, aB, ea, eb, ec, ed, aC, ee, v, ef int64
	var eg, eh, ei, aD, ej, ek, el, em, aE, en, w, eo, ep, eq, er, aF int64
	var es, et, aG, eu, x, ev, ew, ex, ey, aH, ez, eA, aI, eB, y, eC int64
	var eD, eE, eF, aJ, eG, eH, eI, eJ, eK, eL, aK, eM, eN, aL, eO, eP int64
	var aM, aN, eQ, eR, aO, aP, eS, eT, eU, z, k, eV, H, aQ, eW, eX int64
	var I, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int64
	var fd, fe, ff, aR, fg, fh, fi, fj, fk, fl, fm, fn, aS, aT, fo, fp int64
	var aU, aV, fq, fr int64
	var aW, aX, fs, ft, fu, n, aY, aZ, a0, a1, a2, fv, a3, a4, a5, fw float64
	var e, a6, fx, a7, l, fy, a8, fz, J, fA, fB, a9, ba, fC, bb, bc float64
	var fD, bd, be, fE, bf, bg, fF, bh, bi, fG, fH, bj, A, fI, bk, fJ float64
	var K, bl float64
	bm = m.G0
	b = bm - 4304
	m.G0 = b
	if 33030144 <= uint32(b+2240) {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bn-(b+2240)) < 131073 {
		goto o
	}
	Fn8678(m, b+2240)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
o:
	c = 0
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
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cD
	Fn4531(m, b+4288, l1, b+1520)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if 1 < uint64(W+-1) {
		goto G
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) != 1 {
		goto f
	}
H:
	cI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cJ
	Fn8719(m, b+4288, b+1488)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if base.F64_eq(fs, float64(0)) != 0 {
		goto I
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ft = *(*float64)(unsafe.Add(a, uint32(l5)))
	t = cK
	n = ft
J:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = n
	L = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	N = Fn10106(m, L, 2)
	a = m.M
	g = f + N
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 72
	aY = base.F64_convert_i32_u(N)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = aY
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cP
	O = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
K:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cR
	Fn4531(m, b+4288, l1, b+1440)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if 1 < uint64(ab+-1) {
		goto L
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto p
	}
q:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bE == 0 {
		goto M
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ak
	al = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = am
	Fn9303(m, b+4288, b+1216, b+1200, -378767545)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = an
	df = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = di
	Fn9870(m, b+4288, b+1184, b+1168, b+1152)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
N:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = base.F64_convert_i32_u(bI)
	E = t & 4294967295
	if E != 72 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(n))))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(bJ)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = a2
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aq
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if ds != aq {
		goto Q
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_gt(fv, a2) != 0 {
		goto r
	}
R:
	at = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(at+-1) {
		goto S
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l6)))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto g
	}
h:
	d = f + l1
	R = base.I32_trunc_sat_f64_u(n)
	s = f + R
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	S = base.I32_wrap_i64(t)
	e = float64(0)
	a6 = base.F64_convert_i32_u(bV)
T:
	if E != 72 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(bW)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = e
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ax
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if dQ != ax {
		goto W
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_lt(e, fx) != 0 {
		goto s
	}
X:
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cB == 0 {
		goto Y
	}
	aU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aU
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aU
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fr
	Fn10004(m, l0, b+928, b+912)
	a = m.M
b:
	m.G0 = b + 4304
	return
a:
	return
f:
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if br == 0 {
		goto Z
	}
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cH
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
G:
	if W == 0 {
		goto f
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cF
	bq = Fn10003(m, b+1504)
	a = m.M
	if bq != 0 {
		goto H
	}
	goto f
Z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
I:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Z
	aa = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aa
	cL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cL
	Fn9888(m, b+4288, b+1472, b+1456)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	fu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	t = cN
	n = fu
	goto J
p:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bw == 0 {
		goto aa
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ad
	ae = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = af
	Fn9303(m, b+2160, b+1408, b+1392, -378767545)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cV
	Fn10157(m, b+2144, b+1376, 111688, 2690952)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c1
	Fn9870(m, b+4288, b+1360, b+1344, b+1328)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
ab:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = da
	Fn10157(m, b+4288, b+1248, 111656, 2690808)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if D == 0 {
		goto t
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if D != 7 {
		goto ac
	}
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		goto t
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = a1
ad:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = de
	goto K
L:
	if ab == 0 {
		goto q
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cT
	bv = Fn10003(m, b+1424)
	a = m.M
	if bv == 0 {
		goto q
	}
	goto p
aa:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c3
	Fn10157(m, b+2176, b+1312, 111688, 2691024)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	o = Fn10049(m, O, 72)
	a = m.M
	p = f + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	P = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c5
	Fn10109(m, o, P, b+1296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(o)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ag
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c8
	Fn9301(m, b+4288, b+1280, b+1264)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto ab
t:
	db = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dc
	Fn10157(m, b+4288, b+1232, 111672, 2690880)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ah
	goto ad
M:
	q = Fn10049(m, O, 72)
	a = m.M
	r = f + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dk
	Fn10109(m, q, Q, b+1136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(q)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ap
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dn
	Fn9301(m, b+4288, b+1120, b+1104)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto N
O:
	do = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dp
	Fn9872(m, b+4288, b+1088)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dr
	goto P
r:
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bN == 0 {
		goto ae
	}
	ar = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dy
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
Q:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dw
	bL = Fn10149(m, b+1072, b+1056)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != -1 {
		goto R
	}
	goto r
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
g:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = base.F64_convert_i32_u(bP)
	if E != 72 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(n))))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(bQ)
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = a5
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if dF != au {
		goto ah
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_lt(fw, a5) == 0 {
		goto h
	}
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bU == 0 {
		goto aj
	}
	av = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
S:
	if at == 0 {
		goto g
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dA
	bO = Fn10003(m, b+1040)
	a = m.M
	if bO != 0 {
		goto h
	}
	goto g
af:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dC
	Fn9872(m, b+4288, b+1024)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dE
	goto ag
ah:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dJ
	bS = Fn10149(m, b+1008, b+992)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 1 {
		goto h
	}
	goto ai
aj:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cA == 0 {
		goto al
	}
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aS
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fp
	Fn10004(m, l0, b+144, b+128)
	a = m.M
	goto b
U:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dN
	Fn9872(m, b+4288, b+976)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dP
	goto V
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	a7 = float64(-1)
	l = base.F64_add(a6, a7)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = l
	if base.F64_gt(l, a7) == 0 {
		goto u
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(l)
am:
	if 2147483646 < uint32(h) {
		goto v
	}
	if base.F64_ne(l, base.F64_convert_i32_u(h)) != 0 {
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(b0) <= uint32(h) {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(b1) <= uint32(h) {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+b2+h<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto an
	}
	G = 1
	J = base.F64_reinterpret_i64(j)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = J
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(l1)
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	fA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = fA
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = az
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d6
	Fn10157(m, b+4288, b+848, 104176, 2691096)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = fB
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = u
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d9
	Fn9870(m, b+1776, b+832, b+816, b+800)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(aB+-1) {
		goto ap
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto x
	}
y:
	fC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = fC
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ee
	Fn10157(m, b+2080, b+752, 107440, 2691240)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ei
	Fn9870(m, b+1744, b+736, b+720, b+704)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(aD+-1) {
		goto aq
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto z
	}
A:
	fD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = fD
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aE
	en = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = en
	Fn10157(m, b+2048, b+656, 110800, 2691384)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = er
	Fn9870(m, b+1712, b+640, b+624, b+608)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(aF+-1) {
		goto ar
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		goto i
	}
as:
	bj = float64(111704)
at:
	z = 195
	A = bj
au:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = e
	if S != 72 {
		goto av
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto B
	}
	i = base.I32_trunc_sat_f64_u(e)
aw:
	if 2147483646 < uint32(i) {
		goto C
	}
	if base.F64_ne(e, base.F64_convert_i32_u(i)) != 0 {
		goto C
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(cr) <= uint32(i) {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(cs) <= uint32(i) {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+ct+i<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto ax
	}
	I = 1
	K = base.F64_reinterpret_i64(k)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = K
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = A
	bl = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if aR != 1 {
		goto ay
	}
	if z != 1 {
		goto c
	}
	if base.F64_ne(bl, A) != 0 {
		goto c
	}
k:
	e = base.F64_add(e, float64(1))
	a6 = l
	goto T
W:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dU
	bY = Fn10149(m, b+960, b+944)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != -1 {
		goto X
	}
	goto s
u:
	if base.F64_gt(l, float64(0)) != 0 {
		goto az
	}
	T = 0
aA:
	h = T
	goto am
az:
	T = -1
	goto aA
v:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d1
	Fn9290(m, b+4288, b+896, b+880)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d3
	goto ao
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = aY
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ay
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dW
	Fn9424(m, b+4288, b+864, h)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	fz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	G = dX
	J = fz
	goto w
an:
	if j&4398046511104 == 0 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	fy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	F = dV
	a8 = fy
aC:
	if base.I32_wrap_i64(F) != 0 {
		G = F
		J = a8
		goto w
	}
	goto d
aB:
	F = int64(uint64(j)>>43) & 255
	a8 = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto aC
l:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	fH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	z = eU
	A = fH
	goto au
x:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ed
	Fn10157(m, b+4288, b+768, 368, 2691168)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto l
ap:
	if aB == 0 {
		goto y
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eb
	b7 = Fn10003(m, b+784)
	a = m.M
	if b7 == 0 {
		goto y
	}
	goto x
z:
	el = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = em
	Fn10157(m, b+4288, b+672, 3152, 2691312)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto l
aq:
	if aD == 0 {
		goto A
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ek
	cb = Fn10003(m, b+688)
	a = m.M
	if cb == 0 {
		goto A
	}
	goto z
i:
	fE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = fE
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aG
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eu
	Fn10157(m, b+2016, b+576, 107536, 2691456)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ey
	Fn9870(m, b+1680, b+560, b+544, b+528)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(aH+-1) {
		goto aD
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		goto m
	}
aE:
	bj = float64(111712)
	goto at
ar:
	if aF == 0 {
		goto i
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = et
	cf = Fn10003(m, b+592)
	a = m.M
	if cf != 0 {
		goto as
	}
	goto i
m:
	fF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fF
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eB
	Fn10157(m, b+1984, b+496, 106784, 2691528)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eF
	Fn9870(m, b+1648, b+480, b+464, b+448)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(aJ+-1) {
		goto aF
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto E
	}
F:
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cq == 0 {
		goto aG
	}
	aO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aO
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eT
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
aD:
	if aH == 0 {
		goto m
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eA
	ci = Fn10003(m, b+512)
	a = m.M
	if ci != 0 {
		goto aE
	}
	goto m
E:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eJ
	Fn10157(m, b+1968, b+416, 111736, 2691600)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eL
	Fn10157(m, b+1952, b+400, 368, 2691672)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if B < 6 {
		goto n
	}
	fG = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.B2i32(B == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fG) == 0) != 0 {
		goto n
	}
	if B|128 == 195 {
		goto n
	}
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aK
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eN
	aL = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	Fn9293(m, b+1936, b+384, b+368)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
aH:
	aM = 4682414302907334656
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eR
	Fn9233(m, b+4288, b+352, b+336)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto l
aF:
	if aJ == 0 {
		goto F
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eH
	cl = Fn10003(m, b+432)
	a = m.M
	if cl == 0 {
		goto F
	}
	goto E
n:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eP
	goto aH
aG:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
av:
	if S&-129 != 67 {
		goto aI
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e7
	Fn9060(m, b+4288, b+288, b+272)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e9
	goto j
B:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aJ
	}
	U = 0
aK:
	i = U
	goto aw
aJ:
	U = -1
	goto aK
C:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e1
	Fn9878(m, b+4288, b+256, b+240)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e3
	goto j
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(R)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eW
	Fn9424(m, b+4288, b+224, i)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	I = eX
	K = fJ
	goto D
ax:
	if k&4398046511104 == 0 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	fI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	H = eV
	bk = fI
aM:
	if base.I32_wrap_i64(H) != 0 {
		I = H
		K = bk
		goto D
	}
	goto e
aL:
	H = int64(uint64(k)>>43) & 255
	bk = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto aM
aI:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fd
	Fn9878(m, b+4288, b+320, b+304)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ff
	goto j
c:
	goto ak
ay:
	V = base.I32_wrap_i64(z)
	C = base.I32_wrap_i64(aR)
	if C&-129 != 67 {
		goto aN
	}
	if V&-129 == 67 {
		goto aO
	}
aN:
	if C != V {
		goto c
	}
	if C != 4 {
		goto aP
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fj
	cy = Fn10146(m, b+208, b+192)
	a = m.M
	if cy != 0 {
		goto c
	}
	goto k
aP:
	if base.I32_trunc_sat_f64_u(bl) != base.I32_trunc_sat_f64_u(A) {
		goto c
	}
	goto k
aO:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fn
	cz = Fn10130(m, b+176, b+160)
	a = m.M
	if cz != 0 {
		goto k
	}
	goto c
al:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
}
func Fn4893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bd, b, be, bf, d, n, e, bg, bh, bi, bj, bk, bl, P, bm, Q int32
	var f, bn, R, bo, bp, bq, S, T, br, U, g, bs, V, bt, bu, bv int32
	var q, r, W, X, bw, bx, by, Y, bz, Z, h, bA, aa, bB, bC, bD int32
	var bE, bF, ab, s, t, ac, bG, bH, bI, ad, ae, af, ag, F, u, bJ int32
	var v, bK, bL, bM, bN, G, ah, j, ai, H, bO, bP, bQ, aj, bR, bS int32
	var bT, bU, ak, al, bV, bW, bX, am, I, an, o, bY, ao, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, ap, J, aq, cb, cc, cd, ce int32
	var cf, ar, K, as, cg, ch, ci, cj, w, x, at, ck, au, cl, cm, cn int32
	var co, av, aw, cp, L, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, k int32
	var c, ax, cE, cF, ay, az, cG, cH, aA, cI, cJ, cK, cL, cM, cN, aB int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, aC, c0, c1, c2 int64
	var c3, c4, aD, c5, c6, c7, c8, c9, da, db, dc, aE, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, aF, do, dp, dq, dr, i, aG, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, l, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var aH, aI, dZ, aJ, d0, d1, d2, aK, d3, d4, d5, aL, aM, aN, aO, d6 int64
	var d7, d8, d9, ea, aP, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int64
	var aQ, em, en, eo, ep, eq, er, es, aR, aS, aT, aU, y, et, z, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, A, eQ, B, eR, eS, eT, eU, eV, eW, aV, aW int64
	var eX, eY, eZ, e0, e1, e2, e3, e4, aX, e5, e6, e7, aY, e8, e9, fa int64
	var fb, fc, aZ, fd, N, a0, a1, a2, a3, fe, ff, fg, fh, fi, fj, a4 int64
	var fk, fl, fm, C, fn, D, fo, fp, fq, fr, fs, ft, fu, fv, a5, a6 int64
	var fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, E, fR, fS float64
	var fT, p, fU, fV, a7, fW, fX, a8, fY, fZ, f0, a9, f1, ba, f2, f3 float64
	var f4, f5, O, bb, f6, bc, f7 float64
	_ = bJ
	bd = m.G0
	b = bd - 3968
	m.G0 = b
	if 33030144 <= uint32(b+1920) {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(be-(b+1920)) < 131073 {
		goto h
	}
	Fn8678(m, b+1920)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
h:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn10114(m, l1, 2)
	a = m.M
	e = d + n
	fE = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = fE
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto r
	}
	Fn10056(m, n)
	a = m.M
r:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cF
	Fn10157(m, b+1888, b+1360, 3152, 5589456)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ay
	Fn8719(m, b+1632, b+1344)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.F64_ne(fF, float64(0)) != 0 {
		goto s
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cH
	Fn10157(m, b+1632, b+272, 710344, 5589528)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aA
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cI
	if base.I32_wrap_i64(aA) != 72 {
		goto t
	}
	fG = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bj = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fG))+12))
	if bj == 0 {
		goto u
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cK
	Fn10157(m, b+1824, b+160, 111680, 5589600)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cM
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	P = d + bl
	fH = *(*float64)(unsafe.Add(a, uint32(P)+8))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	Q = 4
	Fn9120(m, b+1744, Q)
	a = m.M
	fI = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	f = d + base.I32_trunc_sat_f64_u(fI)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4683572088651382784
	bn = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bn)
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = fJ
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(cN)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bm)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = fH
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if R != 0 {
		goto v
	}
	bo = Fn10115(m, 753664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bo)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cQ
	Fn9394(m, b+1632, b+144, 2499000, b+128)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
w:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	Fn9870(m, b+1856, b+112, b+96, b+80)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	k = l2
b:
	fC = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fD
	m.G0 = b + 3968
	return
a:
	return
s:
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dn
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1912)))
	if aF != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 1
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bE = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fQ))))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(bE)
y:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	s = Fn10049(m, ab, 72)
	a = m.M
	t = d + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dr
	Fn10109(m, s, ac, b+1312)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = i
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ds
	Fn8862(m, b+1856, b+1296, b+1280, b+1264)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if bH == 0 {
		goto z
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dw
	Fn9166(m, b+1840, b+1248, 3152, b+1232, 5589744, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ad = 0
	ae = Fn10106(m, ad, 2)
	a = m.M
	af = d + ae
	*(*int32)(unsafe.Add(a, uint32(af))) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(ae)
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	u = base.I32_wrap_i64(aF)
	bJ = base.B2i32(u != 72)
	E = float64(0)
	v = ag
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = base.I64_extend_i32_u(v) & 255
	if u != 72 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 1
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bK = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fR))))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(bK)
B:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if dB != 1 {
		goto i
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if dC != 1 {
		goto i
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	fT = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_lt(fS, fT) != 0 {
		goto j
	}
C:
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	if cu == 0 {
		k = l2
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, _consts[43]))
	if cv != 0 {
		bc = float64(87832)
		goto D
	}
	cw = Fn9365(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bc = base.F64_convert_i32_u(cw)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = bc
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a4
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fm
	Fn8940(m, b+1632, b+1168, b+1152)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = C
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fn
	if C == 0 {
		goto E
	}
	if C != 7 {
		goto k
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.I32_trunc_sat_f64_u(f7) != 0 {
		goto k
	}
E:
	Fn10017(m, 42, 97192)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c9
	Fn10157(m, b+1792, b+256, 111680, 6304272)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = db
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = d + by
	fN = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	Z = 4
	Fn9120(m, b+1664, Z)
	a = m.M
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	h = d + base.I32_trunc_sat_f64_u(fO)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4683572088651382784
	bA = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(bA)
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = fP
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(dc)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(bz)
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = fN
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if aa != 0 {
		goto F
	}
	bB = Fn10115(m, 908288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(bB)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = df
	Fn9394(m, b+1632, b+240, 5589672, b+224)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
G:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dl
	Fn9870(m, b+1872, b+208, b+192, b+176)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	k = l2
	goto b
u:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cY
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(S)
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 37
	T = d + S
	fK = *(*float64)(unsafe.Add(a, uint32(T)+8))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	U = 4
	Fn9120(m, b+1792, U)
	a = m.M
	fL = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	g = d + base.I32_trunc_sat_f64_u(fL)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4683572088651382784
	bs = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bs)
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = fM
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cZ)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = fK
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if V != 0 {
		goto H
	}
	bt = Fn10115(m, 753712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(bt)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c2
	Fn9394(m, b+1632, b+64, 2499072, b+48)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
I:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	q = Fn10049(m, bv, 72)
	a = m.M
	r = d + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	W = 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + W
	X = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c4
	Fn10109(m, q, X, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(q)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	Fn9301(m, b+1856, b+W, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	k = l2
	goto b
v:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(R)
	goto w
H:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(V)
	goto I
F:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aa)
	goto G
x:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dp
	Fn9872(m, b+1872, b+1328)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto y
z:
	Fn10017(m, 42, 96824)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 97192)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10017(m, 42, 97192)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dy
	Fn9872(m, b+1632, b+1216)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dA
	goto B
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	p = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = base.I64_extend_i32_u(G) & 255
	if u != 72 {
		goto K
	}
	if G&255 != 1 {
		goto d
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto m
	}
	j = base.I32_trunc_sat_f64_u(p)
L:
	if 2147483646 < uint32(j) {
		goto n
	}
	if base.F64_ne(p, base.F64_convert_i32_u(j)) != 0 {
		goto n
	}
	fU = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	ai = base.I32_trunc_sat_f64_u(fU)
	H = d + ai
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(bO) <= uint32(j) {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(bP) <= uint32(j) {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bQ+j<<3)))
	if l == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(l) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = l
f:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aI
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dZ
	if base.I32_wrap_i64(aI) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(ai)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aJ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d0
	Fn9424(m, b+1824, b+928, j)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
N:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d2
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(ak)
	al = d + ak
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(al)+32)))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	fV = *(*float64)(unsafe.Add(a, uint32(al)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = fV
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aK
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d5
	Fn10157(m, b+1632, b+912, 644304, 5589816)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aL
	Fn10157(m, b+1808, b+896, 721928, 5589888)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aN
	Fn10157(m, b+1776, b+880, 455464, 5589960)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d9
	am = 0
	I = 2
	an = Fn10106(m, am, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+an))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 72
	a7 = base.F64_convert_i32_u(an)
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = a7
	Fn9120(m, b+1664, I)
	a = m.M
	fW = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	o = d + base.I32_trunc_sat_f64_u(fW)
	fX = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = fX
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(ea)
	bY = 72
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(bY)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = a7
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(I)
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if ao != 0 {
		goto O
	}
	bZ = Fn10115(m, 753760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(bZ)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aP
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ed
	Fn9394(m, b+1632, b+864, 2499144, b+848)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
P:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = el
	Fn9876(m, b+1696, b+832, b+816, b+800, b+784)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if b2 != 33 {
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[43]))
	if b3 != 0 {
		a8 = float64(87832)
		goto R
	}
	b4 = Fn9365(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	a8 = base.F64_convert_i32_u(b4)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = a8
	aQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aQ
	em = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aQ
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eo
	Fn9164(m, b+1632, b+752, b+736)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
S:
	fY = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.F64_eq(fY, float64(0)) != 0 {
		goto T
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = es
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	b9 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fZ))+12))
	if b9 == 0 {
		goto U
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aR
	Fn10157(m, b+1632, b+672, 111680, 5590032)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aT
	y = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = y
	et = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = et
	if y == 0 {
		goto o
	}
	if y != 7 {
		goto V
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.I32_trunc_sat_f64_u(f0) == 0 {
		goto o
	}
V:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	a9 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = base.I64_extend_i32_u(ap) & 255
	J = Fn10114(m, n, 1)
	a = m.M
	aq = d + J
	*(*uint8)(unsafe.Add(a, uint32(aq)+16)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(aq)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(J)
	cb = Fn10113(m, F+6238, J)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(cb)
	if base.I32_wrap_i64(y) != 32 {
		goto W
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = z
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	Fn8768(m, b+1632, b+592, b+576, b+560)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ez
X:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eP
	Fn9870(m, b+1632, b+544, b+528, b+512)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
p:
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	f3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fd
	Fn9067(m, b+1632, b+336)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = N
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = N
	if base.I32_wrap_i64(N) != 4 {
		goto Y
	}
	a1 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	Fn9085(m, b+1632, b+320)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a3
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fe
	av = base.B2i32(a3 == 1)
Z:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if ff != 1 {
		goto q
	}
	if av == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	O = base.F64_add(f4, f5)
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = O
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = O
	E = O
	v = aw
	goto c
i:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dG
	bM = Fn10149(m, b+1200, b+1184)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != -1 {
		goto C
	}
	goto j
e:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aH
	goto f
d:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dW
	Fn9878(m, b+1632, b+992, b+976)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dY
	goto g
K:
	if u&-129 != 67 {
		goto d
	}
	if G&255 != 1 {
		goto d
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dQ
	Fn9060(m, b+1632, b+1024, b+1008)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dS
	goto g
m:
	if base.F64_gt(p, float64(0)) != 0 {
		goto aa
	}
	ah = 0
ab:
	j = ah
	goto L
aa:
	ah = -1
	goto ab
n:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dK
	Fn9878(m, b+1632, b+960, b+944)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dM
	goto g
M:
	if l&4398046511104 != 0 {
		aj = b + 1632
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
O:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(ao)
	goto P
Q:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eq
	b7 = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9034(m, b+1632, b+768, 32, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto S
o:
	goto J
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(au)
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	f2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aY
	cl = *(*int32)(unsafe.Add(a, uint32(d+au)))
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aY
	Fn4892(m, b+1632, cl, b+720, b+704, b+688)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto p
U:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = A
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eQ
	if A == 0 {
		goto l
	}
	if A != 7 {
		goto ac
	}
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.I32_trunc_sat_f64_u(f1) == 0 {
		goto l
	}
ac:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	ba = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = base.I64_extend_i32_u(ar) & 255
	K = Fn10114(m, n, 1)
	a = m.M
	as = d + K
	*(*uint8)(unsafe.Add(a, uint32(as)+16)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(as)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(K)
	cg = Fn10113(m, F+6239, K)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(cg)
	if base.I32_wrap_i64(A) != 32 {
		goto ad
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = B
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	Fn8768(m, b+1760, b+432, b+416, b+400)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
ae:
	w = Fn10049(m, ab, 72)
	a = m.M
	x = d + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	at = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e4
	Fn10109(m, w, at, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(w)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e7
	Fn9301(m, b+1632, b+368, b+352)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto p
W:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eB
	Fn10157(m, b+1648, b+656, 54560, 6304344)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eH
	Fn9870(m, b+1632, b+640, b+624, b+608)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eJ
	goto X
ad:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eW
	Fn10157(m, b+1632, b+496, 54560, 6304416)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aV
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e0
	Fn9870(m, b+1632, b+480, b+464, b+448)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e2
	goto ae
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = 4607182418800017408
	av = 1
	goto Z
q:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fj
	Fn9558(m, b+1792, b+304, b+288)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	L = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bb
	if uint32(L) < 3 {
		E = bb
		v = L
		goto c
	}
	Fn10056(m, n)
	a = m.M
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	f6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	E = f6
	v = cq
	goto c
k:
	cA = Fn10113(m, F+6240, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(cA)
	if base.I32_wrap_i64(C) != 32 {
		goto af
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = D
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = D
	Fn8768(m, b+1632, b+1072, b+1056, b+1040)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ft
	k = b + 1856
	goto b
af:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fv
	Fn10157(m, b+1632, b+1136, 54560, 6304488)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a5
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fz
	Fn9870(m, b+1632, b+1120, b+1104, b+1088)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fB
	k = b + 1856
	goto b
}
func Fn5735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, x, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, S, as, at, cu, cv, au, av, cw, cx, cy, cz, T, h int64
	var cA, cB, cC, cD, i, aw, ax, cE, cF, ay, az, cG, aA, cH, cI, U int64
	var aB, aC, cJ, cK, aD, aE, V, aF, cL, cM, cN, cO, cP, G, j, aG int64
	var aH, aI, cQ, cR, aJ, aK, cS, cT, cU, aL, W, cV, aM, cW, cX, aN int64
	var X, Y, cY, cZ, c0, c1, aO, aP, c2, c3, c4, c5, c6, H, k, c7 int64
	var c8, c9, da, l, aQ, aR, db, dc, aS, aT, dd, aU, de, aV, I, aW int64
	var aX, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var aY, Z, J, aZ, a0, a1, a2, du, aa, dv, dw, dx, dy, dz, dA, K int64
	var dB, dC, dD, dE, dF, dG, a3, a4, dH, dI, dJ, dK, s, a5, a6, a7 int64
	var dL, ab, dM, dN, dO, dP, dQ, dR, a8, a9, L, dS, dT, dU, dV, dW int64
	var dX, ba, dY, dZ, d0, d1, d2, d3, d4, d5, d6, n, bb, bc, d7, d8 int64
	var bd, d9, ea, eb, ec, o, be, bf, ed, ee, ef, eg, eh, ei, ej, ek int64
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, bg, eG, eH, eI, eJ, eK, bh int64
	var eL, b, bi, eM, eN, eO, bj, eP, eQ, eR, eS, eT, eU, eV, eW, N int32
	var eX, eY, eZ, e0, e1, y, p, bk, bl, bm, ac, O, bn, bo, g, e2 int32
	var bp, bq, e, P, ad, br, bs, bt, f, e3, bu, e4, e5, bv, e6, ae int32
	var e7, e8, e9, bw, fa, fb, Q, z, fc, bx, fd, fe, by, af, ff, fg int32
	var fh, bz, fi, fj, fk, ag, fl, fm, fn, bA, A, B, bB, ah, ai, d int32
	var fo, fp, bC, fq, fr, bD, fs, aj, ft, fu, fv, bE, fw, fx, q, fy int32
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, bF, bG, fM int32
	var bH, bI, bJ, fN, ak, fO, fP, fQ, fR, fS, fT, bK, bL, fU, bM, bN int32
	var bO, fV, al, fW, fX, am, t, fY, an, fZ, f0, f1, bP, bQ, bR, f2 int32
	var ao, u, f3, ap, f4, f5, f6, bS, bT, bU, bV, f7, aq, bW, C, R int32
	var f8, v, r, w, D, f9, bX, ga, bY, bZ, gb, gc, b0, gd int32
	var ge, b1, b2, b3, gf, b4, b5, gg, gh, gi, gj, gk, ar, b6, gl, b7 float64
	var b8, E, gm, F, gn, gp, gq, gr, b9, ca, gs, cb, cc, gt, gu float64
	_, _ = eY, e2
	c = 0
	eL = m.G0
	b = eL - 1568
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
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bi != 0 {
		goto N
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= eN {
		goto O
	}
	S = -2251799813685248
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
A:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = as
	Fn10157(m, b+1536, b+848, 127048, 4833240)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cv
	Fn10157(m, b+1520, b+832, 622128, 4833312)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = au
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	av = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if base.I32_wrap_i64(av) == 72 {
		goto Q
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cx
	Fn9115(m, b+1504, b+816)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cz
	Fn10116(m, b+800)
	a = m.M
Q:
	y = 0
	p = eM
	T = av
	b2 = b1
	bk = y
	bl = y
	bm = y
	ac = y
	O = base.I32_trunc_sat_f64_u(b1)
	bn = y
R:
	bo = l1 + 48
	g = l1 + 64
	e2 = 0
	bp = *(*int32)(unsafe.Add(a, _consts[8]))
	bq = bp + 8450
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	P = e + p
	ad = e + O
	b3 = base.F64_convert_i32_u(p)
	br = bk
	bs = bl
	bt = bm
	f = bn
S:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if uint32(e3+-1) < 2 {
		A = br
		B = bs
		bB = bt
		ah = f
		goto T
	}
	if T&4294967295 != 72 {
		goto U
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bu <= f {
		goto e
	}
	if uint32(bu) <= uint32(f) {
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(e4) <= uint32(f) {
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+e5+f<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h
g:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = az
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cG
	if base.I32_wrap_i64(az) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(O)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aA
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cH
	Fn9424(m, b+1456, b+752, f)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
W:
	Q = f + 1
h:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cI
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = U
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aB
	z = base.I32_wrap_i64(aB)
	if uint32(z+-80) < 12 {
		aG = U
		goto B
	}
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	aC = 0
	if z == 72 {
		G = aC
		goto i
	}
	if z == 195 {
		G = aC
		goto i
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cK
	Fn9115(m, b+1168, b+736)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aD
	Fn10116(m, b+720)
	a = m.M
	gh = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bx = base.I32_trunc_sat_f64_u(gh)
	V = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	aF = V & 4294967295
	if aF != 0 {
		goto X
	}
	if bx == 0 {
		G = V
		goto i
	}
X:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cM
	Fn8912(m, b+1168, b+688)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cO
	Fn9207(m, b+1168, b+672)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	ag = base.B2i32(aF == 0) | base.B2i32(bx != 0)
	X = cP
	Y = V
	ar = gi
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ar
	if Y != 0 {
		goto Y
	}
	if ag == 0 {
		goto Z
	}
Y:
	Fn10117(m)
	a = m.M
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cZ
	Fn9116(m, b+1168, b+592)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
Z:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c1
	Fn10157(m, b+1168, b+576, 622176, 4833384)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aP
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = b6
	if base.I32_wrap_i64(aP) == 72 {
		goto aa
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c3
	Fn9115(m, b+1408, b+560)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c5
	Fn10116(m, b+544)
	a = m.M
aa:
	bA = 0
	A = bA
	B = base.I32_trunc_sat_f64_u(b6)
	bB = bA
	ah = Q
T:
	ai = e + B
	c6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1256)))
	d = bB
	H = c6
D:
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	switch fo + -1 {
	case 0:
		bF = d
		a4 = H
		goto E
	case 1:
		bK = d
		goto j
	default:
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if fp != 72 {
		goto ab
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bC <= d {
		C = A
		R = d
		goto c
	}
	if uint32(bC) <= uint32(d) {
		goto k
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(fq) <= uint32(d) {
		goto k
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+fr+d<<3)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = k
l:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aT
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dd
	if base.I32_wrap_i64(aT) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(B)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aU
	de = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = de
	Fn9424(m, b+1360, b+496, d)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
ad:
	q = d + 1
m:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aV
	I = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	E = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	Fn10157(m, b+1168, b+480, 3152, 4833456)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	Fn10157(m, b+1344, b+464, 139696, 4833528)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dg
	fA = Fn10129(m, b+448, 98552, 18)
	a = m.M
	if fA != 0 {
		goto ae
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = di
	Fn10157(m, b+1328, b+432, 3152, 4833600)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dk
	Fn10157(m, b+1312, b+416, 139696, 4833672)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dm
	fD = Fn10129(m, b+400, 98512, 12)
	a = m.M
	if fD == 0 {
		goto af
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = b3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dn
	gm = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = gm
	do = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dp
	Fn10157(m, b+1296, b+384, 3152, 4833744)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dr
	Fn10157(m, b+1280, b+368, 597000, 4833816)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dt
	Fn10157(m, b+1264, b+352, 596928, 4833888)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if base.I32_wrap_i64(H) == 6 {
		Z = H
		goto ag
	}
	aY = 6
	fH = Fn10113(m, bq, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(fH)
	Z = aY
ag:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = J
	F = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	a0 = aZ + -1
	if 3 < uint64(a0) {
		goto n
	}
	switch base.I32_wrap_i64(a0) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto ah
	}
	a1 = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(a1) {
		goto ai
	}
	a2 = a1
aj:
	aa = a2
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aa
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dA
	Fn9927(m, b+1232, 2, bq, b+336, p, b+320, b+304, 1, b+1016)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dE
	Fn9870(m, b+1000, b+288, b+272, b+256)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dG
	Fn9115(m, b+1216, b+240)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a3
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fL != 1 {
		ao = 0
		u = q
		bd = Z
		goto G
	}
	bF = q
	a4 = Z
E:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bG
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if fM == bG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if dH == 38 {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
am:
	ak = g
an:
	dI = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dJ
	fO = *(*int32)(unsafe.Add(a, _consts[50]))
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fP != 1 {
		ao = fO
		u = bF
		bd = a4
		goto G
	}
	goto E
N:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	ge = *(*float64)(unsafe.Add(a, uint32(l1)+168))
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ct
	if 3 <= uint32(bi) {
		goto ao
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	p = eV
	T = cl
	b2 = ge
	bk = eP
	bl = eQ
	bm = eR
	ac = eS
	O = eT
	bn = eU
	goto R
O:
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	x = *(*int64)(unsafe.Add(a, uint32(l1+eO)+168))
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1168)) = x
		goto A
	}
	if x&4398046511104 == 0 {
		S = x
		goto P
	}
	bj = b + 1168
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
	goto A
ao:
	eW = m.G0
	N = eW - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(N))) = 33554836
	eX = *(*int32)(unsafe.Add(a, _consts[51]))
	eY = Fn9991(m, eX, 33554854, N)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
o:
	m.G0 = b + 1568
	return
H:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if eG != 0 {
		goto ap
	}
	gu = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.I32_trunc_sat_f64_u(gu) == 0 {
		goto aq
	}
ap:
	Fn10117(m)
	a = m.M
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eI
	Fn9116(m, b+1168, b)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
aq:
	if b0 == 0 {
		goto ar
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eK
	goto o
b:
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = T
	*(*float64)(unsafe.Add(a, uint32(l1)+168)) = b2
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = w
	em = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = er
	es = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(l1)+232)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l1)+264)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l1)+272)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(l1)+280)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(l1)+288)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l1)+304)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l1)+296)) = eD
	*(*int32)(unsafe.Add(a, uint32(l1)+336)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+332)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+328)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+324)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+320)) = O
	*(*int32)(unsafe.Add(a, uint32(l1)+316)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+312)) = p
	D = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if D == 0 {
		goto p
	}
	f9 = 0
	bX = *(*int32)(unsafe.Add(a, _consts[52]))
	if bX == f9 {
		goto p
	}
	if uint32(D) < uint32(bX) {
		goto as
	}
	ga = *(*int32)(unsafe.Add(a, _consts[53]))
	bY = int32(uint32(D) >> 5)
	bZ = ga + bY&134217472 + bY&224
	eE = *(*int64)(unsafe.Add(a, uint32(bZ)))
	eF = *(*int64)(unsafe.Add(a, uint32(bZ)+16))
	if eE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(D)>>4)))%64))&(eF^-1) == 0 {
		goto p
	}
as:
	gb = *(*int32)(unsafe.Add(a, _consts[54]))
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(gb+int32(uint32(D)>>9)))) = uint8(gc)
p:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto o
at:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = el
	b0 = 1
	goto H
f:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ay
	goto g
e:
	b0 = base.B2i32(ac == 2)
	goto H
U:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cB
	Fn9207(m, b+1168, b+784)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cD
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	ae = e + base.I32_trunc_sat_f64_u(gf)
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(e7) < 3 {
		goto q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(e8) <= 2 {
		goto q
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+e9)+16))
	if i == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(i) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i
r:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(ax+-1) {
		goto av
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) != 1 {
		Q = f
		goto h
	}
	goto e
V:
	if h&4398046511104 != 0 {
		bv = b + 1168
		*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
q:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aw
	goto r
au:
	if i&4398046511104 != 0 {
		bw = b + 1136
		*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto r
av:
	if ax == 0 {
		Q = f
		goto h
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cF
	fa = Fn10003(m, b+768)
	a = m.M
	if fa == 0 {
		Q = f
		goto h
	}
	goto e
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = W
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cV
	if base.I32_wrap_i64(W) != 0 {
		aN = W
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(by)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aM
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cW
	Fn9424(m, b+1424, b+704, 1)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	aN = cX
aw:
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	ag = 0
	X = aN
	Y = G
	ar = gk
	goto C
s:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aL
	goto d
B:
	if z&-129 != 67 {
		goto ax
	}
	aH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aI
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aI
	Fn9060(m, b+1168, b+624, b+608)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
ay:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	ag = 0
	X = cU
	Y = aG
	ar = gj
	goto C
i:
	if z != 72 {
		aG = G
		goto B
	}
	by = base.I32_trunc_sat_f64_u(gg)
	af = e + by
	ff = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(ff) < 2 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(fg) <= 1 {
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(af)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+fh)+8))
	if j == 0 {
		goto s
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1168)) = j
		goto d
	}
	if j&4398046511104 != 0 {
		bz = b + 1168
		*(*int64)(unsafe.Add(a, uint32(bz)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bz))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
ax:
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aK
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	Fn9878(m, b+1168, b+656, b+640)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto ay
c:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if eh != 0 {
		goto az
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.I32_trunc_sat_f64_u(gt) == 0 {
		goto aA
	}
az:
	Fn10117(m)
	a = m.M
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	Fn9116(m, b+1168, b+16)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
aA:
	if C != 2 {
		br = C
		bs = B
		bt = R
		f = ah
		goto S
	}
	goto at
I:
	ef = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eg
	C = 2
	R = bW
	goto c
aB:
	aq = b + 1184
	bW = u
	goto I
G:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ec
	Fn9150(m, b+1184, b+224, b+208, ao)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	ap = e + base.I32_trunc_sat_f64_u(gs)
	f4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(f4) < 3 {
		goto t
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(f5) <= 2 {
		goto t
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+f6)+16))
	if o == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(o) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = o
u:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+976))
	if 1 < uint64(bf+-1) {
		goto aD
	}
	bT = 1
	cb = *(*float64)(unsafe.Add(a, uint32(b)+968))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == bT {
		goto J
	}
	v = u
	r = b + 1184
	w = bT
	goto b
K:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d4
	Fn9150(m, b+1168, b+64, b+48, am)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d6
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	an = e + base.I32_trunc_sat_f64_u(gr)
	fZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(fZ) < 3 {
		goto v
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(f0) <= 2 {
		goto v
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+f1)+16))
	if n == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(n) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = n
w:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(bc+-1) {
		goto aF
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto L
	}
	v = t
	r = b + 1232
	w = 2
	goto b
j:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bL
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if fU == bL {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if dY == 38 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
aI:
	al = g
aJ:
	dZ = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d0
	fW = *(*int32)(unsafe.Add(a, _consts[50]))
	fX = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fX == 2 {
		goto j
	}
	am = fW
	t = bK
	goto K
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = b3
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dK
	gp = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = gp
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = s
	a5 = I + -1
	if 3 < uint64(a5) {
		goto x
	}
	switch base.I32_wrap_i64(a5) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto aK
	}
	a6 = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(a6) {
		goto aL
	}
	a7 = a6
aM:
	ab = a7
M:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ab
	dM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dR
	Fn9927(m, b+1168, 2, bp+7351, b+176, p, b+160, b+144, 1, b+912)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a9
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	Fn9870(m, b+896, b+128, b+112, b+96)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dV
	Fn9115(m, b+1168, b+80)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dX
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ba
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fT != 2 {
		am = 0
		t = q
		goto K
	}
	bK = q
	goto j
k:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aS
	goto l
ab:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c8
	Fn9207(m, b+1168, b+528)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = da
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aj = e + base.I32_trunc_sat_f64_u(gl)
	ft = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(ft) < 3 {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(fu) <= 2 {
		goto y
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+fv)+16))
	if l == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(l) {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = l
z:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(aR+-1) {
		goto aO
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) != 1 {
		q = d
		goto m
	}
	C = A
	R = d
	goto c
ac:
	if k&4398046511104 != 0 {
		bD = b + 1168
		*(*int64)(unsafe.Add(a, uint32(bD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
y:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aQ
	goto z
aN:
	if l&4398046511104 != 0 {
		bE = b + 1056
		*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto z
aO:
	if aR == 0 {
		q = d
		goto m
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dc
	fw = Fn10003(m, b+512)
	a = m.M
	if fw != 0 {
		C = A
		R = d
		goto c
	}
	q = d
	goto m
n:
	aa = aZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto F
ah:
	if base.F64_ge(F, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto n
	}
aP:
	du = Fn9997(m, F)
	a = m.M
	aa = du
	goto F
ai:
	a2 = 9221120237041090560
	goto aj
ak:
	fN = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = fN
	goto am
al:
	gn = *(*float64)(unsafe.Add(a, uint32(g)))
	bH = base.I32_trunc_sat_f64_u(gn)
	if bH != 0 {
		goto aQ
	}
	bI = 2
aR:
	*(*int32)(unsafe.Add(a, _consts[50])) = bI
	if bH != 0 {
		goto aS
	}
	bJ = bo
aT:
	ak = bJ
	goto an
aQ:
	bI = 1
	goto aR
aS:
	bJ = g
	goto aT
x:
	ab = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto M
aK:
	if base.F64_ge(E, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto x
	}
aU:
	dL = Fn9997(m, E)
	a = m.M
	ab = dL
	goto M
aL:
	a7 = 9221120237041090560
	goto aM
aG:
	fV = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = fV
	goto aI
aH:
	gq = *(*float64)(unsafe.Add(a, uint32(g)))
	bM = base.I32_trunc_sat_f64_u(gq)
	if bM != 0 {
		goto aV
	}
	bN = 2
aW:
	*(*int32)(unsafe.Add(a, _consts[50])) = bN
	if bM != 0 {
		goto aX
	}
	bO = bo
aY:
	al = bO
	goto aJ
aV:
	bN = 1
	goto aW
aX:
	bO = g
	goto aY
v:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bb
	goto w
aE:
	if n&4398046511104 != 0 {
		bP = b + 864
		*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto w
L:
	if am != 2 {
		d = t
		goto D
	}
	aq = b + 1232
	bW = t
	goto I
aF:
	bQ = 2
	bR = b + 1232
	if bc == 0 {
		v = t
		r = bR
		w = bQ
		goto b
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d8
	f2 = Fn10003(m, b+32)
	a = m.M
	if f2 == 0 {
		v = t
		r = bR
		w = bQ
		goto b
	}
	goto L
t:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = be
	goto u
aC:
	if o&4398046511104 != 0 {
		bS = b + 968
		*(*int64)(unsafe.Add(a, uint32(bS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+968)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto u
J:
	if ao != 2 {
		d = u
		H = bd
		goto D
	}
	goto aB
aD:
	bU = 1
	bV = b + 1184
	if bf == 0 {
		v = u
		r = bV
		w = bU
		goto b
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ee
	f7 = Fn10003(m, b+192)
	a = m.M
	if f7 == 0 {
		v = u
		r = bV
		w = bU
		goto b
	}
	goto J
ar:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto o
}
func Fn6261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, bR, bS, bT, bU, bV, bW, bX, bY, ak, bZ, b0, b1, b2, K int64
	var b3, b4, k, L, b5, b6, l, N, b7, b8, n, O, b9, ca, o, P int64
	var cb, cc, p, cd, Q, z, ce, cf, al, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, A, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, am, an, cF, cG, cH, e, cI, cJ, cK, cL, ao, g, ap int64
	var aq, cM, cN, cO, cP, ar, as, cQ, cR, at, cS, cT, cU, cV, au, cW int64
	var cX, cY, cZ, av, aw, ax, c0, c1, ay, B, c2, c3, c4, c5, c6, c7 int64
	var c8, R, S, az, aA, c9, da, db, dc, aB, aC, dd, de, df, dg, dh int64
	var di, dj, dk, aD, dl, dm, dn, do, T, U, aE, aF, dp, dq, dr, ds int64
	var aG, aH, aI, aJ, aK, aL, dt, du, aM, aN, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, dI, aO, h, aP, aQ, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, aR, C, dR, dS, dT, V, dU, i, aS, aT, aU, dV int64
	var W, aV, aW, aX, aY, dW, X, aZ, a0, a1, a2, dX, Y, a3, a4, a5 int64
	var dY, Z, dZ, d0, d1, d2, d3, d4, a6, a7, d5, d6, d7, a8, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, a9, em, en, eo int64
	var ep, eq, er, D, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, eH, ba int64
	var eI, b, bb, aa, ab, eJ, bc, eK, bd, eL, E, eM, eN, q, eO, be int32
	var eP, r, eQ, bf, eR, s, eS, bg, eT, t, eU, bh, eV, ac, eW, bi int32
	var eX, eY, eZ, e0, bj, e1, e2, e3, e4, e5, e6, e7, bk, ad, bl, e8 int32
	var bm, bn, bo, e9, ae, fa, fb, af, f, fc, F, ag, fd, fe, ff, bp int32
	var bq, br, bs, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, bt int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, bu, fG int32
	var fH, fI, fJ, bv, ah, bw, fK, bx, by, bz, fL, ai, fM, fN, aj, bA int32
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, G, u, H, v, fX, bB, fY int32
	var bC, bD, fZ, f0 int32
	var bE, f1, I, f2, f3, bF, f4, d, f5, bG, bH, bI, bJ, f6, bK, f7 float64
	var bL, bM, f8, f9, ga, w, x, y, bN, gb, bO, bP, bQ, J float64
	_ = eN
	c = 0
	eI = m.G0
	b = eI - 1760
	m.G0 = b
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
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bb != 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= ab {
		goto N
	}
	K = -2251799813685248
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	q = ab
l:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = b4
	if q < 2 {
		L = -2251799813685248
		goto m
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	k = *(*int64)(unsafe.Add(a, uint32(l1+eO)+176))
	if 18444492273895866367 < uint64(k) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = k
	r = q
n:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = b6
	if r < 3 {
		N = -2251799813685248
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	l = *(*int64)(unsafe.Add(a, uint32(l1+eQ)+184))
	if 18444492273895866367 < uint64(l) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = l
	s = r
p:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b8
	if s < 4 {
		O = -2251799813685248
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	n = *(*int64)(unsafe.Add(a, uint32(l1+eS)+192))
	if 18444492273895866367 < uint64(n) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = n
	t = s
r:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ca
	if t < 5 {
		P = -2251799813685248
		goto s
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	o = *(*int64)(unsafe.Add(a, uint32(l1+eU)+200))
	if 18444492273895866367 < uint64(o) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = o
	ac = t
t:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cc
	if ac < 6 {
		Q = -2251799813685248
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	p = *(*int64)(unsafe.Add(a, uint32(l1+eW)+208))
	if 18444492273895866367 < uint64(p) {
		goto T
	}
	z = 1
	I = base.F64_reinterpret_i64(p)
v:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cf
	Fn10157(m, b+1744, b+1040, 123848, 4415784)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if eY != 0 {
		goto w
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.I32_trunc_sat_f64_u(f2) != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
b:
	m.G0 = b + 1760
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = H
	es = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = ez
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = D
	*(*float64)(unsafe.Add(a, uint32(l1)+216)) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = G
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l1)+232)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(l1)+264)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(l1)+272)) = eF
	v = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if v == 0 {
		goto f
	}
	fX = 0
	bB = *(*int32)(unsafe.Add(a, _consts[52]))
	if bB == fX {
		goto f
	}
	if uint32(v) < uint32(bB) {
		goto U
	}
	fY = *(*int32)(unsafe.Add(a, _consts[53]))
	bC = int32(uint32(v) >> 5)
	bD = fY + bC&134217472 + bC&224
	eG = *(*int64)(unsafe.Add(a, uint32(bD)))
	eH = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	if eG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(v)>>4)))%64))&(eH^-1) == 0 {
		goto f
	}
U:
	fZ = *(*int32)(unsafe.Add(a, _consts[54]))
	f0 = 1
	*(*uint8)(unsafe.Add(a, uint32(fZ+int32(uint32(v)>>9)))) = uint8(f0)
f:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto b
x:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eb
	fO = Fn9956(m, b+128, b+112, aj)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ed
	fQ = Fn9958(m, b+96)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(fS)+148)) = fQ
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ef
	Fn9957(m, b+1568, b+80)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fO != 0 {
		goto V
	}
	G = bA
	D = a8
	J = bO
	u = b + 1568
	H = 2
	goto c
y:
	ah = l1 + 64
W:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bw
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if fK == bw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if d5 == 38 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
Z:
	ai = ah
aa:
	d6 = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d7
	fM = *(*int32)(unsafe.Add(a, _consts[50]))
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fN == 2 {
		goto W
	}
	aj = fM
	bA = bv
	a8 = a7
	bO = bN
	goto x
z:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cL
	Fn9150(m, b+1472, b+848, b+832, af)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	ag = F + base.I32_trunc_sat_f64_u(f5)
	fd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(fd) < 3 {
		goto ab
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if 2 < uint32(fe) {
		goto ac
	}
ab:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ao
d:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(aq+-1) {
		goto ad
	}
	bq = 1
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == bq {
		goto A
	}
	G = f
	D = e
	J = d
	u = b + 1472
	H = bq
	goto c
B:
	ad = l1 + 64
ae:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bl
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if e8 == bl {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if cF == 38 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
ah:
	ae = ad
ai:
	cG = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cH
	fa = *(*int32)(unsafe.Add(a, _consts[50]))
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fb == 1 {
		goto ae
	}
	af = fa
	f = bk
	e = an
	d = bF
	goto z
M:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bY
	bE = *(*float64)(unsafe.Add(a, uint32(l1)+216))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b2
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	switch bb + -1 {
	case 0:
		bk = bd
		an = ak
		bF = bE
		goto B
	case 1:
		bv = bd
		a7 = ak
		bN = bE
		goto y
	default:
	}
	eL = m.G0
	E = eL - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(E))) = 33554836
	eM = *(*int32)(unsafe.Add(a, _consts[51]))
	eN = Fn9991(m, eM, 33554854, E)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	j = *(*int64)(unsafe.Add(a, uint32(l1+eJ)+168))
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1744)) = j
		q = ab
		goto l
	}
	if j&4398046511104 == 0 {
		K = j
		goto O
	}
	bc = b + 1744
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bc))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	q = eK
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	r = q
	goto n
P:
	if k&4398046511104 == 0 {
		L = k
		goto m
	}
	be = b + 1744
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(be))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	r = eP
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	s = r
	goto p
Q:
	if l&4398046511104 == 0 {
		N = l
		goto o
	}
	bf = b + 1744
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	s = eR
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	t = s
	goto r
R:
	if n&4398046511104 == 0 {
		O = n
		goto q
	}
	bg = b + 1744
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	t = eT
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	ac = t
	goto t
S:
	if o&4398046511104 == 0 {
		P = o
		goto s
	}
	bh = b + 1744
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	ac = eV
	goto t
u:
	z = int64(uint64(Q)>>43) & 255
	I = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto v
T:
	if p&4398046511104 == 0 {
		Q = p
		goto u
	}
	bi = b + 1744
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bi))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	z = cd
	I = f1
	goto v
a:
	return
w:
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = e0 + aa
	f3 = *(*float64)(unsafe.Add(a, uint32(bj)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = f3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(bj)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = al
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cg
	Fn10157(m, b+1616, b+1024, 482392, 4415856)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ck
	Fn10157(m, b+1584, b+1008, 123848, 4415928)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cq
	Fn10157(m, b+1536, b+992, 511240, 4416000)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cs
	Fn10157(m, b+1520, b+976, 511200, 4416072)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = A
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cC
	Fn9924(m, b+1456, b+960, b+944, b+928, b+912, b+896, b+880)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cE
	Fn9115(m, b+1504, b+864)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = am
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if e7 != 1 {
		af = eZ
		f = aa
		e = z
		d = I
		goto z
	}
	bk = aa
	an = z
	bF = I
	goto B
af:
	e9 = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = e9
	goto ah
ag:
	f4 = *(*float64)(unsafe.Add(a, uint32(ad)))
	bm = base.I32_trunc_sat_f64_u(f4)
	if bm != 0 {
		goto aj
	}
	bn = 2
ak:
	*(*int32)(unsafe.Add(a, _consts[50])) = bn
	if bm != 0 {
		goto al
	}
	bo = l1 + 48
am:
	ae = bo
	goto ai
aj:
	bn = 1
	goto ak
al:
	bo = ad
	goto am
ac:
	ff = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	g = *(*int64)(unsafe.Add(a, uint32(F+ff)+16))
	if g == 0 {
		ap = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ap
		*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ap
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1424)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		bp = b + 1424
		*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
A:
	if af != 2 {
		goto an
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cP
	goto b
ad:
	br = 1
	bs = b + 1472
	if aq == 0 {
		G = f
		D = e
		J = d
		u = bs
		H = br
		goto c
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cN
	fg = Fn10003(m, b+816)
	a = m.M
	if fg == 0 {
		G = f
		D = e
		J = d
		u = bs
		H = br
		goto c
	}
	goto A
an:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = as
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ar
	Fn9886(m, b+1408, b+800, b+784)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(at+-1) {
		goto ao
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto C
	}
D:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dQ
	Fn9887(m, b+1744, b+256, b+240)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	bu = F + f
	ga = *(*float64)(unsafe.Add(a, uint32(bu)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ga
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aR
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dT
	Fn9870(m, b+1744, b+224, b+208, b+192)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = V
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dU
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	w = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	aS = V + -1
	if 3 < uint64(aS) {
		goto g
	}
	switch base.I32_wrap_i64(aS) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ap
	}
	aT = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(aT) {
		goto aq
	}
	aU = aT
ar:
	W = aU
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = W
	x = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	aW = aV + -1
	if 3 < uint64(aW) {
		goto h
	}
	switch base.I32_wrap_i64(aW) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto as
	}
	aX = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(aX) {
		goto at
	}
	aY = aX
au:
	X = aY
F:
	fH = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = X
	y = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	a0 = aZ + -1
	if 3 < uint64(a0) {
		goto i
	}
	switch base.I32_wrap_i64(a0) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto av
	}
	a1 = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(a1) {
		goto aw
	}
	a2 = a1
ax:
	Y = a2
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Y
	a3 = e + -1
	if 3 < uint64(a3) {
		goto j
	}
	switch base.I32_wrap_i64(a3) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ay
	}
	a4 = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(a4) {
		goto az
	}
	a5 = a4
aA:
	Z = a5
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Z
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d4
	Fn9927(m, b+1600, 2, fH+4503, b+176, f, b+160, b+144, 4, b+1056)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a6
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fJ != 2 {
		aj = 0
		bA = f
		a8 = e
		bO = d
		goto x
	}
	bv = f
	a7 = e
	bN = d
	goto y
C:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cV
	Fn10157(m, b+1744, b+752, 482192, 4416144)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	au = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = f6
	if au&4294967167 != 67 {
		goto aB
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cX
aC:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 4692590283022401536
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = 4692591107656122368
	Fn10143(m, b+1744, 3, b+1344)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c1
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[8]))
	fn = Fn10113(m, fm+4525, fl)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(fn)
	fo = *(*int32)(unsafe.Add(a, _consts[56]))
	if fo != 0 {
		bK = float64(87744)
		goto aD
	}
	fp = Fn9340(m)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	bK = base.F64_convert_i32_u(fp)
aD:
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = bK
	ay = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ay
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = B
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c6
	Fn9128(m, b+1568, b+720, b+704, b+688, b+672)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if bt == 81 {
		goto aE
	}
	if bt != 72 {
		goto aF
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	fs = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(f7))+12))
	if fs == 0 {
		goto aG
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c8
	Fn10157(m, b+1744, b+528, 97264, 4416288)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = R
	az = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = da
	Fn9870(m, b+1744, b+512, b+496, b+480)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dc
aH:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = di
I:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if dB != 1 {
		goto J
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if dC != 1 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_add(f8, f9)
aI:
	aO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aO
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h
	aQ = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	Fn9118(m, b+1200, b+336, b+320, b+304, b+288)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dM
	Fn10015(m, b+272)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if at == 0 {
		goto D
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cT
	fi = Fn10003(m, b+768)
	a = m.M
	if fi == 0 {
		goto D
	}
	goto C
aB:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cZ
	Fn9072(m, b+1392, b+736)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto aC
K:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dA
	goto I
k:
	aM = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aN
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	Fn9179(m, b+1744, b+560, b+544)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dy
	goto K
aF:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	Fn10157(m, b+1488, b+432, 97264, 6249912)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	aI = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = du
	Fn9870(m, b+1552, b+416, b+400, b+384)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto I
aE:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dk
	Fn8778(m, b+1264, b+656)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(aD+-1) {
		goto aJ
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto L
	}
	goto k
aG:
	aB = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aC
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	Fn9192(m, b+1744, b+464, b+448)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dg
	goto aH
L:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = do
	Fn10157(m, b+1744, b+624, 97264, 4416360)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = T
	aE = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dq
	Fn9870(m, b+1744, b+608, b+592, b+576)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ds
	goto K
aJ:
	if aD == 0 {
		goto k
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dm
	fw = Fn10003(m, b+640)
	a = m.M
	if fw == 0 {
		goto k
	}
	goto L
J:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dG
	Fn9558(m, b+1744, b+368, b+352)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dI
	goto aI
g:
	W = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto E
ap:
	if base.F64_ge(w, float64(0)) == 0 {
		goto aK
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto g
	}
aK:
	dV = Fn9997(m, w)
	a = m.M
	W = dV
	goto E
aq:
	aU = 9221120237041090560
	goto ar
h:
	X = aV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto F
as:
	if base.F64_ge(x, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto h
	}
aL:
	dW = Fn9997(m, x)
	a = m.M
	X = dW
	goto F
at:
	aY = 9221120237041090560
	goto au
i:
	Y = aZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto G
av:
	if base.F64_ge(y, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto i
	}
aM:
	dX = Fn9997(m, y)
	a = m.M
	Y = dX
	goto G
aw:
	a2 = 9221120237041090560
	goto ax
j:
	Z = e<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto H
ay:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aN
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto j
	}
aN:
	dY = Fn9997(m, d)
	a = m.M
	Z = dY
	goto H
az:
	a5 = 9221120237041090560
	goto aA
X:
	fL = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = fL
	goto Z
Y:
	gb = *(*float64)(unsafe.Add(a, uint32(ah)))
	bx = base.I32_trunc_sat_f64_u(gb)
	if bx != 0 {
		goto aO
	}
	by = 2
aP:
	*(*int32)(unsafe.Add(a, _consts[50])) = by
	if bx != 0 {
		goto aQ
	}
	bz = l1 + 48
aR:
	ai = bz
	goto aa
aO:
	by = 1
	goto aP
aQ:
	bz = ah
	goto aR
V:
	if aj == 2 {
		eg = *(*int64)(unsafe.Add(a, uint32(b)+1576))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eg
		eh = *(*int64)(unsafe.Add(a, uint32(b)+1568))
		*(*int64)(unsafe.Add(a, uint32(l0))) = eh
		goto b
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = el
	Fn9905(m, b+1744, b+64, b+48)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(a9+-1) {
		goto aS
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) != 1 {
		goto e
	}
aT:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b))) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = er
	Fn6251(m, b+1744, b+16, b)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aS:
	if a9 == 0 {
		goto e
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = en
	fV = Fn10003(m, b+32)
	a = m.M
	if fV != 0 {
		goto aT
	}
	goto e
	goto e
}
func Fn8517(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b9, b, ca, cb, ah, c, e, cc, f, H, cd, ai, aj, ak, ce, cf int32
	var al, g, cg, h, I, ch, am, an, ao, ci, cj, ap, i, ck, j, J int32
	var cl, aq, ar, as, cm, cn, co, cp, at, k, cq, l, K, cr, au, av int32
	var aw, cs, L, ax, ay, ct, az, n, cu, o, N, cv, aA, aB, aC, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, aD, p, cG, q, O, cH, aE int32
	var aF, aG, cI, aH, r, cJ, s, P, cK, aI, aJ, aK, cL, cM, cN, cO int32
	var cP, aL, t, cQ, u, Q, cR, aM, aN, aO, cS, cT, cU, aP, v, cV int32
	var w, R, cW, aQ, aR, aS, cX, cY, cZ, c0, c1, c2, c3, c4, aT, x int32
	var c5, y, S, c6, aU, aV, aW, c7, c8, aX, z, c9, A, T, da, aY int32
	var aZ, a0, db, dc, dd, a1, B, de, C, U, df, a2, a3, a4, dg, dh int32
	var di, dj, dk, dl, a5, D, dm, E, V, dn, a6, a7, a8, do, dp, dq int32
	var dr, a9, F, ds, G, W, dt, ba, bb, bc, du, dv, dw, dx, dy int32
	var d, dz, dA, dB, dC, bd, be, dD, dE, dF, dG, dH, dI, bf, bg, bh int64
	var bi, dJ, dK, dL, dM, dN, dO, dP, dQ, X, Y, bj, bk, dR, dS, bl int64
	var bm, dT, dU, bn, dV, dW, dX, dY, dZ, d0, d1, d2, bo, bp, bq, br int64
	var d3, d4, d5, d6, d7, d8, d9, bs, bt, ea, eb, ec, ed, ee, ef, eg int64
	var eh, bu, ei, ej, ek, el, em, bv, bw, en, eo, ep, eq, er, es, et int64
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, bx int64
	var by, eJ, eK, eL, eM, bz, bA, bB, bC, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, Z, aa, bD, bE, e3, e4, bF int64
	var e5, e6, e7, e8, e9, fa, fb, fc, bG, bH, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, bI, bJ, fn, fo, fp, fq, fr, fs, ft, fu, bK, bL int64
	var bM, bN, fv, fw, fx, fy, fz, fA, fB, fC, ab, ac, bO, bP, fD, fE int64
	var bQ, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, ad, ae, bR, bS, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, bT, bU, fX, fY, bV, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, bW, bX, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, af, ag, bY, bZ, gj, gk, gl, gm int64
	var gn, gp, gq, gr, gs, gt, b0, b1, gu, gv, b2, gw, gx, gy, gz, gA float64
	var gB, gC, gD, gE, gF, b3, b4, gG, gH, gI, gJ, gK, gL, b5, b6, gM float64
	var gN, b7, b8, gO, gP, gQ, gR float64
	b9 = m.G0
	b = b9 - 3760
	m.G0 = b
	if 33030144 <= uint32(b+1712) {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ca-(b+1712)) < 131073 {
		goto e
	}
	Fn8678(m, b+1712)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
e:
	d = 0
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
	ah = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	gn = *(*float64)(unsafe.Add(a, uint32(l2)))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dz == 7 {
		goto y
	}
	e = ah
z:
	if e == 0 {
		f = ah
		goto A
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = cc
A:
	if f == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[57])))
	if int32(uint32(H)>>16) != f {
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ai = c + cd
	aj = H & 65535
	ak = aj << 3
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dA
	gp = *(*float64)(unsafe.Add(a, uint32(ai+ak+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gp
B:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bd
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dE
	Fn9881(m, b+1696, b+1232, b+1216)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	al = 0
	gq = *(*float64)(unsafe.Add(a, uint32(l2)))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dF == 7 {
		goto C
	}
	g = al
D:
	if g == 0 {
		h = al
		goto E
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = cg
E:
	if h == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[58])))
	if int32(uint32(I)>>16) != h {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	am = c + ch
	an = I & 65535
	ao = an << 3
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dG
	gr = *(*float64)(unsafe.Add(a, uint32(am+ao+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gr
F:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bg
	bh = 4635541022703616000
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bh
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bf
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dJ
	Fn9870(m, b+1520, b+1184, b+1168, b+1152)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dM
	ap = 0
	gs = *(*float64)(unsafe.Add(a, uint32(l2)))
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dN == 7 {
		goto G
	}
	i = ap
H:
	if i == 0 {
		j = ap
		goto I
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ck
I:
	if j == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[59])))
	if int32(uint32(J)>>16) != j {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aq = c + cl
	ar = J & 65535
	as = ar << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dO
	gt = *(*float64)(unsafe.Add(a, uint32(aq+as+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gt
J:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = X
	bj = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bj
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Y
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bj
	Fn9870(m, b+1520, b+1120, b+1104, b+1088)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bl
	bm = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bm
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bm
	Fn9906(m, b+1472, b+1072, b+1056)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(bn+-1) {
		goto K
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) != 1 {
		goto b
	}
L:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eE
	aD = 0
	gA = *(*float64)(unsafe.Add(a, uint32(l2)))
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eF == 7 {
		goto M
	}
	p = aD
N:
	if p == 0 {
		q = aD
		goto O
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cG
O:
	if q == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[60])))
	if int32(uint32(O)>>16) != q {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aE = c + cH
	aF = O & 65535
	aG = aF << 3
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eG
	gB = *(*float64)(unsafe.Add(a, uint32(aE+aG+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gB
P:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bx
	aH = 0
	gC = *(*float64)(unsafe.Add(a, uint32(l2)))
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eJ == 7 {
		goto Q
	}
	r = aH
R:
	if r == 0 {
		s = aH
		goto S
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cJ
S:
	if s == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[61])))
	if int32(uint32(P)>>16) != s {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aI = c + cK
	aJ = P & 65535
	aK = aJ << 3
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eK
	gD = *(*float64)(unsafe.Add(a, uint32(aI+aK+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gD
T:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bz
	Fn10157(m, b+1520, b+992, 3152, 3491736)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bC
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eP
	Fn9870(m, b+1520, b+976, b+960, b+944)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eS
	cO = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if cO == 0 {
		goto U
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eW
	Fn9166(m, b+1568, b+928, 141216, b+912, 3491808, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
V:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eY
	aL = 0
	gE = *(*float64)(unsafe.Add(a, uint32(l2)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eZ == 7 {
		goto W
	}
	t = aL
X:
	if t == 0 {
		u = aL
		goto Y
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cQ
Y:
	if u == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[62])))
	if int32(uint32(Q)>>16) != u {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aM = c + cR
	aN = Q & 65535
	aO = aN << 3
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e0
	gF = *(*float64)(unsafe.Add(a, uint32(aM+aO+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gF
Z:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Z
	bD = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bD
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e3
	Fn9870(m, b+1408, b+608, b+592, b+576)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(bF+-1) {
		goto aa
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto l
	}
m:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if c3 == 0 {
		goto ab
	}
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bI
	bJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bJ
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bJ
	Fn9166(m, b+1520, b+464, 149184, b+448, 3492096, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fq
ac:
	aT = 0
	gI = *(*float64)(unsafe.Add(a, uint32(l2)))
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fr == 7 {
		goto ad
	}
	x = aT
ae:
	if x == 0 {
		y = aT
		goto af
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = c5
af:
	if y == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[63])))
	if int32(uint32(S)>>16) != y {
		goto n
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aU = c + c6
	aV = S & 65535
	aW = aV << 3
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fs
	gJ = *(*float64)(unsafe.Add(a, uint32(aU+aW+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gJ
ag:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bL
	bM = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bM
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bK
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fv
	Fn9870(m, b+1520, b+416, b+400, b+384)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fy
	aX = 0
	gK = *(*float64)(unsafe.Add(a, uint32(l2)))
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fz == 7 {
		goto ah
	}
	z = aX
ai:
	if z == 0 {
		A = aX
		goto aj
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = c9
aj:
	if A == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[64])))
	if int32(uint32(T)>>16) != A {
		goto o
	}
	da = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aY = c + da
	aZ = T & 65535
	a0 = aZ << 3
	fA = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fA
	gL = *(*float64)(unsafe.Add(a, uint32(aY+a0+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gL
ak:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ab
	bO = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bO
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fD
	Fn9870(m, b+1344, b+352, b+336, b+320)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(bQ+-1) {
		goto al
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto p
	}
c:
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bT
	bU = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bU
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bT
	Fn9906(m, b+1296, b+192, b+176)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(bV+-1) {
		goto am
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto q
	}
d:
	a9 = 0
	gQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gf == 7 {
		goto an
	}
	F = a9
ao:
	if F == 0 {
		G = a9
		goto ap
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = ds
ap:
	if G == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[65])))
	if int32(uint32(W)>>16) != G {
		goto r
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	ba = c + dt
	bb = W & 65535
	bc = bb << 3
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gg
	gR = *(*float64)(unsafe.Add(a, uint32(ba+bc+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gR
s:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ag
	bY = 4682218589837590528
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gm
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	dv = m.ExcPending
	if dv == 0 {
		m.G0 = b + 3760
		return
	}
a:
	return
y:
	e = base.I32_trunc_sat_f64_u(gn)
	goto z
f:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dC
	Fn9162(m, b+1520, b+1248, 244960, 3490944)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto B
C:
	g = base.I32_trunc_sat_f64_u(gq)
	goto D
g:
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dI
	Fn9162(m, b+1520, b+1200, 268080, 3491016)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto F
G:
	i = base.I32_trunc_sat_f64_u(gs)
	goto H
h:
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dQ
	Fn9162(m, b+1520, b+1136, 268080, 3491088)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto J
aq:
	Fn10017(m, 42, 96824)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn10017(m, 42, 96824)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 42, 96824)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dY
	at = 0
	gu = *(*float64)(unsafe.Add(a, uint32(l2)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dZ == 7 {
		goto at
	}
	k = at
au:
	if k == 0 {
		l = at
		goto av
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cq
av:
	if l == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[66])))
	if int32(uint32(K)>>16) != l {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	au = c + cr
	av = K & 65535
	aw = av << 3
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d0
	gv = *(*float64)(unsafe.Add(a, uint32(au+aw+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gv
aw:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bp
	bq = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bq
	b2 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = b2
	L = c + l1
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(ax)
	ay = c + ax
	br = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+1232)))
	gw = *(*float64)(unsafe.Add(a, uint32(ay)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = br
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d3
	Fn10157(m, b+1584, b+880, 303152, 3491232)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d5
	az = 0
	gx = *(*float64)(unsafe.Add(a, uint32(l2)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d6 == 7 {
		goto ax
	}
	n = az
ay:
	if n == 0 {
		o = az
		goto az
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cu
az:
	if o == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[67])))
	if int32(uint32(N)>>16) != o {
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aA = c + cv
	aB = N & 65535
	aC = aB << 3
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d7
	gy = *(*float64)(unsafe.Add(a, uint32(aA+aC+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gy
aA:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bs
	Fn10157(m, b+1536, b+848, 262944, 3491376)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ec
	Fn9876(m, b+1520, b+832, b+816, b+800, b+784)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	gz = *(*float64)(unsafe.Add(a, uint32(L)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = b2
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bu
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ek
	Fn10157(m, b+1632, b+768, 376, 3491448)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = em
	Fn8763(m, b+1440, b+752)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bv
	bw = 4688513293906608128
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bv
	en = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eq
	Fn9218(m, b+1616, b+736, b+720, b+704)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eu
	Fn9881(m, b+1600, b+688, b+672)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if cD == 0 {
		goto aB
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ey
	Fn9166(m, b+1520, b+656, 141216, b+640, 3491520, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eA
	goto V
K:
	if bn == 0 {
		goto b
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dW
	cp = Fn10003(m, b+1040)
	a = m.M
	if cp != 0 {
		goto L
	}
	goto b
at:
	k = base.I32_trunc_sat_f64_u(gu)
	goto au
t:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d2
	Fn9162(m, b+1520, b+896, 245448, 3491160)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto aw
ax:
	n = base.I32_trunc_sat_f64_u(gx)
	goto ay
u:
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d9
	Fn9162(m, b+1520, b+864, 245536, 3491304)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto aA
aB:
	Fn10017(m, 42, 96824)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	p = base.I32_trunc_sat_f64_u(gA)
	goto N
i:
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eI
	Fn9162(m, b+1520, b+1024, 244248, 3491592)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto P
Q:
	r = base.I32_trunc_sat_f64_u(gC)
	goto R
j:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eM
	Fn9162(m, b+1520, b+1008, 245536, 3491664)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto T
W:
	t = base.I32_trunc_sat_f64_u(gE)
	goto X
k:
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e2
	Fn9162(m, b+1520, b+624, 264544, 3491880)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto Z
l:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e8
	aP = 0
	gG = *(*float64)(unsafe.Add(a, uint32(l2)))
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e9 == 7 {
		goto aC
	}
	v = aP
aD:
	if v == 0 {
		w = aP
		goto aE
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cV
aE:
	if w == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[68])))
	if int32(uint32(R)>>16) != w {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aQ = c + cW
	aR = R & 65535
	aS = aR << 3
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fa
	gH = *(*float64)(unsafe.Add(a, uint32(aQ+aS+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gH
aF:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bG
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fe
	Fn9881(m, b+1520, b+528, b+512)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fg
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if cZ == 0 {
		goto as
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fk
	Fn9166(m, b+1520, b+496, 149184, b+480, 3492024, 1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fm
	goto ac
aa:
	if bF == 0 {
		goto m
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e6
	cU = Fn10003(m, b+560)
	a = m.M
	if cU == 0 {
		goto m
	}
	goto l
aC:
	v = base.I32_trunc_sat_f64_u(gG)
	goto aD
v:
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fc
	Fn9162(m, b+1520, b+544, 305568, 3491952)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aF
ad:
	x = base.I32_trunc_sat_f64_u(gI)
	goto ae
n:
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fu
	Fn9162(m, b+1520, b+432, 268080, 3492168)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto ag
ah:
	z = base.I32_trunc_sat_f64_u(gK)
	goto ai
o:
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fC
	Fn9162(m, b+1520, b+368, 264544, 3492240)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto ak
p:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fK
	a1 = 0
	gM = *(*float64)(unsafe.Add(a, uint32(l2)))
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fL == 7 {
		goto aG
	}
	B = a1
aH:
	if B == 0 {
		C = a1
		goto aI
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = de
aI:
	if C == 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[69])))
	if int32(uint32(U)>>16) != C {
		goto w
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	a2 = c + df
	a3 = U & 65535
	a4 = a3 << 3
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fM
	gN = *(*float64)(unsafe.Add(a, uint32(a2+a4+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gN
aJ:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ad
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bR
	bS = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fP
	Fn9870(m, b+1520, b+272, b+256, b+240)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fS
	di = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if di == 0 {
		goto ar
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fW
	Fn9166(m, b+1552, b+224, 175952, b+208, 3492384, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto c
al:
	if bQ == 0 {
		goto c
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fG
	dd = Fn10003(m, b+304)
	a = m.M
	if dd == 0 {
		goto c
	}
	goto p
aG:
	B = base.I32_trunc_sat_f64_u(gM)
	goto aH
w:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fO
	Fn9162(m, b+1520, b+288, 305600, 3492312)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aJ
q:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f2
	a5 = 0
	gO = *(*float64)(unsafe.Add(a, uint32(l2)))
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f3 == 7 {
		goto aK
	}
	D = a5
aL:
	if D == 0 {
		E = a5
		goto aM
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = dm
aM:
	if E == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[70])))
	if int32(uint32(V)>>16) != E {
		goto x
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	a6 = c + dn
	a7 = V & 65535
	a8 = a7 << 3
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f4
	gP = *(*float64)(unsafe.Add(a, uint32(a6+a8+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gP
aN:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f8
	Fn9881(m, b+1648, b+128, b+112)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if dq == 0 {
		goto aq
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gc
	Fn9166(m, b+1520, b+96, 127936, b+80, 3492528, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ge
	goto d
am:
	if bV == 0 {
		goto d
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f0
	dl = Fn10003(m, b+160)
	a = m.M
	if dl == 0 {
		goto d
	}
	goto q
aK:
	D = base.I32_trunc_sat_f64_u(gO)
	goto aL
x:
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f6
	Fn9162(m, b+1520, b+144, 305624, 3492456)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto aN
an:
	F = base.I32_trunc_sat_f64_u(gQ)
	goto ao
r:
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gi
	Fn9162(m, b+1520, b+64, 245008, 3492600)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto s
	goto s
}
