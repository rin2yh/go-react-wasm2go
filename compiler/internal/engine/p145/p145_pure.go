package p145

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p144"
	"unsafe"
)

func Fn1486(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cC, b, cD, cE, ay, c, h, cF, i, P, cG, az, aA, aB, cH, cI int32
	var cJ, cK, aC, j, cL, k, Q, cM, aD, aE, aF, cN, cO, cP, R, l int32
	var cQ, aG, n, cR, o, S, cS, aH, aI, aJ, cT, cU, cV, aK, p, cW int32
	var q, T, cX, aL, aM, aN, cY, cZ, aO, r, c0, s, U, c1, aP, aQ int32
	var aR, c2, aS, c3, c4, c5, aT, t, c6, u, V, c7, aU, aV, aW, c8 int32
	var c9, da, db, dc, dd, aX, v, de, w, W, df, aY, aZ, a0, dg, dh int32
	var di, dj, dk, dl, a1, x, dm, y, X, dn, a2, a3, a4, do, dp, a5 int32
	var z, dq, A, Y, dr, a6, a7, a8, ds, dt, a9, B, du, C, Z, dv int32
	var ba, bb, bc, dw, bd, dx, dy, dz, be, D, dA, E, aa, dB, bf, bg int32
	var bh, dC, dD, dE, dF, dG, dH, dI, dJ, bi, F, dK, G, ab, dL, bj int32
	var bk, bl, dM, bm, bn, H, dN, I, ac, dO, bo, bp, bq, dP, dQ, dR int32
	var br, J, dS, K, ad, dT, bs, bt, bu, dU, dV, dW, dX, dY, dZ, bv int32
	var d0, d1, d2, bw, ae, af, ag int32
	var d, d3, d4, d5, d6, ah, d7, d8, d9, ea, f, bx, eb, ec, ed, ee int64
	var ef, eg, by, bz, ai, eh, ei, ej, ek, el, em, en, bA, bB, aj, eo int64
	var ep, eq, er, es, et, eu, bC, bD, ev, ew, ex, ey, ez, eA, bE, eB int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, ak, eK, eL, eM, eN, eO, eP, al int64
	var am, eQ, eR, eS, eT, eU, eV, bF, eW, eX, eY, eZ, e0, e1, bG, bH int64
	var bI, bJ, e2, e3, e4, e5, bK, e6, e7, e8, e9, fa, fb, fc, fd, bL int64
	var fe, ff, fg, fh, fi, bM, bN, fj, fk, bO, fl, fm, fn, fo, fp, fq int64
	var bP, bQ, fr, fs, ft, fu, fv, fw, fx, fy, an, ao, bR, bS, fz, fA int64
	var fB, fC, fD, fE, fF, fG, bT, fH, fI, fJ, fK, fL, fM, ap, fN, fO int64
	var fP, fQ, fR, bU, bV, fS, fT, bW, fU, fV, bX, fW, fX, bY, bZ, fY int64
	var fZ, b0, f0, f1, b1, f2, f3, f4, f5, f6, f7, g, b2, f8, f9, ga int64
	var gb, aq, ar, b3, b4, gc, gd, b5, ge, gf, gg, gh, gi, gj, gk, gl int64
	var gm, gn, gp, b6, gq, gr, b7, gs, gt, gu, gv, gw, b8, gx, gy, b9 int64
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, L, as, gK, gL int64
	var gM, gN, gO, e, ca, cb, gP, gQ, cc, cd, gR, gS, ce, cf, gT, gU float64
	var gV, gW, at, gX, cg, gY, gZ, ch, ci, cj, ck, g0, g1, cl, cm, g2 float64
	var g3, g4, g5, g6, g7, au, g8, cn, co, cp, g9, ha, cq, cr, cs, ct float64
	var cu, cv, cw, cx, hb, hc, hd, he, hf, cy, cz, hg, hh, hi, hj, av float64
	var cA, N, aw, O, ax, cB float64
	_ = cQ
	cC = m.G0
	b = cC - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1552) {
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cD-(b+1552)) < 131073 {
		goto q
	}
	Fn8678(m, b+1552)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	ay = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	gM = *(*float64)(unsafe.Add(a, uint32(l2)))
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d3 == 7 {
		goto U
	}
	h = ay
V:
	if h == 0 {
		i = ay
		goto W
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = cF
W:
	if i == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[2])))
	if int32(uint32(P)>>16) != i {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	az = c + cG
	aA = P & 65535
	aB = aA << 3
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = d4
	gN = *(*float64)(unsafe.Add(a, uint32(az+aB+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gN
X:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ah
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d7
	if ah == 0 {
		goto s
	}
	if ah != 7 {
		goto Y
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.I32_trunc_sat_f64_u(gO) == 0 {
		goto s
	}
Y:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d9
	Fn10157(m, b+1520, b+1120, 97528, 3456096)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ea
	f = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f
	e = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn1472(m, b+3600, b+1104)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if 1 < uint64(bx+-1) {
		goto Z
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto t
	}
u:
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bM
	bN = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bN
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bM
	Fn9906(m, b+1280, b+624, b+608)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(bO+-1) {
		goto aa
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto b
	}
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 3616
	return
a:
	return
U:
	h = base.I32_trunc_sat_f64_u(gM)
	goto V
r:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d6
	Fn9162(m, b+3600, b+1136, 245536, 3456024)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto X
b:
	a1 = 0
	g2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fn == 7 {
		goto ab
	}
	x = a1
ac:
	if x == 0 {
		y = a1
		goto ad
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dm
ad:
	if y == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[3])))
	if int32(uint32(X)>>16) != y {
		goto w
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	a2 = c + dn
	a3 = X & 65535
	a4 = a3 << 3
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fo
	g3 = *(*float64)(unsafe.Add(a, uint32(a2+a4+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = g3
ae:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bP
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fs
	Fn9881(m, b+1408, b+560, b+544)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fu
	a5 = 0
	g4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fv == 7 {
		goto af
	}
	z = a5
ag:
	if z == 0 {
		A = a5
		goto ah
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dq
ah:
	if A == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[4])))
	if int32(uint32(Y)>>16) != A {
		goto x
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	a6 = c + dr
	a7 = Y & 65535
	a8 = a7 << 3
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fw
	g5 = *(*float64)(unsafe.Add(a, uint32(a6+a8+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = g5
ai:
	an = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ao
	bR = 4687774422092742656
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bR
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bS
	Fn9876(m, b+1392, b+512, b+496, b+480, b+464)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	a9 = 0
	g6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fD == 7 {
		goto aj
	}
	B = a9
ak:
	if B == 0 {
		C = a9
		goto al
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = du
al:
	if C == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[5])))
	if int32(uint32(Z)>>16) != C {
		goto y
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	ba = c + dv
	bb = Z & 65535
	bc = bb << 3
	fE = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fE
	g7 = *(*float64)(unsafe.Add(a, uint32(ba+bc+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = g7
am:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bT
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fH
	if base.I32_wrap_i64(bT) != 195 {
		goto g
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if fI != 1 {
		goto g
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.F64_ge(au, float64(0)) == 0 {
		goto g
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bd = c + base.I32_trunc_sat_f64_u(g8)
	dx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if base.F64_lt(au, base.F64_convert_i32_s(dx)) == 0 {
		goto g
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bd+base.I32_trunc_sat_f64_u(au))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	cn = base.F64_convert_i32_u(dy)
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = cn
	cp = cn
an:
	if base.F64_ne(cp, float64(44)) != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
s:
	Fn10017(m, 42, 96968)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if f != 1 {
		goto ao
	}
	if base.F64_eq(e, float64(96)) != 0 {
		goto z
	}
ap:
	if base.F64_eq(e, float64(101)) != 0 {
		goto e
	}
	if base.F64_eq(e, float64(131)) != 0 {
		goto h
	}
	if base.F64_eq(e, float64(130)) != 0 {
		goto h
	}
	goto b
Z:
	if bx == 0 {
		goto u
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ec
	cK = Fn10003(m, b+1088)
	a = m.M
	if cK == 0 {
		goto u
	}
	goto t
h:
	aG = 0
	gR = *(*float64)(unsafe.Add(a, uint32(l2)))
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ek == 7 {
		goto aq
	}
	n = aG
ar:
	if n == 0 {
		o = aG
		goto as
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cR
as:
	if o == 0 {
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[6])))
	if int32(uint32(S)>>16) != o {
		goto A
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aH = c + cS
	aI = S & 65535
	aJ = aI << 3
	el = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = el
	gS = *(*float64)(unsafe.Add(a, uint32(aH+aJ+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gS
at:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bA
	Fn10157(m, b+3600, b+1008, 263592, 3456384)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aj
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eo
	if 1 < uint64(aj+-1) {
		goto au
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto b
	}
B:
	aK = 0
	gT = *(*float64)(unsafe.Add(a, uint32(l2)))
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if er == 7 {
		goto av
	}
	p = aK
aw:
	if p == 0 {
		q = aK
		goto ax
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cW
ax:
	if q == 0 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[7])))
	if int32(uint32(T)>>16) != q {
		goto C
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aL = c + cX
	aM = T & 65535
	aN = aM << 3
	es = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = es
	gU = *(*float64)(unsafe.Add(a, uint32(aL+aN+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gU
ay:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bC
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ew
	Fn9881(m, b+1504, b+960, b+944)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aO = 0
	gV = *(*float64)(unsafe.Add(a, uint32(l2)))
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ex == 7 {
		goto az
	}
	r = aO
aA:
	if r == 0 {
		s = aO
		goto aB
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = c0
aB:
	if s == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[8])))
	if int32(uint32(U)>>16) != s {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aP = c + c1
	aQ = U & 65535
	aR = aQ << 3
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ey
	gW = *(*float64)(unsafe.Add(a, uint32(aP+aR+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gW
aC:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bE
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eB
	if base.I32_wrap_i64(bE) != 195 {
		goto i
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if eC != 1 {
		goto i
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_ge(at, float64(0)) == 0 {
		goto i
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aS = c + base.I32_trunc_sat_f64_u(gX)
	c3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if base.F64_lt(at, base.F64_convert_i32_s(c3)) == 0 {
		goto i
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(at))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(c4)
aD:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eJ
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ak
	cg = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if ak != 1 {
		goto aE
	}
	if base.F64_ne(cg, float64(123)) != 0 {
		goto n
	}
j:
	aX = 0
	g0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e8 == 7 {
		goto aF
	}
	v = aX
aG:
	if v == 0 {
		w = aX
		goto aH
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = de
aH:
	if w == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[9])))
	if int32(uint32(W)>>16) != w {
		goto E
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aY = c + df
	aZ = W & 65535
	a0 = aZ << 3
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = e9
	g1 = *(*float64)(unsafe.Add(a, uint32(aY+a0+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = g1
aI:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fd
	dh = Fn10115(m, 295768)
	a = m.M
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(dh)
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fg
	Fn9870(m, b+3600, b+672, b+656, b+640)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
F:
	if l != 1 {
		goto aJ
	}
	if R == 131 {
		goto h
	}
aJ:
	if l != 1 {
		goto b
	}
	if R != 130 {
		goto b
	}
	goto h
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
o:
	R = base.I32_trunc_sat_f64_u(e)
	l = base.I32_wrap_i64(f)
	cQ = base.B2i32(l != 1)
	if l != 1 {
		goto F
	}
	if R != 101 {
		goto F
	}
	goto e
z:
	aC = 0
	gP = *(*float64)(unsafe.Add(a, uint32(l2)))
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ed == 7 {
		goto aK
	}
	j = aC
aL:
	if j == 0 {
		k = aC
		goto aM
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = cL
aM:
	if k == 0 {
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[10])))
	if int32(uint32(Q)>>16) != k {
		goto G
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aD = c + cM
	aE = Q & 65535
	aF = aE << 3
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ee
	gQ = *(*float64)(unsafe.Add(a, uint32(aD+aF+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gQ
aN:
	by = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = by
	Fn10157(m, b+3600, b+1056, 263592, 3456240)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ai
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eh
	if 1 < uint64(ai+-1) {
		goto aO
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto H
	}
	goto e
ao:
	if base.I32_wrap_i64(f) != 1 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(e) != 96 {
		goto o
	}
	goto z
aK:
	j = base.I32_trunc_sat_f64_u(gP)
	goto aL
G:
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eg
	Fn9162(m, b+3600, b+1072, 245536, 3456168)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aN
H:
	if f != 1 {
		goto o
	}
	goto ap
aO:
	if ai == 0 {
		goto e
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ej
	cP = Fn10003(m, b+1040)
	a = m.M
	if cP == 0 {
		goto e
	}
	goto H
aq:
	n = base.I32_trunc_sat_f64_u(gR)
	goto ar
A:
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = en
	Fn9162(m, b+3600, b+1024, 245536, 3456312)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto at
au:
	if aj == 0 {
		goto B
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eq
	cV = Fn10003(m, b+992)
	a = m.M
	if cV != 0 {
		goto b
	}
	goto B
av:
	p = base.I32_trunc_sat_f64_u(gT)
	goto aw
C:
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eu
	Fn9162(m, b+3600, b+976, 264744, 3456456)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto ay
az:
	r = base.I32_trunc_sat_f64_u(gV)
	goto aA
D:
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eA
	Fn9162(m, b+3600, b+928, 45304, 3456528)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto aC
i:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eG
	Fn9869(m, b+3600, b+912, b+896)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eI
	goto aD
n:
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eL
	aT = 0
	gY = *(*float64)(unsafe.Add(a, uint32(l2)))
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eM == 7 {
		goto aP
	}
	t = aT
aQ:
	if t == 0 {
		u = aT
		goto aR
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = c6
aR:
	if u == 0 {
		goto I
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[11])))
	if int32(uint32(V)>>16) != u {
		goto I
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aU = c + c7
	aV = V & 65535
	aW = aV << 3
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eN
	gZ = *(*float64)(unsafe.Add(a, uint32(aU+aW+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gZ
aS:
	al = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = al
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eV
	Fn9876(m, b+1328, b+864, b+848, b+832, b+816)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(bF+-1) {
		goto aT
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) != 1 {
		goto b
	}
aU:
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e1
	Fn10155(m, b+1440, b+784, 267848, 3456672, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bG = 4687774422092742656
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bJ
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e2
	Fn9876(m, b+1312, b+768, b+752, b+736, b+720)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(bK+-1) {
		goto aV
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto b
	}
	goto j
aE:
	if base.I32_wrap_i64(ak) != 1 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(cg) == 123 {
		goto j
	}
	goto n
aP:
	t = base.I32_trunc_sat_f64_u(gY)
	goto aQ
I:
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eP
	Fn9162(m, b+3600, b+880, 293528, 3456600)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto aS
aT:
	if bF == 0 {
		goto b
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eX
	da = Fn10003(m, b+800)
	a = m.M
	if da == 0 {
		goto b
	}
	goto aU
aV:
	if bK == 0 {
		goto j
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e7
	dd = Fn10003(m, b+704)
	a = m.M
	if dd != 0 {
		goto b
	}
	goto j
aF:
	v = base.I32_trunc_sat_f64_u(g0)
	goto aG
E:
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fb
	Fn9162(m, b+3600, b+688, 266632, 3456744)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aI
aa:
	if bO == 0 {
		goto v
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fm
	dl = Fn10003(m, b+592)
	a = m.M
	if dl != 0 {
		goto b
	}
	goto v
ab:
	x = base.I32_trunc_sat_f64_u(g2)
	goto ac
w:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fq
	Fn9162(m, b+3600, b+576, 264744, 3456816)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto ae
af:
	z = base.I32_trunc_sat_f64_u(g4)
	goto ag
x:
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fy
	Fn9162(m, b+3600, b+528, 267848, 3456888)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto ai
aj:
	B = base.I32_trunc_sat_f64_u(g6)
	goto ak
y:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fG
	Fn9162(m, b+3600, b+448, 45304, 3456960)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto am
c:
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bY
	bZ = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bZ
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bY
	Fn9906(m, b+1232, b+320, b+304)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(b0+-1) {
		goto aW
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto J
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
l:
	be = 0
	g9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fO == 7 {
		goto aX
	}
	D = be
aY:
	if D == 0 {
		E = be
		goto aZ
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = dA
aZ:
	if E == 0 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[12])))
	if int32(uint32(aa)>>16) != E {
		goto K
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bf = c + dB
	bg = aa & 65535
	bh = bg << 3
	fP = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fP
	ha = *(*float64)(unsafe.Add(a, uint32(bf+bh+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = ha
a0:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bU
	Fn10157(m, b+1456, b+384, 97528, 3457104)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fT
	Fn1472(m, b+3600, b+368)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if 1 < uint64(bW+-1) {
		goto a1
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto L
	}
	goto c
a2:
	if base.I32_wrap_i64(ap) != 1 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(co) == 44 {
		goto m
	}
	goto l
g:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fM
	Fn9869(m, b+3600, b+432, b+416)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ap
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fN
	co = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if ap != 1 {
		goto a2
	}
	cp = co
	goto an
aX:
	D = base.I32_trunc_sat_f64_u(g9)
	goto aY
K:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fR
	Fn9162(m, b+3600, b+400, 245536, 3457032)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto a0
L:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(bX+-1) {
		goto a3
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) != 1 {
		goto c
	}
	goto m
a1:
	if bW == 0 {
		goto c
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fV
	dF = Fn10003(m, b+352)
	a = m.M
	if dF == 0 {
		goto c
	}
	goto L
a3:
	if bX == 0 {
		goto c
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fX
	dG = Fn10003(m, b+336)
	a = m.M
	if dG == 0 {
		goto c
	}
	goto m
J:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(b1+-1) {
		goto a4
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) != 1 {
		goto f
	}
a5:
	bi = 0
	hb = *(*float64)(unsafe.Add(a, uint32(l2)))
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f4 == 7 {
		goto a6
	}
	F = bi
a7:
	if F == 0 {
		G = bi
		goto a8
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = dK
a8:
	if G == 0 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[13])))
	if int32(uint32(ab)>>16) != G {
		goto M
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bj = c + dL
	bk = ab & 65535
	bl = bk << 3
	f5 = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = f5
	hc = *(*float64)(unsafe.Add(a, uint32(bj+bl+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = hc
a9:
	g = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = g
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g
	if g == 0 {
		goto N
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bm = base.I32_trunc_sat_f64_u(hd)
	if g != 7 {
		goto ba
	}
	if bm == 0 {
		goto N
	}
ba:
	bn = 0
	he = *(*float64)(unsafe.Add(a, uint32(l2)))
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f8 == 7 {
		goto bb
	}
	H = bn
bc:
	if H == 0 {
		I = bn
		goto bd
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = dN
bd:
	if I == 0 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[14])))
	if int32(uint32(ac)>>16) != I {
		goto O
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bo = c + dO
	bp = ac & 65535
	bq = bp << 3
	f9 = int64(*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = f9
	hf = *(*float64)(unsafe.Add(a, uint32(bo+bq+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = hf
be:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aq
	b3 = 4688823493624594432
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gc
	Fn9870(m, b+1200, b+224, b+208, b+192)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(b5+-1) {
		goto bf
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto P
	}
Q:
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gv
	Fn10155(m, b+1360, b+112, 264872, 3457392, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if gw != 1 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	hj = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_add(hj, float64(4))
p:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gB
	Fn9870(m, b+1424, b+64, b+48, b+32)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if base.I32_wrap_i64(g) != 195 {
		goto k
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if gF != 1 {
		goto k
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	if base.F64_ge(av, float64(0)) == 0 {
		goto k
	}
	bv = c + bm
	d0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if base.F64_lt(av, base.F64_convert_i32_s(d0)) == 0 {
		goto k
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bv+base.I32_trunc_sat_f64_u(av))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	cA = base.F64_convert_i32_u(d1)
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = cA
	aw = cA
bh:
	ae = base.F64_eq(aw, float64(34))
	af = 1
	as = 1
	O = aw
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 2
	ax = base.F64_convert_i32_u(ae)
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = ax
	cB = float64(0)
	if base.F64_gt(ax, cB)|base.F64_lt(ax, cB) != 0 {
		goto bi
	}
	if af == 0 {
		goto bj
	}
	ag = base.F64_eq(O, float64(39))
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(ag)
bi:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gL
	goto d
aW:
	if b0 == 0 {
		goto f
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f1
	dI = Fn10003(m, b+288)
	a = m.M
	if dI == 0 {
		goto f
	}
	goto J
a4:
	if b1 == 0 {
		goto f
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f3
	dJ = Fn10003(m, b+272)
	a = m.M
	if dJ == 0 {
		goto f
	}
	goto a5
a6:
	F = base.I32_trunc_sat_f64_u(hb)
	goto a7
M:
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f7
	Fn9162(m, b+3600, b+256, 45304, 3457176)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto a9
N:
	Fn10017(m, 42, 97192)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	H = base.I32_trunc_sat_f64_u(he)
	goto bc
O:
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gb
	Fn9162(m, b+3600, b+240, 245184, 3457248)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto be
P:
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gh
	br = 0
	hg = *(*float64)(unsafe.Add(a, uint32(l2)))
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gi == 7 {
		goto bk
	}
	J = br
bl:
	if J == 0 {
		K = br
		goto bm
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = dS
bm:
	if K == 0 {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[15])))
	if int32(uint32(ad)>>16) != K {
		goto T
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bs = c + dT
	bt = ad & 65535
	bu = bt << 3
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = gj
	hh = *(*float64)(unsafe.Add(a, uint32(bs+bu+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = hh
bn:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if gp != 1 {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	hi = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_add(hi, float64(4))
	goto p
bf:
	if b5 == 0 {
		goto Q
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gf
	dR = Fn10003(m, b+176)
	a = m.M
	if dR == 0 {
		goto Q
	}
	goto P
bk:
	J = base.I32_trunc_sat_f64_u(hg)
	goto bl
T:
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gl
	Fn9162(m, b+3600, b+160, 264768, 3457320)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto bn
bo:
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b6
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gr
	b7 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b6
	Fn9558(m, b+1344, b+144, b+128)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto p
bg:
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b8
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gy
	b9 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	Fn9558(m, b+1344, b+96, b+80)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto p
bp:
	bw = 0
	if base.I32_wrap_i64(L) == 1 {
		goto bq
	}
	ae = 0
	af = bw
	as = L
	O = N
	goto R
k:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gJ
	Fn9869(m, b+1376, b+16, b)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	L = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if L != 1 {
		goto bp
	}
	aw = N
	goto bh
bq:
	ae = base.B2i32(base.I32_trunc_sat_f64_u(N) == 34)
	af = bw
	as = L
	O = N
	goto R
bj:
	if base.I32_wrap_i64(as) != 1 {
		ag = 0
		goto S
	}
	ag = base.B2i32(base.I32_trunc_sat_f64_u(O) == 39)
	goto S
}
func Fn1899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aj, b, ak, al, am, an, v, c, e, ao, f, n, ap, w, x, y int32
	var aq, ar, z, g, as, h, o, at, A, B, C, au, av, D, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, E, i, aF, j, p, aG, F, G, H int32
	var aH, aI, aJ, I, k, aK, l, q, aL, J, K, L, aM, aN, aO int32
	var d, N, aP, aQ, aR, aS, aT, aU, O, P, aV, aW, aX, aY, aZ, a0 int64
	var Q, R, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, r, s, S, T int64
	var bb, bc, U, bd, be, bf, V, bg, bh, bi, bj, W, X, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, Y, Z, bu, bv, bw, bx, by, bz, bA int64
	var bB, aa, ab, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, ac, ad, bM int64
	var bN, bO, bP, ae, af, bQ, bR, bS, bT, bU, bV, t, u, bW, bX, bY int64
	var bZ, b0, b1, ag int64
	var b2, b3, b4, b5, b6, b7, ah, ai, b8, b9, ca, cb float64
	aj = m.G0
	b = aj - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ak-(b+816)) < 131073 {
		goto b
	}
	Fn8678(m, b+816)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if N == d {
		goto c
	}
	if N != 7 {
		goto k
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(b2) == 0 {
		goto c
	}
k:
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	Fn10157(m, b+784, b+576, 127936, 3850944)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aU
	Fn10157(m, b+672, b+560, 170264, 3851016)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aW
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aX == 7 {
		goto l
	}
	e = v
m:
	if e == 0 {
		f = v
		goto n
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ao
n:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[16])))
	if int32(uint32(n)>>16) != f {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	w = c + ap
	x = n & 65535
	y = x << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aY
	b4 = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b4
o:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	Fn9870(m, b+672, b+528, b+512, b+496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	z = 0
	b5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a7 == 7 {
		goto p
	}
	g = z
q:
	if g == 0 {
		h = z
		goto r
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = as
r:
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[17])))
	if int32(uint32(o)>>16) != h {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	A = c + at
	B = o & 65535
	C = B << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a8
	b6 = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b6
s:
	r = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	S = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = s
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	Fn9870(m, b+672, b+464, b+448, b+432)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	D = c + l1
	b7 = *(*float64)(unsafe.Add(a, uint32(D)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = b7
	U = int64(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	bd = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	Fn10157(m, b+736, b+416, 445128, 3851232)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if ax != 6 {
		goto t
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	Fn8778(m, b+640, b+304)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(V+-1) {
		goto u
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto f
	}
g:
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	ab = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	bC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bE
	Fn9876(m, b+672, b+176, b+160, b+144, b+128)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
h:
	E = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bI == 7 {
		goto v
	}
	i = E
w:
	if i == 0 {
		j = E
		goto x
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aF
x:
	if j == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[18])))
	if int32(uint32(p)>>16) != j {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	F = c + aG
	G = p & 65535
	H = G << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bJ
	b9 = *(*float64)(unsafe.Add(a, uint32(F+H+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b9
y:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	Fn9881(m, b+672, b+96, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	Fn10157(m, b+672, b+64, 127912, 3851448)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ae
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	I = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l3)))
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bS == 7 {
		goto z
	}
	k = I
A:
	if k == 0 {
		l = I
		goto B
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aK
B:
	if l == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[19])))
	if int32(uint32(q)>>16) != l {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	J = c + aL
	K = q & 65535
	L = K << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bT
	cb = *(*float64)(unsafe.Add(a, uint32(J+L+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cb
C:
	t = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	Fn9870(m, b+672, b+32, b+16, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO == 0 {
		goto D
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
E:
	m.G0 = b + 2864
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = base.I32_trunc_sat_f64_u(b3)
	goto m
d:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	Fn9162(m, b+672, b+544, 443768, 3851088)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto o
p:
	g = base.I32_trunc_sat_f64_u(b5)
	goto q
e:
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	Fn9162(m, b+672, b+480, 444056, 3851160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto s
t:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bt
	Fn10157(m, b+688, b+400, 96720, 6220608)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	Z = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Z
	bu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	Fn9933(m, b+672, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto h
f:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	Fn10157(m, b+720, b+272, 96720, 3851304)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = W
	X = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Fn9933(m, b+672, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto h
u:
	if V == 0 {
		goto g
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	ay = Fn10003(m, b+288)
	a = m.M
	if ay == 0 {
		goto g
	}
	goto f
v:
	i = base.I32_trunc_sat_f64_u(b8)
	goto w
i:
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	Fn9162(m, b+672, b+112, 444040, 3851376)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto y
z:
	k = base.I32_trunc_sat_f64_u(ca)
	goto A
j:
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	Fn9162(m, b+672, b+48, 443768, 3851520)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto C
D:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto E
}
func Fn4923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bV, b, bW, bX, Z, c, i, bY, j, G, bZ, aa, ab, ac, b0, b1 int32
	var b2, b3, b4, b5, ad, ae, b6, b7, af, ag, b8, b9, ah, k, l, ai int32
	var aj, ca, n, f, ak, cb, cc, cd, al, ce, cf, am, o, cg, p, H int32
	var ch, an, ao, ap, ci, cj, ck, cl, aq, cm, cn, ar, q, co, r, I int32
	var cp, as, at, au, cq, cr, cs, av, aw, ct, cu, ax, ay, cv, cw, s int32
	var t, az, cx, cy, cz, aA, cA, cB, cC, cD, cE, J, cF, u, aB, aC int32
	var cG, aD, K, cH, cI, aE, aF, cJ, aG, L, cK, cL, aH, v, cM, w int32
	var N, cN, aI, aJ, aK, cO, aL, aM, cP, cQ, aN, x, cR, y, O, cS int32
	var aO, aP, aQ, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, aR, z, c8, A, P, c9, aS, aT, aU, da, db, dc, dd, de int32
	var Q, df, dg, aV, dh, aW, R, di, dj, g, dk, dl, dm int32
	var d, dn, do, dp, dq, S, dr, ds, dt, du, dv, dw, dx, dy, e, aX int64
	var aY, aZ, dz, dA, a0, a1, dB, a2, B, a3, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, a4, a5, dK, dL, dM, T, U, dN, dO, C, D, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, a6, a7, a8, dX, E, a9, ba, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, bb, d8, bc, bd, d9, ea, V, eb, ec, be int64
	var bf, ed, ee, bg, bh, ef, eg, eh, ei, ej, ek, el, bi, bj, em, en int64
	var eo, bk, ep, eq, er, bl, bm, bn, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, bo, bp, bq, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int64
	var br, bs, eN, bt, bu, eO, eP, eQ, eR, eS, eT, eU, eV, bv, eW, eX int64
	var bw, bx, eY, by, bz, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int64
	var fa, fb, fc, fd, fe, bA, bB, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, bC, fq, bD, fr, fs, bE, ft, fu, bF, bG, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, bH, bI, fV, fW, W, fX, bJ, fY, fZ, bK int64
	var f0, f1, f2, f3, f4, f5, f6, f7, bL, f8, X, bM, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, gi, gj, gk, bN int64
	var gl, gm, gn, h, bO, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz float64
	var gA, gB, gC, F, gD, bP, bQ, bR, gE, bS, bT, gF, gG, gH, gI, gJ float64
	var gK, gL, gM, gN, gO, gP, Y, bU float64
	_ = cm
	bV = m.G0
	b = bV - 4016
	m.G0 = b
	if 33030144 <= uint32(b+1952) {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bW-(b+1952)) < 131073 {
		goto k
	}
	Fn8678(m, b+1952)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d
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
	Z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	gl = *(*float64)(unsafe.Add(a, uint32(l2)))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dn == 7 {
		goto y
	}
	i = Z
z:
	if i == 0 {
		j = Z
		goto A
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bY
A:
	if j == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[20])))
	if int32(uint32(G)>>16) != j {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aa = c + bZ
	ab = G & 65535
	ac = ab << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = do
	gm = *(*float64)(unsafe.Add(a, uint32(aa+ac+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = gm
B:
	S = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = S
	dr = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dr
	if S == 0 {
		goto m
	}
	if S != 7 {
		goto C
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(gn) == 0 {
		goto m
	}
C:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dt
	Fn10157(m, b+1904, b+1424, 263232, 3272568)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dx
	Fn10157(m, b+1872, b+1408, 97528, 3272640)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dy
	e = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e
	h = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if e != 1 {
		goto D
	}
	if base.F64_eq(h, float64(56)) != 0 {
		goto n
	}
E:
	if base.F64_eq(h, float64(144)) != 0 {
		goto o
	}
	if base.F64_ne(h, float64(145)) != 0 {
		goto h
	}
F:
	V = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1928)))
	if V != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	gv = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cn = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gv))))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(cn)
	J = b + 1936
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	gC = *(*float64)(unsafe.Add(a, uint32(J)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_add(gC, float64(-1))
H:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eK
	Fn9878(m, b+1760, b+1264, b+1248)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eM
	br = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = br
	F = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = br
	u = c + l1
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(aB)
	aC = c + aB
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(aC)+320)))
	gD = *(*float64)(unsafe.Add(a, uint32(aC)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bs
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eN
	Fn10157(m, b+1840, b+1232, 245992, 3273288)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if bu != 1 {
		goto I
	}
	if bt != 1 {
		goto b
	}
	if base.F64_eq(bP, bQ) != 0 {
		goto f
	}
b:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eX
	bw = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bw
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(aE)
	aF = c + aE
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+320)))
	gE = *(*float64)(unsafe.Add(a, uint32(aF)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bx
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eY
	Fn10157(m, b+1744, b+1152, 246008, 3273360)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	by = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if bz != 1 {
		goto J
	}
	if by != 1 {
		goto e
	}
	if base.F64_eq(bS, bT) != 0 {
		goto c
	}
e:
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e8
	aH = 0
	gF = *(*float64)(unsafe.Add(a, uint32(l2)))
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e9 == 7 {
		goto K
	}
	v = aH
L:
	if v == 0 {
		w = aH
		goto M
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cM
M:
	if w == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[21])))
	if int32(uint32(N)>>16) != w {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aI = c + cN
	aJ = N & 65535
	aK = aJ << 3
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fa
	gG = *(*float64)(unsafe.Add(a, uint32(aI+aK+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = gG
N:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fe
	bA = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bA
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(aL)
	aM = c + aL
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+320)))
	gH = *(*float64)(unsafe.Add(a, uint32(aM)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bB
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ff
	Fn10157(m, b+1712, b+720, 246024, 3273792)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fi
	Fn9870(m, b+4000, b+704, b+688, b+672)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aN = 0
	gI = *(*float64)(unsafe.Add(a, uint32(l2)))
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fm == 7 {
		goto O
	}
	x = aN
P:
	if x == 0 {
		y = aN
		goto Q
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cR
Q:
	if y == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[22])))
	if int32(uint32(O)>>16) != y {
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aO = c + cS
	aP = O & 65535
	aQ = aP << 3
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fn
	gJ = *(*float64)(unsafe.Add(a, uint32(aO+aQ+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = gJ
R:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bC
	fq = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fq
	if base.I32_wrap_i64(bC) == 0 {
		goto S
	}
	bD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bD
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fs
	bE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bD
	Fn9166(m, b+1808, b+640, 263568, b+624, 3273936, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
d:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	m.G0 = b + 4016
	return
a:
	return
y:
	i = base.I32_trunc_sat_f64_u(gl)
	goto z
l:
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dq
	Fn9162(m, b+4000, b+1440, 245536, 3272496)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto B
T:
	Fn10017(m, 42, 96824)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if V != 72 {
		goto U
	}
	gK = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	c2 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gK))+12))
	if c2 == 0 {
		goto V
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fC
	Fn10157(m, b+1792, b+1024, 212544, 3273432)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fG
	Fn9881(m, b+1808, b+1008, b+992)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
W:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fK
X:
	aR = 0
	gL = *(*float64)(unsafe.Add(a, uint32(l2)))
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fR == 7 {
		goto Y
	}
	z = aR
Z:
	if z == 0 {
		A = aR
		goto aa
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = c8
aa:
	if A == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[23])))
	if int32(uint32(P)>>16) != A {
		goto s
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aS = c + c9
	aT = P & 65535
	aU = aT << 3
	fS = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fS
	gM = *(*float64)(unsafe.Add(a, uint32(aS+aU+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = gM
ab:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bH
	if V != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	gN = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	db = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gN))))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(db)
	Q = b + 1792
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	gO = *(*float64)(unsafe.Add(a, uint32(Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_add(gO, float64(-1))
ad:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f5
	Fn9878(m, b+4000, b+880, b+864)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f7
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 37
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	aV = c + dg
	gP = *(*float64)(unsafe.Add(a, uint32(aV)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = gP
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bL
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f8
	Fn10157(m, b+4000, b+848, 246024, 3273576)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	X = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = Y
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if bM != 1 {
		goto ae
	}
	g = base.B2i32(X == 1) & base.F64_eq(bU, Y)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(g)
	dk = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if dk == 0 {
		goto T
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gk
	Fn9166(m, b+1664, b+768, 263568, b+752, 3273648, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto d
af:
	Fn10017(m, 42, 96824)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10017(m, 42, 96824)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(l1)
	cW = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fw
	Fn4918(m, b+1856, cW, b+1376)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if cY == 0 {
		goto af
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fA
	Fn9166(m, b+4000, b+1360, 263568, b+1344, 3274080, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto d
v:
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fu
	Fn9162(m, b+4000, b+1392, 245536, 3274008)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto u
G:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eA
	Fn9872(m, b+1936, b+1328)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if base.I32_wrap_i64(bo) != 4 {
		goto ag
	}
	bp = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bp
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bq
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bq
	Fn9070(m, b+4000, 1, b+1296, b+1280)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eE
	goto H
o:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+1928))
	if cq != 72 {
		goto ah
	}
	gy = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cr = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gy))+12))
	if cr == 0 {
		goto ai
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	Fn10157(m, b+1856, b+528, 111680, 3273072)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ee
	bg = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bg
	av = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(av)
	aw = c + av
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+320)))
	gz = *(*float64)(unsafe.Add(a, uint32(aw)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bh
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ef
	Fn10157(m, b+1776, b+512, 245992, 3273144)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = el
	Fn9870(m, b+4000, b+496, b+480, b+464)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto d
h:
	ar = 0
	gw = *(*float64)(unsafe.Add(a, uint32(l2)))
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eb == 7 {
		goto aj
	}
	q = ar
ak:
	if q == 0 {
		r = ar
		goto al
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = co
al:
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[24])))
	if int32(uint32(I)>>16) != r {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	as = c + cp
	at = I & 65535
	au = at << 3
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ec
	gx = *(*float64)(unsafe.Add(a, uint32(as+au+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = gx
	goto u
i:
	aq = base.I32_trunc_sat_f64_u(h)
	cm = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto am
	}
	if aq == 144 {
		goto o
	}
am:
	if base.I32_wrap_i64(e) != 1 {
		goto h
	}
	if aq == 145 {
		goto F
	}
	goto h
j:
	if e == 1 {
		goto E
	}
	goto i
an:
	Fn10017(m, 42, 96824)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96968)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bO = *(*float64)(unsafe.Add(a, uint32(l3)))
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aX != 1 {
		goto ao
	}
	if base.F64_eq(bO, float64(144)) != 0 {
		goto w
	}
	goto j
D:
	if base.I32_wrap_i64(e) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(h) != 56 {
		goto i
	}
	goto n
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+1928))
	if b3 != 72 {
		goto ap
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	b4 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gp))+12))
	if b4 == 0 {
		goto aq
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	Fn10157(m, b+1856, b+272, 262536, 3272712)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dA
	a0 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a0
	ad = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(ad)
	ae = c + ad
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+320)))
	gq = *(*float64)(unsafe.Add(a, uint32(ae)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a1
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dB
	Fn10157(m, b+1776, b+256, 246008, 3272784)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a2 = -4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a2
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = B
	a3 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dH
	Fn9933(m, b+4000, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dJ
ar:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dW
as:
	am = 0
	gt = *(*float64)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d4 == 7 {
		goto at
	}
	o = am
au:
	if o == 0 {
		p = am
		goto av
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cg
av:
	if p == 0 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[25])))
	if int32(uint32(H)>>16) != p {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	an = c + ch
	ao = H & 65535
	ap = ao << 3
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d5
	gu = *(*float64)(unsafe.Add(a, uint32(an+ap+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = gu
aw:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bb
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d8
	if base.I32_wrap_i64(bb) == 0 {
		goto an
	}
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bc
	bd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bd
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ea
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn9166(m, b+4000, b+16, 263568, b, 3273000, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto d
ao:
	if base.I32_wrap_i64(aX) != 1 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(bO) != 144 {
		goto j
	}
	goto w
ap:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a6
	Fn10157(m, b+1728, b+384, 262536, 6203184)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	al = c + cd
	gs = *(*float64)(unsafe.Add(a, uint32(al)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = gs
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(al)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dX
	Fn10157(m, b+1664, b+368, 246008, 6203256)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = E
	a9 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = E
	ba = -4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d3
	Fn9933(m, b+1936, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto as
aq:
	a4 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(l1)
	af = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(af)
	ag = c + af
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+320)))
	gr = *(*float64)(unsafe.Add(a, uint32(ag)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dK
	Fn10157(m, b+1824, b+160, 246008, 3272856)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	ah = 72
	k = Fn10049(m, b9, ah)
	a = m.M
	l = c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	ai = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + ai
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dM
	Fn10109(m, k, aj, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	n = Fn10049(m, ca, ah)
	a = m.M
	f = c + n
	T = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = T
	U = -4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n + ai
	ak = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dO
	Fn10109(m, n, ak, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = T
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(k)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dS
	Fn8740(m, b+4000, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dU
	goto ar
at:
	o = base.I32_trunc_sat_f64_u(gt)
	goto au
x:
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d7
	Fn9162(m, b+4000, b+32, 245536, 3272928)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto aw
aj:
	q = base.I32_trunc_sat_f64_u(gw)
	goto ak
ah:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	Fn10157(m, b+1728, b+608, 111680, 6203328)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	aA = c + cz
	gB = *(*float64)(unsafe.Add(a, uint32(aA)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = gB
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bn
	es = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = es
	Fn10157(m, b+1664, b+592, 245992, 6203400)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ey
	Fn9870(m, b+1936, b+576, b+560, b+544)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto d
ai:
	bi = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(l1)
	ax = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(ax)
	ay = c + ax
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+320)))
	gA = *(*float64)(unsafe.Add(a, uint32(ay)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	em = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = em
	Fn10157(m, b+1824, b+448, 245992, 3273216)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	s = Fn10049(m, cw, 72)
	a = m.M
	t = c + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	az = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	en = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eo
	Fn10109(m, s, az, b+432)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(s)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = er
	Fn9301(m, b+4000, b+416, b+400)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto d
ag:
	if bo == 1 {
		J = b + 1936
		goto p
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eG
	Fn9067(m, b+4000, b+1312)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	J = b + 4000
	goto p
f:
	bR = *(*float64)(unsafe.Add(a, uint32(l3)))
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bv != 1 {
		goto ax
	}
	if base.F64_ne(bR, float64(56)) != 0 {
		goto b
	}
	goto c
I:
	aD = base.I32_wrap_i64(bt)
	K = base.I32_wrap_i64(bu)
	if K&-129 != 67 {
		goto ay
	}
	if aD&-129 == 67 {
		goto az
	}
ay:
	if K != aD {
		goto b
	}
	if K != 4 {
		goto aA
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eR
	cH = Fn10146(m, b+1216, b+1200)
	a = m.M
	if cH == 0 {
		goto f
	}
	goto b
az:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eV
	cI = Fn10130(m, b+1184, b+1168)
	a = m.M
	if cI == 0 {
		goto b
	}
	goto f
aA:
	if base.I32_trunc_sat_f64_u(bP) == base.I32_trunc_sat_f64_u(bQ) {
		goto f
	}
	goto b
ax:
	if base.I32_wrap_i64(bv) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bR) == 56 {
		goto c
	}
	goto b
J:
	aG = base.I32_wrap_i64(by)
	L = base.I32_wrap_i64(bz)
	if L&-129 != 67 {
		goto aB
	}
	if aG&-129 == 67 {
		goto aC
	}
aB:
	if L != aG {
		goto e
	}
	if L != 4 {
		goto aD
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e2
	cK = Fn10146(m, b+1136, b+1120)
	a = m.M
	if cK == 0 {
		goto c
	}
	goto e
aD:
	if base.I32_trunc_sat_f64_u(bS) == base.I32_trunc_sat_f64_u(bT) {
		goto c
	}
	goto e
aC:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e6
	cL = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cL == 0 {
		goto e
	}
	goto c
K:
	v = base.I32_trunc_sat_f64_u(gF)
	goto L
q:
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fc
	Fn9162(m, b+4000, b+736, 289144, 3273720)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto N
O:
	x = base.I32_trunc_sat_f64_u(gI)
	goto P
r:
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fp
	Fn9162(m, b+4000, b+656, 245536, 3273864)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto R
U:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fM
	Fn10157(m, b+1728, b+1072, 212544, 6203472)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fQ
	Fn9881(m, b+1824, b+1056, b+1040)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto X
V:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fI
	Fn8734(m, b+1808, b+976)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto W
Y:
	z = base.I32_trunc_sat_f64_u(gL)
	goto Z
s:
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fU
	Fn9162(m, b+4000, b+960, 245536, 3273504)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto ab
ac:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fW
	Fn9872(m, b+4000, b+944)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = W
	fX = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fX
	if base.I32_wrap_i64(W) != 4 {
		goto aE
	}
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bJ
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fZ
	bK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bJ
	Fn9070(m, b+1776, 1, b+912, b+896)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto ad
aE:
	if W == 1 {
		Q = b + 1792
		goto t
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f1
	Fn9067(m, b+4000, b+928)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Q = b + 4000
	goto t
ae:
	aW = base.I32_wrap_i64(X)
	R = base.I32_wrap_i64(bM)
	if R&-129 != 67 {
		goto aF
	}
	if aW&-129 == 67 {
		f9 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = f9
		ga = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+800)) = ga
		gb = *(*int64)(unsafe.Add(a, uint32(b)+4000))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = gb
		gc = *(*int64)(unsafe.Add(a, uint32(b)+4008))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = gc
		di = Fn10130(m, b+800, b+784)
		a = m.M
		g = di
		goto g
	}
aF:
	if R != aW {
		g = 0
		goto g
	}
	if R == 4 {
		gd = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = gd
		ge = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = ge
		gf = *(*int64)(unsafe.Add(a, uint32(b)+4000))
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = gf
		gg = *(*int64)(unsafe.Add(a, uint32(b)+4008))
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = gg
		dj = Fn10146(m, b+832, b+816)
		a = m.M
		g = base.B2i32(dj == 0)
		goto g
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(bU) == base.I32_trunc_sat_f64_u(Y))
	goto g
}
func Fn5744(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var bV, a, bW, bX, bY, bZ, b0, b1, d, O, z, g, P, b2, b3, Q int32
	var b4, A, b5, b6, b7, R, b8, b9, ca, cb, S, B, e, T, cc, cd int32
	var U, ce, C, cf, cg, ch, V, W, ci, cj, ck, t, h, u, cl, X int32
	var D, r, cm, cn, co, Y, Z, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, aa, cz, ab, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, ac, f, ad, ae, cT, cU, cV, cW, cX int32
	var cY, v, w, cZ, af, E, s, c0, c1, c2, ag, ah, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, ai, dd, aj, de, df, dg, dh, di, dj, dk int32
	var c, ak, al, am, dl, dm, an, ao, dn, do, dp, dq, i, dr, ds, dt int64
	var du, j, ap, aq, dv, dw, dx, dy, dz, dA, dB, ar, dC, as, at, dD int64
	var dE, au, av, k, dF, dG, l, aw, ax, dH, dI, dJ, dK, dL, ay, az int64
	var aA, dM, aB, dN, dO, dP, dQ, aC, F, aD, dR, dS, aE, aF, G, aG int64
	var x, n, H, aH, aI, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, aJ int64
	var aK, d3, d4, d5, d6, aL, aM, d7, d8, d9, ea, aN, aO, eb, ec, ed int64
	var ee, aP, aQ, ef, aR, eg, eh, ei, ej, ek, o, aS, aT, el, aU, em int64
	var en, eo, ep, eq, I, er, es, aV, et, eu, ev, ew, ex, ey, aW, aX int64
	var aY, aZ, ez, eA, a0, eB, eC, a1, a2, a3, a4, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, a5, a6, a7, a8, eT int64
	var eU, eV, eW, a9, eX, eY, ba, bb, bc, bd, be, bf, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, bg, fa, fb, fc, fd, fe, ff, fg, bh int64
	var bi, fh, bj, fi, fj, J, bk, bl, fk, fl, bm, bn, K, bo, y, p int64
	var L, bp, fm, fn, bq, fo, fp, fq, fr, fs, ft, br, bs, fu, fv, fw int64
	var fx, bt, bu, fy, fz, fA, fB, bv, bw, fC, fD, fE, fF, bx, by, fG int64
	var bz, fH, fI, fJ, q, bA, bB, fK, bC, fL, fM, fN, N, fO, fP, bD int64
	var fQ, fR, fS, fT, bE, fU, fV, bF, bG, bH, bI, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, f4, f5, f6, f7, bJ, bK, f8, f9, ga, gb int64
	var gc, gd, bL, bM, ge, gf, gg, bN, bO, gh, gi, gj, bP, bQ, bR, bS float64
	var gk, gl, gm, gn, gp, gq, bT, bU float64
	bV = m.G0
	a = bV - 4080
	m.G0 = a
	if 33030144 <= uint32(a+2032) {
		goto x
	}
	bW = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bW-(a+2032)) < 131073 {
		goto x
	}
	Fn8678(m, a+2032)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
x:
	c = 0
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
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ak
	al = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = al
	am = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	Fn8869(m, a+2016, a+1344, a+1328, a+1312)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dm
	Fn10157(m, a+2000, a+1296, 622128, 4648776)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = an
	gc = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	ao = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2008)))
	if ao == 72 {
		goto N
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = do
	Fn9115(m, a+1984, a+1280)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = dq
	Fn10116(m, a+1264)
	b = m.M
N:
	b1 = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	O = base.I32_trunc_sat_f64_u(gc)
	z = d + O
	g = b1
y:
	if ao != 72 {
		goto O
	}
	P = *(*int32)(unsafe.Add(b, uint32(z)))
	if P <= g {
		goto c
	}
	if uint32(P) <= uint32(g) {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if uint32(b2) <= uint32(g) {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(z)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+b3+g<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = i
e:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bi
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = fh
	if base.I32_wrap_i64(bi) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(O)
	bj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bj
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fi
	Fn9424(m, a+1952, a+416, g)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
Q:
	v = g + 1
f:
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fj
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = J
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bk
	w = base.I32_wrap_i64(bk)
	if uint32(w+-80) < 12 {
		L = J
		goto z
	}
	gp = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	bl = 0
	if w == 72 {
		y = bl
		goto A
	}
	if w == 195 {
		y = bl
		goto A
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = fl
	Fn9115(m, a+1696, a+400)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bm
	Fn10116(m, a+384)
	b = m.M
	gq = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	af = base.I32_trunc_sat_f64_u(gq)
	K = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	bo = K & 4294967295
	if bo != 0 {
		goto B
	}
	if af != 0 {
		goto B
	}
	y = K
A:
	if w != 72 {
		L = y
		goto z
	}
	E = base.I32_trunc_sat_f64_u(gp)
	s = d + E
	c0 = *(*int32)(unsafe.Add(b, uint32(s)))
	if c0 == 0 {
		goto g
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if c1 == 0 {
		goto g
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(s)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+c2)))
	if p == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(p) {
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = p
h:
	by = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = by
	fG = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fG
	if base.I32_wrap_i64(by) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(E)
	bz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bz
	fH = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = fH
	Fn9424(m, a+1920, a+368, 0)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
S:
	fI = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = fJ
	da = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(da) < 2 {
		goto i
	}
	db = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(db) <= 1 {
		goto i
	}
	dc = *(*int32)(unsafe.Add(b, uint32(s)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+dc)+8))
	if q == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(q) {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = q
j:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bB
	fK = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = fK
	if base.I32_wrap_i64(bB) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_convert_i32_u(E)
	bC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bC
	fL = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = fL
	Fn9424(m, a+1904, a+352, 1)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
U:
	fM = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fN
	N = y
C:
	fO = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = fP
	aj = 0
	bD = N
V:
	if bD != 0 {
		goto W
	}
	if aj == 0 {
		goto X
	}
W:
	Fn10117(m)
	b = m.M
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fR
	Fn9116(m, a+1696, a+176)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
X:
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = fT
	Fn8778(m, a+1552, a+160)
	b = m.M
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if 1 < uint64(bE+-1) {
		goto Y
	}
	bT = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) == 1 {
		goto k
	}
D:
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f7
	Fn10157(m, a+1696, a+32, 111736, 4648920)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bK
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f9
	*(*int64)(unsafe.Add(b, uint32(a))) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bJ
	Fn8871(m, a+1696, a+16, a)
	b = m.M
	dk = m.ExcPending
	if dk == 0 {
		ga = *(*int64)(unsafe.Add(b, uint32(a)+1704))
		*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ga
		gb = *(*int64)(unsafe.Add(b, uint32(a)+1696))
		*(*int64)(unsafe.Add(b, uint32(a)+1920)) = gb
		g = v
		goto y
	}
a:
	return
d:
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bh
	goto e
c:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	if dx != 0 {
		goto Z
	}
	ge = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	if base.I32_trunc_sat_f64_u(ge) == 0 {
		goto aa
	}
Z:
	Fn10117(m)
	b = m.M
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = dz
	Fn9116(m, a+1696, a+1216)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
aa:
	dA = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = dB
	Fn10157(m, a+1696, a+1200, 622128, 4648992)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ar
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dC
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = as
	gf = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	at = ar & 4294967295
	if at == 72 {
		goto ab
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dE
	Fn9115(m, a+1696, a+1184)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = au
	Fn10116(m, a+1168)
	b = m.M
ab:
	S = base.I32_trunc_sat_f64_u(gf)
	B = d + S
	e = 0
b:
	if at != 72 {
		goto ac
	}
	T = *(*int32)(unsafe.Add(b, uint32(B)))
	if T <= e {
		goto l
	}
	if uint32(T) <= uint32(e) {
		goto m
	}
	cc = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(cc) <= uint32(e) {
		goto m
	}
	cd = *(*int32)(unsafe.Add(b, uint32(B)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+cd+e<<3)))
	if k == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(k) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = k
n:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aA
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dM
	if base.I32_wrap_i64(aA) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(S)
	aB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aB
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dN
	Fn9424(m, a+1696, a+1104, e)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dP
ae:
	t = a + 1952
	h = e + 1
o:
	dQ = *(*int64)(unsafe.Add(b, uint32(t)))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = dQ
	aC = *(*int64)(unsafe.Add(b, uint32(t)+8))
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aC
	u = base.I32_wrap_i64(aC)
	if uint32(u+-80) < 12 {
		H = F
		goto E
	}
	gi = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	aD = 0
	if u == 72 {
		x = aD
		goto F
	}
	if u == 195 {
		x = aD
		goto F
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dS
	Fn9115(m, a+1696, a+1088)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aE
	Fn10116(m, a+1072)
	b = m.M
	gj = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	X = base.I32_trunc_sat_f64_u(gj)
	G = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	aG = G & 4294967295
	if aG != 0 {
		goto G
	}
	if X != 0 {
		goto G
	}
	x = G
F:
	if u != 72 {
		H = x
		goto E
	}
	D = base.I32_trunc_sat_f64_u(gi)
	r = d + D
	cm = *(*int32)(unsafe.Add(b, uint32(r)))
	if cm == 0 {
		goto p
	}
	cn = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if cn == 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(b, uint32(r)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+co)))
	if n == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(n) {
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = n
q:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aQ
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ef
	if base.I32_wrap_i64(aQ) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(D)
	aR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aR
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eg
	Fn9424(m, a+1696, a+1056, 0)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ei
ag:
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ek
	cw = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(cw) < 2 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(cx) <= 1 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(b, uint32(r)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+cy)+8))
	if o == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(o) {
		goto ah
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = o
s:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aT
	el = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = el
	if base.I32_wrap_i64(aT) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(D)
	aU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aU
	em = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = em
	Fn9424(m, a+1696, a+1040, 1)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = eo
ai:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = eq
	I = x
H:
	er = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = es
	ab = 0
	aV = I
aj:
	et = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = eu
	if aV != 0 {
		goto ak
	}
	if ab == 0 {
		goto al
	}
ak:
	Fn10117(m)
	b = m.M
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ew
	Fn9116(m, a+1696, a+864)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
al:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ey
	Fn10157(m, a+1696, a+848, 622144, 4649064)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aW
	Fn10157(m, a+1696, a+832, 139696, 4649136)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aY
	cD = Fn10129(m, a+816, 617360, 8)
	b = m.M
	if cD == 0 {
		e = h
		goto b
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eA
	Fn8778(m, a+1392, a+800)
	b = m.M
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if 1 < uint64(a0+-1) {
		goto am
	}
	bP = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto I
	}
J:
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eS
	Fn10157(m, a+1696, a+656, 622144, 4649352)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a5
	Fn10157(m, a+1696, a+640, 97168, 4649424)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = a8
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a7
	Fn8803(m, a+1696, a+624, a+608)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = eW
an:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	if 1 < uint64(a9+-1) {
		goto ao
	}
	bR = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		e = h
		goto b
	}
K:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ba
	Fn10157(m, a+1696, a+576, 622144, 4649496)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bc
	Fn10157(m, a+1696, a+560, 615224, 4649568)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = be
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e0
	Fn10157(m, a+1792, a+544, 622144, 4649640)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = e2
	Fn10157(m, a+1696, a+528, 111736, 4649712)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = e4
	gk = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	Fn10157(m, a+1776, a+512, 622144, 4649784)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = e7
	Fn10157(m, a+1696, a+496, 128032, 4649856)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	gl = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	ac = 5
	Fn9120(m, a+1760, ac)
	b = m.M
	gm = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	f = d + base.I32_trunc_sat_f64_u(gm)
	ad = 195
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(ad)
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = 4686656218767294464
	gn = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	*(*float64)(unsafe.Add(b, uint32(f)+32)) = gn
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*uint8)(unsafe.Add(b, uint32(f)+19)) = uint8(e5)
	*(*uint8)(unsafe.Add(b, uint32(f)+17)) = uint8(e9)
	*(*uint8)(unsafe.Add(b, uint32(f)+18)) = uint8(ad)
	*(*uint8)(unsafe.Add(b, uint32(f)+20)) = uint8(e8)
	*(*int64)(unsafe.Add(b, uint32(f)+40)) = 4693384474015039488
	*(*float64)(unsafe.Add(b, uint32(f)+48)) = gk
	*(*float64)(unsafe.Add(b, uint32(f)+56)) = gl
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(ac)
	ae = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[28])))
	if ae != 0 {
		goto ap
	}
	cT = Fn10115(m, 622648)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(cT)
	bg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bg
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fc
	Fn9394(m, a+1696, a+480, 2378832, a+464)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
aq:
	cV = *(*int32)(unsafe.Add(b, uint32(a)+1880))
	if cV == 0 {
		goto ar
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fg
	Fn9166(m, a+1696, a+448, 622144, a+432, 4649928, 1)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	e = h
	goto b
O:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ds
	Fn9207(m, a+1696, a+1248)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = du
	gd = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	A = d + base.I32_trunc_sat_f64_u(gd)
	b5 = *(*int32)(unsafe.Add(b, uint32(A)))
	if uint32(b5) < 3 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if uint32(b6) <= 2 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(A)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+b7)+16))
	if j == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(j) {
		goto as
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = j
u:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	if 1 < uint64(aq+-1) {
		goto at
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) != 1 {
		v = g
		goto f
	}
	goto c
P:
	if i&4398046511104 != 0 {
		Q = a + 1696
		*(*int64)(unsafe.Add(b, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
t:
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ap
	goto u
as:
	if j&4398046511104 != 0 {
		R = a + 1664
		*(*int64)(unsafe.Add(b, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto u
at:
	if aq == 0 {
		v = g
		goto f
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dw
	b8 = Fn10003(m, a+1232)
	b = m.M
	if b8 == 0 {
		v = g
		goto f
	}
	goto c
ar:
	Fn10017(m, 42, 96824)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = az
	goto n
l:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	if dJ != 0 {
		goto au
	}
	gh = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	if base.I32_trunc_sat_f64_u(gh) == 0 {
		goto av
	}
au:
	Fn10117(m)
	b = m.M
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = dL
	Fn9116(m, a+1696, a+1120)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
av:
	ay = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(b, uint32(l0))) = ay
	m.G0 = a + 4080
	return
ac:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = dG
	Fn9207(m, a+1840, a+1152)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	gg = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	C = d + base.I32_trunc_sat_f64_u(gg)
	cf = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(cf) < 3 {
		goto v
	}
	cg = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(cg) <= 2 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(b, uint32(C)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+ch)+16))
	if l == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(l) {
		goto aw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = l
w:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if 1 < uint64(ax+-1) {
		goto ax
	}
	bN = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) != 1 {
		t = a + 1840
		h = e
		goto o
	}
	goto l
ad:
	if k&4398046511104 != 0 {
		U = a + 1696
		*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto n
v:
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aw
	goto w
aw:
	if l&4398046511104 != 0 {
		V = a + 1504
		*(*int64)(unsafe.Add(b, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto w
ax:
	W = a + 1840
	if ax == 0 {
		t = W
		h = e
		goto o
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dI
	ci = Fn10003(m, a+1136)
	b = m.M
	if ci == 0 {
		t = W
		h = e
		goto o
	}
	goto l
p:
	aP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aP
	goto q
L:
	if Z != 67 {
		goto ay
	}
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aL
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aM
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aM
	Fn9060(m, a+1696, a+896, a+880)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ea
	I = H
	goto H
az:
	aJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aK
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aK
	Fn9060(m, a+1696, a+960, a+944)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = d6
	goto L
G:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dY
	Fn9207(m, a+1696, a+1024)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = d0
	Fn9207(m, a+1696, a+1008)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = d2
	ab = base.B2i32(aG == 0) | base.B2i32(X != 0)
	aV = G
	goto aj
E:
	Z = u & -129
	if Z == 67 {
		goto az
	}
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aH
	aI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aI
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aI
	Fn9878(m, a+1696, a+992, a+976)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dW
	goto L
af:
	if n&4398046511104 != 0 {
		Y = a + 1696
		*(*int64)(unsafe.Add(b, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto q
ay:
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aN
	aO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aO
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aO
	Fn9878(m, a+1696, a+928, a+912)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ee
	I = H
	goto H
r:
	aS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aS
	goto s
ah:
	if o&4398046511104 != 0 {
		aa = a + 1696
		*(*int64)(unsafe.Add(b, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto s
I:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = a2
	a3 = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = a4
	Fn9303(m, a+1696, a+768, a+752, -1535856657)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eG
	Fn10157(m, a+1824, a+736, 622144, 4649208)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = eI
	Fn10157(m, a+1808, a+720, 97168, 4649280)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = eO
	Fn9870(m, a+1696, a+704, a+688, a+672)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = eQ
	goto an
am:
	if a0 == 0 {
		goto J
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eC
	cE = Fn10003(m, a+784)
	b = m.M
	if cE == 0 {
		goto J
	}
	goto I
ao:
	if a9 == 0 {
		goto K
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = eY
	cM = Fn10003(m, a+592)
	b = m.M
	if cM != 0 {
		e = h
		goto b
	}
	goto K
ap:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(ae)
	goto aq
g:
	bx = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bx
	goto h
M:
	if ah != 67 {
		goto aA
	}
	bt = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bt
	bu = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bu
	fy = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fz
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bu
	Fn9060(m, a+1696, a+208, a+192)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fB
	N = L
	goto C
aB:
	br = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = br
	bs = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bs
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fv
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bs
	Fn9060(m, a+1696, a+272, a+256)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = fx
	goto M
B:
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fp
	Fn9207(m, a+1696, a+336)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fr
	Fn9207(m, a+1696, a+320)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ft
	aj = base.B2i32(bo == 0) | base.B2i32(af != 0)
	bD = K
	goto V
z:
	ah = w & -129
	if ah == 67 {
		goto aB
	}
	bp = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bp
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fn
	bq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bp
	Fn9878(m, a+1936, a+304, a+288)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto M
R:
	if p&4398046511104 != 0 {
		ag = a + 1696
		*(*int64)(unsafe.Add(b, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto h
aA:
	bv = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bv
	bw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bw
	fC = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = fD
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bw
	Fn9878(m, a+1696, a+240, a+224)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fF
	N = L
	goto C
i:
	bA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bA
	goto j
T:
	if q&4398046511104 != 0 {
		ai = a + 1696
		*(*int64)(unsafe.Add(b, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto j
k:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bG
	bH = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bH
	bI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bI
	Fn9303(m, a+1888, a+128, a+112, -130334799)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fX
	Fn10157(m, a+1872, a+96, 111736, 4648848)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f3
	Fn9870(m, a+1696, a+80, a+64, a+48)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = f5
	g = v
	goto y
Y:
	if bE == 0 {
		goto D
	}
	fU = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fV
	df = Fn10003(m, a+144)
	b = m.M
	if df == 0 {
		goto D
	}
	goto k
	goto k
}
func Fn6735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cH, b, cI, cJ, aL, aM, c, aN, D, aO, cK, y, aP, ai, cL, cM int32
	var aQ, cN, cO, cP, cQ, aR, aS, aj, E, cR, cS, cT, cU, q, aT, cV int32
	var F, ak, aU, aV, G, cW, cX, aW, cY, cZ, aX, e, c0, aY, c1, c2 int32
	var c3, c4, c5, aZ, a0, al, H, c6, c7, c8, c9, r, a1, da, I, am int32
	var a2, a3, J, db, dc, a4, dd, de, a5, f, df, a6, dg, dh, di, a7 int32
	var K, L, a8, dj, a9, ba, bb, N, bc, O, dk, z, bd, an, dl, dm int32
	var be, dn, do, dp, dq, bf, bg, ao, P, dr, ds, dt, du, s, bh, dv int32
	var Q, ap, aq, bi, bj, t, dw, bk, dx, dy, bl, g, dz, bm, dA, dB int32
	var dC, dD, dE, bn, bo, ar, R, dF, dG, dH, dI, u, bp, dJ, S, as int32
	var at, bq, br, v, dK, bs, dL, dM, bt, h, dN, bu, dO, dP, dQ, bv int32
	var T, U, bw, dR, bx, by, bz, V, bA, dS, A, bB, au, dT, dU, bC int32
	var dV, dW, dX, dY, bD, bE, av, W, dZ, d0, d1, d2, w, bF, d3, X int32
	var B, aw, bG, bH, Y, d4, d5, bI, d6, d7, bJ, i, d8, d9, ea, bK int32
	var eb, ec, ed, ee, ef, bL, bM, ax, Z, eg, eh, ei, ej, x, bN, ek int32
	var aa, C, ay, bO, bP, ab, el, em, bQ, en, eo, bR, j, ep, eq, er int32
	var bS, es, et, eu, bT, ac, ad, bU, ev, bV, bW, ew int32
	var d, n, ex, az, bX, ey, ez, aA, eA, eB, bY, bZ, eC, eD, eE, eF int64
	var eG, eH, b0, eI, eJ, eK, eL, eM, eN, b1, eO, eP, eQ, ae, eR, eS int64
	var eT, eU, eV, eW, b2, eX, eY, eZ, e0, e1, e2, e3, e4, e5, b3, e6 int64
	var e7, e8, e9, fa, fb, b4, fc, fd, fe, af, ff, fg, fh, fi, fj, fk int64
	var aB, fl, fm, fn, fo, fp, o, fq, aC, b5, fr, fs, aD, ft, fu, b6 int64
	var b7, b8, b9, fv, fw, fx, fy, fz, fA, ca, fB, fC, fD, fE, fF, fG int64
	var cb, fH, fI, fJ, ag, fK, fL, fM, fN, fO, fP, cc, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, cd, f1, f2, f3, f4, f5, f6, ce, f7 int64
	var f8, f9, ah, ga, gb, gc, gd, ge, gf, aE, gg, gh, gi, gj, gk, p int64
	var gl, aF, cf, gm, gn, aG, gp, gq, cg, ch, ci, cj, gr, gs, gt, gu int64
	var ck, gv, gw, cl, gx, gy, gz, gA, gB, cm, gC, cn, gD, gE, gF, k int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, co, gO, gP, gQ, gR, gS, gT, gU int64
	var gV, gW, cp, cq, gX, gY, gZ, g0, g1, g2, g3, cr, g4, cs, g5, g6 int64
	var g7, l, g8, g9, ha, hb, hc, hd, he, hf, aH, hg, hh, hi, hj, hk int64
	var ct, cu, hl, hm, hn, ho int64
	var hp, cv, hq, aI, hr, cw, hs, ht, hu, cx, hv, hw, hx, cy, hy, cz float64
	var hz, aJ, hA, cA, cB, hB, hC, hD, cC, cD, hE, hF, hG, hH, cE, hI float64
	var aK, hJ, cF, hK, hL, hM, cG, hN, hO, hP float64
	cH = m.G0
	b = cH - 4208
	m.G0 = b
	if 33030144 <= uint32(b+2160) {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cI-(b+2160)) < 131073 {
		goto e
	}
	Fn8678(m, b+2160)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
e:
	d = 0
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
	aL = Fn10115(m, 866784)
	a = m.M
	aM = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = Fn10106(m, aM, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aN))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(aN)
	D = c + aL
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if aO < 1 {
		goto i
	}
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	y = 0
	aP = aO
	ai = c
j:
	if uint32(aP) <= uint32(y) {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(cL) <= uint32(y) {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	n = *(*int64)(unsafe.Add(a, uint32(ai+cM)))
	if n == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(n) {
		goto k
	}
	aI = base.F64_reinterpret_i64(n)
	aA = 1
f:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = aI
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eB
	hr = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hr))+12))
	if cO == 0 {
		goto l
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bY
	Fn10157(m, b+2080, b+1328, 111680, 5899488)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eD
	cQ = 2
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[29]))))
	aj = aR * 12
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[30])))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31])))
	if uint32(cR) <= uint32(E) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[30]))) = E + aS
	cS = *(*int32)(unsafe.Add(a, _consts[32]))
	cT = 72
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(E)>>4)))) = uint8(cT)
	q = E
n:
	aT = 0
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	F = cV + q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = aT
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eF
	ak = 0
	Fn10109(m, q, ak, b+1312)
	a = m.M
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eH
	aU = 2
	aV = Fn10106(m, ak, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aV))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 72
	cw = base.F64_convert_i32_u(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = cw
	Fn9120(m, b+2016, aU)
	a = m.M
	hs = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	G = c + base.I32_trunc_sat_f64_u(hs)
	cW = 195
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(cW)
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = 4695510448466821120
	cX = 1
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(cX)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if aW != 0 {
		goto o
	}
	cY = Fn10115(m, 866848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(cY)
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b0
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eK
	Fn9394(m, b+1888, b+1296, 2579496, b+1280)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
p:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eM
	aX = 7
	Fn9120(m, b+1984, aX)
	a = m.M
	ht = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	e = c + base.I32_trunc_sat_f64_u(ht)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4693863036451028992
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cw
	c0 = 49992
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(c0)
	hu = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = hu
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(eN)
	*(*int32)(unsafe.Add(a, uint32(e)+19)) = -1010629949
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4693790881000456192
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = 4693750199070228480
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if aY != 0 {
		goto q
	}
	c1 = Fn10115(m, 866872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(c1)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b1
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eQ
	Fn9394(m, b+1888, b+1264, 2579568, b+1248)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
r:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ae
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ae
	Fn6732(m, b+1824, l1, b+1232, b+1216, b+1200)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eW
	Fn10112(m, q, 1, b+1184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(q)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b2
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e1
	Fn9870(m, b+1888, b+1168, b+1152, b+1136)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
s:
	a9 = y + 1
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if a9 < ba {
		y = a9
		aP = ba
		ai = ai + 8
		goto j
	}
i:
	bb = Fn10115(m, 867088)
	a = m.M
	N = c + bb
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if bc < 1 {
		goto t
	}
	O = c + l1
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	cy = base.F64_convert_i32_u(l1)
	z = 0
	bd = bc
	an = c
u:
	if uint32(bd) <= uint32(z) {
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(dl) <= uint32(z) {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	o = *(*int64)(unsafe.Add(a, uint32(an+dm)))
	if o == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(o) {
		goto v
	}
	aJ = base.F64_reinterpret_i64(o)
	aD = 1
g:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = aJ
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fu
	hA = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	do = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hA))+12))
	if do == 0 {
		goto w
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b6
	Fn10157(m, b+1888, b+912, 111680, 5899560)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b8
	dq = 2
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[29]))))
	ao = bf * 12
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[30])))
	dr = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[31])))
	if uint32(dr) <= uint32(P) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[30]))) = P + bg
	ds = *(*int32)(unsafe.Add(a, _consts[32]))
	dt = 72
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(P)>>4)))) = uint8(dt)
	s = P
y:
	bh = 0
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = dv + s
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fw
	ap = 0
	Fn10109(m, s, ap, b+896)
	a = m.M
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fy
	aq = 2
	bi = Fn10106(m, ap, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bi))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = cy
	cA = base.F64_convert_i32_u(bi)
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = cA
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[35]))))
	cB = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = base.I64_extend_i32_u(bj) & 255
	Fn9120(m, b+1888, aq)
	a = m.M
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fA
	hB = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	t = c + base.I32_trunc_sat_f64_u(hB)
	dw = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(bj)
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = cB
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4676843077489393664
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aq)
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if bk != 0 {
		goto z
	}
	dx = Fn10115(m, 867120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(dx)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ca
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fD
	Fn9394(m, b+1888, b+880, 2579784, b+864)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
A:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fF
	bl = 7
	Fn9120(m, b+1936, bl)
	a = m.M
	hC = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	g = c + base.I32_trunc_sat_f64_u(hC)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4693863036451028992
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cA
	dz = 49992
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dz)
	hD = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = hD
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(fG)
	*(*int32)(unsafe.Add(a, uint32(g)+19)) = -1010629949
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4693790262525165568
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = 4693750199070228480
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if bm != 0 {
		goto B
	}
	dA = Fn10115(m, 867152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(dA)
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cb
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fJ
	Fn9394(m, b+1888, b+848, 2579856, b+832)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
C:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ag
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ag
	Fn6732(m, b+1664, l1, b+816, b+800, b+784)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fP
	Fn10112(m, s, 1, b+768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(s)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cc
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fU
	Fn9870(m, b+1888, b+752, b+736, b+720)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
D:
	bx = z + 1
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if bx < by {
		z = bx
		bd = by
		an = an + 8
		goto u
	}
t:
	bz = Fn10115(m, 867472)
	a = m.M
	V = c + bz
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if bA < 1 {
		goto E
	}
	dS = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	A = 0
	bB = bA
	au = c
F:
	if uint32(bB) <= uint32(A) {
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(dT) <= uint32(A) {
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	p = *(*int64)(unsafe.Add(a, uint32(au+dU)))
	if p == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto G
	}
	aK = base.F64_reinterpret_i64(p)
	aG = 1
h:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = aK
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gq
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	dW = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hJ))+12))
	if dW == 0 {
		goto H
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cg
	Fn10157(m, b+1888, b+496, 111680, 5899632)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ci
	dY = 2
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[29]))))
	av = bD * 12
	W = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[30])))
	dZ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[31])))
	if uint32(dZ) <= uint32(W) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[30]))) = W + bE
	d0 = *(*int32)(unsafe.Add(a, _consts[32]))
	d1 = 72
	*(*uint8)(unsafe.Add(a, uint32(d0+int32(uint32(W)>>4)))) = uint8(d1)
	w = W
J:
	bF = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = d3 + w
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(X))) = bF
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gs
	B = 0
	Fn10109(m, w, B, b+480)
	a = m.M
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gu
	aw = 2
	bG = Fn10106(m, B, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bG))) = B
	ck = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ck
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(bG)
	bH = Fn10106(m, B, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bH))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ck
	cF = base.F64_convert_i32_u(bH)
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = cF
	Fn9120(m, b+1888, aw)
	a = m.M
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gw
	hK = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	Y = c + base.I32_trunc_sat_f64_u(hK)
	d4 = 195
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(d4)
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = 4695510448466821120
	d5 = 1
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(d5)
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if bI != 0 {
		goto K
	}
	d6 = Fn10115(m, 867544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(d6)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cl
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gz
	Fn9394(m, b+1888, b+464, 2580072, b+448)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
L:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gB
	bJ = 6
	Fn9120(m, b+1968, bJ)
	a = m.M
	hL = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	i = c + base.I32_trunc_sat_f64_u(hL)
	cm = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cm
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = cF
	d8 = 49992
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(d8)
	hM = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = hM
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(gC)
	d9 = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(d9)
	ea = 707
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(ea)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = cm
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = 4693790262525165568
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if bK != 0 {
		goto M
	}
	eb = Fn10115(m, 867568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(eb)
	cn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cn
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gF
	Fn9394(m, b+1888, b+432, 2580144, b+416)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
N:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = k
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	Fn6729(m, b+1504, l1, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gN
	Fn10112(m, w, 1, b+320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(w)
	co = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gS
	Fn9870(m, b+1888, b+304, b+288, b+272)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
O:
	bV = A + 1
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if bV < bW {
		A = bV
		bB = bW
		au = au + 8
		goto F
	}
E:
	ct = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ct
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cu
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b))) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ho
	Fn6733(m, l0, l1, b+32, b+16, b)
	a = m.M
	ew = m.ExcPending
	if ew == 0 {
		m.G0 = b + 4208
		return
	}
a:
	return
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(aL)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bX
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ey
	Fn9424(m, b+1888, b+1344, y)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	hq = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	aI = hq
	aA = ez
	goto f
k:
	if n&4398046511104 == 0 {
		goto P
	}
	aQ = b + 1888
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	hp = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	cv = hp
	az = ex
Q:
	if base.I32_wrap_i64(az) != 0 {
		aI = cv
		aA = az
		goto f
	}
	goto b
P:
	cv = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	az = int64(uint64(n)>>43) & 255
	goto Q
l:
	c5 = 2
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[29]))))
	al = aZ * 12
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[30])))
	c6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[31])))
	if uint32(c6) <= uint32(H) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[30]))) = H + a0
	c7 = *(*int32)(unsafe.Add(a, _consts[32]))
	c8 = 72
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(H)>>4)))) = uint8(c8)
	r = H
S:
	a1 = 0
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	I = da + r
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e3
	am = 0
	Fn10109(m, r, am, b+1120)
	a = m.M
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e5
	a2 = 2
	a3 = Fn10106(m, am, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+a3))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 72
	cx = base.F64_convert_i32_u(a3)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = cx
	Fn9120(m, b+2064, a2)
	a = m.M
	hv = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	J = c + base.I32_trunc_sat_f64_u(hv)
	db = 195
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(db)
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = 4695510448466821120
	dc = 1
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(dc)
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if a4 != 0 {
		goto T
	}
	dd = Fn10115(m, 866944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(dd)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b3
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e8
	Fn9394(m, b+1888, b+1104, 2579640, b+1088)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
U:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fa
	a5 = 7
	Fn9120(m, b+2032, a5)
	a = m.M
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	f = c + base.I32_trunc_sat_f64_u(hw)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4693863036451028992
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cx
	df = 49992
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(df)
	hx = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = hx
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(f)+19)) = -1010629949
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4693790881000456192
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = 4693750199070228480
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if a6 != 0 {
		goto V
	}
	dg = Fn10115(m, 866968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(dg)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b4
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fe
	Fn9394(m, b+1888, b+1072, 2579712, b+1056)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
W:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = af
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = af
	Fn6732(m, b+1760, l1, b+1040, b+1024, b+1008)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fk
	a7 = 1
	Fn10112(m, r, a7, b+992)
	a = m.M
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(r)
	K = Fn10049(m, cK, 72)
	a = m.M
	L = c + K
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K + 16
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fm
	Fn10109(m, K, a8, b+976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(K)
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aB
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fp
	Fn9301(m, b+1888, b+960, b+944)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto s
m:
	cU = Fn10019(m, aS, 72)
	a = m.M
	q = cU
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(aW)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aY)
	goto r
R:
	c9 = Fn10019(m, a0, 72)
	a = m.M
	r = c9
	goto S
T:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(a4)
	goto U
V:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(a6)
	goto W
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(bb)
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b5
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fr
	Fn9424(m, b+1888, b+928, z)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	hz = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	aJ = hz
	aD = fs
	goto g
v:
	if o&4398046511104 == 0 {
		goto X
	}
	be = b + 1888
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(be))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	hy = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	cz = hy
	aC = fq
Y:
	if base.I32_wrap_i64(aC) != 0 {
		aJ = cz
		aD = aC
		goto g
	}
	goto c
X:
	cz = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	aC = int64(uint64(o)>>43) & 255
	goto Y
w:
	dE = 2
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[29]))))
	ar = bn * 12
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[30])))
	dF = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[31])))
	if uint32(dF) <= uint32(R) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[30]))) = R + bo
	dG = *(*int32)(unsafe.Add(a, _consts[32]))
	dH = 72
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(R)>>4)))) = uint8(dH)
	u = R
aa:
	bp = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	S = dJ + u
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fW
	as = 0
	Fn10109(m, u, as, b+704)
	a = m.M
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fY
	at = 2
	bq = Fn10106(m, as, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bq))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = cy
	cC = base.F64_convert_i32_u(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = cC
	br = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[35]))))
	cD = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = base.I64_extend_i32_u(br) & 255
	Fn9120(m, b+1888, at)
	a = m.M
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f0
	hE = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	v = c + base.I32_trunc_sat_f64_u(hE)
	dK = 195
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(dK)
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = cD
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4676843077489393664
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(at)
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if bs != 0 {
		goto ab
	}
	dL = Fn10115(m, 867224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(dL)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cd
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f3
	Fn9394(m, b+1888, b+688, 2579928, b+672)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
ac:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f5
	bt = 7
	Fn9120(m, b+2000, bt)
	a = m.M
	hF = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	h = c + base.I32_trunc_sat_f64_u(hF)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4693863036451028992
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = cC
	dN = 49992
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(dN)
	hG = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = hG
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(f6)
	*(*int32)(unsafe.Add(a, uint32(h)+19)) = -1010629949
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4693790262525165568
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = 4693750199070228480
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if bu != 0 {
		goto ad
	}
	dO = Fn10115(m, 867256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(dO)
	ce = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ce
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f9
	Fn9394(m, b+1888, b+656, 2580000, b+640)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
ae:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ah
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	Fn6732(m, b+1600, l1, b+624, b+608, b+592)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gf
	bv = 1
	Fn10112(m, u, bv, b+576)
	a = m.M
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(u)
	T = Fn10049(m, dk, 72)
	a = m.M
	U = c + T
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T + 16
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gh
	Fn10109(m, T, bw, b+560)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gk
	Fn9301(m, b+1888, b+544, b+528)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto D
x:
	du = Fn10019(m, bg, 72)
	a = m.M
	s = du
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(bk)
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bm)
	goto C
Z:
	dI = Fn10019(m, bo, 72)
	a = m.M
	u = dI
	goto aa
ab:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(bs)
	goto ac
ad:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bu)
	goto ae
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(bz)
	cf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cf
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gm
	Fn9424(m, b+1888, b+512, A)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	hI = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	aK = hI
	aG = gn
	goto h
G:
	if p&4398046511104 == 0 {
		goto af
	}
	bC = b + 1888
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	hH = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	cE = hH
	aF = gl
ag:
	if base.I32_wrap_i64(aF) != 0 {
		aK = cE
		aG = aF
		goto h
	}
	goto d
af:
	cE = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	aF = int64(uint64(p)>>43) & 255
	goto ag
H:
	ef = 2
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bL<<1)+uint32(_consts[29]))))
	ax = bL * 12
	Z = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[30])))
	eg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[31])))
	if uint32(eg) <= uint32(Z) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[30]))) = Z + bM
	eh = *(*int32)(unsafe.Add(a, _consts[32]))
	ei = 72
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(Z)>>4)))) = uint8(ei)
	x = Z
ai:
	bN = 0
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = ek + x
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gU
	C = 0
	Fn10109(m, x, C, b+256)
	a = m.M
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gW
	ay = 2
	bO = Fn10106(m, C, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bO))) = C
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(bO)
	bP = Fn10106(m, C, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bP))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cp
	cG = base.F64_convert_i32_u(bP)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = cG
	Fn9120(m, b+2048, ay)
	a = m.M
	hN = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	ab = c + base.I32_trunc_sat_f64_u(hN)
	el = 195
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(el)
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = 4695510448466821120
	em = 1
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(em)
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if bQ != 0 {
		goto aj
	}
	en = Fn10115(m, 867632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(en)
	cq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cq
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gZ
	Fn9394(m, b+1888, b+240, 2580216, b+224)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
ak:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g1
	bR = 6
	Fn9120(m, b+1888, bR)
	a = m.M
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = g3
	hO = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	j = c + base.I32_trunc_sat_f64_u(hO)
	cr = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cr
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = cG
	ep = 49992
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(ep)
	hP = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = hP
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(g4)
	eq = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(eq)
	er = 707
	*(*uint16)(unsafe.Add(a, uint32(j)+20)) = uint16(er)
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = cr
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = 4693790262525165568
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if bS != 0 {
		goto al
	}
	es = Fn10115(m, 867656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(es)
	cs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cs
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g7
	Fn9394(m, b+1888, b+208, 2580288, b+192)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
am:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = l
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	Fn6729(m, b+1424, l1, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hf
	bT = 1
	Fn10112(m, x, bT, b+96)
	a = m.M
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(x)
	ac = Fn10049(m, dS, 72)
	a = m.M
	ad = c + ac
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac + 16
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hh
	Fn10109(m, ac, bU, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad))) = bT
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hk
	Fn9301(m, b+1888, b+64, b+48)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto O
I:
	d2 = Fn10019(m, bE, 72)
	a = m.M
	w = d2
	goto J
K:
	*(*uint16)(unsafe.Add(a, uint32(Y)+6)) = uint16(bI)
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(bK)
	goto N
ah:
	ej = Fn10019(m, bM, 72)
	a = m.M
	x = ej
	goto ai
aj:
	*(*uint16)(unsafe.Add(a, uint32(ab)+6)) = uint16(bQ)
	goto ak
al:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bS)
	goto am
}
func Fn7168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bm, b, bn, bo, e, d, bp, E, bq, v, Z, br, bs, bt, bu, bv int32
	var bw, bx, aa, F, by, bz, G, bA, bB, bC, H, bD, bE, bF, ab, ac int32
	var ad, bG, ae, bH, bI, af, g, ag, I, bJ, bK, bL, ah, bM, bN, bO int32
	var bP, bQ, bR, J, w, bS, ai, h, aj, K, bT, bU, bV, ak, bW, bX int32
	var bY, L, x, bZ, al, i, am, N, b0, b1, b2, an, b3, b4, b5, b6 int32
	var b7, O, ao, j, ap, P, b8, b9, ca, aq, cb, cc, cd, ce, cf, A int32
	var B, ar, cg, ch, ci, Q, as, k, at, R, cj, ck, cl, au, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, av, aw int32
	var c, ax, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, ay, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, az, cO, cP, aA, cQ, aB, aC, aD, cR, cS int64
	var cT, cU, aE, aF, aG, cV, cW, aH, cX, cY, aI, cZ, c0, aJ, aK, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, aL int64
	var aM, aN, dh, di, dj, dk, dl, aO, C, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, aP, D, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, S, l, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, aQ, aR, dY, aS, dZ, d0, d1, d2, d3, y, d4, d5, aT int64
	var aU, d6, d7, n, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, o, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, aV, aW, eE, aX, eF, eG, eH, eI, aY, aZ, eJ int64
	var eK, eL, eM, p, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, a0, a1, e5, a2, e6, e7, e8, e9, fa, fb int64
	var fc, fd, fe, a3, ff, fg, fh, fi, fj, a4, a5, fk, a6, fl, fm, fn int64
	var fo, a7, a8, fp, fq, fr, fs, q, ft, fu, fv, fw, fx, fy, fz, fA int64
	var fB, fC, fD, fE, fF, fG, fH, fI, a9, ba, fJ, bb, fK, fL, fM, fN int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, bc, f1, bd int64
	var f2, f3, be, bf, f4, f5, f6, f7, f8, f9, ga, gb int64
	var gc, f, T, bg, U, bh, gd, ge, gf, bi, bj, V, bk, gg, W, bl float64
	var gh, gi, X, gj, gk, z, gl, r, gm, s, gn, gp, t, gq, gr, u float64
	var gs, gt, Y float64
	_, _ = bS, bZ
	bm = m.G0
	b = bm - 4016
	m.G0 = b
	if 33030144 <= uint32(b+1952) {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bn-(b+1952)) < 131073 {
		goto C
	}
	Fn8678(m, b+1952)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
C:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	gc = *(*float64)(unsafe.Add(a, uint32(d)+168))
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gc
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ax
	Fn7162(m, b+1936, l1, b+1440, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = f
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	T = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = base.I64_extend_i32_u(E) & 255
	if 1 < uint32((E+-1)&255) {
		goto R
	}
	bg = float64(0)
	if base.F64_gt(T, bg)|base.F64_lt(T, bg) != 1 {
		goto f
	}
b:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cW
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aH
	if aH != 1 {
		goto S
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if base.F64_eq(ge, float64(-1)) != 0 {
		goto c
	}
S:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cY
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aI != 72 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	gf = *(*float64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(gf))))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(bw)
U:
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if aK != 1 {
		goto V
	}
	if aJ != 1 {
		goto d
	}
	if base.F64_eq(bi, bj) != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = f
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	V = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = base.I64_extend_i32_u(G) & 255
	if 1 < uint32((G+-1)&255) {
		goto W
	}
	bk = float64(0)
	if base.F64_gt(V, bk)|base.F64_lt(V, bk) == 1 {
		goto D
	}
E:
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dg
	Fn9878(m, b+4000, b+1120, b+1104)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = f
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+432)))
	gg = *(*float64)(unsafe.Add(a, uint32(d)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aN
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dh
	Fn9878(m, b+1904, b+1088, b+1072)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
X:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dj
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	W = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = base.I64_extend_i32_u(H) & 255
	if 1 < uint32((H+-1)&255) {
		goto Y
	}
	bl = float64(0)
	if base.F64_gt(W, bl)|base.F64_lt(W, bl) != 1 {
		goto g
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = f
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+640)))
	gi = *(*float64)(unsafe.Add(a, uint32(d)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gi
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = D
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dB
	Fn9933(m, b+1824, b+960, b+944, b+928, b+912, b+896)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ab = 0
	ac = Fn10106(m, ab, 2)
	a = m.M
	ad = e + ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = ab
	X = base.F64_convert_i32_u(ac)
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	ae = base.I32_wrap_i64(aI)
Z:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if dC != 1 {
		goto G
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if dD != 1 {
		goto G
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.F64_le(gj, gk) == 0 {
		Y = X
		goto h
	}
aa:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if ae != 72 {
		goto ab
	}
	if S != 1 {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.F64_gt(z, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto H
	}
	g = base.I32_trunc_sat_f64_u(z)
ac:
	if 2147483646 < uint32(g) {
		goto I
	}
	if base.F64_ne(z, base.F64_convert_i32_u(g)) != 0 {
		goto I
	}
	gl = *(*float64)(unsafe.Add(a, uint32(l2)))
	ag = base.I32_trunc_sat_f64_u(gl)
	I = e + ag
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(bJ) <= uint32(g) {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(bK) <= uint32(g) {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+bL+g<<3)))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = l
k:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aR
	dY = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dY
	if base.I32_wrap_i64(aR) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(ag)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aS
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dZ
	Fn9424(m, b+4000, b+752, g)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d1
ae:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d3
	y = 1
l:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = X
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if bQ == 0 {
		goto af
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aT
	Fn10157(m, b+1856, b+736, 111680, 3757416)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = f
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 37
	r = *(*float64)(unsafe.Add(a, uint32(d)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = r
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = base.I64_extend_i32_u(J) & 255
	w = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	bS = base.B2i32(w != 72)
	if w != 72 {
		goto ag
	}
	if J&255 != 1 {
		goto m
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto J
	}
	h = base.I32_trunc_sat_f64_u(r)
ah:
	if 2147483646 < uint32(h) {
		goto K
	}
	if base.F64_ne(r, base.F64_convert_i32_u(h)) != 0 {
		goto K
	}
	gm = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	aj = base.I32_trunc_sat_f64_u(gm)
	K = e + aj
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(bT) <= uint32(h) {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(bU) <= uint32(h) {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+bV+h<<3)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = n
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a5
	fk = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fk
	if base.I32_wrap_i64(a5) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(aj)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fl
	Fn9424(m, b+1744, b+624, h)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
aj:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fn
p:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if fo != 1 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_add(gr, float64(1))
al:
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 37
	u = *(*float64)(unsafe.Add(a, uint32(d)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = u
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = base.I64_extend_i32_u(Q) & 255
	if w != 72 {
		goto am
	}
	if Q&255 != 1 {
		goto q
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto L
	}
	k = base.I32_trunc_sat_f64_u(u)
an:
	if 2147483646 < uint32(k) {
		goto M
	}
	if base.F64_ne(u, base.F64_convert_i32_u(k)) != 0 {
		goto M
	}
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	at = base.I32_trunc_sat_f64_u(gs)
	R = e + at
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(cj) <= uint32(k) {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(ck) <= uint32(k) {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+cl+k<<3)))
	if q == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(q) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = q
s:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ba
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fJ
	if base.I32_wrap_i64(ba) != 0 {
		goto ap
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(at)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bb
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fK
	Fn9424(m, b+1680, b+480, k)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
ap:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fM
t:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fQ
	Fn7167(m, b+1680, b+464, b+448)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fW
	Fn9870(m, b+4000, b+432, b+416, b+400)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fY
aq:
	if base.I32_wrap_i64(y) == 1 {
		bd = y
		goto ar
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f0
	Fn9067(m, b+4000, b+48)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bc
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f1
	bd = bc & 4294967295
ar:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f3
	if base.I32_wrap_i64(bd) != 4 {
		goto as
	}
	be = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = be
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	Fn9085(m, b+1472, b+32)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b))) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f7
	Fn9070(m, b+4000, 0, b+16, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f9
at:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gb
	goto Z
a:
	return
f:
	U = *(*float64)(unsafe.Add(a, uint32(d)+184))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = base.I64_extend_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = U
	bh = *(*float64)(unsafe.Add(a, uint32(l6)))
	ay = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if ay != 1 {
		goto au
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(bh, U) != 0 {
		goto e
	}
	goto b
R:
	if E&255 == 0 {
		goto f
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cF
	bq = Fn10003(m, b+1360)
	a = m.M
	if bq != 0 {
		goto b
	}
	goto f
e:
	az = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1944)))
	if az == 1 {
		aB = az
		goto av
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cP
	Fn9067(m, b+4000, b+1280)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aA
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cQ
	aB = aA & 4294967295
av:
	if base.I32_wrap_i64(aB) != 4 {
		goto aw
	}
	aC = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aD
	Fn9085(m, b+1664, b+1264)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cU
	Fn9070(m, b+4000, 0, b+1248, b+1232)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aE
	goto b
au:
	Z = base.I32_wrap_i64(ay)
	if Z&-129 != 67 {
		goto ax
	}
	if v&127 == 67 {
		goto ay
	}
ax:
	if Z != v {
		goto b
	}
	if v != 4 {
		goto az
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cJ
	br = Fn10146(m, b+1344, b+1328)
	a = m.M
	if br == 0 {
		goto e
	}
	goto b
ay:
	cK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cN
	bs = Fn10130(m, b+1312, b+1296)
	a = m.M
	if bs == 0 {
		goto b
	}
	goto e
az:
	if base.I32_trunc_sat_f64_u(bh) == base.I32_trunc_sat_f64_u(U) {
		goto e
	}
	goto b
aw:
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_add(gd, float64(1))
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aG
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cV
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 4016
	return
c:
	av = 0
	aw = Fn10106(m, av, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+aw))) = av
	Y = base.F64_convert_i32_u(aw)
	goto h
T:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c0
	Fn9872(m, b+1888, b+1216)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto U
V:
	aa = base.I32_wrap_i64(aJ)
	F = base.I32_wrap_i64(aK)
	if F&-129 != 67 {
		goto aA
	}
	if aa&-129 == 67 {
		goto aB
	}
aA:
	if F != aa {
		goto d
	}
	if F != 4 {
		goto aC
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c4
	by = Fn10146(m, b+1200, b+1184)
	a = m.M
	if by == 0 {
		goto c
	}
	goto d
aC:
	if base.I32_trunc_sat_f64_u(bi) == base.I32_trunc_sat_f64_u(bj) {
		goto c
	}
	goto d
aB:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c8
	bz = Fn10130(m, b+1168, b+1152)
	a = m.M
	if bz == 0 {
		goto d
	}
	goto c
D:
	db = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dc
	goto X
W:
	if G&255 == 0 {
		goto E
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = da
	bA = Fn10003(m, b+1136)
	a = m.M
	if bA == 0 {
		goto E
	}
	goto D
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = f
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+656)))
	gh = *(*float64)(unsafe.Add(a, uint32(d)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aO
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = C
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ds
	Fn9933(m, b+4000, b+1040, b+1024, b+1008, b+992, b+976)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = du
	goto F
Y:
	if H&255 == 0 {
		goto g
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dl
	bD = Fn10003(m, b+1056)
	a = m.M
	if bD != 0 {
		goto F
	}
	goto g
G:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dH
	bH = Fn10149(m, b+880, b+864)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if 0 < bH {
		Y = X
		goto h
	}
	goto aa
j:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = aQ
	goto k
i:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dV
	Fn9878(m, b+4000, b+816, b+800)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dX
	y = S
	goto l
ab:
	if ae&-129 != 67 {
		goto i
	}
	if S != 1 {
		goto i
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dP
	Fn9060(m, b+4000, b+848, b+832)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dR
	y = 1
	goto l
H:
	if base.F64_gt(z, float64(0)) != 0 {
		goto aD
	}
	af = 0
aE:
	g = af
	goto ac
aD:
	af = -1
	goto aE
I:
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dL
	Fn9878(m, b+1920, b+784, b+768)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	y = 1
	goto l
ad:
	if l&4398046511104 != 0 {
		ah = b + 4000
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
n:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = a4
	goto o
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = f
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+672)))
	s = *(*float64)(unsafe.Add(a, uint32(d)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = base.I64_extend_i32_u(L) & 255
	x = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	bZ = base.B2i32(x != 72)
	if x != 72 {
		goto aF
	}
	if L&255 != 1 {
		goto u
	}
	if base.F64_gt(s, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto N
	}
	i = base.I32_trunc_sat_f64_u(s)
aG:
	if 2147483646 < uint32(i) {
		goto O
	}
	if base.F64_ne(s, base.F64_convert_i32_u(i)) != 0 {
		goto O
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	am = base.I32_trunc_sat_f64_u(gn)
	N = e + am
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(b0) <= uint32(i) {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(b1) <= uint32(i) {
		goto v
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+b2+i<<3)))
	if o == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(o) {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = o
w:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aW
	eE = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eE
	if base.I32_wrap_i64(aW) != 0 {
		goto aI
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(am)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eF
	Fn9424(m, b+1792, b+288, i)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
aI:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eH
x:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if eI != 1 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_add(gp, float64(1))
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+688)))
	t = *(*float64)(unsafe.Add(a, uint32(d)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = base.I64_extend_i32_u(O) & 255
	if x != 72 {
		goto aL
	}
	if O&255 != 1 {
		goto y
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto P
	}
	j = base.I32_trunc_sat_f64_u(t)
aM:
	if 2147483646 < uint32(j) {
		goto Q
	}
	if base.F64_ne(t, base.F64_convert_i32_u(j)) != 0 {
		goto Q
	}
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ap = base.I32_trunc_sat_f64_u(gq)
	P = e + ap
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(b8) <= uint32(j) {
		goto z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(b9) <= uint32(j) {
		goto z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+ca+j<<3)))
	if p == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(p) {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = p
A:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a1
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e5
	if base.I32_wrap_i64(a1) != 0 {
		goto aO
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(ap)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e6
	Fn9424(m, b+1728, b+144, j)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
aO:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e8
B:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fc
	Fn7167(m, b+1728, b+128, b+112)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	A = Fn10049(m, bG, 72)
	a = m.M
	B = e + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = ar
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fe
	Fn10109(m, A, ar, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(A)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fh
	Fn9301(m, b+4000, b+80, b+64)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fj
	goto aq
m:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = el
	Fn9878(m, b+4000, b+688, b+672)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = en
	goto p
ag:
	if w&-129 != 67 {
		goto m
	}
	if J&255 != 1 {
		goto m
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ef
	Fn9060(m, b+4000, b+720, b+704)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eh
	goto p
J:
	if base.F64_gt(r, float64(0)) != 0 {
		goto aP
	}
	ai = 0
aQ:
	h = ai
	goto ah
aP:
	ai = -1
	goto aQ
K:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eb
	Fn9878(m, b+1760, b+656, b+640)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto p
ai:
	if n&4398046511104 != 0 {
		ak = b + 4000
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto o
v:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = aV
	goto w
u:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eB
	Fn9878(m, b+4000, b+352, b+336)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eD
	goto x
aF:
	if x&-129 != 67 {
		goto u
	}
	if L&255 != 1 {
		goto u
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ev
	Fn9060(m, b+4000, b+384, b+368)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ex
	goto x
N:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aR
	}
	al = 0
aS:
	i = al
	goto aG
aR:
	al = -1
	goto aS
O:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = er
	Fn9878(m, b+1840, b+320, b+304)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto x
aH:
	if o&4398046511104 != 0 {
		an = b + 4000
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto w
aJ:
	aY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aY
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aZ
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	Fn9558(m, b+4000, b+272, b+256)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eM
	goto aK
z:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = a0
	goto A
y:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e2
	Fn9878(m, b+4000, b+208, b+192)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e4
	goto B
aL:
	if x&-129 != 67 {
		goto y
	}
	if O&255 != 1 {
		goto y
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eW
	Fn9060(m, b+4000, b+240, b+224)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eY
	goto B
P:
	if base.F64_gt(t, float64(0)) != 0 {
		goto aT
	}
	ao = 0
aU:
	j = ao
	goto aM
aT:
	ao = -1
	goto aU
Q:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eQ
	Fn9878(m, b+4000, b+176, b+160)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eS
	goto B
aN:
	if p&4398046511104 != 0 {
		aq = b + 4000
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto A
ak:
	a7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a8
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	Fn9558(m, b+4000, b+608, b+592)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fs
	goto al
r:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = a9
	goto s
q:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fG
	Fn9878(m, b+4000, b+544, b+528)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fI
	goto t
am:
	if w&-129 != 67 {
		goto q
	}
	if Q&255 != 1 {
		goto q
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fA
	Fn9060(m, b+4000, b+576, b+560)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fC
	goto t
L:
	if base.F64_gt(u, float64(0)) != 0 {
		goto aV
	}
	as = 0
aW:
	k = as
	goto an
aV:
	as = -1
	goto aW
M:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fw
	Fn9878(m, b+1696, b+512, b+496)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto t
ao:
	if q&4398046511104 != 0 {
		au = b + 4000
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto s
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_add(gt, float64(1))
	goto at
}
func Fn7358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cb, b, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, X, g, h, cm int32
	var i, B, cn, Y, Z, aa, co, cp, c, ab, j, cq, k, C, cr, ac int32
	var ad, ae, cs, ct, l, cu, cv, af, cw, cx, cy, cz, cA, cB, cC, cD int32
	var ag, ah, ai, cE, cF, cG, aj, n, cH, o, D, cI, ak, al, am, cJ int32
	var cK, an, cL, cM, ao, p, cN, q, E, cO, ap, aq, ar, cP, cQ, cR int32
	var cS, as, at, au, av, r, cT, s, F, cU, aw, ax, ay, cV, cW, az int32
	var t, cX, u, G, cY, aA, aB, aC, cZ, c0, c1, c2, c3, c4, c5, aD int32
	var v, c6, w, H, c7, aE, aF, aG, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, aH, x, ds, y int32
	var I, dt, aI, aJ, aK, du, dv, aL, dw, dx, dy, dz, aM, z, dA, A int32
	var J, dB, aN, aO, aP, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO int32
	var d, K, dP, dQ, aQ, dR, dS, aR, aS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, aT, aU, aV, aW, d5, d6, aX, aY, d7, d8, d9 int64
	var ea, eb, ec, aZ, a0, ed, ee, a1, ef, eg, eh, ei, ej, ek, el, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, L, a2, a3, a4, ew, ex, ey int64
	var ez, eA, eB, a5, eC, eD, a6, eE, eF, a7, eG, eH, eI, eJ, eK, eL int64
	var eM, eN, a8, a9, ba, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, bb, bc, e1, e2, bd, be, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, N, O, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int64
	var bf, bg, fp, fq, bh, bi, bj, bk, fr, fs, ft, fu, fv, fw, bl, fx int64
	var fy, bm, fz, fA, bn, fB, fC, fD, fE, fF, fG, fH, fI, P, Q, fJ int64
	var fK, fL, fM, fN, fO, fP, fQ, bo, fR, fS, fT, fU, fV, fW, bp, fX int64
	var fY, fZ, f0, f1, f2, f3, f4, bq, f5, f6, f7, f8, f9, ga, gb, gc int64
	var br, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, bs, bt, gn, gp, bu int64
	var bv, gq, gr, gs, gt, gu, gv, bw, bx, by, gw, bz, bA, gx, gy, gz int64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, R, S, bB int64
	var bC, gN, gO, gP, gQ, gR, gS, gT, gU, bD, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2 int64
	var g3, bE, bF, g4, g5, g6, g7, bG, g8, g9, e, bH, T, bI, bJ, U float64
	var bK, bL, bM, bN, bO, bP, bQ, ha, hb, hc, hd, he, hf, f, bR, V float64
	var bS, bT, W, bU, hg, hh, hi, hj, bV, bW, bX, bY, bZ, b0, hk, hl float64
	var hm, b1, b2, b3, b4, b5, b6, b7, b8, hn, ho, hp, hq, hr, hs, b9 float64
	var ca float64
	cb = m.G0
	b = cb - 3792
	m.G0 = b
	if 33030144 <= uint32(b+1744) {
		goto p
	}
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cc-(b+1744)) < 131073 {
		goto p
	}
	Fn8678(m, b+1744)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
p:
	d = 0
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
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if K != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	g3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+base.I32_trunc_sat_f64_u(g3))))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(cf)
H:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(aQ+-1) {
		goto I
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto q
	}
r:
	X = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	g4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d1 == 7 {
		goto J
	}
	h = X
K:
	if h == 0 {
		i = X
		goto L
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(g+h)+6)))
	i = cm
L:
	if i == 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(g+i<<2&28)+uint32(_consts[47])))
	if int32(uint32(B)>>16) != i {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g+h)+12))
	Y = g + cn
	Z = B & 65535
	aa = Z << 3
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d2
	g5 = *(*float64)(unsafe.Add(a, uint32(Y+aa+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = g5
M:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aT
	Fn10157(m, b+1472, b+1280, 262944, 3556536)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aV
	c = g
N:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d6
	Fn9120(m, b+1472, 2)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aX
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d8
	ab = 0
	g6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d9 == 7 {
		goto O
	}
	j = ab
P:
	if j == 0 {
		k = ab
		goto Q
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = cq
Q:
	if k == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[48])))
	if int32(uint32(C)>>16) != k {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ac = c + cr
	ad = C & 65535
	ae = ad << 3
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ea
	g7 = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = g7
R:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aZ
	ct = Fn10115(m, 308744)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 72
	bG = base.F64_convert_i32_u(ct)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bG
	Fn9120(m, b+1472, 2)
	a = m.M
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ee
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	l = c + base.I32_trunc_sat_f64_u(g8)
	cu = 72
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cu)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = bG
	cv = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(cv)
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if af != 0 {
		goto S
	}
	cw = Fn10115(m, 308800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(cw)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a1
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eh
	Fn9394(m, b+1472, b+1248, 2224248, b+1232)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
T:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	em = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ek
	Fn9876(m, b+1472, b+1216, b+1200, b+1184, b+1168)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = er
	Fn10157(m, b+1616, b+1152, 149920, 2224320)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = et
	Fn10157(m, b+1600, b+1136, 149944, 2224392)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ev
	Fn10157(m, b+1584, b+1120, 153848, 2224464)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a2 = L & 4294967295
	if a2 != 4 {
		goto U
	}
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a3
	a4 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = a4
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ew
	Fn9070(m, b+1472, 6, b+1088, b+1072)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ez
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	U = g9
V:
	bK = float64(0)
	if base.F64_gt(U, bK)|base.F64_lt(U, bK) != 0 {
		goto d
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(a5+-1) {
		goto W
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) != 1 {
		goto e
	}
b:
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eJ
	aj = 0
	ha = *(*float64)(unsafe.Add(a, uint32(l2)))
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eK == 7 {
		goto X
	}
	n = aj
Y:
	if n == 0 {
		o = aj
		goto Z
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cH
Z:
	if o == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[50])))
	if int32(uint32(D)>>16) != o {
		goto u
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ak = c + cI
	al = D & 65535
	am = al << 3
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eL
	hb = *(*float64)(unsafe.Add(a, uint32(ak+am+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = hb
aa:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	cK = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	an = c + cK
	hc = *(*float64)(unsafe.Add(a, uint32(an)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = hc
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(an)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ba
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eO
	Fn10157(m, b+1552, b+992, 303024, 3556752)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eR
	Fn9876(m, b+1472, b+976, b+960, b+944, b+928)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
d:
	ao = 0
	hd = *(*float64)(unsafe.Add(a, uint32(l2)))
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eX == 7 {
		goto ab
	}
	p = ao
ac:
	if p == 0 {
		q = ao
		goto ad
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cN
ad:
	if q == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[51])))
	if int32(uint32(E)>>16) != q {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ap = c + cO
	aq = E & 65535
	ar = aq << 3
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eY
	he = *(*float64)(unsafe.Add(a, uint32(ap+ar+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = he
ae:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bb
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e2
	Fn9881(m, b+1536, b+896, b+880)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if a2 != 4 {
		goto af
	}
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bd
	be = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = be
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e3
	Fn9070(m, b+1472, 6, b+848, b+832)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e6
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	W = hf
ag:
	bU = float64(0)
	if base.F64_gt(W, bU)|base.F64_lt(W, bU) != 1 {
		goto ah
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fa
	av = 0
	hg = *(*float64)(unsafe.Add(a, uint32(l2)))
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fb == 7 {
		goto ai
	}
	r = av
aj:
	if r == 0 {
		s = av
		goto ak
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cT
ak:
	if s == 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[52])))
	if int32(uint32(F)>>16) != s {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aw = c + cU
	ax = F & 65535
	ay = ax << 3
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fc
	hh = *(*float64)(unsafe.Add(a, uint32(aw+ay+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = hh
al:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fi
	Fn9870(m, b+1472, b+800, b+784, b+768)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
ah:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fk
	az = 0
	hi = *(*float64)(unsafe.Add(a, uint32(l2)))
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fl == 7 {
		goto am
	}
	t = az
an:
	if t == 0 {
		u = az
		goto ao
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cX
ao:
	if u == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[53])))
	if int32(uint32(G)>>16) != u {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aA = c + cY
	aB = G & 65535
	aC = aB << 3
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fm
	hj = *(*float64)(unsafe.Add(a, uint32(aA+aC+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = hj
ap:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bf
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fq
	Fn10157(m, b+1472, b+736, 128032, 3557040)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bh
	Fn10157(m, b+1472, b+720, 128016, 3557112)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bk
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bj
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ft
	Fn9876(m, b+1520, b+704, b+688, b+672, b+656)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(bl+-1) {
		goto aq
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) != 1 {
		goto f
	}
c:
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fE
	aD = 0
	hk = *(*float64)(unsafe.Add(a, uint32(l2)))
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fF == 7 {
		goto ar
	}
	v = aD
as:
	if v == 0 {
		w = aD
		goto at
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = c6
at:
	if w == 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[54])))
	if int32(uint32(H)>>16) != w {
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aE = c + c7
	aF = H & 65535
	aG = aF << 3
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fG
	hl = *(*float64)(unsafe.Add(a, uint32(aE+aG+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = hl
au:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fM
	Fn9870(m, b+1504, b+576, b+560, b+544)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if K != 72 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
	hm = *(*float64)(unsafe.Add(a, uint32(l4)))
	da = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hm))))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(da)
aw:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(bo+-1) {
		goto ax
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto z
	}
g:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(bp+-1) {
		goto ay
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto A
	}
h:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(bq+-1) {
		goto az
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto B
	}
i:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(br+-1) {
		goto aA
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto C
	}
j:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gm
	Fn10157(m, b+1472, b+320, 97528, 3557544)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	dp = Fn10129(m, b+304, 102208, 10)
	a = m.M
	if dp != 0 {
		goto D
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gp
	Fn10157(m, b+1472, b+288, 97528, 3557616)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	dr = Fn10129(m, b+272, 97960, 17)
	a = m.M
	if dr != 0 {
		goto D
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gr
	aH = 0
	hn = *(*float64)(unsafe.Add(a, uint32(l2)))
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gs == 7 {
		goto aB
	}
	x = aH
aC:
	if x == 0 {
		y = aH
		goto aD
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = ds
aD:
	if y == 0 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[55])))
	if int32(uint32(I)>>16) != y {
		goto E
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aI = c + dt
	aJ = I & 65535
	aK = aJ << 3
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gt
	ho = *(*float64)(unsafe.Add(a, uint32(aI+aK+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = ho
aE:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	dv = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	aL = c + dv
	hp = *(*float64)(unsafe.Add(a, uint32(aL)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = hp
	by = int64(*(*uint8)(unsafe.Add(a, uint32(aL)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gw
	Fn10157(m, b+1472, b+240, 303192, 3557760)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bA
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gz
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gC
	Fn9876(m, b+1472, b+224, b+208, b+192, b+176)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
D:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if dy == 0 {
		goto aF
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gG
	Fn9166(m, b+1472, b+160, 169440, b+144, 3557832, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gI
	aM = 0
	hq = *(*float64)(unsafe.Add(a, uint32(l2)))
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gJ == 7 {
		goto aG
	}
	z = aM
aH:
	if z == 0 {
		A = aM
		goto aI
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dA
aI:
	if A == 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[56])))
	if int32(uint32(J)>>16) != A {
		goto F
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aN = c + dB
	aO = J & 65535
	aP = aO << 3
	gK = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gK
	hr = *(*float64)(unsafe.Add(a, uint32(aN+aP+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = hr
aJ:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = S
	bB = 4681984393860874240
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	Fn9876(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
aK:
	m.G0 = b + 3792
	return
a:
	return
G:
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dQ
	Fn9872(m, b+1712, b+1392)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto H
q:
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aR
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aS
	dT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aR
	Fn9878(m, b+1680, b+1360, b+1344)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dW
	Fn10157(m, b+1664, b+1328, 128032, 3556320)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dY
	Fn10157(m, b+1648, b+1312, 128016, 3556392)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d0
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	c = cl
	goto N
I:
	if aQ == 0 {
		goto r
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dS
	ch = Fn10003(m, b+1376)
	a = m.M
	if ch == 0 {
		goto r
	}
	goto q
J:
	h = base.I32_trunc_sat_f64_u(g4)
	goto K
s:
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d4
	Fn9162(m, b+1472, b+1296, 245536, 3556464)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto M
O:
	j = base.I32_trunc_sat_f64_u(g6)
	goto P
t:
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ec
	Fn9162(m, b+1472, b+1264, 303880, 3556608)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto R
S:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(af)
	goto T
U:
	if L == 1 {
		ag = l3
		goto aL
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eB
	Fn9067(m, b+1472, b+1104)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ag = b + 1472
aL:
	e = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto aM
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
	bJ = base.F64_convert_i32_u(ai & 4)
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = bJ
	U = bJ
	goto V
aM:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ah = 0
		goto aO
	}
	bH = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), bH)), e)
	if base.F64_lt(T, float64(0)) != 0 {
		goto aP
	}
	bI = T
aQ:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bI))
aO:
	ai = ah
	goto aN
aP:
	bI = base.F64_add(T, bH)
	goto aQ
e:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(a6+-1) {
		goto aR
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) != 1 {
		goto k
	}
	goto b
W:
	if a5 == 0 {
		goto e
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eD
	cE = Fn10003(m, b+1056)
	a = m.M
	if cE != 0 {
		goto b
	}
	goto e
k:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(a7+-1) {
		goto aS
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto b
	}
	goto d
aR:
	if a6 == 0 {
		goto k
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eF
	cF = Fn10003(m, b+1040)
	a = m.M
	if cF != 0 {
		goto b
	}
	goto k
aS:
	if a7 == 0 {
		goto d
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eH
	cG = Fn10003(m, b+1024)
	a = m.M
	if cG == 0 {
		goto d
	}
	goto b
X:
	n = base.I32_trunc_sat_f64_u(ha)
	goto Y
u:
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eN
	Fn9162(m, b+1472, b+1008, 245448, 3556680)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto aa
ab:
	p = base.I32_trunc_sat_f64_u(hd)
	goto ac
v:
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e0
	Fn9162(m, b+1472, b+912, 269984, 3556824)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto ae
af:
	if L == 1 {
		as = l3
		goto aT
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e8
	Fn9067(m, b+1472, b+864)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	as = b + 1472
aT:
	f = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto aU
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
	bT = base.F64_convert_i32_u(au & 2)
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = bT
	W = bT
	goto ag
aU:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		at = 0
		goto aW
	}
	bR = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bR)), f)
	if base.F64_lt(V, float64(0)) != 0 {
		goto aX
	}
	bS = V
aY:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bS))
aW:
	au = at
	goto aV
aX:
	bS = base.F64_add(V, bR)
	goto aY
ai:
	r = base.I32_trunc_sat_f64_u(hg)
	goto aj
w:
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fe
	Fn9162(m, b+1472, b+816, 269752, 3556896)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto al
am:
	t = base.I32_trunc_sat_f64_u(hi)
	goto an
x:
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fo
	Fn9162(m, b+1472, b+752, 269984, 3556968)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto ap
aZ:
	Fn10017(m, 42, 96824)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if K != 72 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
	hs = *(*float64)(unsafe.Add(a, uint32(l4)))
	dJ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hs))))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(dJ)
a1:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(bD+-1) {
		goto a2
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto m
	}
n:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g2
	goto aK
f:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(bm+-1) {
		goto a3
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) != 1 {
		goto o
	}
	goto c
aq:
	if bl == 0 {
		goto f
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fy
	c3 = Fn10003(m, b+640)
	a = m.M
	if c3 != 0 {
		goto c
	}
	goto f
o:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(bn+-1) {
		goto a4
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto c
	}
	goto l
a3:
	if bm == 0 {
		goto o
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fA
	c4 = Fn10003(m, b+624)
	a = m.M
	if c4 != 0 {
		goto c
	}
	goto o
a4:
	if bn == 0 {
		goto l
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fC
	c5 = Fn10003(m, b+608)
	a = m.M
	if c5 == 0 {
		goto l
	}
	goto c
ar:
	v = base.I32_trunc_sat_f64_u(hk)
	goto as
y:
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fI
	Fn9162(m, b+1472, b+592, 269176, 3557184)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto au
av:
	fN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fO
	Fn9872(m, b+1472, b+528)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fQ
	goto aw
aF:
	Fn10017(m, 42, 96824)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn10017(m, 42, 96824)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn10017(m, 42, 96824)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn10017(m, 42, 96824)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn10017(m, 42, 96824)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if dd == 0 {
		goto a8
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fW
	Fn9166(m, b+1696, b+496, 136208, b+480, 3557256, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto g
ax:
	if bo == 0 {
		goto g
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fS
	dc = Fn10003(m, b+512)
	a = m.M
	if dc == 0 {
		goto g
	}
	goto z
A:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if dg == 0 {
		goto a7
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f2
	Fn9166(m, b+1472, b+448, 149920, b+432, 3557328, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f4
	goto h
ay:
	if bp == 0 {
		goto h
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fY
	df = Fn10003(m, b+464)
	a = m.M
	if df == 0 {
		goto h
	}
	goto A
B:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if dj == 0 {
		goto a6
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ga
	Fn9166(m, b+1472, b+400, 153848, b+384, 3557400, 1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gc
	goto i
az:
	if bq == 0 {
		goto i
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f6
	di = Fn10003(m, b+416)
	a = m.M
	if di == 0 {
		goto i
	}
	goto B
C:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if dm == 0 {
		goto a5
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gi
	Fn9166(m, b+1472, b+352, 149944, b+336, 3557472, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gk
	goto j
aA:
	if br == 0 {
		goto j
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ge
	dl = Fn10003(m, b+368)
	a = m.M
	if dl == 0 {
		goto j
	}
	goto C
aB:
	x = base.I32_trunc_sat_f64_u(hn)
	goto aC
E:
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gv
	Fn9162(m, b+1472, b+256, 245448, 3557688)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto aE
aG:
	z = base.I32_trunc_sat_f64_u(hq)
	goto aH
F:
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gM
	Fn9162(m, b+1472, b+128, 245008, 3557904)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto aJ
a0:
	gR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gS
	Fn9872(m, b+1472, b+48)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gU
	goto a1
m:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if dM == 0 {
		goto aZ
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g0
	Fn9166(m, b+1472, b+16, 136208, b, 3557976, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto n
a2:
	if bD == 0 {
		goto n
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gW
	dL = Fn10003(m, b+32)
	a = m.M
	if dL == 0 {
		goto n
	}
	goto m
	goto m
}
func Fn7917(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var bP, a, bQ, bR, c, d, bS, bT, bU, bV, e, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var f, dw float64
	var g, dx, h, i, dy, dz, dA, dB, j, k, l, dC, dD, dE, n, o int64
	var p, dF, dG, dH, q, r, s, dI, dJ, dK, t, u, v, dL, dM, dN int64
	var w, x, y, dO, dP, dQ, z, A, B, dR, dS, dT, C, D, E, dU int64
	var dV, dW, F, G, H, dX, dY, dZ, I, J, K, d0, d1, d2, L, N int64
	var O, d3, d4, d5, P, Q, R, d6, d7, d8, S, T, U, d9, ea, eb int64
	var V, W, X, ec, ed, ee, Y, Z, aa, ef, eg, eh, ab, ac, ad, ei int64
	var ej, ek, ae, af, ag, el, em, en, ah, ai, aj, eo, ep, eq, ak, al int64
	var am, er, es, et, an, ao, ap, eu, ev, ew, aq, ar, as, ex, ey, ez int64
	var at, au, av, eA, eB, eC, aw, ax, ay, eD, eE, eF, az, aA, aB, eG int64
	var eH, eI, aC, aD, aE, eJ, eK, eL, aF, aG, aH, eM, eN, eO, aI, aJ int64
	var aK, eP, eQ, eR, aL, aM, aN, eS, eT, eU, aO, aP, aQ, eV, eW, eX int64
	var aR, aS, aT, eY, eZ, e0, aU, aV, aW, e1, e2, e3, aX, aY, aZ, e4 int64
	var e5, e6, a0, a1, a2, e7, e8, e9, a3, a4, a5, fa, fb, fc, a6, a7 int64
	var a8, fd, fe, ff, a9, ba, bb, fg, fh, fi, bc, bd, be, fj, fk, fl int64
	var bf, bg, bh, fm, fn, fo, bi, bj, bk, fp, fq, fr, bl, bm, bn, fs int64
	var ft, fu, bo, bp, bq, fv, fw, fx, br, bs, bt, fy, fz, fA, bu, bv int64
	var bw, fB, fC, fD, bx, by, bz, fE, fF, fG, bA, bB, bC, fH, fI, fJ int64
	var bD, bE, bF, fK, fL, fM, bG, bH, bI, fN, fO, fP, bJ, bK, bL, fQ int64
	var fR, fS, bM, bN, bO, fT, fU, fV, fW int64
	bP = m.G0
	a = bP - 6016
	m.G0 = a
	if 33030144 <= uint32(a+3968) {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bQ-(a+3968)) < 131073 {
		goto b
	}
	Fn8678(m, a+3968)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(b, _consts[57]))
	d = Fn10114(m, l1, 1)
	b = m.M
	bS = Fn10113(m, c+2672, d)
	b = m.M
	f = base.F64_convert_i32_u(bS)
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = g
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = dx
	Fn10157(m, a+3936, a+2352, 376, 3712488)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(b, _consts[0]))
	e = d + bV
	bW = 6
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(bW)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = f
	Fn10056(m, d)
	b = m.M
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = h
	i = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = h
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = dB
	Fn9136(m, a+3904, a+2336, a+2320, a+2304, bU)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn10113(m, c+2673, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3872)) = base.F64_convert_i32_u(bY)
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = j
	k = 4689189905874550784
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = l
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = dE
	Fn9216(m, a+3904, a+2288, a+2272, a+2256)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn10113(m, c+2674, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = base.F64_convert_i32_u(b0)
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = n
	o = 4691151846935363584
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = p
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = dH
	Fn9216(m, a+3904, a+2240, a+2224, a+2208)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn10113(m, c+2675, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = base.F64_convert_i32_u(b2)
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = q
	r = 4691191017037103104
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = s
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = dK
	Fn9216(m, a+3904, a+2192, a+2176, a+2160)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn10113(m, c+2676, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = base.F64_convert_i32_u(b4)
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = t
	u = 4691194453010939904
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = v
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dN
	Fn9430(m, a+3904, a+2144, a+2128, a+2112)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn10113(m, c+2677, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = base.F64_convert_i32_u(b6)
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = w
	x = 4691195140205707264
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = y
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dQ
	Fn9430(m, a+3904, a+2096, a+2080, a+2064)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn10113(m, c+2678, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = base.F64_convert_i32_u(b8)
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = z
	A = 4691196514595241984
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = B
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = dT
	Fn9430(m, a+3904, a+2048, a+2032, a+2016)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn10113(m, c+2679, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(ca)
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = C
	D = 4691198301301637120
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = E
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = dW
	Fn9430(m, a+3904, a+2000, a+1984, a+1968)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = Fn10113(m, c+2680, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_convert_i32_u(cc)
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = F
	G = 4691199263374311424
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = H
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = dZ
	Fn9430(m, a+3904, a+1952, a+1936, a+1920)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = Fn10113(m, c+2681, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = base.F64_convert_i32_u(ce)
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = I
	J = 4691199950569078784
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = K
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = d2
	Fn9430(m, a+3904, a+1904, a+1888, a+1872)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = Fn10113(m, c+2682, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = base.F64_convert_i32_u(cg)
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = L
	N = 4691200225446985728
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = O
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = d5
	Fn9430(m, a+3904, a+1856, a+1840, a+1824)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn10113(m, c+2683, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(ci)
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = P
	Q = 4691201599836520448
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = R
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = d8
	Fn9430(m, a+3904, a+1808, a+1792, a+1776)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn10113(m, c+2684, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = base.F64_convert_i32_u(ck)
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = S
	T = 4691140714380132352
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = U
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eb
	Fn9430(m, a+3904, a+1760, a+1744, a+1728)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = Fn10113(m, c+2685, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3488)) = base.F64_convert_i32_u(cm)
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = V
	W = 4691202974226055168
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = X
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ee
	Fn9430(m, a+3904, a+1712, a+1696, a+1680)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn10113(m, c+2686, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = base.F64_convert_i32_u(co)
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = Y
	Z = 4691197201790009344
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aa
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eh
	Fn9430(m, a+3904, a+1664, a+1648, a+1632)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn10113(m, c+2687, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = base.F64_convert_i32_u(cq)
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = ab
	ac = 4691204486054543360
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ad
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ek
	Fn9430(m, a+3904, a+1616, a+1600, a+1584)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn10113(m, c+2688, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3392)) = base.F64_convert_i32_u(cs)
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ae
	af = 4691204760932450304
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ag
	el = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = en
	Fn9430(m, a+3904, a+1568, a+1552, a+1536)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn10113(m, c+2689, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3360)) = base.F64_convert_i32_u(cu)
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = ah
	ai = 4691183732772569088
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aj
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = eq
	Fn9430(m, a+3904, a+1520, a+1504, a+1488)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = Fn10113(m, c+2690, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3328)) = base.F64_convert_i32_u(cw)
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ak
	al = 4686360450139422720
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = am
	er = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = et
	Fn9430(m, a+3904, a+1472, a+1456, a+1440)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = Fn10113(m, c+2691, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3296)) = base.F64_convert_i32_u(cy)
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = an
	ao = 4691205173249310720
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ao
	ap = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ap
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ew
	Fn9430(m, a+3904, a+1424, a+1408, a+1392)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = Fn10113(m, c+2692, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_convert_i32_u(cA)
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = aq
	ar = 4691183320455708672
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = as
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ez
	Fn9430(m, a+3904, a+1376, a+1360, a+1344)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = Fn10113(m, c+2693, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = base.F64_convert_i32_u(cC)
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = at
	au = 4691206822516752384
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = au
	av = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = av
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = eC
	Fn9430(m, a+3904, a+1328, a+1312, a+1296)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn10113(m, c+2694, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_u(cE)
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = aw
	ax = 4691207097394659328
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ay
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = eF
	Fn9430(m, a+3904, a+1280, a+1264, a+1248)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = Fn10113(m, c+2695, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = base.F64_convert_i32_u(cG)
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = az
	aA = 4691197751545823232
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = aA
	aB = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aB
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eI
	Fn9430(m, a+3904, a+1232, a+1216, a+1200)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn10113(m, c+2696, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_convert_i32_u(cI)
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aC
	aD = 4691198026423730176
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aE
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eL
	Fn9430(m, a+3904, a+1184, a+1168, a+1152)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = Fn10113(m, c+2697, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = base.F64_convert_i32_u(cK)
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = aF
	aG = 4691108141348159488
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = aG
	aH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aH
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eO
	Fn9430(m, a+3904, a+1136, a+1120, a+1104)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = Fn10113(m, c+2698, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = base.F64_convert_i32_u(cM)
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aI
	aJ = 4691209433856868352
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aK
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eR
	Fn9430(m, a+3904, a+1088, a+1072, a+1056)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = Fn10113(m, c+2699, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = base.F64_convert_i32_u(cO)
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aL
	aM = 4691209708734775296
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aM
	aN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aN
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = eU
	Fn9430(m, a+3904, a+1040, a+1024, a+1008)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn10113(m, c+2700, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = base.F64_convert_i32_u(cQ)
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aO
	aP = 4691209983612682240
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = aP
	aQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aQ
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eX
	Fn9430(m, a+3904, a+992, a+976, a+960)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = Fn10113(m, c+2701, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = base.F64_convert_i32_u(cS)
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aR
	aS = 4683475331628138496
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = aS
	aT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aT
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = e0
	Fn9430(m, a+3904, a+944, a+928, a+912)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn10113(m, c+2702, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2944)) = base.F64_convert_i32_u(cU)
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = aU
	aV = 4691210258490589184
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = aV
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aW
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = e3
	Fn9430(m, a+3904, a+896, a+880, a+864)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn10113(m, c+2704, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2912)) = base.F64_convert_i32_u(cW)
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = aX
	aY = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = aY
	aZ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aZ
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = e6
	Fn9430(m, a+3904, a+848, a+832, a+816)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = Fn10113(m, c+2705, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = base.F64_convert_i32_u(cY)
	a0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = a0
	a1 = 4691182908138848256
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = a1
	a2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = a2
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = e9
	Fn9430(m, a+3904, a+800, a+784, a+768)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = Fn10113(m, c+2706, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = base.F64_convert_i32_u(c0)
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = a3
	a4 = 4691182495821987840
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = a4
	a5 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = a5
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fc
	Fn9430(m, a+3904, a+752, a+736, a+720)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn10113(m, c+2707, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = base.F64_convert_i32_u(c2)
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = a6
	a7 = 4691184145089429504
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = a7
	a8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = a8
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ff
	Fn9430(m, a+3904, a+704, a+688, a+672)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = Fn10113(m, c+2708, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = base.F64_convert_i32_u(c4)
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = a9
	ba = 4691211907758030848
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = ba
	bb = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bb
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = fi
	Fn9430(m, a+3904, a+656, a+640, a+624)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = Fn10113(m, c+2709, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = base.F64_convert_i32_u(c6)
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bc
	bd = 4691216030926635008
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bd
	be = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = be
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fl
	Fn9430(m, a+3904, a+608, a+592, a+576)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = Fn10113(m, c+2710, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(c8)
	bf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bf
	bg = 4691133842432458752
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bg
	bh = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bh
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fo
	Fn9430(m, a+3904, a+560, a+544, a+528)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = Fn10113(m, c+2711, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = base.F64_convert_i32_u(da)
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bi
	bj = 4691184557406289920
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bj
	bk = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bk
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fr
	Fn9430(m, a+3904, a+512, a+496, a+480)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn10113(m, c+2712, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = base.F64_convert_i32_u(dc)
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bl
	bm = 4691134667066179584
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bm
	bn = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bn
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = fu
	Fn9430(m, a+3904, a+464, a+448, a+432)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = Fn10113(m, c+2713, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(de)
	bo = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bo
	bp = 4691135354260946944
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bp
	bq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bq
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fx
	Fn9430(m, a+3904, a+416, a+400, a+384)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = Fn10113(m, c+2714, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = base.F64_convert_i32_u(dg)
	br = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = br
	bs = 4691216443243495424
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bs
	bt = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bt
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fA
	Fn9430(m, a+3904, a+368, a+352, a+336)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn10113(m, c+2715, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = base.F64_convert_i32_u(di)
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bu
	bv = 4691216992999309312
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bv
	bw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bw
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fD
	Fn9430(m, a+3904, a+320, a+304, a+288)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = Fn10113(m, c+2716, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(dk)
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bx
	by = 4691197476667916288
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = by
	bz = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bz
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = fG
	Fn9430(m, a+3904, a+272, a+256, a+240)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn10113(m, c+2717, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_convert_i32_u(dm)
	bA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bA
	bB = 4691218367388844032
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bB
	bC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bC
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fJ
	Fn9430(m, a+3904, a+224, a+208, a+192)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = Fn10113(m, c+2718, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = base.F64_convert_i32_u(do)
	bD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bD
	bE = 4691218779705704448
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bE
	bF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bF
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fM
	Fn9430(m, a+3904, a+176, a+160, a+144)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = Fn10113(m, c+2719, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(dq)
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bG
	bH = 4691141813891760128
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bH
	bI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bI
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fP
	Fn9430(m, a+3904, a+128, a+112, a+96)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = Fn10113(m, c+2720, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_u(ds)
	bJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bJ
	bK = 4691219192022564864
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bK
	bL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bL
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fS
	Fn9430(m, a+3904, a+80, a+64, a+48)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = Fn10113(m, c+2721, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = base.F64_convert_i32_u(du)
	bM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bM
	bN = 4691219604339425280
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = bN
	bO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bO
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a))) = fV
	Fn9430(m, a+3904, a+32, a+16, a)
	b = m.M
	dv = m.ExcPending
	if dv == 0 {
		fW = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fW
		dw = *(*float64)(unsafe.Add(b, uint32(e)+8))
		*(*float64)(unsafe.Add(b, uint32(l0))) = dw
		m.G0 = a + 6016
		return
	}
a:
	return
}
func Fn8230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c5, b, c6, c7, c, k, d, aH, aI, z, c8, A, af, c9, aJ, aK int32
	var aL, da, db, dc, aM, B, dd, C, ag, de, aN, aO, aP, df, dg, aQ int32
	var D, dh, E, ah, di, aR, aS, aT, dj, F, aU, dk, dl, G, dm, H int32
	var ai, dn, aV, aW, aX, do, dp, dq, aY, o, dr, I, aj, ds, aZ, a0 int32
	var a1, a2, dt, a3, J, du, K, ak, dv, a4, a5, a6, dw, a7, p, dx int32
	var L, al, dy, a8, a9, ba, bb, dz, bc, N, dA, O, am, dB, bd, be int32
	var bf, dC, bg, P, dD, Q, an, dE, bh, bi, bj, dF, dG, q, R, dH int32
	var g, bk, dI, dJ, dK, dL, dM, dN, dO, dP, bl, r, dQ, S, ao, dR int32
	var bm, bn, bo, bp, dS, bq, T, dT, U, ap, dU, br, bs, bt, dV, bu int32
	var bv, s, V, dW, h, bw, dX, dY, dZ, d0, bx, d1, d2, by, d3, d4 int32
	var t, d5, W, aq, d6, bz, bA, bB, bC, d7, bD, X, d8, Y, ar, d9 int32
	var bE, bF, bG, ea, bH, bI, u, Z, eb, i, bJ, ec, ed, ee, ef, bK int32
	var eg, eh, ei, ej, bL, v, ek, aa, as, el, bM, bN, bO, bP, em, bQ int32
	var ab, en, ac, at, eo, bR, bS, bT, ep, bU, bV, w, ad, eq, j, bW int32
	var er, es, et, eu, bX, ev, ew, ex, ey, bY, x, ez, ae, au, eA, bZ int32
	var b0, b1, b2, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO int32
	var f, l, b3, eP, eQ, eR, eS, b4, b5, eT, eU, b6, av, eV, eW, eX int64
	var eY, b7, b8, aw, eZ, e0, e1, e2, e3, b9, ca, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, ax, fc, fd, fe, cb, cc, n, cd, ff, fg, fh, ce, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, ay, fs, ft, cf, fu, fv, fw int64
	var fx, fy, fz, fA, fB, az, fC, fD, fE, fF, fG, cg, ch, fH, fI, fJ int64
	var fK, ci, cj, fL, fM, fN, fO, ck, fP, fQ, fR, fS, cl, cm, fT, fU int64
	var cn, co, cp, fV, aA, cq, cr, cs, fW, aB, ct, cu, fX, fY, fZ, cv int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, aC, ga, cw, gb, gc, gd int64
	var ge, gf, gg, gh, cx, gi, gj, gk, gl, gm, gn, cy, cz, gp, gq, cA int64
	var cB, gr, gs, gt, cC, gu, gv, gw, gx, gy, gz, gA, gB, aD, gC, cD int64
	var gD, gE, gF, gG, gH, gI, gJ, cE, gK, gL, gM, gN, gO, gP, cF, cG int64
	var gQ, gR, cH, cI, cJ, gS, aE, cK, cL, gT, gU, gV, gW, gX, cM, gY int64
	var gZ, g0, g1, g2, g3, g4, g5, aF, g6, cN, g7, g8, g9, ha, hb, hc int64
	var hd, cO, he, hf, hg, hh, hi, hj, cP, cQ, hk, hl, cR, cS, cT, hm int64
	var aG, cU, cV, hn, ho, hp, hq, hr, cW, hs, ht, hu, hv int64
	var e, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK float64
	var hL, hM, hN, hO, hP, hQ, hR, hS, cX, cY, y, hT, hU, hV, hW, hX float64
	var hY, hZ, cZ, c0, h0, h1, h2, h3, h4, h5, h6, c1, c2, h7, h8, h9 float64
	var ia, ib, ic, id, c3, c4, ie, ig float64
	c5 = m.G0
	b = c5 - 3360
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(c6-(b+1296)) < 131073 {
		goto j
	}
	Fn8678(m, b+1296)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
j:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn10114(m, l1, 8)
	a = m.M
	d = c + k
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = e
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(l)
	aH = base.I32_wrap_i64(l)
	if uint32(aH) < 3 {
		goto S
	}
	Fn10056(m, k)
	a = m.M
S:
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(b3) != 0 {
		av = b3
		goto T
	}
	aI = 0
	hw = *(*float64)(unsafe.Add(a, uint32(l2)))
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eP == 7 {
		goto U
	}
	z = aI
V:
	if z == 0 {
		A = aI
		goto W
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = c8
W:
	if A == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[58])))
	if int32(uint32(af)>>16) != A {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aJ = c + c9
	aK = af & 65535
	aL = aK << 3
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eQ
	hx = *(*float64)(unsafe.Add(a, uint32(aJ+aL+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = hx
X:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b4
	Fn10157(m, b+1264, b+1000, 139232, 3087528)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eU
	b6 = 2
	dc = Fn10129(m, b+984, 139328, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = b6
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(dc)
	av = b6
T:
	aM = 0
	hy = *(*float64)(unsafe.Add(a, uint32(l2)))
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eV == 7 {
		goto Y
	}
	B = aM
Z:
	if B == 0 {
		C = aM
		goto aa
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dd
aa:
	if C == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[59])))
	if int32(uint32(ag)>>16) != C {
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aN = c + de
	aO = ag & 65535
	aP = aO << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eW
	hz = *(*float64)(unsafe.Add(a, uint32(aN+aP+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = hz
ab:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b7
	Fn10157(m, b+3344, b+952, 263216, 3087672)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aw
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eZ
	hA = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = hA
	if uint32(base.I32_wrap_i64(aw)) < 3 {
		goto ac
	}
	Fn10056(m, k)
	a = m.M
ac:
	aQ = 0
	hB = *(*float64)(unsafe.Add(a, uint32(l2)))
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e0 == 7 {
		goto ad
	}
	D = aQ
ae:
	if D == 0 {
		E = aQ
		goto af
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = dh
af:
	if E == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[60])))
	if int32(uint32(ah)>>16) != E {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	aR = c + di
	aS = ah & 65535
	aT = aS << 3
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = e1
	hC = *(*float64)(unsafe.Add(a, uint32(aR+aT+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = hC
ag:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b9
	F = 0
	aU = Fn10106(m, F, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aU))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aU)
	dk = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if dk == F {
		goto ah
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e7
	Fn9166(m, b+1232, b+920, 263216, b+904, 3087816, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	hD = *(*float64)(unsafe.Add(a, uint32(l2)))
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e8 == 7 {
		goto ai
	}
	G = 0
aj:
	if G == 0 {
		H = F
		goto ak
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = dm
ak:
	if H == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[61])))
	if int32(uint32(ai)>>16) != H {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	aV = c + dn
	aW = ai & 65535
	aX = aW << 3
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = e9
	hE = *(*float64)(unsafe.Add(a, uint32(aV+aX+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = hE
al:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ax
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fc
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ax)
	hF = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = hF
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto am
	}
	Fn10056(m, k)
	a = m.M
am:
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fe
	cb = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cb
	cc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cc
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = n
	cd = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = n
	Fn8869(m, b+3344, b+872, b+856, b+840)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fg
	dq = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if dq == 0 {
		goto an
	}
	aY = 0
	hG = *(*float64)(unsafe.Add(a, uint32(l2)))
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fh == 7 {
		goto ao
	}
	o = aY
ap:
	if o == 0 {
		I = aY
		goto aq
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	I = dr
aq:
	if I == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[62])))
	if int32(uint32(aj)>>16) != I {
		goto o
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	ds = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aZ = c + ds
	a0 = aj & 65535
	a1 = 3
	a2 = a0 << (uint(a1) % 32)
	hH = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(aZ+a2+aj&65528)+8)) = hH
	*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a2&524224))) = uint8(ce)
	if uint32(base.I32_wrap_i64(ce)) < uint32(a1) {
		goto p
	}
	Fn10056(m, o)
	a = m.M
p:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fn
	a3 = 0
	hI = *(*float64)(unsafe.Add(a, uint32(l2)))
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fo == 7 {
		goto ar
	}
	J = a3
as:
	if J == 0 {
		K = a3
		goto at
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = du
at:
	if K == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[63])))
	if int32(uint32(ak)>>16) != K {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	a4 = c + dv
	a5 = ak & 65535
	a6 = a5 << 3
	fp = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fp
	hJ = *(*float64)(unsafe.Add(a, uint32(a4+a6+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = hJ
au:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ay
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fs
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(ay)
	hK = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = hK
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto av
	}
	Fn10056(m, k)
	a = m.M
av:
	if aH == 0 {
		goto aw
	}
	a7 = 0
	hL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ft == 7 {
		goto ax
	}
	p = a7
ay:
	if p == 0 {
		L = a7
		goto az
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	L = dx
az:
	if L == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[64])))
	if int32(uint32(al)>>16) != L {
		goto r
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	a8 = c + dy
	a9 = al & 65535
	ba = 3
	bb = a9 << (uint(ba) % 32)
	hM = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(a8+bb+al&65528)+8)) = hM
	*(*uint8)(unsafe.Add(a, uint32(a8+a9+bb&524224))) = uint8(cf)
	if uint32(base.I32_wrap_i64(cf)) < uint32(ba) {
		goto s
	}
	Fn10056(m, p)
	a = m.M
s:
	bc = 0
	hN = *(*float64)(unsafe.Add(a, uint32(l2)))
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fy == 7 {
		goto aA
	}
	N = bc
aB:
	if N == 0 {
		O = bc
		goto aC
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = dA
aC:
	if O == 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[65])))
	if int32(uint32(am)>>16) != O {
		goto t
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bd = c + dB
	be = am & 65535
	bf = be << 3
	fz = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fz
	hO = *(*float64)(unsafe.Add(a, uint32(bd+bf+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = hO
aD:
	az = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = az
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fC
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(az)
	hP = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = hP
	if uint32(base.I32_wrap_i64(az)) < 3 {
		goto aE
	}
	Fn10056(m, k)
	a = m.M
aE:
	bg = 0
	hQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fD == 7 {
		goto aF
	}
	P = bg
aG:
	if P == 0 {
		Q = bg
		goto aH
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = dD
aH:
	if Q == 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[66])))
	if int32(uint32(an)>>16) != Q {
		goto u
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bh = c + dE
	bi = an & 65535
	bj = bi << 3
	fE = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fE
	hR = *(*float64)(unsafe.Add(a, uint32(bh+bj+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = hR
aI:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cg
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fI
	Fn9881(m, b+1216, b+712, b+696)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fK
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cj
	q = b + 1120
	R = b + 680
	dH = m.G0
	g = dH - 48
	m.G0 = g
	bk = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bk == 6 {
		goto aJ
	}
	if bk != 33 {
		goto aK
	}
	fL = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fM
	Fn8721(m, g+32, g+16)
	a = m.M
	fN = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = fO
	Fn8779(m, q, g)
	a = m.M
v:
	m.G0 = g + 48
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(ck+-1) {
		goto aL
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto w
	}
x:
	Fn10017(m, 42, 243456)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
U:
	z = base.I32_trunc_sat_f64_u(hw)
	goto V
k:
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eS
	Fn9162(m, b+3344, b+1016, 149184, 3087456)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto X
Y:
	B = base.I32_trunc_sat_f64_u(hy)
	goto Z
l:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eY
	Fn9162(m, b+3344, b+968, 245536, 3087600)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ab
ad:
	D = base.I32_trunc_sat_f64_u(hB)
	goto ae
m:
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e3
	Fn9162(m, b+3344, b+936, 245536, 3087744)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto ag
b:
	Fn10017(m, 42, 243456)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 243456)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 243456)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn10017(m, 42, 96824)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn10017(m, 42, 96824)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn10017(m, 42, 96824)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn10017(m, 42, 96824)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn10017(m, 42, 96824)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn10017(m, 42, 96824)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn10017(m, 42, 96824)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	G = base.I32_trunc_sat_f64_u(hD)
	goto aj
n:
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fb
	Fn9162(m, b+3344, b+888, 268880, 3087888)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto al
ao:
	o = base.I32_trunc_sat_f64_u(hG)
	goto ap
o:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fl
	Fn9166(m, b+3344, b+824, 268880, b+808, 3087960, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto p
ar:
	J = base.I32_trunc_sat_f64_u(hI)
	goto as
q:
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fr
	Fn9162(m, b+3344, b+792, 261352, 3088032)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto au
ax:
	p = base.I32_trunc_sat_f64_u(hL)
	goto ay
r:
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fx
	Fn9166(m, b+3344, b+776, 261352, b+760, 3088104, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto s
aA:
	N = base.I32_trunc_sat_f64_u(hN)
	goto aB
t:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fB
	Fn9162(m, b+3344, b+744, 268120, 3088176)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto aD
aF:
	P = base.I32_trunc_sat_f64_u(hQ)
	goto aG
u:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fG
	Fn9162(m, b+3344, b+728, 268904, 3088248)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto aI
aJ:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	hS = *(*float64)(unsafe.Add(a, uint32(R)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+base.I32_trunc_sat_f64_u(hS))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[67]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(dK)>>4) & 1)
	goto v
aK:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto v
w:
	Fn9120(m, b+1248, 4)
	a = m.M
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fS
	Fn10157(m, b+3344, b+648, 376, 3088320)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cm
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cl
	Fn9306(m, b+3344, b+632, b+616)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	cn = l + -1
	if 3 < uint64(cn) {
		goto e
	}
	switch base.I32_wrap_i64(cn) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aQ
	}
	co = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(co) {
		goto aR
	}
	cp = co
aS:
	aA = cp
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aA
	y = *(*float64)(unsafe.Add(a, uint32(l3)))
	cq = av + -1
	if 3 < uint64(cq) {
		goto f
	}
	switch base.I32_wrap_i64(cq) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aT
	}
	cr = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(cr) {
		goto aU
	}
	cs = cr
aV:
	aB = cs
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aB
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cu
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cu
	Fn9895(m, b+1200, b+600, b+584, b+568, 2, b+1104)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if dP == 0 {
		goto aP
	}
	bl = 0
	hT = *(*float64)(unsafe.Add(a, uint32(l2)))
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fZ == 7 {
		goto aW
	}
	r = bl
aX:
	if r == 0 {
		S = bl
		goto aY
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	S = dQ
aY:
	if S == 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[68])))
	if int32(uint32(ao)>>16) != S {
		goto A
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	dR = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bm = c + dR
	bn = ao & 65535
	bo = 3
	bp = bn << (uint(bo) % 32)
	hU = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(bm+bp+ao&65528)+8)) = hU
	*(*uint8)(unsafe.Add(a, uint32(bm+bn+bp&524224))) = uint8(cv)
	if uint32(base.I32_wrap_i64(cv)) < uint32(bo) {
		goto B
	}
	Fn10056(m, r)
	a = m.M
B:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f5
	bq = 0
	hV = *(*float64)(unsafe.Add(a, uint32(l2)))
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f6 == 7 {
		goto aZ
	}
	T = bq
a0:
	if T == 0 {
		U = bq
		goto a1
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = dT
a1:
	if U == 0 {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[69])))
	if int32(uint32(ap)>>16) != U {
		goto C
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	br = c + dU
	bs = ap & 65535
	bt = bs << 3
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = f7
	hW = *(*float64)(unsafe.Add(a, uint32(br+bt+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = hW
a2:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aC
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ga
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(aC)
	hX = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = hX
	if uint32(base.I32_wrap_i64(aC)) < 3 {
		goto a3
	}
	Fn10056(m, k)
	a = m.M
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(bu)
	bv = c + bu
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(bv)+800)))
	hY = *(*float64)(unsafe.Add(a, uint32(bv)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = hY
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cw
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gd
	s = b + 1088
	V = b + 504
	dW = m.G0
	h = dW - 48
	m.G0 = h
	bw = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if bw == 6 {
		goto a4
	}
	if bw != 33 {
		goto a5
	}
	ge = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = gf
	Fn8721(m, h+32, h+16)
	a = m.M
	gg = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = gh
	Fn8779(m, s, h)
	a = m.M
D:
	m.G0 = h + 48
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(cx+-1) {
		goto a6
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) == 1 {
		goto E
	}
	goto b
aL:
	if ck == 0 {
		goto x
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fQ
	dL = Fn10003(m, b+664)
	a = m.M
	if dL == 0 {
		goto x
	}
	goto w
e:
	aA = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto y
aQ:
	if base.F64_ge(e, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
a7:
	fV = Fn9997(m, e)
	a = m.M
	aA = fV
	goto y
aR:
	cp = 9221120237041090560
	goto aS
f:
	aB = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto z
aT:
	if base.F64_ge(y, float64(0)) == 0 {
		goto a8
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto f
	}
a8:
	fW = Fn9997(m, y)
	a = m.M
	aB = fW
	goto z
aU:
	cs = 9221120237041090560
	goto aV
aW:
	r = base.I32_trunc_sat_f64_u(hT)
	goto aX
A:
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f3
	Fn9166(m, b+3344, b+552, 268120, b+536, 3088392, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto B
aZ:
	T = base.I32_trunc_sat_f64_u(hV)
	goto a0
C:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f9
	Fn9162(m, b+3344, b+520, 268136, 3088464)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto a2
a4:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	hZ = *(*float64)(unsafe.Add(a, uint32(V)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+base.I32_trunc_sat_f64_u(hZ))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+uint32(_consts[67]))))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(int32(uint32(dZ)>>4) & 1)
	goto D
a5:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto D
E:
	bx = b + 3344
	Fn9120(m, bx, 2)
	a = m.M
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gn
	Fn10157(m, bx, b+472, 376, 3088536)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cz
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cy
	Fn9306(m, b+3344, b+456, b+440)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = -2251799813685248
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cB
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cB
	by = 0
	Fn9895(m, b+1184, b+424, b+408, b+392, by, b+1080)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if d4 == 0 {
		goto aO
	}
	h0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gt == 7 {
		goto a9
	}
	t = 0
ba:
	if t == 0 {
		W = by
		goto bb
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	W = d5
bb:
	if W == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[70])))
	if int32(uint32(aq)>>16) != W {
		goto F
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	d6 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	bz = c + d6
	bA = aq & 65535
	bB = 3
	bC = bA << (uint(bB) % 32)
	h1 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(bz+bC+aq&65528)+8)) = h1
	*(*uint8)(unsafe.Add(a, uint32(bz+bA+bC&524224))) = uint8(cC)
	if uint32(base.I32_wrap_i64(cC)) < uint32(bB) {
		goto G
	}
	Fn10056(m, t)
	a = m.M
G:
	bD = 0
	h2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gy == 7 {
		goto bc
	}
	X = bD
bd:
	if X == 0 {
		Y = bD
		goto be
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = d8
be:
	if Y == 0 {
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[71])))
	if int32(uint32(ar)>>16) != Y {
		goto H
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	bE = c + d9
	bF = ar & 65535
	bG = bF << 3
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(bE+bF+bG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = gz
	h3 = *(*float64)(unsafe.Add(a, uint32(bE+bG+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = h3
bf:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aD
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gC
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(aD)
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = h4
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto bg
	}
	Fn10056(m, k)
	a = m.M
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(bH)
	bI = c + bH
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(bI)+816)))
	h5 = *(*float64)(unsafe.Add(a, uint32(bI)+808))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = h5
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cD
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gF
	u = b + 1064
	Z = b + 328
	eb = m.G0
	i = eb - 48
	m.G0 = i
	bJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bJ == 6 {
		goto bh
	}
	if bJ != 33 {
		goto bi
	}
	gG = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = gH
	Fn8721(m, i+32, i+16)
	a = m.M
	gI = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = gJ
	Fn8779(m, u, i)
	a = m.M
I:
	m.G0 = i + 48
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	if 1 < uint64(cE+-1) {
		goto bj
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1064))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto J
	}
	goto c
a6:
	if cx == 0 {
		goto b
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gj
	d0 = Fn10003(m, b+488)
	a = m.M
	if d0 == 0 {
		goto b
	}
	goto E
a9:
	t = base.I32_trunc_sat_f64_u(h0)
	goto ba
F:
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gx
	Fn9166(m, b+3344, b+376, 268136, b+360, 3088608, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto G
bc:
	X = base.I32_trunc_sat_f64_u(h2)
	goto bd
H:
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gB
	Fn9162(m, b+3344, b+344, 245368, 3088680)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto bf
bh:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	h6 = *(*float64)(unsafe.Add(a, uint32(Z)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+base.I32_trunc_sat_f64_u(h6))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[67]))))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(int32(uint32(ee)>>4) & 1)
	goto I
bi:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	goto I
J:
	bK = b + 3344
	Fn9120(m, bK, 3)
	a = m.M
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gP
	Fn10157(m, bK, b+296, 376, 3088752)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cG
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	Fn9306(m, b+3344, b+280, b+264)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cH = l + -1
	if 3 < uint64(cH) {
		goto g
	}
	switch base.I32_wrap_i64(cH) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto bk
	}
	cI = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(cI) {
		goto bl
	}
	cJ = cI
bm:
	aE = cJ
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aE
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cL
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cL
	Fn9895(m, b+3344, b+248, b+232, b+216, 1, b+1056)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gW
	ej = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if ej == 0 {
		goto aN
	}
	bL = 0
	h7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gX == 7 {
		goto bn
	}
	v = bL
bo:
	if v == 0 {
		aa = bL
		goto bp
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	aa = ek
bp:
	if aa == 0 {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[72])))
	if int32(uint32(as)>>16) != aa {
		goto L
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	el = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	bM = c + el
	bN = as & 65535
	bO = 3
	bP = bN << (uint(bO) % 32)
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(bM+bP+as&65528)+8)) = h8
	*(*uint8)(unsafe.Add(a, uint32(bM+bN+bP&524224))) = uint8(cM)
	if uint32(base.I32_wrap_i64(cM)) < uint32(bO) {
		goto M
	}
	Fn10056(m, v)
	a = m.M
M:
	bQ = 0
	h9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g2 == 7 {
		goto bq
	}
	ab = bQ
br:
	if ab == 0 {
		ac = bQ
		goto bs
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c+ab)+6)))
	ac = en
bs:
	if ac == 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+ac<<2&28)+uint32(_consts[73])))
	if int32(uint32(at)>>16) != ac {
		goto N
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c+ab)+12))
	bR = c + eo
	bS = at & 65535
	bT = bS << 3
	g3 = int64(*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = g3
	ia = *(*float64)(unsafe.Add(a, uint32(bR+bT+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = ia
bt:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aF
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = g6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(aF)
	ib = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = ib
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto bu
	}
	Fn10056(m, k)
	a = m.M
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(bU)
	bV = c + bU
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(bV)+832)))
	ic = *(*float64)(unsafe.Add(a, uint32(bV)+824))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = ic
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cN
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g9
	w = b + 1040
	ad = b + 152
	eq = m.G0
	j = eq - 48
	m.G0 = j
	bW = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if bW == 6 {
		goto bv
	}
	if bW != 33 {
		goto bw
	}
	ha = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = hb
	Fn8721(m, j+32, j+16)
	a = m.M
	hc = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = hd
	Fn8779(m, w, j)
	a = m.M
O:
	m.G0 = j + 48
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(cO+-1) {
		goto bx
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto P
	}
	goto d
bj:
	if cE == 0 {
		goto c
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gL
	ef = Fn10003(m, b+312)
	a = m.M
	if ef == 0 {
		goto c
	}
	goto J
g:
	aE = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto K
bk:
	if base.F64_ge(e, float64(0)) == 0 {
		goto by
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto g
	}
by:
	gS = Fn9997(m, e)
	a = m.M
	aE = gS
	goto K
bl:
	cJ = 9221120237041090560
	goto bm
bn:
	v = base.I32_trunc_sat_f64_u(h7)
	goto bo
L:
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g1
	Fn9166(m, b+3344, b+200, 245368, b+184, 3088824, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto M
bq:
	ab = base.I32_trunc_sat_f64_u(h9)
	goto br
N:
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g5
	Fn9162(m, b+3344, b+168, 268152, 3088896)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto bt
bv:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	er = *(*int32)(unsafe.Add(a, _consts[0]))
	id = *(*float64)(unsafe.Add(a, uint32(ad)))
	es = *(*int32)(unsafe.Add(a, uint32(er+base.I32_trunc_sat_f64_u(id))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[67]))))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(int32(uint32(et)>>4) & 1)
	goto O
bw:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto O
P:
	bX = b + 3344
	Fn9120(m, bX, 2)
	a = m.M
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hj
	Fn10157(m, bX, b+120, 376, 3088968)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cQ
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	Fn9306(m, b+3344, b+104, b+88)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cR = l + -1
	if 3 < uint64(cR) {
		goto h
	}
	switch base.I32_wrap_i64(cR) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto bz
	}
	cS = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(cS) {
		goto bA
	}
	cT = cS
bB:
	aG = cT
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aG
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cV
	Fn9895(m, b+3344, b+72, b+56, b+40, 1, b+1032)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hq
	ey = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if ey == 0 {
		goto aM
	}
	bY = 0
	ie = *(*float64)(unsafe.Add(a, uint32(l2)))
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hr == 7 {
		goto bC
	}
	x = bY
bD:
	if x == 0 {
		ae = bY
		goto bE
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	ae = ez
bE:
	if ae == 0 {
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+ae<<2&28)+uint32(_consts[74])))
	if int32(uint32(au)>>16) != ae {
		goto R
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	eA = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bZ = c + eA
	b0 = au & 65535
	b1 = 3
	b2 = b0 << (uint(b1) % 32)
	ig = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(bZ+b2+au&65528)+8)) = ig
	*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b2&524224))) = uint8(cW)
	if uint32(base.I32_wrap_i64(cW)) < uint32(b1) {
		goto i
	}
	Fn10056(m, x)
	a = m.M
i:
	eC = *(*int32)(unsafe.Add(a, _consts[57]))
	eD = Fn10113(m, eC+1659, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(eD)
	m.G0 = b + 3360
	return
bx:
	if cO == 0 {
		goto d
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hf
	eu = Fn10003(m, b+136)
	a = m.M
	if eu == 0 {
		goto d
	}
	goto P
h:
	aG = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto Q
bz:
	if base.F64_ge(e, float64(0)) == 0 {
		goto bF
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto h
	}
bF:
	hm = Fn9997(m, e)
	a = m.M
	aG = hm
	goto Q
bA:
	cT = 9221120237041090560
	goto bB
bC:
	x = base.I32_trunc_sat_f64_u(ie)
	goto bD
R:
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hv
	Fn9166(m, b+3344, b+24, 268152, b+8, 3089040, 1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto i
	goto i
}
