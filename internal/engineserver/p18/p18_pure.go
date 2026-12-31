package p18

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p17"
	"math"
	"unsafe"
)

func Fn17(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var dj, b, dk, dl, A, z, dm, dn, do, B, U, dp, c, aE, dq, aF int32
	var V, dr, ds, dt, du, dv, dw, W, dx, dy, dz, F, aG, dA, aH, aI int32
	var X, G, dB, dC, dD, dE, H, dF, dG, I, aJ, aK, aL, dH, dI, dJ int32
	var aM, dK, Y, aN, aO, dL, aP, dM, Z, aQ, aR, dN, aS, dO, aa, aT int32
	var aU, dP, aV, dQ, ab, aW, aX, dR, aY, dS, ac, aZ, a0, dT, a1, dU int32
	var ad, a2, a3, dV, a4, dW, ae, a5, a6, dX, a7, dY, af, a8, a9, dZ int32
	var ba, d0, ag, bb, bc, d1, bd, d2, ah, be, bf, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, bg, bh, bi, ai, J int32
	var ej, ek, el, C, K, bj, em, bk, en, aj, bl, bm, eo, ep, bn, eq int32
	var er, es, et, eu, bo, ev, bp, bq, ak, L, ew, ex, ey, ez, N, eA int32
	var eB, O, br, bs, bt, v, eC, eD, bu, eE, eF, w, eG, D, al, bv int32
	var am, eH, eI, eJ, an, ao, ap, eK, eL, bw, bx, eM, eN, eO, eP, eQ int32
	var eR, by, bz, bA, aq, P, eS, eT, eU, E, Q, bB, eV, bC, eW, ar int32
	var bD, bE, eX, eY, bF, eZ, e0, e1, e2, e3, e4 int32
	var h, e5, e6, e7, bG, e8, e9, bH, fa, fb, bI, fc, fd, bJ, y, bK int64
	var bL, bM, bN, fe, ff, as, fg, fh, fi, fj, fk, fl, bO, bP, bQ, bR int64
	var at, bS, bT, bU, bV, au, bW, bX, bY, bZ, av, b0, b1, b2, b3, b4 int64
	var aw, b5, b6, b7, b8, b9, ax, ca, cb, cc, cd, ce, ay, cf, cg, ch int64
	var ci, cj, az, ck, cl, cm, cn, co, aA, cp, cq, cr, cs, ct, aB, cu int64
	var cv, cw, cx, cy, aC, cz, cA, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, cB, cC, x, cD, cE, R, fE int64
	var fF, cF, cG, fG, fH, fI, fJ, fK, fL, cH, cI, fM, fN, cJ, cK, cL int64
	var d, e, cM, cN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, cO, fY int64
	var fZ, f0, f1, f2, cP, cQ, cR, cS, cT, S, cU, cV, f3, f4, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, cW, cX, gi, gj, gk int64
	var gl, gm, gn, cY, cZ, gp, c0, gq, gr, gs, gt, gu, gv, gw, c1, c2 int64
	var gx, gy, c3, f, g, c4, c5, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, gK, c6, gL, gM, gN, c7, gO, gP, gQ, c8, c9, da, db, dc int64
	var T, dd, de, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, i, j, k, g5, g6, df, dg, dh, di, aD, l, n, o, p, q float64
	var r, s, g7, t, g8, g9, ha, hb, u float64
	dj = m.G0
	b = dj - 4016
	m.G0 = b
	if 33030144 <= uint32(b+1968) {
		goto q
	}
	dk = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dk-(b+1968)) < 131073 {
		goto q
	}
	Fn465(m, b+1968)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
q:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	z = A + l1
	g4 = *(*float64)(unsafe.Add(a, uint32(z)+2888))
	e5 = int64(*(*uint8)(unsafe.Add(a, uint32(z)+2896)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e5
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = g4
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e7
	Fn2092(m, b+1920, b+1256, 85840, 1241136)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e9
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	j = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	Fn2092(m, b+1904, b+1240, 100736, 1241208)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fb
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	k = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	Fn2092(m, b+1888, b+1224, 89776, 1241280)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fd
	B = b + 1776
	U = b + 1208
	dp = m.G0
	c = dp - 48
	m.G0 = c
	aE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aE == 6 {
		goto S
	}
	if aE != 33 {
		goto T
	}
	dq = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	g5 = *(*float64)(unsafe.Add(a, uint32(U)))
	V = aF + base.I32_trunc_sat_f64_u(g5)
	dr = *(*int32)(unsafe.Add(a, uint32(V)))
	if dr == dq {
		goto U
	}
	ds = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if ds != 0 {
		goto V
	}
U:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bJ
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bJ
b:
	bL = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(c))) = bM
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bL
	Fn1031(m, B, c)
	a = m.M
r:
	m.G0 = c + 48
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(bN+-1) {
		goto W
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	dg = float64(0)
	if base.F64_gt(df, dg)|base.F64_lt(df, dg) == 1 {
		goto s
	}
t:
	Fn1983(m, 42, 73352)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
S:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	g6 = *(*float64)(unsafe.Add(a, uint32(U)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+base.I32_trunc_sat_f64_u(g6))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(int32(uint32(dw)>>4) & 1)
	goto r
T:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	goto r
V:
	dt = *(*int32)(unsafe.Add(a, uint32(V)+4))
	y = *(*int64)(unsafe.Add(a, uint32(aF+dt)))
	if y == 0 {
		bK = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bK
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bK
		goto b
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
		goto b
	}
	if y&4398046511104 != 0 {
		Fn1964(m, c+32, y)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto b
s:
	aG = b + 1872
	dA = 32
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[4]))))
	X = aH * 12
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	dB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	if uint32(dB) <= uint32(G) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5]))) = G + aI
	dC = *(*int32)(unsafe.Add(a, _consts[7]))
	dD = 7
	*(*uint8)(unsafe.Add(a, uint32(dC+int32(uint32(G)>>4)))) = uint8(dD)
	H = G
Y:
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_convert_i32_u(H)
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	I = dG + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(dA)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(dF)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	aJ = H + 16
	aK = 2147483647
	if uint32(aJ) < uint32(aK) {
		goto Z
	}
	aL = aK
aa:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aL
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fh
	Fn2092(m, b+1856, b+1176, 328, 1241352)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fl
	Fn672(m, b+1760, b+1160, b+1144)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bO = bH + -1
	if 3 < uint64(bO) {
		goto c
	}
	switch base.I32_wrap_i64(bO) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto ab
	}
	bP = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bP) {
		goto ac
	}
	bQ = bP
ad:
	at = bQ
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = at
	bS = bG + -1
	if 3 < uint64(bS) {
		goto d
	}
	switch base.I32_wrap_i64(bS) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ae
	}
	bT = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bT) {
		goto af
	}
	bU = bT
ag:
	au = bU
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = au
	bW = bI + -1
	if 3 < uint64(bW) {
		goto e
	}
	switch base.I32_wrap_i64(bW) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ah
	}
	bX = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bX) {
		goto ai
	}
	bY = bX
aj:
	av = bY
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = av
	l = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	b1 = b0 + -1
	if 3 < uint64(b1) {
		goto f
	}
	switch base.I32_wrap_i64(b1) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ak
	}
	b2 = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(b2) {
		goto al
	}
	b3 = b2
am:
	aw = b3
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aw
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	b6 = b5 + -1
	if 3 < uint64(b6) {
		goto g
	}
	switch base.I32_wrap_i64(b6) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto an
	}
	b7 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(b7) {
		goto ao
	}
	b8 = b7
ap:
	ax = b8
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ax
	o = *(*float64)(unsafe.Add(a, uint32(l6)))
	ca = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cb = ca + -1
	if 3 < uint64(cb) {
		goto h
	}
	switch base.I32_wrap_i64(cb) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aq
	}
	cc = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(cc) {
		goto ar
	}
	cd = cc
as:
	ay = cd
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ay
	p = *(*float64)(unsafe.Add(a, uint32(l7)))
	cf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	cg = cf + -1
	if 3 < uint64(cg) {
		goto i
	}
	switch base.I32_wrap_i64(cg) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto at
	}
	ch = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(ch) {
		goto au
	}
	ci = ch
av:
	az = ci
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = az
	q = *(*float64)(unsafe.Add(a, uint32(l8)))
	ck = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	cl = ck + -1
	if 3 < uint64(cl) {
		goto j
	}
	switch base.I32_wrap_i64(cl) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aw
	}
	cm = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(cm) {
		goto ax
	}
	cn = cm
ay:
	aA = cn
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aA
	r = *(*float64)(unsafe.Add(a, uint32(l9)))
	cp = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	cq = cp + -1
	if 3 < uint64(cq) {
		goto k
	}
	switch base.I32_wrap_i64(cq) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto az
	}
	cr = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(cr) {
		goto aA
	}
	cs = cr
aB:
	aB = cs
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aB
	s = *(*float64)(unsafe.Add(a, uint32(l10)))
	cu = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	cv = cu + -1
	if 3 < uint64(cv) {
		goto l
	}
	switch base.I32_wrap_i64(cv) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aC
	}
	cw = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(cw) {
		goto aD
	}
	cx = cw
aE:
	aC = cx
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aC
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cA
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cA
	Fn1327(m, l4, b+1128, b+1112, b+1096, 11, b+1672)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fr
	Fn2092(m, b+1936, b+1080, 88576, 1241424)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if d5 == 0 {
		goto aF
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fv
	Fn718(m, b+1760, b+1064, 88576, b+1048, 1241496, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fz
	Fn2092(m, b+1952, b+1032, 106384, 1241568)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if d8 != 1 {
		goto aG
	}
	fA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fD
	Fn2092(m, b+1760, b+552, 100736, 1241640)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cC
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = x
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = x
	cE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cE
	R = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = x
	fE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	Fn49(m, l5, b+536, b+520, b+504, b+488, b+472, b+456)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if eb == 0 {
		goto aH
	}
	cF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cF
	cG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cG
	fG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cG
	Fn718(m, b+1760, b+440, 88544, b+424, 1241712, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fL
	Fn2092(m, b+1760, b+408, 100792, 1241784)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cH
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fN
	Fn2092(m, b+1760, b+392, 100736, 1241856)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cK
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(z)+2912)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cL
	g7 = *(*float64)(unsafe.Add(a, uint32(z)+2904))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = g7
	d = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	cM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cM
	cN = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e
	fO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	fS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cL
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	Fn50(m, b+1760, l1, b+376, b+360, b+344, b+328, b+312, b+296, b+280, b+264, b+248, b+232, b+216, b+200, b+184, b+168, b+152)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fX
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cO
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fY
	Fn51(m, b+1760, l1, b+136)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f0
	Fn2092(m, b+1808, b+120, 87952, 1241928)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if ei != 72 {
		goto aI
	}
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bh = 72
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[4]))))
	ai = bg * 12
	J = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	ej = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	if uint32(ej) <= uint32(J) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5]))) = J + bi
	ek = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(ek+int32(uint32(J)>>4)))) = uint8(bh)
	C = J
aK:
	K = A + C
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f2
	bj = b + 40
	t = *(*float64)(unsafe.Add(a, uint32(bj)))
	cP = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	cQ = cP + -1
	if 3 < uint64(cQ) {
		goto m
	}
	switch base.I32_wrap_i64(cQ) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aL
	}
	cR = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(cR) {
		goto aM
	}
	cS = cR
aN:
	S = cS
E:
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = ep + C
	*(*int32)(unsafe.Add(a, uint32(bn))) = 1
	if S == 0 {
		goto aO
	}
	cU = S
aP:
	*(*int64)(unsafe.Add(a, uint32(bn+eo)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1432)) = base.F64_convert_i32_u(C)
	cV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f5
	Fn660(m, b+1760, b+24, b+8)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
n:
	g2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g3
	m.G0 = b + 4016
	return
W:
	if bN == 0 {
		goto t
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ff
	W = b + 1192
	as = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if as != 1 {
		goto aQ
	}
	dh = *(*float64)(unsafe.Add(a, uint32(W)))
	di = float64(0)
	F = base.F64_gt(dh, di) | base.F64_lt(dh, di)
o:
	if F == 0 {
		goto t
	}
	goto s
aQ:
	aD = *(*float64)(unsafe.Add(a, uint32(W)))
	if as&-129 == 67 {
		dx = 0
		dy = *(*int32)(unsafe.Add(a, _consts[0]))
		dz = *(*int32)(unsafe.Add(a, uint32(dy+base.I32_trunc_sat_f64_u(aD))))
		F = base.B2i32(dz != dx)
		goto o
	}
	if as == 4 {
		F = base.F64_ne(aD, float64(0))
		goto o
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto o
X:
	dE = Fn1985(m, aI, 7)
	a = m.M
	H = dE
	goto Y
Z:
	aL = aJ
	goto aa
c:
	at = bH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto u
ab:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto c
	}
aR:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	aO = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
aS:
	at = base.I64_extend_i32_u(aO) | -2212217395085312
	goto u
ac:
	bQ = 9221120237041090560
	goto ad
F:
	dJ = 0
	aM = Fn1963(m, dJ, 4)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = aM + dK
	bR = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(j, float64(0))
	if uint64(bR) < 4294967296 {
		goto aT
	}
	aN = 2
aU:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aN
	aO = aM
	goto aS
aT:
	aN = 1
	goto aU
d:
	au = bG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto v
ae:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aV
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
aV:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	aR = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aW:
	au = base.I64_extend_i32_u(aR) | -2212217395085312
	goto v
af:
	bU = 9221120237041090560
	goto ag
G:
	dL = 0
	aP = Fn1963(m, dL, 4)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = aP + dM
	bV = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.F64_lt(i, float64(0))
	if uint64(bV) < 4294967296 {
		goto aX
	}
	aQ = 2
aY:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aQ
	aR = aP
	goto aW
aX:
	aQ = 1
	goto aY
e:
	av = bI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto w
ah:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
aZ:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	aU = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
a0:
	av = base.I64_extend_i32_u(aU) | -2212217395085312
	goto w
ai:
	bY = 9221120237041090560
	goto aj
H:
	dN = 0
	aS = Fn1963(m, dN, 4)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = aS + dO
	bZ = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.F64_lt(k, float64(0))
	if uint64(bZ) < 4294967296 {
		goto a1
	}
	aT = 2
a2:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aT
	aU = aS
	goto a0
a1:
	aT = 1
	goto a2
f:
	aw = b0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto x
ak:
	if base.F64_ge(l, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto f
	}
a3:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	aX = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
a4:
	aw = base.I64_extend_i32_u(aX) | -2212217395085312
	goto x
al:
	b3 = 9221120237041090560
	goto am
I:
	dP = 0
	aV = Fn1963(m, dP, 4)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = aV + dQ
	b4 = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(l, float64(0))
	if uint64(b4) < 4294967296 {
		goto a5
	}
	aW = 2
a6:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aW
	aX = aV
	goto a4
a5:
	aW = 1
	goto a6
g:
	ax = b5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto y
an:
	if base.F64_ge(n, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
a7:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	a0 = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
a8:
	ax = base.I64_extend_i32_u(a0) | -2212217395085312
	goto y
ao:
	b8 = 9221120237041090560
	goto ap
J:
	dR = 0
	aY = Fn1963(m, dR, 4)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = aY + dS
	b9 = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.F64_lt(n, float64(0))
	if uint64(b9) < 4294967296 {
		goto a9
	}
	aZ = 2
ba:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aZ
	a0 = aY
	goto a8
a9:
	aZ = 1
	goto ba
h:
	ay = ca<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto z
aq:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
bb:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	a3 = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bc:
	ay = base.I64_extend_i32_u(a3) | -2212217395085312
	goto z
ar:
	cd = 9221120237041090560
	goto as
K:
	dT = 0
	a1 = Fn1963(m, dT, 4)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = a1 + dU
	ce = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.F64_lt(o, float64(0))
	if uint64(ce) < 4294967296 {
		goto bd
	}
	a2 = 2
be:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a2
	a3 = a1
	goto bc
bd:
	a2 = 1
	goto be
i:
	az = cf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto A
at:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto i
	}
bf:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	a6 = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bg:
	az = base.I64_extend_i32_u(a6) | -2212217395085312
	goto A
au:
	ci = 9221120237041090560
	goto av
L:
	dV = 0
	a4 = Fn1963(m, dV, 4)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = a4 + dW
	cj = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(ae))) = base.F64_lt(p, float64(0))
	if uint64(cj) < 4294967296 {
		goto bh
	}
	a5 = 2
bi:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = a5
	a6 = a4
	goto bg
bh:
	a5 = 1
	goto bi
j:
	aA = ck<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto B
aw:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bj
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto j
	}
bj:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	a9 = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
bk:
	aA = base.I64_extend_i32_u(a9) | -2212217395085312
	goto B
ax:
	cn = 9221120237041090560
	goto ay
M:
	dX = 0
	a7 = Fn1963(m, dX, 4)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	af = a7 + dY
	co = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(af))) = base.F64_lt(q, float64(0))
	if uint64(co) < 4294967296 {
		goto bl
	}
	a8 = 2
bm:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = a8
	a9 = a7
	goto bk
bl:
	a8 = 1
	goto bm
k:
	aB = cp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto C
az:
	if base.F64_ge(r, float64(0)) == 0 {
		goto bn
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto k
	}
bn:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	bc = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
bo:
	aB = base.I64_extend_i32_u(bc) | -2212217395085312
	goto C
aA:
	cs = 9221120237041090560
	goto aB
N:
	dZ = 0
	ba = Fn1963(m, dZ, 4)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = ba + d0
	ct = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.F64_lt(r, float64(0))
	if uint64(ct) < 4294967296 {
		goto bp
	}
	bb = 2
bq:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bb
	bc = ba
	goto bo
bp:
	bb = 1
	goto bq
l:
	aC = cu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto D
aC:
	if base.F64_ge(s, float64(0)) == 0 {
		goto br
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto l
	}
br:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	bf = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
bs:
	aC = base.I64_extend_i32_u(bf) | -2212217395085312
	goto D
aD:
	cx = 9221120237041090560
	goto aE
O:
	d1 = 0
	bd = Fn1963(m, d1, 4)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = bd + d2
	cy = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(ah))) = base.F64_lt(s, float64(0))
	if uint64(cy) < 4294967296 {
		goto bt
	}
	be = 2
bu:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = be
	bf = bd
	goto bs
bt:
	be = 1
	goto bu
aH:
	Fn1983(m, 42, 72808)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn1983(m, 42, 72808)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ge = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gh
	Fn2092(m, b+1760, b+1016, 106368, 1242000)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cW
	gi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gj
	Fn2092(m, b+1760, b+1000, 106384, 1242072)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	bo = b + 1760
	ev = 3
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[4]))))
	ak = bp * 12
	L = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5])))
	ew = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	if uint32(ew) <= uint32(L) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5]))) = L + bq
	ex = *(*int32)(unsafe.Add(a, _consts[7]))
	ey = 7
	*(*uint8)(unsafe.Add(a, uint32(ex+int32(uint32(L)>>4)))) = uint8(ey)
	N = L
bw:
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bo))) = base.F64_convert_i32_u(N)
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	O = eB + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(ev)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(eA)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	br = N + 16
	bs = 2147483647
	if uint32(br) < uint32(bs) {
		goto bx
	}
	bt = bs
by:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bt
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gm
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	v = A + base.I32_trunc_sat_f64_u(g9)
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = ha
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(gk)
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(gn)
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+18)) = uint8(eC)
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = g8
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = 0
	eD = 3
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(eD)
	bu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	if bu != 0 {
		goto bz
	}
	eE = 0
	eF = m.G0
	w = eF - 32
	m.G0 = w
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[11])))
	al = Fn2053(m, D, D)
	a = m.M
	bv = D << 3
	if bv == eE {
		goto bA
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	eH = *(*int32)(unsafe.Add(a, uint32(am+al)+4))
	base.MemoryCopy(m, am+eH, am+106760, bv)
bA:
	if D < 1 {
		goto bB
	}
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	an = 106760
	ao = eI
	ap = eJ
bC:
	cY = *(*int64)(unsafe.Add(a, uint32(ap+an)))
	if cY&-8796093022208 != -1618481116086272 {
		bw = ap
		goto bD
	}
	eK = Fn2062(m, base.I32_wrap_i64(cY))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_convert_i32_u(eK)
	cZ = 72
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cZ
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cZ
	gp = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = gp
	Fn2059(m, al, ao, w)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = eL
bD:
	bx = ao + 1
	if D != bx {
		an = an + 8
		ao = bx
		ap = bw
		goto bC
	}
bB:
	m.G0 = w + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = base.F64_convert_i32_u(al)
	c0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c0
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gs
	Fn994(m, b+1760, b+984, 1063296, b+968)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
bE:
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gw
	Fn2092(m, b+1760, b+952, 100792, 1242144)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c1
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gy
	Fn2092(m, b+1840, b+936, 100736, 1242216)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(z)+2912)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c3
	hb = *(*float64)(unsafe.Add(a, uint32(z)+2904))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = hb
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c4
	c5 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = g
	gz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c3
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	Fn53(m, b+1760, l1, b+920, b+904, b+888, b+872, b+856, b+840, b+824, b+808, b+792, b+776, b+760, b+744, b+728, b+712)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = gK
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(l2))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c6
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gL
	Fn51(m, b+1760, l1, b+696)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gN
	Fn2092(m, b+1760, b+680, 87952, 1242288)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c7
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gO
	if base.I32_wrap_i64(c7) != 72 {
		goto bF
	}
	by = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bz = 72
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[4]))))
	aq = by * 12
	P = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[5])))
	eS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[6])))
	if uint32(eS) <= uint32(P) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[5]))) = P + bA
	eT = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(eT+int32(uint32(P)>>4)))) = uint8(bz)
	E = P
bH:
	Q = A + E
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gQ
	bB = b + 600
	u = *(*float64)(unsafe.Add(a, uint32(bB)))
	c8 = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	c9 = c8 + -1
	if 3 < uint64(c9) {
		goto p
	}
	switch base.I32_wrap_i64(c9) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bI
	}
	da = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(da) {
		goto bJ
	}
	db = da
bK:
	T = db
P:
	eX = 0
	eY = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = eY + E
	*(*int32)(unsafe.Add(a, uint32(bF))) = 1
	if T == 0 {
		goto bL
	}
	dd = T
bM:
	*(*int64)(unsafe.Add(a, uint32(bF+eX)+16)) = dd
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1272)) = base.F64_convert_i32_u(E)
	de = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = de
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gT
	Fn660(m, b+1760, b+584, b+568)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto n
aI:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f7
	Fn2092(m, b+1792, b+104, 108416, 1268784)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gd
	Fn1291(m, b+1760, b+88, b+72, b+56)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto n
aJ:
	el = Fn1985(m, bi, bh)
	a = m.M
	C = el
	goto aK
m:
	S = cP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto E
aL:
	if base.F64_ge(t, float64(0)) == 0 {
		goto bN
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto m
	}
bN:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	bm = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
bO:
	S = base.I64_extend_i32_u(bm) | -2212217395085312
	goto E
aM:
	cS = 9221120237041090560
	goto aN
Q:
	em = 0
	bk = Fn1963(m, em, 4)
	a = m.M
	en = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = bk + en
	cT = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(aj))) = base.F64_lt(t, float64(0))
	if uint64(cT) < 4294967296 {
		goto bP
	}
	bl = 2
bQ:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bl
	bm = bk
	goto bO
bP:
	bl = 1
	goto bQ
aO:
	cU = -2243003720663040
	goto aP
bv:
	ez = Fn1985(m, bq, 7)
	a = m.M
	N = ez
	goto bw
bx:
	bt = br
	goto by
bz:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(bu)
	goto bE
bF:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gV
	Fn2092(m, b+1792, b+664, 108416, 1268856)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g1
	Fn1291(m, b+1760, b+648, b+632, b+616)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto n
bG:
	eU = Fn1985(m, bA, bz)
	a = m.M
	E = eU
	goto bH
p:
	T = c8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto P
bI:
	if base.F64_ge(u, float64(0)) == 0 {
		goto bR
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto p
	}
bR:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	bE = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
bS:
	T = base.I64_extend_i32_u(bE) | -2212217395085312
	goto P
bJ:
	db = 9221120237041090560
	goto bK
R:
	eV = 0
	bC = Fn1963(m, eV, 4)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = bC + eW
	dc = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(ar))) = base.F64_lt(u, float64(0))
	if uint64(dc) < 4294967296 {
		goto bT
	}
	bD = 2
bU:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bD
	bE = bC
	goto bS
bT:
	bD = 1
	goto bU
bL:
	dd = -2243003720663040
	goto bM
}
func Fn132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, cs, b, a1, T, U, V, W, X, O, Y, au, ct, a2, cu, cv int32
	var cw, cx, p, a3, E, a4, C, w, x, D, cy, a5, cz, a6, a7, av int32
	var Z, cA, cB, cC, cD, aa, cE, cF, ab, a8, a9, ba, I, cG, cH, cI int32
	var cJ, cK, bb, bc, cL, cM, bd, aw, ax, P, be, cN, cO, bf, cP, bg int32
	var cQ, bh, bi, ac, ad, ae, af, ag, ah, ay, cR, az, aA, cS, bj, cT int32
	var cU, cV, bk, aB, aC, Q, bl, cW, cX, bm, cY, bn, cZ, bo, bp, g int32
	var i, j, c, f, ai, aj, bq, br, n, o, c0, c1, bs, c2, ak, J int32
	var c3, c4, d, bt, aD, c5, c6, c7, bu, bv, bw, bx, aE, c8, aF, aG int32
	var c9, da, db, dc, dd, de, R, aH, df, dg, dh, al, di, by, K, dj int32
	var dk, e, bz, aI, dl, dm, dn, bA, bB, bC, bD, aJ, do, aK, aL, dp int32
	var dq, S, aM, dr, ds, dt, am, du, dv, dw, dx, dy, dz, bE, dA, dB int32
	var dC, dD, bF, dE, y, r, s, z, q, bG, L, A, bH, dF, dG, dH int32
	var dI, aN, dJ, dK, dL, an, aO, dM, dN, dO, dP, dQ, dR, bI, aP, dS int32
	var dT, dU, bJ, bK, aQ, bL, bM, dV, aR, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4 int32
	var bN, N, ao, t, d5, F, d6, ap, aq, k, h, d7, bO, bP, d8, d9 float64
	var ea, bQ, eb, ec, bR, bS, bT, bU, aS, ed, ee, ef, bV, bW, bX, bY float64
	var bZ, b0, aT, eg, eh, ei, ej, ek, u, v, b1, el, b2, b3, b4, b5 float64
	var aU, em, en, eo float64
	var l, b6, ep, eq, er, es, et, b7, b8, eu, ev, b9, ca, ew, ex, ey int64
	var ez, cb, eA, eB, eC, eD, eE, eF, ar, eG, eH, eI, eJ, eK, aV, eL int64
	var as, eM, eN, eO, eP, eQ, eR, cc, eS, eT, cd, G, ce, cf, eU, eV int64
	var eW, eX, eY, cg, eZ, e0, aW, e1, e2, e3, aX, e4, e5, e6, e7, ch int64
	var H, ci, cj, e8, e9, fa, fb, fc, ck, fd, fe, ff, fg, aY, fh, fi int64
	var fj, aZ, cl, cm, fk, fl, fm, fn, fo, fp, cn, co, fq, fr, fs, ft int64
	var fu, fv, fw, at, fx, fy, fz, fA, fB, fC, fD, fE, cp, fF, fG, a0 int64
	var fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, cq, fR, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, cr int64
	_, _, _, _, _, _, _, _ = cK, cM, cN, cS, cV, cW, dy, dE
	B = 0
	bN = float64(0)
	cs = m.G0
	b = cs - 3200
	m.G0 = b
	a1 = -1
	N = bN
	T = B
	U = B
	V = B
	W = B
	X = B
	ao = bN
	O = B
	Y = B
	au = B
y:
	switch a1 + -1 {
	case 0:
		ap = N
		ac = T
		ad = U
		ae = V
		af = W
		ag = X
		aq = ao
		ah = O
		ay = au
		goto m
	case 1:
		k = N
		g = T
		i = U
		j = V
		c = W
		f = X
		h = ao
		ai = O
		aj = Y
		bq = au
		goto n
	default:
	}
	if 33030144 <= uint32(b+1104) {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ct-(b+1104)) < 131073 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = ao
	a2 = 1
	cu = O & a2
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(cu)
	cv = Y & a2
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(cv)
	Fn465(m, b+1104)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
o:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = l
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	p = cx + l1
	d5 = *(*float64)(unsafe.Add(a, uint32(p)+184))
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(p)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d5
	a3 = 1
	E = Y & a3
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	a4 = O & a3
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(a4)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = N
	C = b + 1064
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	w = p + 192
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	x = p + 184
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	D = b + 1080
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b6
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ep
	Fn2092(m, b+1040, b+616, 73096, 1071144)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = er
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(a4)
	a5 = b + 1072
	cz = 2
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[4]))))
	av = a6 * 12
	Z = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[5])))
	cA = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6])))
	if uint32(cA) <= uint32(Z) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[5]))) = Z + a7
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	cC = 7
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(Z)>>4)))) = uint8(cC)
	aa = Z
A:
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_convert_i32_u(aa)
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = cF + aa
	*(*uint16)(unsafe.Add(a, uint32(ab)+2)) = uint16(cz)
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(cE)
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = 65536
	a8 = aa + 16
	a9 = 2147483647
	if uint32(a8) < uint32(a9) {
		goto B
	}
	ba = a9
C:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ba
	es = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = et
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1096)))
	b8 = 7
	I = base.B2i32(b7 == b8)
	F = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if b7 != b8 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto E
	}
D:
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ev
	Fn2092(m, b+896, b+600, 74560, 1071216)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b9
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ez
	Fn718(m, b+880, b+584, 74560, b+568, 1052928, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = t
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cb
	d6 = *(*float64)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d6
	if cb != 0 {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	Fn1983(m, 42, 72808)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d4 == 0 {
		goto I
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fZ
J:
	m.G0 = b + 3200
	return
a:
	dU = int32(m.ExcTag)
	fX = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dU == 0 {
		goto K
	}
	m.ExcPending = 1
L:
	return
p:
	A = bG & 1
	if A != 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4607182418800017408
N:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	dF = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(dF)
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fE
	Fn2092(m, b+688, b+120, 74560, 1053000)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+688))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(q))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(base.B2i32(dH != 7) | base.B2i32(base.I32_trunc_sat_f64_u(el) != 0))
O:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(cp+-1) {
		goto P
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto q
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = v
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cq
	em = *(*float64)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = em
	if cq != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	dQ = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(dQ)
	Fn1983(m, 42, 72808)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto g
R:
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = az + -1
	fB = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fB
	fC = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fC
	u = ap
	y = ac
	r = ad
	s = ae
	z = af
	q = ag
	v = aq
	bG = ah
	L = aA
	goto p
n:
	if bq != 0 {
		goto S
	}
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	br = 1
	n = aj & br
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	o = ai & br
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	eG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	Fn1302(m, b+992, b+472, b+456)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = h
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(g))) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	d7 = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d7
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eK
	Fn2092(m, b+832, b+440, 73104, 1071360)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aV
	eL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eL
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_wrap_i64(aV) == 7 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4607182418800017408
U:
	*(*int64)(unsafe.Add(a, uint32(g))) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bO
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eR
	Fn1298(m, b+800, b+424, b+408, b+392, b+376)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
V:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	ak = base.I32_wrap_i64(cc)
	if ak != 33 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eT
	J = b + 784
	c3 = 0
	c4 = m.G0
	d = c4 - 48
	m.G0 = d
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = *(*float64)(unsafe.Add(a, uint32(b+360)))
	aD = bt + base.I32_trunc_sat_f64_u(d8)
	c5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c5 == c3 {
		goto X
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if c6 != 0 {
		goto Y
	}
X:
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cd
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cd
b:
	cf = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cf
	eU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eU
	bu = base.I32_wrap_i64(cf)
	if bu == 33 {
		goto Z
	}
	if bu != 6 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665131079630323712
r:
	m.G0 = d + 48
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	eX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eY
	bv = b + 344
	bw = 7664
	bx = 6
	cg = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	if cg&-129 == 67 {
		goto ab
	}
	R = 0
c:
	bQ = base.F64_convert_i32_s(R)
ac:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bQ
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e0
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_eq(eb, float64(0)) != 0 {
		goto ad
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(g))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(base.B2i32(cc&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ec) != 0))
ad:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aW
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e1
	if 1 < uint64(aW+-1) {
		goto ae
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto s
	}
i:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aY
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fh
	if 1 < uint64(aY+-1) {
		goto af
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto t
	}
d:
	dx = *(*int32)(unsafe.Add(a, _consts[13]))
	bF = dx + -1
ag:
	*(*int32)(unsafe.Add(a, _consts[13])) = bF + -1
	u = k
	y = g
	r = i
	s = j
	z = c
	q = f
	v = h
	bG = ai
	L = aj
	goto p
m:
	cR = 0
	az = *(*int32)(unsafe.Add(a, _consts[13]))
	aA = base.B2i32(ay == cR)
	if ay != 0 {
		goto R
	}
	cS = 0
	bj = az + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = bj
	cT = *(*int32)(unsafe.Add(a, _consts[16]))
	if az < cT {
		bn = bj
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = aq
	cU = ah & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(cU)
	cV = 0
	bk = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = *(*int32)(unsafe.Add(a, _consts[16]))
	if bk <= aB {
		bl = aB
		goto ah
	}
	aC = aB
ai:
	if aC != 0 {
		goto aj
	}
	Q = 8
ak:
	if Q < bk {
		aC = Q
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = Q
	bl = Q
ah:
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[17]))
	bm = Fn461(m, cX, bl*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = bm
	if bm != 0 {
		goto al
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cD = Fn1985(m, a7, 7)
	a = m.M
	aa = cD
	goto A
B:
	ba = a8
	goto C
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 0
	goto F
G:
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eD
	Fn718(m, b+864, b+552, 73096, b+536, 1071288, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = 0
	bb = *(*int32)(unsafe.Add(a, _consts[13]))
	bc = bb + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = bc
	eE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eF
	cL = *(*int32)(unsafe.Add(a, _consts[16]))
	if bb < cL {
		bg = bc
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	cM = 0
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	aw = *(*int32)(unsafe.Add(a, _consts[16]))
	if bd <= aw {
		be = aw
		goto am
	}
	ax = aw
an:
	if ax != 0 {
		goto ao
	}
	P = 8
ap:
	if P < bd {
		ax = P
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = P
	be = P
am:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[17]))
	bf = Fn461(m, cO, be*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = bf
	if bf != 0 {
		goto aq
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cQ = *(*int32)(unsafe.Add(a, _consts[17]))
	bh = cQ + bg*164 + -164
	bi = b + 636
	if bi == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	ap = F
	ac = C
	ad = w
	ae = x
	af = p
	ag = D
	aq = t
	ah = I
	ay = 0
	goto m
aq:
	cP = *(*int32)(unsafe.Add(a, _consts[13]))
	bg = cP
	goto v
ao:
	P = ax << 1
	goto ap
ar:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cZ = *(*int32)(unsafe.Add(a, _consts[17]))
	bo = cZ + bn*164 + -164
	bp = b + 636
	if bp == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	k = ap
	g = ac
	i = ad
	j = ae
	c = af
	f = ag
	h = aq
	ai = ah
	aj = aA
	bq = 0
	goto n
al:
	cY = *(*int32)(unsafe.Add(a, _consts[13]))
	bn = cY
	goto u
aj:
	Q = aC << 1
	goto ak
as:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(g))) = fw
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = dz + -1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = h
	ek = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ek
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	bE = 1
	dA = aj & bE
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(dA)
	dB = ai & bE
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(dB)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = at
	fz = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fz
	fA = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fA
	Fn1291(m, b+704, b+520, b+504, b+488)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, _consts[13]))
	bF = dD
	goto ag
T:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	bs = base.I32_trunc_sat_f64_u(bO)
	if bs != 0 {
		goto at
	}
	bP = float64(0)
au:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bP
	if bs == 0 {
		goto V
	}
	goto U
at:
	bP = float64(1)
	goto au
W:
	bQ = base.F64_convert_i32_u(base.B2i32(2 < uint32(ak&-5)) & base.B2i32(ak&-129 != 67))
	goto ac
Y:
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	G = *(*int64)(unsafe.Add(a, uint32(bt+c7)))
	if G == 0 {
		ce = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ce
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ce
		goto b
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = G
		goto b
	}
	if G&4398046511104 != 0 {
		Fn1964(m, d+32, G)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto b
aa:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665148671816368128
	goto r
Z:
	eV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eW
	Fn1036(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	d9 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d9))
	goto r
ab:
	ea = *(*float64)(unsafe.Add(a, uint32(bv)))
	aE = base.I32_trunc_sat_f64_u(ea)
	if bw == aE {
		R = 1
		goto c
	}
	c8 = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = aF + aE
	c9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if c9 != bx {
		goto av
	}
	if cg == 195 {
		goto aw
	}
	da = Fn2073(m, bw, aE, bx)
	a = m.M
	R = da
	goto c
av:
	R = c8
	goto c
aw:
	db = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[18])))
	dd = *(*int32)(unsafe.Add(a, uint32(aG+6)))
	de = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[19])))
	R = base.B2i32(db == dc) & base.B2i32(dd == de)
	goto c
s:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e5
	Fn2092(m, b+976, b+312, 31320, 1071432)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if by != 33 {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e7
	K = b + 768
	dj = 0
	dk = m.G0
	e = dk - 48
	m.G0 = e
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	ed = *(*float64)(unsafe.Add(a, uint32(b+296)))
	aI = bz + base.I32_trunc_sat_f64_u(ed)
	dl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dl == dj {
		goto ay
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if dm != 0 {
		goto az
	}
ay:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ch
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ch
e:
	cj = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cj
	e8 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = e8
	bA = base.I32_wrap_i64(cj)
	if bA == 33 {
		goto aA
	}
	if bA != 6 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665131079630323712
w:
	m.G0 = e + 48
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	fb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fc
	bB = b + 280
	bC = 7648
	bD = 8
	ck = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	if ck&-129 == 67 {
		goto aC
	}
	S = 0
f:
	bW = base.F64_convert_i32_s(S)
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bW
	goto i
ae:
	if aW == 0 {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e3
	aH = b + 328
	aX = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	if aX != 1 {
		goto aE
	}
	bT = *(*float64)(unsafe.Add(a, uint32(aH)))
	bU = float64(0)
	al = base.F64_gt(bT, bU) | base.F64_lt(bT, bU)
j:
	if al == 0 {
		goto i
	}
	goto s
aE:
	aS = *(*float64)(unsafe.Add(a, uint32(aH)))
	if aX&-129 == 67 {
		df = 0
		dg = *(*int32)(unsafe.Add(a, _consts[0]))
		dh = *(*int32)(unsafe.Add(a, uint32(dg+base.I32_trunc_sat_f64_u(aS))))
		al = base.B2i32(dh != df)
		goto j
	}
	if aX == 4 {
		al = base.F64_ne(aS, float64(0))
		goto j
	}
	al = base.B2i32(base.I32_trunc_sat_f64_u(aS) != 0)
	goto j
ax:
	if by == 6 {
		goto aF
	}
	bV = float64(0)
aG:
	bW = bV
	goto aD
az:
	dn = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	H = *(*int64)(unsafe.Add(a, uint32(bz+dn)))
	if H == 0 {
		ci = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ci
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ci
		goto e
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = H
		goto e
	}
	if H&4398046511104 != 0 {
		Fn1964(m, e+32, H)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto e
aB:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665148671816368128
	goto w
aA:
	e9 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fa
	Fn1036(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	ee = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ee))
	goto w
aC:
	ef = *(*float64)(unsafe.Add(a, uint32(bB)))
	aJ = base.I32_trunc_sat_f64_u(ef)
	if bC == aJ {
		S = 1
		goto f
	}
	do = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = aK + aJ
	dp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dp != bD {
		goto aH
	}
	if ck == 195 {
		goto aI
	}
	dq = Fn2073(m, bC, aJ, bD)
	a = m.M
	S = dq
	goto f
aH:
	S = do
	goto f
aI:
	fd = *(*int64)(unsafe.Add(a, uint32(aL+4)))
	fe = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[20])))
	ff = *(*int64)(unsafe.Add(a, uint32(aL+4)))
	fg = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[20])))
	S = base.B2i32(fd == fe) & base.B2i32(ff == fg)
	goto f
aF:
	bV = float64(1)
	goto aG
t:
	if ak != 32 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cl
	eg = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = eg
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cm
	eh = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = eh
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
	fn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cm
	Fn1038(m, b+752, b+168, b+152, b+136)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto d
af:
	if aY == 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fj
	aM = b + 264
	aZ = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if aZ != 1 {
		goto aK
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(aM)))
	b0 = float64(0)
	am = base.F64_gt(bZ, b0) | base.F64_lt(bZ, b0)
k:
	if am == 0 {
		goto d
	}
	goto t
aK:
	aT = *(*float64)(unsafe.Add(a, uint32(aM)))
	if aZ&-129 == 67 {
		dr = 0
		ds = *(*int32)(unsafe.Add(a, _consts[0]))
		dt = *(*int32)(unsafe.Add(a, uint32(ds+base.I32_trunc_sat_f64_u(aT))))
		am = base.B2i32(dt != dr)
		goto k
	}
	if aZ == 4 {
		am = base.F64_ne(aT, float64(0))
		goto k
	}
	am = base.B2i32(base.I32_trunc_sat_f64_u(aT) != 0)
	goto k
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fp
	Fn2092(m, b+960, b+248, 31320, 1250424)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cn
	ei = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ei
	co = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = co
	ej = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ej
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	fq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cn
	fv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = co
	Fn1298(m, b+736, b+232, b+216, b+200, b+184)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto d
M:
	*(*int64)(unsafe.Add(a, uint32(q))) = 2
	bH = base.I32_trunc_sat_f64_u(u)
	if bH != 0 {
		goto aL
	}
	b1 = float64(0)
aM:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = b1
	if bH == 0 {
		goto O
	}
	goto N
aL:
	b1 = float64(1)
	goto aM
q:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fI
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	aO = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fK
	Fn2092(m, b+672, b+88, 74560, 1053072)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fM
	dN = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if dN != 0 {
		goto aN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aO)
	Fn1983(m, 42, 72808)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto g
P:
	if cp == 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	dI = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(dI)
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fG
	aN = b + 104
	a0 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if a0 != 1 {
		goto aO
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(aN)))
	b5 = float64(0)
	an = base.F64_gt(b4, b5) | base.F64_lt(b4, b5)
l:
	if an == 0 {
		goto h
	}
	goto q
aO:
	aU = *(*float64)(unsafe.Add(a, uint32(aN)))
	if a0&-129 == 67 {
		dJ = 0
		dK = *(*int32)(unsafe.Add(a, _consts[0]))
		dL = *(*int32)(unsafe.Add(a, uint32(dK+base.I32_trunc_sat_f64_u(aU))))
		an = base.B2i32(dL != dJ)
		goto l
	}
	if a0 == 4 {
		an = base.F64_ne(aU, float64(0))
		goto l
	}
	an = base.B2i32(base.I32_trunc_sat_f64_u(aU) != 0)
	goto l
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fQ
	Fn718(m, b+656, b+72, 74560, b+56, 1071504, 1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto h
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	bI = 1
	aP = L & bI
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	fR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fU
	Fn718(m, b+640, b+40, 73096, b+24, 1071576, bI)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if aP != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aP)
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fW
	Fn1981(m, b+8)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto g
K:
	bJ = int32(fX)
	m.G0 = b
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = b + 636
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bM == 0 {
		goto x
	}
	if bL == 0 {
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dV == bL {
		goto aP
	}
	aR = 0
aQ:
	if aR != 0 {
		en = *(*float64)(unsafe.Add(a, uint32(b)+3192))
		dW = *(*int32)(unsafe.Add(a, uint32(b)+3188))
		dX = *(*int32)(unsafe.Add(a, uint32(b)+3184))
		dY = *(*int32)(unsafe.Add(a, uint32(b)+3180))
		dZ = *(*int32)(unsafe.Add(a, uint32(b)+3176))
		d0 = *(*int32)(unsafe.Add(a, uint32(b)+3172))
		eo = *(*float64)(unsafe.Add(a, uint32(b)+3160))
		d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3159)))
		d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3158)))
		a1 = aR
		N = eo
		T = d0
		U = dZ
		V = dY
		W = dX
		X = dW
		ao = en
		O = d1
		Y = d2
		au = bK
		goto y
	}
	Fn23(m, aQ, bK)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	aR = bM
	goto aQ
I:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto J
}
func Fn231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cU, b, cV, cW, d, e, T, U, cX, cY, cZ, v, V, c0, c1, c2 int32
	var w, c3, c4, W, c5, c6, c7, x, X, c8, c9, da, y, db, dc, dd int32
	var de, df, Y, dg, dh, di, z, dj, dk, aV, dl, dm, Z, dn, do, dp int32
	var A, dq, dr, ds, dt, du, aW, aX, aa, B, dv, dw, dx, dy, o, dz int32
	var aY, C, aZ, a0, a1, a2, ab, D, dA, dB, dC, dD, p, dE, a3, E int32
	var a4, dF, a5, dG, a6, a7, ac, F, dH, dI, dJ, dK, G, dL, dM, H int32
	var a8, a9, ba, f, dN, dO, bb, dP, dQ, g, dR, q, ad, bc, ae, dS int32
	var dT, dU, af, ag, ah, dV, dW, bd, be, dX, dY, dZ, bf, d0, bg, bh int32
	var ai, I, d1, d2, d3, d4, J, d5, d6, K, bi, bj, bk, h, d7, d8 int32
	var bl, d9, ea, i, eb, r, aj, bm, ak, ec, ed, ee, al, am, an, ef int32
	var eg, bn, bo, eh, ei, bp, ej, bq, br, ao, L, ek, el, em, en, N int32
	var eo, ep, O, bs, bt, bu, k, eq, er, bv, es, et, j, eu, s, ap int32
	var bw, aq, ev, ew, ex, ar, as, at, ey, ez, bx, by, eA, au, eB, eC int32
	var eD, P, eE, eF, bz, eG, eH, eI, eJ, eK, av, eL, eM, eN, Q, eO int32
	var eP, eQ, eR, eS, bA, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var c, e3, e4, aw, e5, l, e6, e7, e8, ax, e9, fa, fb, fc, fd, fe int64
	var bB, bC, bD, ff, fg, ay, az, fh, fi, fj, aA, fk, fl, fm, fn, bE int64
	var bF, fo, fp, fq, fr, aB, aC, bG, bH, fs, ft, fu, fv, bI, fw, fx int64
	var aD, fy, fz, bJ, bK, fA, fB, bL, fC, t, bM, fD, fE, bN, bO, bP int64
	var bQ, fF, fG, fH, aE, fI, fJ, aF, fK, fL, fM, fN, bR, fO, fP, fQ int64
	var fR, fS, fT, fU, bS, n, bT, bU, fV, fW, bV, bW, fX, bX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, bY, bZ, gi, b0, gj, gk, gl, gm, gn, R, gp, gq, gr, gs int64
	var gt, gu, gv, gw, gx, b1, b2, gy, b3, gz, gA, gB, gC, gD, gE, gF int64
	var aG, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, b4, b5, gR, gS int64
	var gT, gU, b6, gV, gW, aH, gX, gY, b7, b8, gZ, g0, g1, g2, b9, ca int64
	var g3, g4, cb, cc, cd, ce, cf, g5, cg, ch, g6, g7, g8, g9, ci, cj int64
	var ha, hb, hc, hd, he, hf, ck, hg, aI, aJ, hh, hi, hj, hk, hl, hm int64
	var hn, ho, hp, hq, cl int64
	var S, aK, aL, cm, cn, aM, hr, aN, co, cp, cq, cr, aO, cs, ct, cu float64
	var cv, aP, cw, cx, cy, cz, aQ, cA, cB, cC, cD, aR, u, cE, cF, cG float64
	var cH, cI, aS, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, cJ, cK, cL float64
	var aT, cM, hC, cN, cO, cP, cQ, cR, aU, hD, cS, cT, hE, hF float64
	cU = m.G0
	b = cU - 5808
	m.G0 = b
	if 33030144 <= uint32(b+1680) {
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cV-(b+1680)) < 131073 {
		goto o
	}
	Fn465(m, b+1680)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	S = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1792)))
	aK = *(*float64)(unsafe.Add(a, uint32(e)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = base.I64_extend_i32_u(T) & 255
	if 1 < uint32((T+-1)&255) {
		goto D
	}
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto p
	}
	aN = aL
	l = 7
q:
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = l
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e6
	if 1 < uint64(l+-1) {
		goto E
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = S
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1840)))
	hF = *(*float64)(unsafe.Add(a, uint32(e)+1832))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hg
	Fn2092(m, b+3744, b+80, 73104, 1134072)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aI
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	hj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ho
	Fn1921(m, b+3744, b+64, b+48, b+32, b+16, b)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
b:
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e2 == 0 {
		goto F
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hq
G:
	m.G0 = b + 5808
	return
a:
	return
t:
	aN = float64(0)
	l = 7
	goto q
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = S
	e5 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1792)))
	hr = *(*float64)(unsafe.Add(a, uint32(e)+1784))
	aN = hr
	l = e5
	goto q
D:
	if T&255 == 0 {
		goto t
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e4
	U = b + 1200
	aw = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if aw != 1 {
		goto H
	}
	cm = *(*float64)(unsafe.Add(a, uint32(U)))
	cn = float64(0)
	v = base.F64_gt(cm, cn) | base.F64_lt(cm, cn)
e:
	if v == 0 {
		goto t
	}
	goto p
H:
	aM = *(*float64)(unsafe.Add(a, uint32(U)))
	if aw&-129 == 67 {
		cX = 0
		cY = *(*int32)(unsafe.Add(a, _consts[0]))
		cZ = *(*int32)(unsafe.Add(a, uint32(cY+base.I32_trunc_sat_f64_u(aM))))
		v = base.B2i32(cZ != cX)
		goto e
	}
	if aw == 4 {
		v = base.F64_ne(aM, float64(0))
		goto e
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(aM) != 0)
	goto e
r:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fa
	Fn2092(m, b+1648, b+1168, 85840, 1133280)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fe
	Fn2092(m, b+3744, b+1152, 85864, 1133352)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bB
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bD+-1) {
		goto I
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l4)))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto u
	}
	goto b
E:
	if l == 0 {
		goto s
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e8
	V = b + 1184
	ax = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if ax != 1 {
		goto J
	}
	cq = *(*float64)(unsafe.Add(a, uint32(V)))
	cr = float64(0)
	w = base.F64_gt(cq, cr) | base.F64_lt(cq, cr)
f:
	if w == 0 {
		goto s
	}
	goto r
J:
	aO = *(*float64)(unsafe.Add(a, uint32(V)))
	if ax&-129 == 67 {
		c0 = 0
		c1 = *(*int32)(unsafe.Add(a, _consts[0]))
		c2 = *(*int32)(unsafe.Add(a, uint32(c1+base.I32_trunc_sat_f64_u(aO))))
		w = base.B2i32(c2 != c0)
		goto f
	}
	if ax == 4 {
		w = base.F64_ne(aO, float64(0))
		goto f
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(aO) != 0)
	goto f
u:
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = az
	fh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fh
	if 1 < uint64(az+-1) {
		goto K
	}
	cw = *(*float64)(unsafe.Add(a, uint32(l5)))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) != 1 {
		goto g
	}
v:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(l5))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fn
	Fn2092(m, b+3744, b+1104, 88304, 1133424)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bE
	fo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fp
	Fn1289(m, b+1568, b+1088, b+1072)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fr
	Fn2092(m, b+3744, b+1056, 91112, 1133496)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aB
	Fn2092(m, b+1536, b+1040, 72264, 1255896)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bH
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fv
	Fn1291(m, b+1632, b+1024, b+1008, b+992)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(bI+-1) {
		goto L
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto w
	}
x:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bL
M:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fC
	t = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = t
	u = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bM = t & 4294967295
	if bM == 7 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = 4607182418800017408
O:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fE
	Fn2092(m, b+3744, b+912, 91112, 1133640)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bO
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bP
	bQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bN
	fF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fF
	Fn1294(m, b+3744, b+896, b+880, b+864)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fH
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aE
	if 1 < uint64(aE+-1) {
		goto P
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) != 1 {
		goto h
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = S
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(e)+896)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gd
	hw = *(*float64)(unsafe.Add(a, uint32(e)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = hw
	hx = *(*float64)(unsafe.Add(a, uint32(l5)))
	hy = *(*float64)(unsafe.Add(a, uint32(l4)))
	ge = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bf = b + 3744
	d0 = 3
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[4]))))
	ai = bg * 12
	I = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	if uint32(d1) <= uint32(I) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5]))) = I + bh
	d2 = *(*int32)(unsafe.Add(a, _consts[7]))
	d3 = 7
	*(*uint8)(unsafe.Add(a, uint32(d2+int32(uint32(I)>>4)))) = uint8(d3)
	J = I
R:
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bf))) = base.F64_convert_i32_u(J)
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	K = d6 + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(d0)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(d5)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	bi = J + 16
	bj = 2147483647
	if uint32(bi) < uint32(bj) {
		goto S
	}
	bk = bj
T:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bk
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gh
	hz = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	h = d + base.I32_trunc_sat_f64_u(hz)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(gf)
	d7 = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(d7)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(ge)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681030017767964672
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = hy
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = hx
	d8 = 3
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(d8)
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if bl != 0 {
		goto U
	}
	d9 = 0
	ea = m.G0
	i = ea - 32
	m.G0 = i
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[22])))
	aj = Fn2053(m, r, r)
	a = m.M
	bm = r << 3
	if bm == d9 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	ec = *(*int32)(unsafe.Add(a, uint32(ak+aj)+4))
	base.MemoryCopy(m, ak+ec, ak+91616, bm)
V:
	if r < 1 {
		goto W
	}
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[0]))
	al = 91616
	am = ed
	an = ee
X:
	bY = *(*int64)(unsafe.Add(a, uint32(an+al)))
	if bY&-8796093022208 != -1618481116086272 {
		bn = an
		goto Y
	}
	ef = Fn2062(m, base.I32_wrap_i64(bY))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(ef)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bZ
	gi = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = gi
	Fn2059(m, aj, am, i)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = eg
Y:
	bo = am + 1
	if r != bo {
		al = al + 8
		am = bo
		an = bn
		goto X
	}
W:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(aj)
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b0
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gl
	Fn994(m, b+3744, b+608, 1056024, b+592)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
Z:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gn
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = R
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	gr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gs
	Fn1298(m, b+3744, b+576, b+560, b+544, b+528)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gu
	bp = b + 3744
	ej = 2
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[4]))))
	ao = bq * 12
	L = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[5])))
	ek = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[6])))
	if uint32(ek) <= uint32(L) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[5]))) = L + br
	el = *(*int32)(unsafe.Add(a, _consts[7]))
	em = 7
	*(*uint8)(unsafe.Add(a, uint32(el+int32(uint32(L)>>4)))) = uint8(em)
	N = L
ab:
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_convert_i32_u(N)
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[0]))
	O = ep + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(ej)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(eo)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	bs = N + 16
	bt = 2147483647
	if uint32(bs) < uint32(bt) {
		goto ac
	}
	bu = bt
ad:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gw
	hA = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	k = d + base.I32_trunc_sat_f64_u(hA)
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(eq)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 0
	hB = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = hB
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(gx)
	er = 2
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(er)
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if bv != 0 {
		goto ae
	}
	es = 0
	et = m.G0
	j = et - 32
	m.G0 = j
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[24])))
	ap = Fn2053(m, s, s)
	a = m.M
	bw = s << 3
	if bw == es {
		goto af
	}
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ev = *(*int32)(unsafe.Add(a, uint32(aq+ap)+4))
	base.MemoryCopy(m, aq+ev, aq+91656, bw)
af:
	if s < 1 {
		goto ag
	}
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = 91656
	as = ew
	at = ex
ah:
	b1 = *(*int64)(unsafe.Add(a, uint32(at+ar)))
	if b1&-8796093022208 != -1618481116086272 {
		bx = at
		goto ai
	}
	ey = Fn2062(m, base.I32_wrap_i64(b1))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(ey)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = b2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b2
	gy = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = gy
	Fn2059(m, ap, as, j)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = ez
ai:
	by = as + 1
	if s != by {
		ar = ar + 8
		as = by
		at = bx
		goto ah
	}
ag:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(ap)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b3
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gB
	Fn994(m, b+3744, b+512, 1056096, b+496)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
aj:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(l5))) = gD
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = t
	if 1 < uint64(t+-1) {
		goto ak
	}
	cJ = float64(0)
	if base.F64_gt(u, cJ)|base.F64_lt(u, cJ) == 1 {
		goto z
	}
c:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g9
	Fn2092(m, b+3744, b+160, 88320, 1134000)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	ha = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hd
	Fn1296(m, b+3744, b+144, b+128, b+112)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hf
	Fn291(m, b+3744, l1, b+96)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto b
I:
	if bD == 0 {
		goto b
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fg
	W = b + 1136
	ay = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if ay != 1 {
		goto al
	}
	cu = *(*float64)(unsafe.Add(a, uint32(W)))
	cv = float64(0)
	x = base.F64_gt(cu, cv) | base.F64_lt(cu, cv)
i:
	if x == 0 {
		goto b
	}
	goto u
al:
	aP = *(*float64)(unsafe.Add(a, uint32(W)))
	if ay&-129 == 67 {
		c5 = 0
		c6 = *(*int32)(unsafe.Add(a, _consts[0]))
		c7 = *(*int32)(unsafe.Add(a, uint32(c6+base.I32_trunc_sat_f64_u(aP))))
		x = base.B2i32(c7 != c5)
		goto i
	}
	if ay == 4 {
		x = base.F64_ne(aP, float64(0))
		goto i
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(aP) != 0)
	goto i
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = 4674136079861809152
	goto v
K:
	if az == 0 {
		goto g
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fj
	X = b + 1120
	aA = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if aA != 1 {
		goto am
	}
	cy = *(*float64)(unsafe.Add(a, uint32(X)))
	cz = float64(0)
	y = base.F64_gt(cy, cz) | base.F64_lt(cy, cz)
j:
	if y != 0 {
		goto v
	}
	goto g
am:
	aQ = *(*float64)(unsafe.Add(a, uint32(X)))
	if aA&-129 == 67 {
		c8 = 0
		c9 = *(*int32)(unsafe.Add(a, _consts[0]))
		da = *(*int32)(unsafe.Add(a, uint32(c9+base.I32_trunc_sat_f64_u(aQ))))
		y = base.B2i32(da != c8)
		goto j
	}
	if aA == 4 {
		y = base.F64_ne(aQ, float64(0))
		goto j
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(aQ) != 0)
	goto j
w:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fz
	Fn2092(m, b+3744, b+960, 91112, 1133568)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bJ
	fA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fB
	Fn1292(m, b+1616, b+944, b+928)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto M
L:
	if bI == 0 {
		goto x
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fx
	Y = b + 976
	aD = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if aD != 1 {
		goto an
	}
	cC = *(*float64)(unsafe.Add(a, uint32(Y)))
	cD = float64(0)
	z = base.F64_gt(cC, cD) | base.F64_lt(cC, cD)
k:
	if z == 0 {
		goto x
	}
	goto w
an:
	aR = *(*float64)(unsafe.Add(a, uint32(Y)))
	if aD&-129 == 67 {
		dg = 0
		dh = *(*int32)(unsafe.Add(a, _consts[0]))
		di = *(*int32)(unsafe.Add(a, uint32(dh+base.I32_trunc_sat_f64_u(aR))))
		z = base.B2i32(di != dg)
		goto k
	}
	if aD == 4 {
		z = base.F64_ne(aR, float64(0))
		goto k
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(aR) != 0)
	goto k
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 2
	aV = base.I32_trunc_sat_f64_u(u)
	if aV != 0 {
		goto ao
	}
	cE = float64(0)
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = cE
	if aV == 0 {
		goto b
	}
	goto O
ao:
	cE = float64(1)
	goto ap
h:
	fK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fL
	Fn362(m, b+3744, l1, b+832)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fN
	if 33030144 <= uint32(b+3744) {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dr-(b+3744)) < 131073 {
		goto A
	}
	Fn465(m, b+3744)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
A:
	hs = *(*float64)(unsafe.Add(a, uint32(e)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hs
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bR
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fO
	Fn2092(m, b+3728, b+816, 86240, 1089504)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fU
	Fn1291(m, b+1520, b+800, b+784, b+768)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[4]))))
	aa = aW * 12
	B = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	dv = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	if uint32(dv) <= uint32(B) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5]))) = B + aX
	dw = *(*int32)(unsafe.Add(a, _consts[7]))
	dx = 72
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(B)>>4)))) = uint8(dx)
	o = B
ar:
	dz = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aY + o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	aZ = o + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, aY+aZ, int32(0), int32(32))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(d+o))) = a0
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[4]))))
	ab = a1 * 12
	D = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	dA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6])))
	if uint32(dA) <= uint32(D) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5]))) = D + a2
	dB = *(*int32)(unsafe.Add(a, _consts[7]))
	dC = 72
	*(*uint8)(unsafe.Add(a, uint32(dB+int32(uint32(D)>>4)))) = uint8(dC)
	p = D
at:
	dE = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	E = a3 + p
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = dE
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	a4 = p + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	base.MemoryFill(m, a3+a4, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(d+p))) = 0
	bS = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bS
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = n
	bT = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bT
	bU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = n
	Fn744(m, b+1504, b+752, b+736, b+720)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	a5 = b + 1488
	dG = 4
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[4]))))
	ac = a6 * 12
	F = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	dH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6])))
	if uint32(dH) <= uint32(F) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5]))) = F + a7
	dI = *(*int32)(unsafe.Add(a, _consts[7]))
	dJ = 7
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(F)>>4)))) = uint8(dJ)
	G = F
av:
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_convert_i32_u(G)
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	H = dM + G
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(dG)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(dL)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 65536
	a8 = G + 16
	a9 = 2147483647
	if uint32(a8) < uint32(a9) {
		goto aw
	}
	ba = a9
ax:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ba
	ht = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	f = d + base.I32_trunc_sat_f64_u(ht)
	hu = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = hu
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(o)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(fV)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(p)
	dN = 18504
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(dN)
	hv = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = hv
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(fW)
	dO = 4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(dO)
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if bb != 0 {
		goto ay
	}
	dP = 0
	dQ = m.G0
	g = dQ - 32
	m.G0 = g
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[29])))
	ad = Fn2053(m, q, q)
	a = m.M
	bc = q << 3
	if bc == dP {
		goto az
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	dS = *(*int32)(unsafe.Add(a, uint32(ae+ad)+4))
	base.MemoryCopy(m, ae+dS, ae+91552, bc)
az:
	if q < 1 {
		goto aA
	}
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[0]))
	af = 91552
	ag = dT
	ah = dU
aB:
	bV = *(*int64)(unsafe.Add(a, uint32(ah+af)))
	if bV&-8796093022208 != -1618481116086272 {
		bd = ah
		goto aC
	}
	dV = Fn2062(m, base.I32_wrap_i64(bV))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(dV)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bW
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bW
	fX = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = fX
	Fn2059(m, ad, ag, g)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = dW
aC:
	be = ag + 1
	if q != be {
		af = af + 8
		ag = be
		ah = bd
		goto aB
	}
aA:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(ad)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f0
	Fn994(m, b+3744, b+704, 1055952, b+688)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
aD:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f4
	Fn2092(m, b+1472, b+672, 88304, 1133712)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	f8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f7
	Fn1296(m, b+3744, b+656, b+640, b+624)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gc
	goto y
P:
	if aE == 0 {
		goto h
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fJ
	Z = b + 848
	aF = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if aF != 1 {
		goto aE
	}
	cH = *(*float64)(unsafe.Add(a, uint32(Z)))
	cI = float64(0)
	A = base.F64_gt(cH, cI) | base.F64_lt(cH, cI)
l:
	if A != 0 {
		goto y
	}
	goto h
aE:
	aS = *(*float64)(unsafe.Add(a, uint32(Z)))
	if aF&-129 == 67 {
		dn = 0
		do = *(*int32)(unsafe.Add(a, _consts[0]))
		dp = *(*int32)(unsafe.Add(a, uint32(do+base.I32_trunc_sat_f64_u(aS))))
		A = base.B2i32(dp != dn)
		goto l
	}
	if aF == 4 {
		A = base.F64_ne(aS, float64(0))
		goto l
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(aS) != 0)
	goto l
aq:
	dy = Fn1985(m, aX, 72)
	a = m.M
	o = dy
	goto ar
as:
	dD = Fn1985(m, a2, 72)
	a = m.M
	p = dD
	goto at
au:
	dK = Fn1985(m, a7, 7)
	a = m.M
	G = dK
	goto av
aw:
	ba = a8
	goto ax
ay:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bb)
	goto aD
Q:
	d4 = Fn1985(m, bh, 7)
	a = m.M
	J = d4
	goto R
S:
	bk = bi
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bl)
	goto Z
aa:
	en = Fn1985(m, br, 7)
	a = m.M
	N = en
	goto ab
ac:
	bu = bs
	goto ad
ae:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bv)
	goto aj
z:
	if bM != 72 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	eE = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(u))))
	cM = base.F64_convert_i32_u(eE)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = cM
	bz = 1
	cN = cM
aG:
	if bz == 0 {
		goto B
	}
	if base.F64_ne(cN, float64(2)) != 0 {
		goto B
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gK
	Fn2092(m, b+1440, b+448, 72792, 1056168)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gO
	Fn156(m, b+3744, b+432, b+416)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
B:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gQ
	Fn2092(m, b+3744, b+400, 91080, 1133784)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b4
	Fn2092(m, b+1424, b+384, 88704, 1133856)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gU
	Fn1289(m, b+1584, b+368, b+352)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(b6+-1) {
		goto aH
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto C
	}
d:
	cg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cg
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ch
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ch
	Fn718(m, b+3744, b+192, 88336, b+176, 1056240, 1)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto c
ak:
	if t == 0 {
		goto c
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gF
	au = b + 480
	aG = *(*int64)(unsafe.Add(a, uint32(au)+8))
	if aG != 1 {
		goto aI
	}
	cK = *(*float64)(unsafe.Add(a, uint32(au)))
	cL = float64(0)
	P = base.F64_gt(cK, cL) | base.F64_lt(cK, cL)
m:
	if P == 0 {
		goto c
	}
	goto z
aI:
	aT = *(*float64)(unsafe.Add(a, uint32(au)))
	if aG&-129 == 67 {
		eB = 0
		eC = *(*int32)(unsafe.Add(a, _consts[0]))
		eD = *(*int32)(unsafe.Add(a, uint32(eC+base.I32_trunc_sat_f64_u(aT))))
		P = base.B2i32(eD != eB)
		goto m
	}
	if aG == 4 {
		P = base.F64_ne(aT, float64(0))
		goto m
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(aT) != 0)
	goto m
aF:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gH
	Fn1299(m, b+1456, b+464)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	hC = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bz = base.B2i32(gI == 1)
	cN = hC
	goto aG
C:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if eO != 72 {
		goto aJ
	}
	hD = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	eP = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(hD))))
	cT = base.F64_convert_i32_u(eP)
aK:
	if base.F64_gt(cT, float64(0)) == 0 {
		goto d
	}
aL:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if bA == 72 {
		goto aM
	}
	if bA == 0 {
		goto aN
	}
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = b9
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ca
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ca
	Fn718(m, b+3744, b+224, 304, b+208, 1133928, 1)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto c
aH:
	if b6 == 0 {
		goto d
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gW
	av = b + 336
	aH = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if aH != 1 {
		goto aO
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(av)))
	cR = float64(0)
	Q = base.F64_gt(cQ, cR) | base.F64_lt(cQ, cR)
n:
	if Q == 0 {
		goto d
	}
	goto C
aO:
	aU = *(*float64)(unsafe.Add(a, uint32(av)))
	if aH&-129 == 67 {
		eL = 0
		eM = *(*int32)(unsafe.Add(a, _consts[0]))
		eN = *(*int32)(unsafe.Add(a, uint32(eM+base.I32_trunc_sat_f64_u(aU))))
		Q = base.B2i32(eN != eL)
		goto n
	}
	if aH == 4 {
		Q = base.F64_ne(aU, float64(0))
		goto n
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(aU) != 0)
	goto n
aP:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g2
	eR = Fn2087(m, b+304, b+288)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != -1 {
		goto d
	}
	goto aL
aJ:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gY
	Fn1299(m, b+3744, b+320)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = cS
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b8
	if b7 != b8 {
		goto aP
	}
	cT = cS
	goto aK
aN:
	Fn1983(m, 42, 72808)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	hE = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hE))
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cb
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cc
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cd
	ce = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ce
	cf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cf
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g5
	Fn700(m, b+3744, b+272, b+256, b+240)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto c
F:
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
	goto G
}
func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bg, b, bh, bi, bj, D, n, bk, bl, v, o, bm, f, ac, ad, bn int32
	var E, w, p, bo, g, ae, af, bp, F, x, q, bq, h, ag, ah, br int32
	var G, y, r, bs, i, ai, aj, bt, H, z, s, bu, j, ak, al, bv int32
	var I, A, t, bw, k, am, an, bx, J, by, K, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, L, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var N, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, O, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, P, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, Q, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, ao, ap, aq, U int32
	var R, cx, cy, cz, B, S, ar, cA, as, cB, V, at, au, cC, cD, av int32
	var cE, cF, cG, cH, u, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var d, cS, cT, aw, W, cU, cV, ax, ay, cW, cX, cY, cZ, c0, X, c1 int64
	var c2, az, aA, c3, c4, c5, c6, c7, Y, c8, c9, aB, aC, da, db, dc int64
	var dd, de, Z, df, dg, aD, aE, dh, di, dj, dk, dl, aa, dm, dn, aF int64
	var aG, do, dp, dq, dr, ds, ab, dt, du, aH, aI, dv, dw, dx, dy, dz int64
	var aJ, dA, dB, dC, dD, dE, dF, dG, dH, dI, aK, aL, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, aM, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, aN, aO, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, eh, aP, ei, ej, ek, el, em, en, eo, ep, eq, aQ, aR, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, aS, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, aT, aU, eN, eO, eP, eQ, eR, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, aV, e0, e1, e2, e3, e4, e5, e6, e7, e8, aW, aX int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, aY, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, aZ, a0, fv, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, a1, a2, a3, a4, a5, a6, a7, T, a8, l int64
	var a9, ba, bb, fI, c, fJ, fK, fL, fM, bc, fN, fO, fP, fQ, fR, fS int64
	var fT, fU, fV, bd, be, fW, fX, bf, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ga, gb, gc, gd int64
	var C, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt float64
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ float64
	var gK, gL, gM, gN, gO, e, gP, gQ, gR float64
	_, _ = bk, bl
	bg = m.G0
	b = bg - 6336
	m.G0 = b
	if 33030144 <= uint32(b+2208) {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bh-(b+2208)) < 131073 {
		goto l
	}
	Fn465(m, b+2208)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
l:
	d = 0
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
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cT
	Fn2092(m, b+2192, b+1744, 90312, 1118160)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if aw != 1 {
		goto v
	}
	if base.F64_eq(C, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(C, float64(1)) != 0 {
		goto b
	}
	if base.F64_eq(C, float64(3)) != 0 {
		goto b
	}
	if base.F64_ne(C, float64(2)) != 0 {
		goto d
	}
b:
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	u = cH + l1
	gP = *(*float64)(unsafe.Add(a, uint32(u)+1064))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = gP
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1072)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bc
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	Fn143(m, b+4288, l1, b+224, b+208)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fR
	Fn2092(m, b+2144, b+192, 90336, 1118232)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fV
	Fn143(m, b+4288, l1, b+176, b+160)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bd
	be = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = be
	fW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	Fn1304(m, b+2128, b+144, b+128)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(u)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gQ
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(u)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fY
	Fn2092(m, b+4272, b+112, 86240, 1089504)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f4
	Fn1291(m, b+2112, b+96, b+80, b+64)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f8
	Fn143(m, b+4288, l1, b+48, b+32)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	gR = *(*float64)(unsafe.Add(a, uint32(u)+1080))
	f9 = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1088)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gR
	if 33030144 <= uint32(b+4288) {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cP-(b+4288)) < 131073 {
		goto m
	}
	Fn465(m, b+4288)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
m:
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gd
	Fn143(m, b+4272, l1, b+16, b)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 6336
	return
a:
	return
d:
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = W
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cV
	ax = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = W
	v = b + 1728
	o = b + 1712
	bm = m.G0
	f = bm - 32
	m.G0 = f
	ay = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if ay != W {
		goto w
	}
	cW = *(*int64)(unsafe.Add(a, uint32(o)+8))
	ge = *(*float64)(unsafe.Add(a, uint32(v)))
	gf = *(*float64)(unsafe.Add(a, uint32(o)))
	E = base.B2i32(cW == 1) & base.F64_eq(ge, gf)
e:
	m.G0 = f + 32
	if E != 0 {
		goto x
	}
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = X
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c2
	az = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = X
	w = b + 1504
	p = b + 1488
	bo = m.G0
	g = bo - 32
	m.G0 = g
	aA = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if aA != X {
		goto y
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	gi = *(*float64)(unsafe.Add(a, uint32(w)))
	gj = *(*float64)(unsafe.Add(a, uint32(p)))
	F = base.B2i32(c3 == 1) & base.F64_eq(gi, gj)
f:
	m.G0 = g + 32
	if F != 0 {
		goto z
	}
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Y
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c9
	aB = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Y
	x = b + 1280
	q = b + 1264
	bq = m.G0
	h = bq - 32
	m.G0 = h
	aC = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if aC != Y {
		goto A
	}
	da = *(*int64)(unsafe.Add(a, uint32(q)+8))
	gm = *(*float64)(unsafe.Add(a, uint32(x)))
	gn = *(*float64)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(da == 1) & base.F64_eq(gm, gn)
g:
	m.G0 = h + 32
	if G != 0 {
		goto B
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = Z
	df = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dg
	aD = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Z
	y = b + 1056
	r = b + 1040
	bs = m.G0
	i = bs - 32
	m.G0 = i
	aE = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if aE != Z {
		goto C
	}
	dh = *(*int64)(unsafe.Add(a, uint32(r)+8))
	gr = *(*float64)(unsafe.Add(a, uint32(y)))
	gs = *(*float64)(unsafe.Add(a, uint32(r)))
	H = base.B2i32(dh == 1) & base.F64_eq(gr, gs)
h:
	m.G0 = i + 32
	if H != 0 {
		goto D
	}
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aa
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dn
	aF = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	z = b + 832
	s = b + 816
	bu = m.G0
	j = bu - 32
	m.G0 = j
	aG = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if aG != aa {
		goto E
	}
	do = *(*int64)(unsafe.Add(a, uint32(s)+8))
	gv = *(*float64)(unsafe.Add(a, uint32(z)))
	gw = *(*float64)(unsafe.Add(a, uint32(s)))
	I = base.B2i32(do == 1) & base.F64_eq(gv, gw)
i:
	m.G0 = j + 32
	if I != 0 {
		goto F
	}
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ab
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = du
	aH = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	A = b + 608
	t = b + 592
	bw = m.G0
	k = bw - 32
	m.G0 = k
	aI = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if aI != ab {
		goto G
	}
	dv = *(*int64)(unsafe.Add(a, uint32(t)+8))
	gz = *(*float64)(unsafe.Add(a, uint32(A)))
	gA = *(*float64)(unsafe.Add(a, uint32(t)))
	J = base.B2i32(dv == 1) & base.F64_eq(gz, gA)
j:
	m.G0 = k + 32
	if J == 0 {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	K = by + l1
	gD = *(*float64)(unsafe.Add(a, uint32(K)+1256))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = gD
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(K)+1264)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aJ
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aJ
	Fn143(m, b+4288, l1, b+576, b+560)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dE
	Fn2092(m, b+2144, b+544, 90336, 1118664)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dI
	Fn143(m, b+4288, l1, b+528, b+512)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aK
	aL = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aL
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	Fn1304(m, b+2128, b+496, b+480)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dM
	Fn216(m, b+2112, l1, b+464)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dQ
	Fn143(m, b+4288, l1, b+448, b+432)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	gE = *(*float64)(unsafe.Add(a, uint32(K)+1272))
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(K)+1280)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gE
	if 33030144 <= uint32(b+4288) {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bF-(b+4288)) < 131073 {
		goto n
	}
	Fn465(m, b+4288)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
n:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dV
	Fn143(m, b+4272, l1, b+416, b+400)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
v:
	D = base.I32_trunc_sat_f64_u(C)
	n = base.I32_wrap_i64(aw)
	bk = base.B2i32(n != 1)
	if n != 1 {
		goto I
	}
	if D == 0 {
		goto b
	}
I:
	if n != 1 {
		goto J
	}
	if D == 1 {
		goto b
	}
J:
	bl = base.B2i32(n != 1)
	if n != 1 {
		goto K
	}
	if D == 3 {
		goto b
	}
K:
	if n != 1 {
		goto d
	}
	if D == 2 {
		goto b
	}
	goto d
H:
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = 72
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[4]))))
	U = ap * 12
	R = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5])))
	cx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	if uint32(cx) <= uint32(R) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5]))) = R + aq
	cy = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(R)>>4)))) = uint8(ao)
	B = R
M:
	S = cw + B
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	a1 = 4645691714051244032
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = a1
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	ar = b + 384
	e = *(*float64)(unsafe.Add(a, uint32(ar)))
	a3 = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	a4 = a3 + -1
	if 3 < uint64(a4) {
		goto k
	}
	switch base.I32_wrap_i64(a4) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto N
	}
	a5 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(a5) {
		goto O
	}
	a6 = a5
P:
	T = a6
o:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	av = cD + B
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	if T == 0 {
		goto Q
	}
	a8 = T
R:
	*(*int64)(unsafe.Add(a, uint32(av+cC)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = l
	a9 = 4645691714051244032
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = l
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(B)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bb
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fI
	Fn232(m, b+2176, b+368, b+352, b+336, b+320)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fK
	Fn742(m, b+1808, b+304, b+288, b+272, b+256)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fM
	Fn1981(m, b+240)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = cm + l1
	gN = *(*float64)(unsafe.Add(a, uint32(Q)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = gN
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aY
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aY
	Fn143(m, b+4288, l1, b+800, b+784)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fq
	Fn2092(m, b+2144, b+768, 90336, 1118592)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fu
	Fn143(m, b+4288, l1, b+752, b+736)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aZ
	a0 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a0
	fv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a0
	Fn1304(m, b+2128, b+720, b+704)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fy
	Fn216(m, b+2112, l1, b+688)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fC
	Fn143(m, b+4288, l1, b+672, b+656)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	gO = *(*float64)(unsafe.Add(a, uint32(Q)+1240))
	fD = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+1248)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = fD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gO
	if 33030144 <= uint32(b+4288) {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ct-(b+4288)) < 131073 {
		goto p
	}
	Fn465(m, b+4288)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
p:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fH
	Fn143(m, b+4272, l1, b+640, b+624)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
D:
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	P = cc + l1
	gL = *(*float64)(unsafe.Add(a, uint32(P)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = gL
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(P)+1200)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aV
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aV
	Fn143(m, b+4288, l1, b+1024, b+1008)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e4
	Fn2092(m, b+2144, b+992, 90336, 1118520)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e8
	Fn143(m, b+4288, l1, b+976, b+960)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aW
	aX = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aX
	e9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aX
	Fn1304(m, b+2128, b+944, b+928)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fc
	Fn216(m, b+2112, l1, b+912)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fg
	Fn143(m, b+4288, l1, b+896, b+880)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	gM = *(*float64)(unsafe.Add(a, uint32(P)+1208))
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(P)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = fh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gM
	if 33030144 <= uint32(b+4288) {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cj-(b+4288)) < 131073 {
		goto q
	}
	Fn465(m, b+4288)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
q:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fl
	Fn143(m, b+4272, l1, b+864, b+848)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
B:
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = b2 + l1
	gJ = *(*float64)(unsafe.Add(a, uint32(O)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = gJ
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(O)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aS
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aS
	Fn143(m, b+4288, l1, b+1248, b+1232)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eI
	Fn2092(m, b+2144, b+1216, 90336, 1118448)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eM
	Fn143(m, b+4288, l1, b+1200, b+1184)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aT
	aU = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aU
	eN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aU
	Fn1304(m, b+2128, b+1168, b+1152)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eQ
	Fn216(m, b+2112, l1, b+1136)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eU
	Fn143(m, b+4288, l1, b+1120, b+1104)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	gK = *(*float64)(unsafe.Add(a, uint32(O)+1176))
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(O)+1184)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = eV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gK
	if 33030144 <= uint32(b+4288) {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b9-(b+4288)) < 131073 {
		goto r
	}
	Fn465(m, b+4288)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
r:
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eZ
	Fn143(m, b+4272, l1, b+1088, b+1072)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
z:
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	N = bS + l1
	gH = *(*float64)(unsafe.Add(a, uint32(N)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = gH
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(N)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aP
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aP
	Fn143(m, b+4288, l1, b+1472, b+1456)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = em
	Fn2092(m, b+2144, b+1440, 90336, 1118376)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eq
	Fn143(m, b+4288, l1, b+1424, b+1408)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aQ
	aR = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aR
	er = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	es = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aR
	Fn1304(m, b+2128, b+1392, b+1376)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eu
	Fn216(m, b+2112, l1, b+1360)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ey
	Fn143(m, b+4288, l1, b+1344, b+1328)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	gI = *(*float64)(unsafe.Add(a, uint32(N)+1144))
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(N)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ez
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gI
	if 33030144 <= uint32(b+4288) {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bZ-(b+4288)) < 131073 {
		goto s
	}
	Fn465(m, b+4288)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
s:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eD
	Fn143(m, b+4272, l1, b+1312, b+1296)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
x:
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	L = bI + l1
	gF = *(*float64)(unsafe.Add(a, uint32(L)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = gF
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(L)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aM
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aM
	Fn143(m, b+4288, l1, b+1696, b+1680)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d0
	Fn2092(m, b+2144, b+1664, 90336, 1118304)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d4
	Fn143(m, b+4288, l1, b+1648, b+1632)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aN
	aO = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aO
	d5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	d6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aO
	Fn1304(m, b+2128, b+1616, b+1600)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d8
	Fn216(m, b+2112, l1, b+1584)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ec
	Fn143(m, b+4288, l1, b+1568, b+1552)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	gG = *(*float64)(unsafe.Add(a, uint32(L)+1112))
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(L)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ed
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gG
	if 33030144 <= uint32(b+4288) {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bP-(b+4288)) < 131073 {
		goto t
	}
	Fn465(m, b+4288)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
t:
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eh
	Fn143(m, b+4272, l1, b+1536, b+1520)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
w:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ad = base.I32_wrap_i64(ay)
	if ad&-129 != 67 {
		goto S
	}
	if ac&-129 == 67 {
		cX = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = cX
		cY = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = cY
		cZ = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(f))) = cZ
		c0 = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = c0
		bn = Fn2075(m, f+16, f)
		a = m.M
		E = bn
		goto e
	}
S:
	if ad != ac {
		E = 0
		goto e
	}
	gg = *(*float64)(unsafe.Add(a, uint32(v)))
	gh = *(*float64)(unsafe.Add(a, uint32(o)))
	E = base.B2i32(base.I32_trunc_sat_f64_u(gg) == base.I32_trunc_sat_f64_u(gh))
	goto e
y:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+8))
	af = base.I32_wrap_i64(aA)
	if af&-129 != 67 {
		goto T
	}
	if ae&-129 == 67 {
		c4 = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = c4
		c5 = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = c5
		c6 = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(g))) = c6
		c7 = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = c7
		bp = Fn2075(m, g+16, g)
		a = m.M
		F = bp
		goto f
	}
T:
	if af != ae {
		F = 0
		goto f
	}
	gk = *(*float64)(unsafe.Add(a, uint32(w)))
	gl = *(*float64)(unsafe.Add(a, uint32(p)))
	F = base.B2i32(base.I32_trunc_sat_f64_u(gk) == base.I32_trunc_sat_f64_u(gl))
	goto f
A:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ah = base.I32_wrap_i64(aC)
	if ah&-129 != 67 {
		goto U
	}
	if ag&-129 == 67 {
		db = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = db
		dc = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = dc
		dd = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(h))) = dd
		de = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = de
		br = Fn2075(m, h+16, h)
		a = m.M
		G = br
		goto g
	}
U:
	if ah != ag {
		G = 0
		goto g
	}
	gp = *(*float64)(unsafe.Add(a, uint32(x)))
	gq = *(*float64)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(base.I32_trunc_sat_f64_u(gp) == base.I32_trunc_sat_f64_u(gq))
	goto g
C:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aj = base.I32_wrap_i64(aE)
	if aj&-129 != 67 {
		goto V
	}
	if ai&-129 == 67 {
		di = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = di
		dj = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = dj
		dk = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(i))) = dk
		dl = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = dl
		bt = Fn2075(m, i+16, i)
		a = m.M
		H = bt
		goto h
	}
V:
	if aj != ai {
		H = 0
		goto h
	}
	gt = *(*float64)(unsafe.Add(a, uint32(y)))
	gu = *(*float64)(unsafe.Add(a, uint32(r)))
	H = base.B2i32(base.I32_trunc_sat_f64_u(gt) == base.I32_trunc_sat_f64_u(gu))
	goto h
E:
	ak = *(*int32)(unsafe.Add(a, uint32(s)+8))
	al = base.I32_wrap_i64(aG)
	if al&-129 != 67 {
		goto W
	}
	if ak&-129 == 67 {
		dp = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = dp
		dq = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = dq
		dr = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(j))) = dr
		ds = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = ds
		bv = Fn2075(m, j+16, j)
		a = m.M
		I = bv
		goto i
	}
W:
	if al != ak {
		I = 0
		goto i
	}
	gx = *(*float64)(unsafe.Add(a, uint32(z)))
	gy = *(*float64)(unsafe.Add(a, uint32(s)))
	I = base.B2i32(base.I32_trunc_sat_f64_u(gx) == base.I32_trunc_sat_f64_u(gy))
	goto i
G:
	am = *(*int32)(unsafe.Add(a, uint32(t)+8))
	an = base.I32_wrap_i64(aI)
	if an&-129 != 67 {
		goto X
	}
	if am&-129 == 67 {
		dw = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = dw
		dx = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = dx
		dy = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(k))) = dy
		dz = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = dz
		bx = Fn2075(m, k+16, k)
		a = m.M
		J = bx
		goto j
	}
X:
	if an != am {
		J = 0
		goto j
	}
	gB = *(*float64)(unsafe.Add(a, uint32(A)))
	gC = *(*float64)(unsafe.Add(a, uint32(t)))
	J = base.B2i32(base.I32_trunc_sat_f64_u(gB) == base.I32_trunc_sat_f64_u(gC))
	goto j
L:
	cz = Fn1985(m, aq, ao)
	a = m.M
	B = cz
	goto M
k:
	T = a3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto o
N:
	if base.F64_ge(e, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto k
	}
Y:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	au = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
Z:
	T = base.I64_extend_i32_u(au) | -2212217395085312
	goto o
O:
	a6 = 9221120237041090560
	goto P
u:
	cA = 0
	as = Fn1963(m, cA, 4)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	V = as + cB
	a7 = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(e, float64(0))
	if uint64(a7) < 4294967296 {
		goto aa
	}
	at = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = at
	au = as
	goto Z
aa:
	at = 1
	goto ab
Q:
	a8 = -2243003720663040
	goto R
}
func Fn339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, b, af, ag, x, y, n, h, ah, ai, aj, ak, c, al, z, am int32
	var A, an, B, ao, C, D, o, i, ap, aq, ar, as, j, at, au, k int32
	var E, F, G, p, f, av, aw, H, ax, ay, d, az, g, q, I, r int32
	var aA, aB, aC, s, t, u, aD, aE, J, K, aF, L, aG, N, aH, O int32
	var P, aI, aJ, aK, aL, aM, Q, aN, R, aO, v, aP, aQ, aR int32
	var e, S, T, aS, U, aT, aU, aV, V, aW, aX, w, aY, l, W, X int64
	var Y, aZ, a0, a1, a2, a3, Z, a4, a5, aa, a6, a7, ab, ac, a8, a9 int64
	var ad, ba, bb float64
	ae = m.G0
	b = ae - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(af-(b+352)) < 131073 {
		goto d
	}
	Fn465(m, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	x = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[4]))))
	n = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	if uint32(ah) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5]))) = h + y
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = 37
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>4)))) = uint8(aj)
	c = h
g:
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(al+c))) = 0
	z = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	A = am + c + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(z)
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(an+c)+4)) = 1
	B = b + 336
	ao = 2
	C = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[4]))))
	o = C * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	if uint32(ap) <= uint32(i) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = i + D
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	ar = 7
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(i)>>4)))) = uint8(ar)
	j = i
i:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(j)
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	k = au + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(ao)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(at)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	E = j + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto j
	}
	G = F
k:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+336))
	f = p + base.I32_trunc_sat_f64_u(ad)
	av = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4679791417919275008
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4679790868163461120
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aw)
	H = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
	if H != 0 {
		goto l
	}
	ax = 0
	ay = m.G0
	d = ay - 32
	m.G0 = d
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[41])))
	q = Fn2053(m, g, g)
	a = m.M
	I = g << 3
	if I == ax {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, uint32(r+q)+4))
	base.MemoryCopy(m, r+aA, r+73600, I)
m:
	if g < 1 {
		goto n
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	s = 73600
	t = aB
	u = aC
o:
	S = *(*int64)(unsafe.Add(a, uint32(u+s)))
	if S&-8796093022208 != -1618481116086272 {
		J = u
		goto p
	}
	aD = Fn2062(m, base.I32_wrap_i64(S))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aD)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aS
	Fn2059(m, q, t, d)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aE
p:
	K = t + 1
	if g != K {
		s = s + 8
		t = K
		u = J
		goto o
	}
n:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(q)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	Fn994(m, b+240, b+160, 1052712, b+144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
q:
	L = p + c
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(L)+8)) = ad
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto b
	}
	aG = 0
	N = *(*int32)(unsafe.Add(a, _consts[38]))
	if N == aG {
		goto b
	}
	if uint32(c) < uint32(N) {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, _consts[40]))
	O = int32(uint32(c) >> 5)
	P = aH + O&134217472 + O&224
	aW = *(*int64)(unsafe.Add(a, uint32(P)))
	aX = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aX^-1) == 0 {
		goto b
	}
r:
	aI = *(*int32)(unsafe.Add(a, _consts[39]))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(c)>>9)))) = uint8(aJ)
b:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	if w == 0 {
		goto e
	}
	if w != 7 {
		goto s
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto e
	}
s:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	W = 4679764479884394496
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	X = 4679799114500669440
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	Fn686(m, b+320, b+128, b+112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[42]))
	Q = Fn1963(m, aL, 6)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Q + aN
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(R))) = aM + 23
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(Q)
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn1303(m, b+288, b+96, b+80, b+64)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if v < 6 {
		goto c
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bb) == 0) != 0 {
		goto c
	}
	if v|128 == 195 {
		goto c
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	aa = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn651(m, b+272, b+48, b+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
t:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = 4679795266209972224
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn888(m, l0, b+16, b)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		m.G0 = b + 2400
		return
	}
a:
	return
f:
	ak = Fn1985(m, y, 37)
	a = m.M
	c = ak
	goto g
h:
	as = Fn1985(m, D, 7)
	a = m.M
	j = as
	goto i
j:
	G = E
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(H)
	goto q
e:
	Fn1983(m, 42, 73624)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	goto t
}
func Fn503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b3, b, b4, b5, b6, k, ai, aj, O, w, b7, b8, b9, ca, t, cb int32
	var ak, x, al, c, am, y, z, A, cc, cd, ce, cf, cg, an, n, ch int32
	var ci, cj, ao, ck, cl, cm, cn, co, ap, aq, P, B, cp, cq, cr, u int32
	var C, ar, cs, as, ct, Q, at, au, cu, cv, av, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, R, aw, cG, cH, ax, cI, S, ay, az, cJ, cK int32
	var cL, cM, cN, cO, cP, aA, aB, T, D, cQ, cR, cS, v, E, aC, cT int32
	var aD, cU, U, aE, aF, cV, cW, aG, cX, cY, cZ, aH, c0, aI, aJ, o int32
	var c1, c2, c3, aK, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, aL, aM, dn, F, do, dp, dq, dr, ds int32
	var dt, aN, aO, du, G, aP, aQ, dv, H, V, dw, dx, dy, I, aR, dz int32
	var aS, dA, aT, p, dB, dC, dD, aU, dE, dF, dG, dH, W, dI, dJ, dK int32
	var J, dL, dM, dN, X, dO int32
	var d, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, q, dZ, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, aV, aW, ef, aX int64
	var eg, eh, ei, ej, ek, el, em, aY, aZ, a0, a1, a2, K, a3, a4, en int64
	var eo, ep, eq, er, es, et, eu, ev, a5, a6, a7, a8, a9, Y, ew, ex int64
	var ba, bb, bc, bd, be, L, bf, l, bg, ey, ez, eA, eB, r, eC, eD int64
	var eE, eF, eG, eH, bh, bi, eI, bj, eJ, eK, eL, bk, bl, eM, eN, bm int64
	var bn, eO, eP, eQ, eR, bo, bp, N, bq, br, eS, eT, bs, bt, eU, eV int64
	var eW, eX, bu, bv, bw, eY, bx, by, eZ, e0, bz, bA, e1, e2, e3, e4 int64
	var bB, bC, e5, e6, e7, e8, Z, e9, fa, fb, aa, bD, s, fc, fd, fe int64
	var ff, fg, fh, bE, bF, fi, bG, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var bH, fs, ft, ab, fu, fv, bI, bJ int64
	var ac, fw, e, fx, fy, f, fz, ad, fA, g, h, i, fB, fC, ae, bK float64
	var fD, fE, bL, bM, fF, fG, bN, bO, af, bP, bQ, bR, bS, bT, bU, bV float64
	var ag, bW, j, bX, bY, bZ, b0, b1, ah, b2, fH float64
	_, _, _, _, _, _, _ = cc, cz, cJ, cN, db, dc, de
	b3 = m.G0
	b = b3 - 5296
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b4-(b+1200)) < 131073 {
		goto s
	}
	Fn465(m, b+1200)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
s:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	b6 = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[4]))))
	O = ai * 12
	w = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	if uint32(b7) <= uint32(w) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5]))) = w + aj
	b8 = *(*int32)(unsafe.Add(a, _consts[7]))
	b9 = 72
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(w)>>4)))) = uint8(b9)
	t = w
W:
	cb = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	x = ak + t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	al = t + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	base.MemoryFill(m, ak+al, int32(0), int32(32))
	c = k + t
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 72
	ac = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = ac
	fw = *(*float64)(unsafe.Add(a, uint32(l4)))
	am = base.I32_trunc_sat_f64_u(fw)
	y = k + am
	z = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	A = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cc = base.B2i32(A != 72)
	e = float64(0)
X:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = e
	if A != 72 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(cd)
Z:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if dR != 1 {
		goto t
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if dS != 1 {
		goto t
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_lt(fx, fy) != 0 {
		goto u
	}
aa:
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = er
	Fn471(m, b+3248, b+752)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(l3))) = et
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cy) < 29 {
		goto ab
	}
	fz = *(*float64)(unsafe.Add(a, _consts[43]))
	cz = base.B2i32(33030144 <= uint32(b+3248))
	if 33030144 <= uint32(b+3248) {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cA-(b+3248)) < 131073 {
		goto v
	}
	Fn465(m, b+3248)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
v:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(fz), int32(0))
	a = m.M
	if 33030144 <= uint32(b+3248) {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cC-(b+3248)) < 131073 {
		goto w
	}
	Fn465(m, b+3248)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
w:
	ad = *(*float64)(unsafe.Add(a, _consts[44]))
	fA = *(*float64)(unsafe.Add(a, _consts[45]))
	if 33030144 <= uint32(b+3248) {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cE-(b+3248)) < 131073 {
		goto x
	}
	Fn465(m, b+3248)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
x:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ev
	R = base.I32_trunc_sat_f64_u(ad)
	aw = b + 528
	cG = base.I32_trunc_sat_f64_u(fA)
	Fn2108(m, R)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(aw)))
	a5 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	a6 = a5 + -1
	if 3 < uint64(a6) {
		goto b
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto ac
	}
	a7 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a7) {
		goto ad
	}
	a8 = a7
ae:
	Y = a8
y:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(cK+R<<3))) = Y
	cL = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*uint8)(unsafe.Add(a, uint32(cL+R))) = uint8(cG)
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if cM != 0 {
		goto af
	}
	bK = float64(0)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = bK
	db = 0
	eO = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eO
	dc = 8
	eP = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eP
	eQ = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eQ
	eR = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eR
	Fn1289(m, b+1168, b+336, b+320)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	de = base.B2i32(33030144 <= uint32(b+3248))
	if 33030144 <= uint32(b+3248) {
		goto z
	}
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(df-(b+3248)) < 131073 {
		goto z
	}
	Fn465(m, b+3248)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
z:
	*(*float64)(unsafe.Add(a, _consts[44])) = fD
	*(*int64)(unsafe.Add(a, _consts[52])) = 6
	bo = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bo
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bp
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	Fn467(m, b+3248, b+304, b+288)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+3248) {
		goto A
	}
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(di-(b+3248)) < 131073 {
		goto A
	}
	Fn465(m, b+3248)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
A:
	*(*float64)(unsafe.Add(a, _consts[53])) = fE
	*(*int64)(unsafe.Add(a, _consts[54])) = 6
	bq = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bq
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eT
	Fn472(m, b+3248, b+272, b+256)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if 33030144 <= uint32(b+3248) {
		goto B
	}
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dl-(b+3248)) < 131073 {
		goto B
	}
	Fn465(m, b+3248)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
B:
	*(*float64)(unsafe.Add(a, _consts[55])) = ad
	*(*int64)(unsafe.Add(a, _consts[56])) = 6
	bs = *(*int64)(unsafe.Add(a, _consts[57]))
	bL = *(*float64)(unsafe.Add(a, _consts[58]))
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt != 1 {
		goto ah
	}
	F = base.B2i32(bs == 1) & base.F64_eq(bM, bL)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_s(F)
	bu = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bu
	bv = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bv
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bu
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eY
	Fn467(m, b+3248, b+208, b+192)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fF = *(*float64)(unsafe.Add(a, _consts[59]))
	if 33030144 <= uint32(b+3248) {
		goto C
	}
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dp-(b+3248)) < 131073 {
		goto C
	}
	Fn465(m, b+3248)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
C:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(fF), int32(6))
	a = m.M
	X = b + 864
ai:
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = bI
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(X))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bJ
	Fn473(m, l0, b+176)
	a = m.M
	dO = m.ExcPending
	if dO == 0 {
		m.G0 = b + 5296
		return
	}
a:
	return
V:
	ca = Fn1985(m, aj, 72)
	a = m.M
	t = ca
	goto W
Y:
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dQ
	Fn1299(m, b+1152, b+800)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto Z
u:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = e
	if A != 72 {
		goto aj
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto D
	}
	n = base.I32_trunc_sat_f64_u(e)
ak:
	if 2147483646 < uint32(n) {
		goto E
	}
	if base.F64_ne(e, base.F64_convert_i32_u(n)) != 0 {
		goto E
	}
	ch = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(ch) <= uint32(n) {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(ci) <= uint32(n) {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	q = *(*int64)(unsafe.Add(a, uint32(k+cj+n<<3)))
	if q == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(q) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = q
e:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aW
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ef
	if base.I32_wrap_i64(aW) != 0 {
		goto am
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(am)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eg
	Fn1086(m, b+1088, b+64, n)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
am:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ei
f:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ek
	Fn471(m, b+1088, b+48)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ap = 72
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[4]))))
	P = z * 12
	B = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	cp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	if uint32(cp) <= uint32(B) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5]))) = B + aq
	cq = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(B)>>4)))) = uint8(ap)
	u = B
ao:
	C = k + u
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	el = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = em
	ar = b + 32
	f = *(*float64)(unsafe.Add(a, uint32(ar)))
	aY = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	aZ = aY + -1
	if 3 < uint64(aZ) {
		goto g
	}
	switch base.I32_wrap_i64(aZ) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ap
	}
	a0 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(a0) {
		goto aq
	}
	a1 = a0
ar:
	K = a1
F:
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	av = cv + u
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	if K == 0 {
		goto as
	}
	a3 = K
at:
	*(*int64)(unsafe.Add(a, uint32(av+cu)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(u)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	en = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b))) = ep
	Fn660(m, b+3248, b+16, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto X
t:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dW
	cf = Fn2087(m, b+784, b+768)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != -1 {
		goto aa
	}
	goto u
d:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aV
	goto e
aj:
	if A&-129 != 67 {
		goto au
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d6
	Fn688(m, b+3248, b+128, b+112)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d8
	goto f
D:
	if base.F64_gt(e, float64(0)) != 0 {
		goto av
	}
	an = 0
aw:
	n = an
	goto ak
av:
	an = -1
	goto aw
E:
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d2
	Fn1292(m, b+1104, b+96, b+80)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto f
al:
	if q&4398046511104 != 0 {
		ao = b + 3248
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto e
au:
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ec
	Fn1292(m, b+3248, b+160, b+144)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ee
	goto f
an:
	cr = Fn1985(m, aq, ap)
	a = m.M
	u = cr
	goto ao
g:
	K = aY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto F
ap:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
ax:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	au = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ay:
	K = base.I64_extend_i32_u(au) | -2212217395085312
	goto F
aq:
	a1 = 9221120237041090560
	goto ar
G:
	cs = 0
	as = Fn1963(m, cs, 4)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = as + ct
	a2 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(f, float64(0))
	if uint64(a2) < 4294967296 {
		goto az
	}
	at = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = at
	au = as
	goto ay
az:
	at = 1
	goto aA
as:
	a3 = -2243003720663040
	goto at
ab:
	fG = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+3248) {
		goto H
	}
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dr-(b+3248)) < 131073 {
		goto H
	}
	Fn465(m, b+3248)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
H:
	*(*float64)(unsafe.Add(a, _consts[44])) = fG
	*(*int64)(unsafe.Add(a, _consts[52])) = 6
	bx = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bx
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e0
	Fn472(m, b+3248, b+736, b+720)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, _consts[60]))
	bN = *(*float64)(unsafe.Add(a, _consts[61]))
	bO = *(*float64)(unsafe.Add(a, uint32(l2)))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bA != 1 {
		goto aB
	}
	G = base.B2i32(bz == 1) & base.F64_eq(bO, bN)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 2
	af = base.F64_convert_i32_s(G)
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = af
	bP = float64(0)
	if base.F64_gt(af, bP)|base.F64_lt(af, bP) != 0 {
		goto aC
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, _consts[62]))
	bR = *(*float64)(unsafe.Add(a, _consts[63]))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC != 1 {
		goto aD
	}
	H = base.B2i32(bB == 1) & base.F64_eq(bQ, bR)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_s(H)
aC:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Z
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e9
	if 1 < uint64(Z+-1) {
		goto aE
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto I
	}
j:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if dA == 0 {
		goto aF
	}
	j = float64(0)
aG:
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_add(j, float64(2))
	if base.F64_gt(j, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto J
	}
	p = base.I32_trunc_sat_f64_u(j)
aH:
	if 2147483646 < uint32(p) {
		goto K
	}
	if base.F64_ne(j, base.F64_convert_i32_u(p)) != 0 {
		goto K
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dB) <= uint32(p) {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(dC) <= uint32(p) {
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int64)(unsafe.Add(a, uint32(k+dD+p<<3)))
	if s == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(s) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = s
l:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bF
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fi
	if base.I32_wrap_i64(bF) != 0 {
		goto aJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ac
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bG
	fj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fj
	Fn1086(m, b+3248, b+592, p)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fl
aJ:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fn
aK:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fr
	Fn472(m, b+3248, b+576, b+560)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bX = base.F64_add(j, float64(1))
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(bX, base.F64_convert_i32_u(dH)) != 0 {
		j = bX
		goto aG
	}
aF:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(bH+-1) {
		goto aL
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto L
	}
m:
	fu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	b2 = base.F64_add(base.F64_convert_i32_u(dL), float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = b2
	fH = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if 33030144 <= uint32(b+3248) {
		goto M
	}
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dM-(b+3248)) < 131073 {
		goto M
	}
	Fn465(m, b+3248)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
M:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(fH), base.I32_trunc_sat_f64_u(b2))
	a = m.M
	X = b + 816
	goto ai
b:
	Y = a5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto y
ac:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
aM:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	az = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aN:
	Y = base.I64_extend_i32_u(az) | -2212217395085312
	goto y
ad:
	a8 = 9221120237041090560
	goto ae
N:
	cH = 0
	ax = Fn1963(m, cH, 4)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	S = ax + cI
	a9 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(S))) = base.F64_lt(g, float64(0))
	if uint64(a9) < 4294967296 {
		goto aO
	}
	ay = 2
aP:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ay
	az = ax
	goto aN
aO:
	ay = 1
	goto aP
af:
	cN = base.B2i32(33030144 <= uint32(b+3248))
	h = float64(0)
aQ:
	if 33030144 <= uint32(b+3248) {
		goto O
	}
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cO-(b+3248)) < 131073 {
		goto O
	}
	Fn465(m, b+3248)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
O:
	*(*float64)(unsafe.Add(a, _consts[44])) = ad
	*(*int64)(unsafe.Add(a, _consts[52])) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = h
	aA = 72
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[4]))))
	T = z * 12
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	cQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	if uint32(cQ) <= uint32(D) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5]))) = D + aB
	cR = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(D)>>4)))) = uint8(aA)
	v = D
aS:
	E = k + v
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ex
	aC = b + 512
	i = *(*float64)(unsafe.Add(a, uint32(aC)))
	ba = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	bb = ba + -1
	if 3 < uint64(bb) {
		goto n
	}
	switch base.I32_wrap_i64(bb) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aT
	}
	bc = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bc) {
		goto aU
	}
	bd = bc
aV:
	L = bd
P:
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = cW + v
	*(*int32)(unsafe.Add(a, uint32(aG))) = 1
	if L == 0 {
		goto aW
	}
	bf = L
aX:
	*(*int64)(unsafe.Add(a, uint32(aG+cV)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(v)
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = l
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eA
	Fn750(m, b+1136, b+496, b+480, b+464, b+448)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1144)))
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if 33030144 <= uint32(b+3248) {
		goto Q
	}
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cY-(b+3248)) < 131073 {
		goto Q
	}
	Fn465(m, b+3248)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
Q:
	aH = k + base.I32_trunc_sat_f64_u(fB)
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, _consts[64])) = c0
	if eB == 195 {
		goto aY
	}
	aI = 5
aZ:
	*(*int32)(unsafe.Add(a, _consts[65])) = aI
	*(*float64)(unsafe.Add(a, _consts[66])) = base.F64_convert_i32_u(aH + 4)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = h
	if base.F64_gt(h, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto R
	}
	o = base.I32_trunc_sat_f64_u(h)
a0:
	if 2147483646 < uint32(o) {
		goto S
	}
	if base.F64_ne(h, base.F64_convert_i32_u(o)) != 0 {
		goto S
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(c1) <= uint32(o) {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(c2) <= uint32(o) {
		goto o
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int64)(unsafe.Add(a, uint32(k+c3+o<<3)))
	if r == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(r) {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = r
p:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bi
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eI
	if base.I32_wrap_i64(bi) != 0 {
		goto a2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ac
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bj
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eJ
	Fn1086(m, b+1120, b+400, o)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
a2:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eL
a3:
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bk
	bl = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eN
	Fn472(m, b+3248, b+384, b+368)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fC = *(*float64)(unsafe.Add(a, _consts[67]))
	if 33030144 <= uint32(b+3248) {
		goto T
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(c7-(b+3248)) < 131073 {
		goto T
	}
	Fn465(m, b+3248)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
T:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(fC), int32(3))
	a = m.M
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bn
	Fn473(m, b+3248, b+352)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	ae = base.F64_add(h, float64(1))
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(ae, base.F64_convert_i32_u(da)) != 0 {
		h = ae
		goto aQ
	}
	bK = ae
	goto ag
aR:
	cS = Fn1985(m, aB, aA)
	a = m.M
	v = cS
	goto aS
n:
	L = ba<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto P
aT:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto n
	}
a4:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	aF = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a5:
	L = base.I64_extend_i32_u(aF) | -2212217395085312
	goto P
aU:
	bd = 9221120237041090560
	goto aV
U:
	cT = 0
	aD = Fn1963(m, cT, 4)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	U = aD + cU
	be = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(i, float64(0))
	if uint64(be) < 4294967296 {
		goto a6
	}
	aE = 2
a7:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aE
	aF = aD
	goto a5
a6:
	aE = 1
	goto a7
aW:
	bf = -2243003720663040
	goto aX
aY:
	aI = 4
	goto aZ
R:
	if base.F64_gt(h, float64(0)) != 0 {
		goto a8
	}
	aJ = 0
a9:
	o = aJ
	goto a0
a8:
	aJ = -1
	goto a9
o:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bh
	goto p
S:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eF
	Fn647(m, b+3248, b+432, b+416)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eH
	goto a3
a1:
	if r&4398046511104 != 0 {
		aK = b + 3248
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto p
ah:
	aL = base.I32_wrap_i64(bs)
	aM = base.I32_wrap_i64(bt)
	if aM&-129 != 67 {
		goto ba
	}
	if aL&-129 == 67 {
		eU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = eU
		eV = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = eV
		eW = *(*int64)(unsafe.Add(a, _consts[58]))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = eW
		eX = *(*int64)(unsafe.Add(a, _consts[57]))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = eX
		dn = Fn2075(m, b+240, b+224)
		a = m.M
		F = dn
		goto c
	}
ba:
	if aM != aL {
		F = 0
		goto c
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(bM) == base.I32_trunc_sat_f64_u(bL))
	goto c
aB:
	aN = base.I32_wrap_i64(bz)
	aO = base.I32_wrap_i64(bA)
	if aO&-129 != 67 {
		goto bb
	}
	if aN&-129 == 67 {
		e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+712)) = e1
		e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+704)) = e2
		e3 = *(*int64)(unsafe.Add(a, _consts[61]))
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = e3
		e4 = *(*int64)(unsafe.Add(a, _consts[60]))
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = e4
		du = Fn2075(m, b+704, b+688)
		a = m.M
		G = du
		goto h
	}
bb:
	if aO != aN {
		G = 0
		goto h
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(bO) == base.I32_trunc_sat_f64_u(bN))
	goto h
aD:
	aP = base.I32_wrap_i64(bB)
	aQ = base.I32_wrap_i64(bC)
	if aQ&-129 != 67 {
		goto bc
	}
	if aP&-129 == 67 {
		e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = e5
		e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = e6
		e7 = *(*int64)(unsafe.Add(a, _consts[63]))
		*(*int64)(unsafe.Add(a, uint32(b)+656)) = e7
		e8 = *(*int64)(unsafe.Add(a, _consts[62]))
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = e8
		dv = Fn2075(m, b+672, b+656)
		a = m.M
		H = dv
		goto i
	}
bc:
	if aQ != aP {
		H = 0
		goto i
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(bQ) == base.I32_trunc_sat_f64_u(bR))
	goto i
I:
	bW = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_ne(bW, float64(0)) != 0 {
		goto bd
	}
	aR = -1
be:
	dz = *(*int32)(unsafe.Add(a, _consts[65]))
	if dz == 6 {
		goto bf
	}
	aS = -1
bg:
	*(*int32)(unsafe.Add(a, _consts[68])) = aS
	goto j
aE:
	if Z == 0 {
		goto j
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fb
	V = b + 640
	aa = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if aa != 1 {
		goto bh
	}
	bU = *(*float64)(unsafe.Add(a, uint32(V)))
	bV = float64(0)
	I = base.F64_gt(bU, bV) | base.F64_lt(bU, bV)
q:
	if I == 0 {
		goto j
	}
	goto I
bh:
	ag = *(*float64)(unsafe.Add(a, uint32(V)))
	if aa&-129 == 67 {
		dw = 0
		dx = *(*int32)(unsafe.Add(a, _consts[0]))
		dy = *(*int32)(unsafe.Add(a, uint32(dx+base.I32_trunc_sat_f64_u(ag))))
		I = base.B2i32(dy != dw)
		goto q
	}
	if aa == 4 {
		I = base.F64_ne(ag, float64(0))
		goto q
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0)
	goto q
bd:
	aR = base.I32_trunc_sat_f64_s(bW)
	goto be
bf:
	aS = aR
	goto bg
J:
	if base.F64_gt(j, float64(0)) != 0 {
		goto bi
	}
	aT = 0
bj:
	p = aT
	goto aH
bi:
	aT = -1
	goto bj
k:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bE
	goto l
K:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ff
	Fn647(m, b+3248, b+624, b+608)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fh
	goto aK
aI:
	if s&4398046511104 != 0 {
		aU = b + 3248
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto l
L:
	*(*int32)(unsafe.Add(a, _consts[68])) = -1
	goto m
aL:
	if bH == 0 {
		goto m
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ft
	W = b + 544
	ab = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if ab != 1 {
		goto bk
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(W)))
	b1 = float64(0)
	J = base.F64_gt(b0, b1) | base.F64_lt(b0, b1)
r:
	if J == 0 {
		goto m
	}
	goto L
bk:
	ah = *(*float64)(unsafe.Add(a, uint32(W)))
	if ab&-129 == 67 {
		dI = 0
		dJ = *(*int32)(unsafe.Add(a, _consts[0]))
		dK = *(*int32)(unsafe.Add(a, uint32(dJ+base.I32_trunc_sat_f64_u(ah))))
		J = base.B2i32(dK != dI)
		goto r
	}
	if ab == 4 {
		J = base.F64_ne(ah, float64(0))
		goto r
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0)
	goto r
}
func Fn625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, bq, eB, eC, eD, eE, eF, eG, eH, br, e, bs, eI, eJ, eK, eL int64
	var bt, bu, eM, eN, bv, eO, eP, eQ, eR, eS, eT, bw, bx, eU, eV, eW int64
	var eX, eY, eZ, e0, av, by, e1, bz, bA, aw, e2, e3, e4, e5, bB, bC int64
	var bD, bE, bF, e6, e7, e8, e9, bG, bH, fa, fb, bI, fc, fd, bJ, fe int64
	var ff, fg, fh, A, bK, fi, fj, fk, fl, fm, fn, fo, bL, bM, fp, fq int64
	var fr, fs, B, bN, ft, fu, fv, bO, fw, fx, fy, fz, fA, bP, fB, fC int64
	var ax, fD, fE, fF, fG, bQ, fH, fI, fJ, fK, fL, fM, bR, ay, fN, fO int64
	var bS, bT, az, bU, aA, bV, bW, U, bX, bY, bZ, fP, aB, fQ, fR, fS int64
	var fT, b0, aC, fU, fV, b1, b2, aD, b3, aE, b4, b5, V, b6, b7, b8 int64
	var fW, b9, C, ca, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, b, aF, f5, cb, f6, aG, cc, f7, c, i, n, j, f8, aH, D int32
	var cd, ce, cf, cg, W, ch, f9, ga, ci, cj, E, aI, gb, ck, gc, cl int32
	var cm, gd, cn, X, ge, aJ, aK, Y, co, cp, gf, Z, aL, aa, gg, cq int32
	var F, cr, cs, gh, ct, cu, gi, cv, aM, gj, gk, cw, aN, cx, cy, G int32
	var cz, gl, gm, aO, aP, aQ, gn, cA, gp, s, gq, cB, cC, gr, gs, gt int32
	var ab, aR, gu, gv, cD, cE, cF, cG, cH, ac, gw, aS, aT, gx, cI, cJ int32
	var gy, ad, cK, gz, cL, cM, gA, cN, aU, gB, cO, gC, gD, gE, cP, gF int32
	var gG, cQ, gH, gI, gJ, gK, gL, o, cR, cS, H, d, ae, gM, aV, I int32
	var cT, af, cU, gN, gO, cV, cW, J, aW, gP, cX, gQ, cY, cZ, gR, c0 int32
	var ag, gS, aX, aY, ah, c1, c2, gT, ai, aZ, aj, gU, c3, K, c4, c5 int32
	var gV, c6, c7, gW, c8, a0, gX, gY, c9, a1, da, db, L, dc, gZ, g0 int32
	var a2, a3, a4, g1, dd, g2, t, g3, de, df, a5, dg, g4, g5, g6, ak int32
	var a6, g7, g8, dh, di, dj, dk, dl, al, g9, a7, a8, ha, dm, dn, hb int32
	var am, do, hc, dp, dq, hd, p, q, dr, a9, ba, he, hf, hg, hh, hi int32
	var hj, ds, dt, du, hk, hl, f, hm, dv, hn, dw, dx, ho, hp, bb, k int32
	var an, hq, hr, hs, dy, dz, dA, ht, dB, dC, dD, hu, dE, hv, dF, dG int32
	var dH, dI, hw, dJ, dK, dL, dM, dN, dO, N, bc, dP, dQ, dR, ao, dS int32
	var bd, be, hx, hy, hz, hA, hB, hC, dT, dU, dV, hD, hE, g, hF, dW int32
	var hG, dX, dY, dZ, hH, hI, hJ, d0, hK, d1, hL, hM, hN, d2, hO, hP int32
	var hQ, d3, hR, hS, u, O, hT, hU, hV, bf, hW, ap, bg, v, hX, hY int32
	var hZ, h0, h1, aq, h2, h3, h4, h5, h6, h7, d4, d5, d6, d7, d8, ar int32
	var bh, d9, ea, eb, bi, h8, P, l, as, h9, ec, ia, ed, ib, ee, ef int32
	var ic, id, w, Q, ie, ig, ih, bj, ii, at, bk, x, ij, ik, il, im int32
	var in, au, io, ip, iq, ir, is, it, eg, eh, ei, ej, ek, R, iu, el int32
	var em, en, eo, bl, iv, iw, ix, iy, iz, iA, ep, eq, er, iB, es, et int32
	var iC int32
	var bm, eu, ev, h, iD, S, y, iE, iF, ew, iG, bn, bo, bp, iH, T float64
	var z, ex, iI, iJ, ey, iK, iL, ez, iM, eA, iN float64
	_, _, _, _, _, _, _ = hP, hU, h2, h5, ig, io, ir
	r = 0
	f4 = m.G0
	b = f4 - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = base.I32_wrap_i64(bq)
	if aF != 6 {
		goto G
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eC
	Fn653(m, b+688, b+560)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto b
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	eu = *(*float64)(unsafe.Add(a, uint32(b)+688))
	br = eD
	ev = eu
	aG = base.I32_trunc_sat_f64_u(eu)
	cc = 65536
H:
	f7 = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + aG
	n = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	j = cc | n
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aG == f7 {
		goto d
	}
	if n != 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ev
	f8 = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = f8 * 20
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cd = aH + D
	if base.I32_wrap_i64(e) != 5 {
		goto J
	}
	if aH < 1 {
		goto d
	}
	ce = base.I32_trunc_sat_f64_u(h)
	cf = 2147483647
	if uint32(ce) < uint32(cf) {
		goto K
	}
	cg = cf
L:
	W = D
M:
	ch = c + W
	f9 = *(*int32)(unsafe.Add(a, uint32(ch+4)))
	if f9 != cg {
		goto N
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ch+18))))
	if ga&255 == 5 {
		s = W
		goto e
	}
N:
	ci = W + 20
	if ci < cd {
		W = ci
		goto M
	}
d:
	if n != 0 {
		goto f
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	Fn662(m, l0, b+16, b, l3)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto b
	}
a:
	m.G0 = b + 704
	return
G:
	cb = base.I32_trunc_sat_f64_u(bm)
	if cb == 0 {
		goto O
	}
	if aF == 7 {
		br = bq
		ev = bm
		aG = cb
		cc = 0
		goto H
	}
O:
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eH
	Fn662(m, l0, b+592, b+576, l3)
	a = m.M
	f6 = m.ExcPending
	if f6 == 0 {
		goto a
	}
b:
	return
g:
	l = P + -1
	as = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if n == 0 {
		el = as
		goto l
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[69]))
	if as != 0 {
		goto P
	}
	ec = i + 12
Q:
	ia = *(*int32)(unsafe.Add(a, uint32(ec)))
	if as != 0 {
		goto R
	}
	ed = 20
S:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(c+ia+l*ed+16))))
	if ib&1 != 0 {
		ee = -2
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c+l4+n<<2&28))) = l | n<<16
	ee = -3
T:
	ef = *(*int32)(unsafe.Add(a, _consts[70]))
	if ef != 0 {
		eg = ef
		goto m
	}
	ic = 0
	id = m.G0
	w = id - 32
	m.G0 = w
	Q = 81920
n:
	ie = *(*int32)(unsafe.Add(a, _consts[38]))
	if ie != 0 {
		goto U
	}
	Fn1987(m)
	a = m.M
	goto n
f:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
	if aF != 6 {
		goto V
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	eU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eU
	cO = base.I32_wrap_i64(bx)
	if cO == 7 {
		goto o
	}
	if cO != 33 {
		goto W
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eW
	Fn655(m, b+672, b+384)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto b
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	iE = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ew = iE
	av = eX
X:
	if base.I32_wrap_i64(av) == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ew
Y:
	by = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e1
	iG = *(*float64)(unsafe.Add(a, uint32(b)+640))
	bo = iG
	aw = by
Z:
	if base.I32_wrap_i64(aw) != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(bo) != 0 {
		goto aa
	}
q:
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e5
	Fn662(m, l0, b+48, b+32, l3)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto b
	}
	goto a
r:
	if base.F64_lt(y, float64(0)) != 0 {
		goto ab
	}
	cN = 2147483647
ac:
	if base.F64_ne(y, y) != 0 {
		goto ad
	}
	aU = cN
ae:
	if aU != 0 {
		P = aU
		goto g
	}
	goto d
I:
	if base.I32_wrap_i64(e) != 5 {
		goto af
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cC == 0 {
		goto f
	}
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[69]))
	gt = *(*int32)(unsafe.Add(a, uint32(c+gs+n*24)+8))
	ab = gt + c + 17
	aR = gr
ag:
	gu = *(*int32)(unsafe.Add(a, uint32(ab+-5)))
	if gu != base.I32_trunc_sat_f64_u(h) {
		goto ah
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if gv&255 == 5 {
		goto ai
	}
ah:
	cD = aR + 1
	if cC != cD {
		ab = ab + 12
		aR = cD
		goto ag
	}
	goto d
e:
	if s == 0 {
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(s-gq), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto r
	}
	cB = base.I32_trunc_sat_f64_s(y)
	if cB != 0 {
		P = cB
		goto g
	}
	goto d
J:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cj&8 != 0 {
		goto aj
	}
	if aH < 1 {
		goto d
	}
	E = D
ak:
	aI = c + E
	gb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if gb != l3 {
		goto al
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if ck == base.I32_trunc_sat_f64_u(h) {
		s = E
		goto e
	}
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(aI+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(ck)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	eI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eJ
	gc = Fn2075(m, b+464, b+448)
	a = m.M
	if gc != 0 {
		s = E
		goto e
	}
al:
	cl = E + 20
	if cl < cd {
		E = cl
		goto ak
	}
	goto d
K:
	cg = ce
	goto L
aj:
	if cj&32 == 0 {
		goto am
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eL
	cm = b + 688
	gd = 0
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	iD = *(*float64)(unsafe.Add(a, uint32(b+512)))
	X = cn + base.I32_trunc_sat_f64_u(iD)
	ge = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aJ = cn + ge
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+19)))
	Y = aK & 31
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	cp = int32(1) << (uint(aK) % 32)
	if cp < 16 {
		Z = gd
		goto s
	}
	if 15 < uint32(Y) {
		goto an
	}
	S = base.F64_convert_i32_u(int32(5) << (uint(Y) % 32))
ao:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto t
	}
	Z = base.I32_trunc_sat_f64_s(S)
s:
	aL = int32(int64(aJ) + int64(int32(20)<<(uint(aK)%32)))
	if Z == 0 {
		goto ap
	}
	base.MemoryFill(m, aL, int32(0), Z)
ap:
	if co < 1 {
		goto aq
	}
	aa = 0
ar:
	gg = *(*int32)(unsafe.Add(a, uint32(aJ+aa*20)))
	cq = gg
as:
	F = cq & int32(int64(int32(2)<<(uint(Y)%32))+int64(int32(-1)))
	if cp < 32769 {
		goto at
	}
	cr = 2
	cs = aL + int32(uint32(F)>>(uint(cr)%32))*20 + F<<(uint(cr)%32)&12
	gh = *(*int32)(unsafe.Add(a, uint32(cs)))
	if gh != 0 {
		goto u
	}
	ct = aa + 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	aM = ct
au:
	if aM != co {
		aa = aM
		goto ar
	}
aq:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(cm))) = bt
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = bt
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	gk = gj & 223
	*(*uint8)(unsafe.Add(a, uint32(X)+4)) = uint8(gk)
am:
	cw = c + D
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+19)))
	cx = int32(int64(cw) + int64(int32(20)<<(uint(aN)%32)))
	cy = l3
av:
	G = cy & int32(int64(int32(2)<<(uint(aN)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aN)%32) < 32769 {
		goto aw
	}
	cz = 2
	gl = *(*int32)(unsafe.Add(a, uint32(cx+int32(uint32(G)>>(uint(cz)%32))*20+G<<(uint(cz)%32)&12)))
	aO = gl
ax:
	if aO == 0 {
		goto d
	}
	aP = D + -20 + aO*20
	aQ = c + aP
	gn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if gn != l3 {
		goto ay
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if cA == base.I32_trunc_sat_f64_u(h) {
		s = aP
		goto e
	}
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cA)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	eM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eN
	gp = Fn2075(m, b+496, b+480)
	a = m.M
	if gp != 0 {
		s = aP
		goto e
	}
ay:
	cy = G + 1
	goto av
t:
	gf = Fn1972(m, S)
	a = m.M
	Z = gf
	goto s
an:
	S = base.F64_convert_i32_s(int32(10) << (uint(Y) % 32))
	goto ao
az:
	cv = aa + 1
	*(*uint16)(unsafe.Add(a, uint32(cu))) = uint16(cv)
	aM = cv
	goto au
u:
	cq = F + 1
	goto as
at:
	cu = aL + F>>3*20 + F<<1&14
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if gi == 0 {
		goto az
	}
	goto u
aw:
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(cx+G>>3*20+G<<1&14))))
	aO = gm
	goto ax
ai:
	P = aR + 1
	goto g
af:
	if n == 1 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, _consts[69]))
	cF = n * 24
	cG = cE + cF
	cH = c + cG
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(cH)+6)))
	if 11 < uint32(ac) {
		goto aA
	}
	if ac == 0 {
		goto f
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	aS = c + gw + 8
	aT = 0
aB:
	gx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if gx == l3 {
		goto aC
	}
	cI = aT + 1
	if ac != cI {
		aS = aS + 12
		aT = cI
		goto aB
	}
	goto d
v:
	gz = *(*int32)(unsafe.Add(a, uint32(c+cK+cF)+8))
	cL = c + gz + ad*12
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM == base.I32_trunc_sat_f64_u(h) {
		P = ad
		goto g
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(cL+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cM)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	eO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eP
	gA = Fn2075(m, b+544, b+528)
	a = m.M
	if gA != 0 {
		P = ad
		goto g
	}
	goto d
aC:
	ad = aT + 1
	cK = cE
	goto v
aA:
	cJ = Fn1179(m, cG, ac, l3)
	a = m.M
	if cJ == 0 {
		goto f
	}
	gy = *(*int32)(unsafe.Add(a, _consts[69]))
	ad = cJ
	cK = gy
	goto v
ab:
	cN = -2147483648
	goto ac
ad:
	aU = 0
	goto ae
aa:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	o = base.I32_trunc_sat_f64_u(h)
	cR = 2147483647
	if uint32(o) < uint32(cR) {
		goto aD
	}
	cS = cR
aE:
	bD = e & 4294967295
	bp = bo
	bE = aw
aF:
	H = base.I32_trunc_sat_f64_u(bp)
	if H == 0 {
		goto c
	}
	d = c + H
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if ae != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bp
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = gM * 20
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cT = aV + I
	if bD != 5 {
		goto aH
	}
	if aV < 1 {
		goto c
	}
	af = I
aI:
	cU = c + af
	gN = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	if gN != cS {
		goto aJ
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(cU+18))))
	if gO&255 == 5 {
		t = af
		goto h
	}
aJ:
	cV = af + 20
	if cV < cT {
		af = cV
		goto aI
	}
c:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bO
	fw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fw
	dZ = base.I32_wrap_i64(bO)
	if dZ == 7 {
		goto w
	}
	if dZ != 33 {
		goto aK
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fy
	Fn655(m, b+672, b+144)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto b
	}
x:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fC
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ax
	d1 = base.I32_wrap_i64(ax)
	if d1 != 0 {
		goto aL
	}
	hL = Fn966(m)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(hL)
	bQ = 7
aM:
	ez = *(*float64)(unsafe.Add(a, uint32(b)+640))
	d2 = base.I32_trunc_sat_f64_u(ez)
	if d2 == 0 {
		goto aN
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if d2 != base.I32_trunc_sat_f64_u(iM) {
		goto aO
	}
aN:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fK
	Fn626(m, b+688, b+80, b+64)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto b
	}
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[71]))
	d3 = *(*int32)(unsafe.Add(a, _consts[70]))
	if d3 != 0 {
		d4 = d3
		goto y
	}
	hR = 0
	hS = m.G0
	u = hS - 32
	m.G0 = u
	O = 81920
z:
	hT = *(*int32)(unsafe.Add(a, _consts[38]))
	if hT != 0 {
		goto aP
	}
	Fn1987(m)
	a = m.M
	goto z
V:
	cQ = c + base.I32_trunc_sat_f64_u(bm)
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+5)))
	switch gH {
	case 0:
		goto aQ
	default:
		goto q
	case 7:
		goto aR
	}
p:
	Fn1030(m, b+688, 6)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto b
	}
	goto Y
o:
	iF = *(*float64)(unsafe.Add(a, uint32(b)+688))
	cP = c + base.I32_trunc_sat_f64_u(iF)
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(cP)+5)))
	gF = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	ew = base.F64_convert_i32_s(gF)
	av = e0
	goto X
W:
	eY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eZ
	Fn653(m, b+688, b+368)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if gE != 7 {
		goto p
	}
	goto o
A:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bn
	bo = bn
	aw = bA
	goto Z
aR:
	bz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	gK = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	bn = base.F64_convert_i32_s(gK)
	bA = bz
	goto A
aQ:
	gI = Fn966(m)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 7
	bn = base.F64_convert_i32_u(gI)
	bA = 7
	goto A
aD:
	cS = o
	goto aE
i:
	if p < 65536 {
		goto aS
	}
	q = p + -1
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if dr != 0 {
		goto aT
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = q * 20
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c+a9+ba+16))))
	if he&1 == 0 {
		goto aU
	}
	ds = a9
	dt = ba + 8
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	du = *(*int32)(unsafe.Add(a, uint32(c+dt+ds)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(du)
	if du != 0 {
		goto aW
	}
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto a
aG:
	if bD != 5 {
		goto aX
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if dg == 0 {
		goto c
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[69]))
	g6 = *(*int32)(unsafe.Add(a, uint32(c+g5+ae*24)+8))
	ak = c + 17 + g6
	a6 = g4
aY:
	g7 = *(*int32)(unsafe.Add(a, uint32(ak+-5)))
	if g7 != o {
		goto aZ
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if g8&255 == 5 {
		goto a0
	}
aZ:
	dh = a6 + 1
	if dg != dh {
		ak = ak + 12
		a6 = dh
		goto aY
	}
	goto c
h:
	if t == 0 {
		goto c
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = base.F64_add(base.F64_div(base.F64_convert_i32_s(t-g3), float64(20)), float64(1))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto B
	}
	de = base.I32_trunc_sat_f64_s(z)
	if de == 0 {
		goto c
	}
	p = de
	goto i
aH:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cW&8 != 0 {
		goto a1
	}
	if aV < 1 {
		goto c
	}
	J = I
a2:
	aW = c + J
	gP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if gP != l3 {
		goto a3
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	if cX == o {
		t = J
		goto h
	}
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(aW+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cX)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e7
	gQ = Fn2075(m, b+272, b+256)
	a = m.M
	if gQ != 0 {
		t = J
		goto h
	}
a3:
	cY = J + 20
	if cY < cT {
		J = cY
		goto a2
	}
	goto c
a1:
	if cW&32 == 0 {
		goto a4
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e9
	cZ = b + 688
	gR = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	iH = *(*float64)(unsafe.Add(a, uint32(b+320)))
	ag = c0 + base.I32_trunc_sat_f64_u(iH)
	gS = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aX = c0 + gS
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+19)))
	ah = aY & 31
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	c2 = int32(1) << (uint(aY) % 32)
	if c2 < 16 {
		ai = gR
		goto C
	}
	if 15 < uint32(ah) {
		goto a5
	}
	T = base.F64_convert_i32_u(int32(5) << (uint(ah) % 32))
a6:
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto D
	}
	ai = base.I32_trunc_sat_f64_s(T)
C:
	aZ = int32(int64(aX) + int64(int32(20)<<(uint(aY)%32)))
	if ai == 0 {
		goto a7
	}
	base.MemoryFill(m, aZ, int32(0), ai)
a7:
	if c1 < 1 {
		goto a8
	}
	aj = 0
a9:
	gU = *(*int32)(unsafe.Add(a, uint32(aX+aj*20)))
	c3 = gU
ba:
	K = c3 & int32(int64(int32(2)<<(uint(ah)%32))+int64(int32(-1)))
	if c2 < 32769 {
		goto bb
	}
	c4 = 2
	c5 = aZ + int32(uint32(K)>>(uint(c4)%32))*20 + K<<(uint(c4)%32)&12
	gV = *(*int32)(unsafe.Add(a, uint32(c5)))
	if gV != 0 {
		goto E
	}
	c6 = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	a0 = c6
bc:
	if a0 != c1 {
		aj = a0
		goto a9
	}
a8:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(cZ))) = bG
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = bG
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	gY = gX & 223
	*(*uint8)(unsafe.Add(a, uint32(ag)+4)) = uint8(gY)
a4:
	c9 = c + I
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+19)))
	da = int32(int64(c9) + int64(int32(20)<<(uint(a1)%32)))
	db = l3
bd:
	L = db & int32(int64(int32(2)<<(uint(a1)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a1)%32) < 32769 {
		goto be
	}
	dc = 2
	gZ = *(*int32)(unsafe.Add(a, uint32(da+int32(uint32(L)>>(uint(dc)%32))*20+L<<(uint(dc)%32)&12)))
	a2 = gZ
bf:
	if a2 == 0 {
		goto c
	}
	a3 = I + -20 + a2*20
	a4 = c + a3
	g1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if g1 != l3 {
		goto bg
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if dd == o {
		t = a3
		goto h
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dd)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	fa = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fb
	g2 = Fn2075(m, b+304, b+288)
	a = m.M
	if g2 != 0 {
		t = a3
		goto h
	}
bg:
	db = L + 1
	goto bd
D:
	gT = Fn1972(m, T)
	a = m.M
	ai = gT
	goto C
a5:
	T = base.F64_convert_i32_s(int32(10) << (uint(ah) % 32))
	goto a6
bh:
	c8 = aj + 1
	*(*uint16)(unsafe.Add(a, uint32(c7))) = uint16(c8)
	a0 = c8
	goto bc
E:
	c3 = K + 1
	goto ba
bb:
	c7 = aZ + K>>3*20 + K<<1&14
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	if gW == 0 {
		goto bh
	}
	goto E
be:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(da+L>>3*20+L<<1&14))))
	a2 = g0
	goto bf
B:
	if base.F64_lt(z, float64(0)) != 0 {
		goto bi
	}
	df = 2147483647
bj:
	if base.F64_ne(z, z) != 0 {
		goto bk
	}
	a5 = df
bl:
	if a5 == 0 {
		goto c
	}
	p = a5
	goto i
bi:
	df = -2147483648
	goto bj
bk:
	a5 = 0
	goto bl
a0:
	p = a6 + 1
	goto i
aX:
	if ae == 1 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, _consts[69]))
	dj = ae * 24
	dk = di + dj
	dl = c + dk
	al = int32(*(*uint16)(unsafe.Add(a, uint32(dl)+6)))
	if 11 < uint32(al) {
		goto bm
	}
	if al == 0 {
		goto c
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	a7 = c + g9 + 8
	a8 = 0
bn:
	ha = *(*int32)(unsafe.Add(a, uint32(a7)))
	if ha == l3 {
		goto bo
	}
	dm = a8 + 1
	if al != dm {
		a7 = a7 + 12
		a8 = dm
		goto bn
	}
	goto c
F:
	hc = *(*int32)(unsafe.Add(a, uint32(c+do+dj)+8))
	dp = c + hc + am*12
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if dq == o {
		p = am
		goto i
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(dp+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dq)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bI
	fc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fd
	hd = Fn2075(m, b+352, b+336)
	a = m.M
	if hd == 0 {
		goto c
	}
	p = am
	goto i
bo:
	am = a8 + 1
	do = di
	goto F
bm:
	dn = Fn1179(m, dk, al, l3)
	a = m.M
	if dn == 0 {
		goto c
	}
	hb = *(*int32)(unsafe.Add(a, _consts[69]))
	am = dn
	do = hb
	goto F
aS:
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if H == base.I32_trunc_sat_f64_u(iJ) {
		bb = -1
		goto bp
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fo
	Fn626(m, b+688, b+240, b+224)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, _consts[71]))
	bb = hp
bp:
	k = p + -1
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if an != 0 {
		goto bq
	}
	hq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dy = c + hq + k*20
	dz = 0
br:
	dA = b + 688
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(dy+16))))
	if ht&1 != 0 {
		goto bs
	}
	dB = dz
bt:
	if an != 0 {
		goto bu
	}
	dC = 0
bv:
	dD = dC | k
	hu = 0
	dE = *(*int32)(unsafe.Add(a, _consts[70]))
	if dE == hu {
		goto bw
	}
	hv = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = dE
	dK = hv
bx:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(dA))) = bL
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = bL
	dL = 15
	dM = l3 ^ j<<(uint(dL)%32)
	dN = (int32(uint32(dM)>>(uint(dL)%32)) ^ dM) * -2048144777
	dO = (int32(uint32(dN)>>13) ^ dN) * -1028477379
	N = dK + dJ + (int32(uint32(dO)>>16)^dO)&4095*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	bc = l4 + 32
	dP = *(*int32)(unsafe.Add(a, uint32(c+bc)))
	if dP != 0 {
		goto by
	}
	dQ = bc
bz:
	if dP != j {
		goto bA
	}
	dR = bc
bB:
	ao = c + dR
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ao))) = j
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if dS != 0 {
		goto bC
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = k * 20
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c+bd+be+16))))
	if hx&1 == 0 {
		goto bD
	}
	dT = bd
	dU = be + 8
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	dV = *(*int32)(unsafe.Add(a, uint32(c+dU+dT)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(dV)
	if dV != 0 {
		goto bF
	}
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto a
bG:
	hn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dw = c + hn
	dx = q << 3
	fk = int64(*(*uint8)(unsafe.Add(a, uint32(dw+q+dx&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fk
	iI = *(*float64)(unsafe.Add(a, uint32(dw+dx+q&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iI
	goto a
aU:
	hl = m.G0
	f = hl - 48
	m.G0 = f
	hm = *(*int32)(unsafe.Add(a, _consts[0]))
	dv = hm + (a9 + ba)
	ex = *(*float64)(unsafe.Add(a, uint32(dv)+8))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(dv)+17)))
	if A != 58 {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = A
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = ex
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = A
	bK = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bK
	*(*int64)(unsafe.Add(a, uint32(f))) = bK
	Fn2072(m, f+32, f)
	a = m.M
	fi = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fj
bI:
	m.G0 = f + 48
	goto a
aT:
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[69]))
	hh = *(*int32)(unsafe.Add(a, uint32(c+hg+dr*24)+8))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(c+hh+q*12+16))))
	if hi&1 == hf {
		goto bG
	}
	hj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ds = hj
	dt = q<<3 + q&-8 + 8
	goto aV
aW:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fh
	Fn1302(m, l0, b+176, b+160)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto b
	}
	goto a
bH:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = ex
	goto bI
bq:
	hr = *(*int32)(unsafe.Add(a, _consts[69]))
	hs = *(*int32)(unsafe.Add(a, uint32(c+hr+an*24)+8))
	dy = c + hs + k*12
	dz = an << 16
	goto br
bs:
	dB = 0
	goto bt
bu:
	dC = dB
	goto bv
bw:
	dF = 0
	dG = 81920
	dH = Fn1985(m, dG, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = dH
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dH+dI, dF, dG)
	hw = *(*int32)(unsafe.Add(a, _consts[70]))
	dJ = hw
	dK = dI
	goto bx
by:
	dQ = l4 + 48
	goto bz
bA:
	dR = dQ
	goto bB
bJ:
	hG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dX = c + hG
	dY = k << 3
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(dX+k+dY&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fv
	iK = *(*float64)(unsafe.Add(a, uint32(dX+dY+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iK
	goto a
bD:
	hE = m.G0
	g = hE - 48
	m.G0 = g
	hF = *(*int32)(unsafe.Add(a, _consts[0]))
	dW = hF + (bd + be)
	ey = *(*float64)(unsafe.Add(a, uint32(dW)+8))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(dW)+17)))
	if B != 58 {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = B
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = ey
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = B
	bN = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bN
	*(*int64)(unsafe.Add(a, uint32(g))) = bN
	Fn2072(m, g+32, g)
	a = m.M
	ft = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fu
bL:
	m.G0 = g + 48
	goto a
bC:
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[69]))
	hA = *(*int32)(unsafe.Add(a, uint32(c+hz+dS*24)+8))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c+hA+k*12+16))))
	if hB&1 == hy {
		goto bJ
	}
	hC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dT = hC
	dU = k<<3 + k&-8 + 8
	goto bE
bF:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fs
	Fn1302(m, l0, b+208, b+192)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto b
	}
	goto a
bK:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l0))) = ey
	goto bL
w:
	iL = *(*float64)(unsafe.Add(a, uint32(b)+688))
	d0 = c + base.I32_trunc_sat_f64_u(iL)
	fB = int64(*(*uint8)(unsafe.Add(a, uint32(d0)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fB
	hK = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(hK)
	goto x
aK:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fA
	Fn653(m, b+688, b+128)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if hJ == 7 {
		goto w
	}
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bP
	goto x
aL:
	if d1 == 7 {
		bQ = ax
		goto aM
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fG
	Fn662(m, l0, b+112, b+96, l3)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto b
	}
	goto a
aO:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fR
	bp = ez
	bE = bQ
	goto aF
y:
	d5 = 15
	d6 = j<<(uint(d5)%32) ^ l3
	d7 = (int32(uint32(d6)>>(uint(d5)%32)) ^ d6) * -2048144777
	d8 = (int32(uint32(d7)>>13) ^ d7) * -1028477379
	ar = c + d4 + (int32(uint32(d8)>>16)^d8)&4095*20
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = hQ
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = j
	bh = l4 + 32
	d9 = *(*int32)(unsafe.Add(a, uint32(c+bh)))
	if d9 != 0 {
		goto bM
	}
	ea = bh
bN:
	if d9 != j {
		goto bO
	}
	eb = bh
bP:
	bi = c + eb
	h8 = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = h8
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(bi)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bi))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto a
bQ:
	*(*int32)(unsafe.Add(a, _consts[70])) = aq
	h6 = 0
	base.MemoryFill(m, c+aq, h6, int32(81920))
	h7 = *(*int32)(unsafe.Add(a, _consts[70]))
	d4 = h7
	goto y
bR:
	h2 = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = h3
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	fP = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(fP) >> 20)
	h4 = *(*int32)(unsafe.Add(a, _consts[74]))
	h5 = Fn1957(m, h4, 33561946, u)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = u + 32
	goto bQ
bS:
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5]))) = v + ap
	hY = *(*int32)(unsafe.Add(a, _consts[7]))
	hZ = -2
	*(*uint8)(unsafe.Add(a, uint32(hY+int32(uint32(v)>>4)))) = uint8(hZ)
	if ap == 0 {
		aq = v
		goto j
	}
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, h1+v, h0, ap)
	aq = v
	goto j
aP:
	hU = 0
	fL = *(*int64)(unsafe.Add(a, _consts[75]))
	fM = *(*int64)(unsafe.Add(a, _consts[76]))
	bR = fL + fM
	ay = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	fN = *(*int64)(unsafe.Add(a, _consts[78]))
	if fN < 51 {
		aA = ay
		goto bT
	}
	fO = *(*int64)(unsafe.Add(a, _consts[79]))
	bS = fO << 1
	bT = 134217728
	if bS < bT {
		goto bU
	}
	az = bT
bV:
	if ay < az {
		goto bW
	}
	bU = ay
bX:
	aA = bU
bT:
	bV = 134217728
	bW = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(bW) < uint64(bV) {
		goto bY
	}
	U = 0
bZ:
	bX = 1048576
	if uint64(bX) < uint64(U) {
		goto b0
	}
	bY = bX
b1:
	if uint64(U) < uint64(aA) {
		goto b2
	}
	bZ = aA
b3:
	if bR < bZ {
		goto b4
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2006(m, bR)
	a = m.M
b4:
	if uint32(O) < 8193 {
		goto b5
	}
	hV = Fn2007(m, O, hR)
	a = m.M
	aq = hV
	goto j
bU:
	az = bS
	goto bV
bW:
	bU = az
	goto bX
bY:
	U = int64(uint64(bV-bW) >> 2)
	goto bZ
b0:
	bY = U
	goto b1
b2:
	bZ = bY
	goto b3
b5:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[80]))))
	hW = Fn2005(m, bf)
	a = m.M
	if hW == 0 {
		goto bR
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[4]))))
	bg = bf * 12
	v = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
	hX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[6])))
	if uint32(hX) <= uint32(v) {
		O = ap
		goto z
	}
	goto bS
bM:
	ea = l4 + 48
	goto bN
bO:
	eb = ea
	goto bP
l:
	em = el & 65535
	if em != 0 {
		goto b6
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eo = l * 20
	bl = c + en + eo
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bl+16))))
	if iv&1 == 0 {
		goto b7
	}
	ep = en
	eq = eo + 8
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	er = *(*int32)(unsafe.Add(a, uint32(c+eq+ep)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(er)
	if er != 0 {
		goto b9
	}
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto a
P:
	ec = c + h9 + as*24 + 8
	goto Q
R:
	ed = 12
	goto S
m:
	eh = 15
	ei = j<<(uint(eh)%32) ^ l3
	ej = (int32(uint32(ei)>>(uint(eh)%32)) ^ ei) * -2048144777
	ek = (int32(uint32(ej)>>13) ^ ej) * -1028477379
	R = c + eg + (int32(uint32(ek)>>16)^ek)&4095*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = base.I32_trunc_sat_f64_u(h)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	el = iu
	goto l
ca:
	*(*int32)(unsafe.Add(a, _consts[70])) = au
	is = 0
	base.MemoryFill(m, c+au, is, int32(81920))
	it = *(*int32)(unsafe.Add(a, _consts[70]))
	eg = it
	goto m
cb:
	io = 0
	ip = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = ip
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	fW = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fW) >> 20)
	iq = *(*int32)(unsafe.Add(a, _consts[74]))
	ir = Fn1957(m, iq, 33561946, w)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = w + 32
	goto ca
cc:
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5]))) = x + at
	ik = *(*int32)(unsafe.Add(a, _consts[7]))
	il = -2
	*(*uint8)(unsafe.Add(a, uint32(ik+int32(uint32(x)>>4)))) = uint8(il)
	if at == 0 {
		au = x
		goto k
	}
	im = 0
	in = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, in+x, im, at)
	au = x
	goto k
U:
	ig = 0
	fS = *(*int64)(unsafe.Add(a, _consts[75]))
	fT = *(*int64)(unsafe.Add(a, _consts[76]))
	b0 = fS + fT
	aC = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	fU = *(*int64)(unsafe.Add(a, _consts[78]))
	if fU < 51 {
		aE = aC
		goto cd
	}
	fV = *(*int64)(unsafe.Add(a, _consts[79]))
	b1 = fV << 1
	b2 = 134217728
	if b1 < b2 {
		goto ce
	}
	aD = b2
cf:
	if aC < aD {
		goto cg
	}
	b3 = aC
ch:
	aE = b3
cd:
	b4 = 134217728
	b5 = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(b5) < uint64(b4) {
		goto ci
	}
	V = 0
cj:
	b6 = 1048576
	if uint64(b6) < uint64(V) {
		goto ck
	}
	b7 = b6
cl:
	if uint64(V) < uint64(aE) {
		goto cm
	}
	b8 = aE
cn:
	if b0 < b8 {
		goto co
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2006(m, b0)
	a = m.M
co:
	if uint32(Q) < 8193 {
		goto cp
	}
	ih = Fn2007(m, Q, ic)
	a = m.M
	au = ih
	goto k
ce:
	aD = b1
	goto cf
cg:
	b3 = aD
	goto ch
ci:
	V = int64(uint64(b4-b5) >> 2)
	goto cj
ck:
	b7 = V
	goto cl
cm:
	b8 = b7
	goto cn
cp:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[80]))))
	ii = Fn2005(m, bj)
	a = m.M
	if ii == 0 {
		goto cb
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[4]))))
	bk = bj * 12
	x = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	ij = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[6])))
	if uint32(ij) <= uint32(x) {
		Q = at
		goto n
	}
	goto cc
b9:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f3
	Fn1302(m, l0, b+432, b+416)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto b
	}
	goto a
cq:
	iB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	es = c + iB
	et = l << 3
	fZ = int64(*(*uint8)(unsafe.Add(a, uint32(es+l+et&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fZ
	iN = *(*float64)(unsafe.Add(a, uint32(es+et+l&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iN
	goto a
b7:
	eA = *(*float64)(unsafe.Add(a, uint32(bl)+8))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+17)))
	if C != 58 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	ca = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	Fn2072(m, b+688, b+400)
	a = m.M
	fX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fY
	goto a
b6:
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[69]))
	iy = *(*int32)(unsafe.Add(a, uint32(c+ix+em*24)+8))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c+iy+l*12+16))))
	if iz&1 == iw {
		goto cq
	}
	iA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ep = iA
	eq = l<<3 + l&-8 + 8
	goto b8
cr:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l0))) = eA
	goto a
}
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, es, bA, et, eu, Q, aC, D, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, aD, aE, aF, aG, bM, bN, aH, aI, Y, aJ, bO, aK, bP int64
	var Z, ev, ew, R, aL, E, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, aM, aN, aO, aP, b1, b2, aQ, aR, aa, aS, b3, aT, b4, ex, ey int64
	var b5, ez, eA, aU, eB, eC, eD, eE, b6, b7, eF, eG, b8, eH, eI, eJ int64
	var eK, eL, eM, b9, p, eN, eO, eP, eQ, eR, ca, cb, cc, eS, cd, F int64
	var ce, cf, eT, eU, eV, eW, ab, cg, ch, ci, eX, eY, eZ, e0, e1, aV int64
	var v, cj, e2, e3, e4, e5, G, ck, aW, cl, e6, e7, e8, e9, fa, cm int64
	var fb, fc, fd, fe, ff, cn, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int64
	var fq, fr, fs, co, ft, fu, fv, fw, fx, w, cp, aX, fy, fz, fA, cq int64
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var cr, fR, fS, fT, fU, fV, cs int64
	var fW, b, f, d, k, g, ct, cu, n, q, fX, fY, fZ, cv, ac, aY int32
	var cw, cx, cy, ad, cz, cA, cB, cC, aZ, ae, af, cD, cE, a0, cF, cG int32
	var ag, f0, f1, f2, cH, cI, a1, a2, H, f3, a3, cJ, cK, f4, cL, a4 int32
	var cM, f5, f6, cN, ah, a5, cO, cP, cQ, ai, cR, cS, cT, cU, a6, aj int32
	var ak, cV, cW, a7, cX, cY, al, cZ, c0, c1, c2, c3, a8, c4, c5, a9 int32
	var f7, c6, f8, c7, c8, f9, ga, gb, c9, gc, ba, gd, ge, gf, bb, gg int32
	var gh, da, gi, gj, gk, db, gl, gm, dc, gn, gp, gq, gr, gs, gt, dd int32
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, de, df int32
	var i, bc, dg, gI, gJ, dh, gK, di, dj, gL, gM, gN, dk, gO, bd, gP int32
	var gQ, gR, be, gS, gT, dl, gU, gV, gW, r, dm, e, dn, I, gX, gY int32
	var gZ, do, g0, dp, am, dq, g1, an, ao, bf, dr, ds, dt, du, bg, g2 int32
	var g3, g4, g5, dv, dw, ap, g6, g7, g8, dx, aq, dy, dz, dA, g9, dB int32
	var ar, ha, as, dC, hb, at, dD, S, dE, dF, T, bh, hc, bi, bj, hd int32
	var dG, dH, dI, he, dJ, dK, hf, dL, bk, hg, hh, hi, bl, dM, bm, s int32
	var hj, hk, hl, dN, hm, dO, hn, ho, dP, dQ, dR, hp, dS, au, hq, av int32
	var dT, hr, aw, dU, U, dV, dW, V, bn, hs, bo, bp, ht, dX, dY, dZ int32
	var hu, d0, d1, hv, d2, hw, hx, hy int32
	var hz, hA, hB, J, bq, d3, d4, c, h, d5, d6, W, d7, d8, hC, hD float64
	var K, br, d9, ea, L, bs, hE, x, o, eb, ec, X, ed, ee, ef, y float64
	var z, eg, eh, hF, hG, hH, ei, hI, hJ, hK, N, bt, ej, ek, O, j float64
	var hL, bu, bv, hM, P, el, em, ax, l, bw, bx, hN, hO, hP, A, en float64
	var hQ, hR, ay, az, t, eo, by, ep, hS, hT, hU, hV, hW, B, hX, hY float64
	var aA, aB, u, eq, bz, er, hZ float64
	_ = f0
	C = 0
	fW = m.G0
	b = fW - 1088
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = C
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	hz = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(hz)
	k = f + d
	*(*int64)(unsafe.Add(a, uint32(k))) = C
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = C
	es = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(es)
	if g < 83 {
		n = 1
		goto n
	}
	if 85 <= uint32(g) {
		goto an
	}
	n = 2
n:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	q = base.I32_wrap_i64(bA)
	if 1 < uint32(q+-13) {
		goto ao
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fX != 1 {
		goto ap
	}
	hA = *(*float64)(unsafe.Add(a, uint32(l3)))
	J = hA
aq:
	bq = float64(0)
	if base.F64_gt(J, bq)|base.F64_lt(J, bq) != 1 {
		c = bq
		goto o
	}
	if base.F64_ne(base.F64_abs(J), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ar
	}
	c = J
o:
	if base.F64_lt(c, float64(0)) != 0 {
		goto z
	}
	if base.F64_gt(c, float64(9.007199254740991e+15)) != 0 {
		goto z
	}
	h = base.F64_convert_i32_u(n)
	if base.F64_gt(c, float64(0)) == 0 {
		goto f
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto f
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto f
	}
	if base.F64_ne(h, h) != 0 {
		goto f
	}
	fZ = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), n)
	d7 = base.F64_convert_i32_s(fZ)
as:
	d8 = float64(0)
	if base.F64_ne(d7, d8) != 0 {
		goto at
	}
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	f0 = base.B2i32(Z == 0)
	if Z == 0 {
		bs = d8
		goto au
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f1 != 1 {
		goto av
	}
	hC = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = hC
aw:
	br = float64(0)
	if base.F64_gt(K, br)|base.F64_lt(K, br) != 1 {
		L = br
		goto p
	}
	if base.F64_ne(base.F64_abs(K), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ax
	}
	L = K
p:
	if base.F64_lt(L, float64(0)) != 0 {
		goto A
	}
	if base.F64_gt(L, float64(9.007199254740991e+15)) != 0 {
		goto A
	}
	bs = base.F64_mul(L, h)
au:
	hE = *(*float64)(unsafe.Add(a, uint32(l2)))
	cH = base.I32_trunc_sat_f64_u(hE)
	cI = 2147483647
	if uint32(cH) < uint32(cI) {
		goto ay
	}
	a1 = cI
az:
	a2 = f + a1
	H = *(*int32)(unsafe.Add(a, uint32(a2)))
	if H <= -1 {
		goto aA
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = f3 & 2147483647
	if 2147483645 < uint32(a3) {
		goto aB
	}
	x = base.F64_convert_i32_u(a3)
aC:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto B
	}
	cL = a3
	a4 = base.I32_trunc_sat_f64_s(x)
aD:
	if Z != 0 {
		goto C
	}
	if a4 < 0 {
		goto C
	}
	if base.F64_gt(c, base.F64_convert_i32_u(H)) != 0 {
		goto aE
	}
	cM = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cM
	a8 = cM
D:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a8
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto E
	}
	a9 = base.I32_trunc_sat_f64_s(c)
aF:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a1 + a9 + 4
	if d == 0 {
		goto b
	}
	f7 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[38]))
	if c6 == f7 {
		goto b
	}
	if uint32(d) < uint32(c6) {
		goto aG
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[40]))
	c7 = int32(uint32(d) >> 5)
	c8 = f8 + c7&134217472 + c7&224
	ex = *(*int64)(unsafe.Add(a, uint32(c8)))
	ey = *(*int64)(unsafe.Add(a, uint32(c8)+16))
	if ex&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ey^-1) == 0 {
		goto aH
	}
aG:
	f9 = *(*int32)(unsafe.Add(a, _consts[39]))
	ga = 1
	*(*uint8)(unsafe.Add(a, uint32(f9+int32(uint32(d)>>9)))) = uint8(ga)
aH:
	if g < 1 {
		goto b
	}
	if uint32(g+-196) < 52 {
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, _consts[7]))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(gb+int32(uint32(d)>>4)))))
	if c9 == g&255 {
		goto b
	}
	if c9 == 246 {
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, _consts[81]))
	ba = int32(uint32(d) >> 13)
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc+ba))))
	switch gd + -1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
b:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
	m.G0 = b + 1088
	return
an:
	if !(87 <= uint32(g)) {
		n = 4
		goto n
	}
	if g == 90 {
		goto aK
	}
	ct = 8
aL:
	if g == 89 {
		goto aM
	}
	cu = ct
aN:
	n = cu
	goto n
aK:
	ct = 4
	goto aL
aM:
	cu = 2
	goto aN
aO:
	if bc == 0 {
		goto b
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	hy = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(hZ))+4))
	base.MemoryCopy(m, f+dg+8, f+hy+4, bc)
	goto b
aP:
	Fn1983(m, 42, 47720)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if hi == 0 {
		goto b
	}
	if i < 1 {
		goto b
	}
	hS = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bl = f + base.I32_trunc_sat_f64_u(hS)
	dM = 0
	bm = dM
	s = dM
aR:
	hj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(hj) <= uint32(s) {
		goto q
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(hk) <= uint32(s) {
		goto q
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	w = *(*int64)(unsafe.Add(a, uint32(f+(bm+hl))))
	if w == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(w) {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = w
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aX
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fA
	cq = aX & 4294967295
	hT = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if 4294967293 < uint32(g+-89) {
		goto aT
	}
	if cq == 1 {
		goto aU
	}
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = hT
	if cq != 1 {
		goto aV
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fC
aW:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fG
aU:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	switch dO + -72 {
	case 0:
		goto aX
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto aY
	case 9:
		goto aZ
	default:
	}
	if dO == 0 {
		goto a0
	}
aY:
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(s)
	fR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fS = *(*int64)(unsafe.Add(a, uint32(l1)))
	fT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cr
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fR
	Fn650(m, b+1072, b+304, b+288, b+272)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
s:
	d2 = s + 1
	if i != d2 {
		bm = bm + 8
		s = d2
		goto aR
	}
	goto b
F:
	Fn1983(m, 45, 36456)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.F64_lt(base.F64_div(float64(2.147483643e+09), base.F64_convert_i32_u(n)), base.F64_convert_i32_s(i)) != 0 {
		goto a1
	}
	bc = i * n
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(bc)
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ab
	cg = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ab
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
	ci = 2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ci
	eX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eX
	dg = Fn1135(m, b+416, b+400, b+384)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dg + 4
	if d == 0 {
		goto c
	}
	gJ = 0
	dh = *(*int32)(unsafe.Add(a, _consts[38]))
	if dh == gJ {
		goto c
	}
	if uint32(d) < uint32(dh) {
		goto a2
	}
	gK = *(*int32)(unsafe.Add(a, _consts[40]))
	di = int32(uint32(d) >> 5)
	dj = gK + di&134217472 + di&224
	eY = *(*int64)(unsafe.Add(a, uint32(dj)))
	eZ = *(*int64)(unsafe.Add(a, uint32(dj)+16))
	if eY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(eZ^-1) == 0 {
		goto a3
	}
a2:
	gL = *(*int32)(unsafe.Add(a, _consts[39]))
	gM = 1
	*(*uint8)(unsafe.Add(a, uint32(gL+int32(uint32(d)>>9)))) = uint8(gM)
a3:
	if g < 1 {
		goto c
	}
	if uint32(g+-196) < 52 {
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, _consts[7]))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(gN+int32(uint32(d)>>4)))))
	if dk == g&255 {
		goto c
	}
	if dk == 246 {
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, _consts[81]))
	bd = int32(uint32(d) >> 13)
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO+bd))))
	switch gP + -1 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
c:
	if 11 < uint32(db) {
		goto aQ
	}
	if q == g {
		goto aO
	}
	if i < 1 {
		goto b
	}
	hL = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	r = f + base.I32_trunc_sat_f64_u(hL)
	dm = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	e = 0
a6:
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e1
	switch dm + -67 {
	case 0:
		goto G
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a7
	case 5:
		goto a8
	case 14:
		goto a9
	default:
	}
	if dm == 195 {
		goto G
	}
a7:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(e)
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cl
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cl
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e8
	Fn647(m, b+1072, b+192, b+176)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fa
t:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	switch dv + -72 {
	case 0:
		goto ba
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bb
	case 9:
		goto bc
	default:
	}
	if dv == 0 {
		goto aP
	}
bb:
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(e)
	ft = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fu = *(*int64)(unsafe.Add(a, uint32(l1)))
	fv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ft
	Fn650(m, b+1072, b+64, b+48, b+32)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
d:
	dL = e + 1
	if dL < e {
		goto bd
	}
	bk = dL
be:
	if bk < i {
		e = bk
		goto a6
	}
	goto b
u:
	if base.F64_gt(base.F64_mul(j, base.F64_convert_i32_u(n)), float64(2.147483643e+09)) == 0 {
		goto bf
	}
	if base.F64_gt(j, float64(9.007199254740991e+15)) == 0 {
		goto bg
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = j
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ca
	cb = 4675304860722135040
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cb
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ca
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eS
	Fn888(m, b+1056, b+576, b+560)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
bh:
	cd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cd
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = F
	ce = 7
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	cf = 4678807904768229376
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ce
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	Fn748(m, b+976, b+544, b+528, b+512, b+496)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eW
	Fn1981(m, b+480)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gD != 1 {
		goto bi
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = hJ
bj:
	bt = float64(0)
	if base.F64_gt(N, bt)|base.F64_lt(N, bt) != 1 {
		O = bt
		goto v
	}
	if base.F64_ne(base.F64_abs(N), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bk
	}
	O = N
v:
	if base.F64_lt(O, float64(0)) != 0 {
		goto F
	}
	if base.F64_gt(O, float64(9.007199254740991e+15)) != 0 {
		goto F
	}
	j = O
	goto u
H:
	Fn1983(m, 42, 36864)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn1983(m, 45, 36624)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn1983(m, 45, 36712)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn1983(m, 45, 36624)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn1983(m, 42, 36560)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1983(m, 45, 36456)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn1983(m, 45, 36480)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1983(m, 45, 36456)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b5
	db = q + -80
	if 11 < uint32(db) {
		goto bn
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eA
	gl = Fn721(m, b+464)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	if uint32(g+-87) < 2 {
		goto bo
	}
	eg = float64(0)
bp:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = eg
	if uint32(q+-87) < 2 {
		goto bq
	}
	eh = float64(0)
br:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eh
	aU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aU
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eC
	dc = Fn2088(m, b+448, b+432)
	a = m.M
	if dc != 2 {
		goto bs
	}
	goto H
ap:
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eu
	Fn740(m, b+1072, b+16)
	a = m.M
	fY = m.ExcPending
	if fY == 0 {
		hB = *(*float64)(unsafe.Add(a, uint32(b)+1072))
		J = hB
		goto aq
	}
a:
	return
ar:
	d3 = float64(0)
	d4 = base.F64_trunc(J)
	if base.F64_eq(d4, d3) != 0 {
		c = d3
		goto o
	}
	c = d4
	goto o
f:
	Q = base.I64_reinterpret_f64(h)
	aC = Q << 1
	if aC == 0 {
		goto I
	}
	if base.F64_ne(h, h) != 0 {
		goto I
	}
	D = base.I64_reinterpret_f64(c)
	cv = 2047
	ac = base.I32_wrap_i64(int64(uint64(D)>>52)) & cv
	if ac != cv {
		goto bt
	}
I:
	d5 = base.F64_mul(c, h)
	W = base.F64_div(d5, d5)
i:
	d7 = W
	goto as
bt:
	bB = D << 1
	if uint64(aC) < uint64(bB) {
		goto bu
	}
	if bB == aC {
		goto bv
	}
	d6 = c
bw:
	W = d6
	goto i
bu:
	aY = base.I32_wrap_i64(int64(uint64(Q)>>52)) & 2047
	if ac != 0 {
		goto bx
	}
	cw = 0
	bC = D << 12
	if bC < 0 {
		ad = cw
		goto by
	}
	bD = bC
	cx = cw
bz:
	cy = cx + -1
	bE = bD << 1
	if -1 < bE {
		bD = bE
		cx = cy
		goto bz
	}
	ad = cy
by:
	bF = D << (uint(base.I64_extend_i32_u(1-ad)) % 64)
	if aY != 0 {
		bH = bF
		cz = ad
		goto J
	}
	bI = bF
	cA = ad
bA:
	bJ = Q << 12
	if 0 <= bJ {
		goto bB
	}
	aZ = 0
bC:
	aD = Q << (uint(base.I64_extend_i32_u(1-aZ)) % 64)
	aE = bI
	ae = cA
	af = aZ
bD:
	if ae <= af {
		aH = aE
		a0 = ae
		goto K
	}
	aF = aE
	cD = ae
bE:
	aG = aF - aD
	if aG <= -1 {
		bM = aF
		goto L
	}
	if aG != 0 {
		bM = aG
		goto L
	}
	W = base.F64_mul(c, float64(0))
	goto i
bv:
	d6 = base.F64_mul(c, float64(0))
	goto bw
J:
	aD = Q&4503599627370495 | 4503599627370496
	aE = bH
	ae = cz
	af = aY
	goto bD
bx:
	bG = D&4503599627370495 | 4503599627370496
	if aY == 0 {
		bI = bG
		cA = ac
		goto bA
	}
	bH = bG
	cz = ac
	goto J
bB:
	bK = bJ
	cB = 0
bF:
	cC = cB + -1
	bL = bK << 1
	if -1 < bL {
		bK = bL
		cB = cC
		goto bF
	}
	aZ = cC
	goto bC
K:
	aI = aH - aD
	if aI <= -1 {
		Y = aH
		goto M
	}
	if aI != 0 {
		Y = aI
		goto M
	}
	W = base.F64_mul(c, float64(0))
	goto i
bG:
	aH = bN
	a0 = af
	goto K
L:
	bN = bM << 1
	cE = cD + -1
	if af < cE {
		aF = bN
		cD = cE
		goto bE
	}
	goto bG
M:
	if 4503599627370495 < uint64(Y) {
		aK = Y
		ag = a0
		goto bH
	}
	aJ = Y
	cF = a0
bI:
	cG = cF + -1
	bO = aJ << 1
	if uint64(aJ) < 2251799813685248 {
		aJ = bO
		cF = cG
		goto bI
	}
	aK = bO
	ag = cG
bH:
	if ag <= 0 {
		goto bJ
	}
	bP = aK + -4503599627370496 | base.I64_extend_i32_u(ag)<<52
bK:
	W = base.F64_reinterpret_i64(bP | D&int64(-9223372036854775807-1))
	goto i
bJ:
	bP = int64(uint64(aK) >> (uint(base.I64_extend_i32_u(1-ag)) % 64))
	goto bK
av:
	ev = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ew
	Fn740(m, b+1072, b)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	hD = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	K = hD
	goto aw
ax:
	d9 = float64(0)
	ea = base.F64_trunc(K)
	if base.F64_eq(ea, d9) != 0 {
		L = d9
		goto p
	}
	L = ea
	goto p
ay:
	a1 = cH
	goto az
B:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bL
	}
	cJ = 2147483647
bM:
	if base.F64_ne(x, x) != 0 {
		goto bN
	}
	cK = cJ
bO:
	f4 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	cL = f4 & 2147483647
	a4 = cK
	goto aD
aB:
	x = float64(-1)
	goto aC
bL:
	cJ = -2147483648
	goto bM
bN:
	cK = 0
	goto bO
C:
	if Z == 0 {
		goto bP
	}
	if base.F64_gt(base.F64_add(c, bs), base.F64_convert_i32_u(H)) == 0 {
		ef = bs
		goto N
	}
	Fn1983(m, 45, 36680)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	y = base.F64_div(ef, h)
	if base.B2i32(cL == 2147483646)|base.B2i32(-1 < a4) != 0 {
		goto bQ
	}
	z = y
bR:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto O
	}
	c1 = base.I32_trunc_sat_f64_s(z)
bS:
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto P
	}
	a8 = base.I32_trunc_sat_f64_s(y)
	goto D
bP:
	o = base.F64_convert_i32_u(H)
	if H == 0 {
		goto w
	}
	if base.F64_ne(o, o) != 0 {
		goto w
	}
	if base.F64_ne(h, h) != 0 {
		goto w
	}
	f6 = base.I32_rem_u_s(H, n)
	ed = base.F64_convert_i32_u(f6)
bT:
	if base.F64_ne(ed, float64(0)) != 0 {
		goto bm
	}
	ee = base.F64_sub(o, c)
	if base.F64_lt(ee, float64(0)) != 0 {
		goto bl
	}
	ef = ee
	goto N
w:
	R = base.I64_reinterpret_f64(h)
	aL = R << 1
	if aL == 0 {
		goto Q
	}
	if base.F64_ne(h, h) != 0 {
		goto Q
	}
	E = base.I64_reinterpret_f64(o)
	cN = 2047
	ah = base.I32_wrap_i64(int64(uint64(E)>>52)) & cN
	if ah != cN {
		goto bU
	}
Q:
	eb = base.F64_mul(o, h)
	X = base.F64_div(eb, eb)
j:
	ed = X
	goto bT
bU:
	bQ = E << 1
	if uint64(aL) < uint64(bQ) {
		goto bV
	}
	if bQ == aL {
		goto bW
	}
	ec = o
bX:
	X = ec
	goto j
bV:
	a5 = base.I32_wrap_i64(int64(uint64(R)>>52)) & 2047
	if ah != 0 {
		goto bY
	}
	cO = 0
	bR = E << 12
	if bR < 0 {
		ai = cO
		goto bZ
	}
	bS = bR
	cP = cO
b0:
	cQ = cP + -1
	bT = bS << 1
	if -1 < bT {
		bS = bT
		cP = cQ
		goto b0
	}
	ai = cQ
bZ:
	bU = E << (uint(base.I64_extend_i32_u(1-ai)) % 64)
	if a5 != 0 {
		bW = bU
		cR = ai
		goto R
	}
	bX = bU
	cS = ai
b1:
	bY = R << 12
	if 0 <= bY {
		goto b2
	}
	a6 = 0
b3:
	aM = R << (uint(base.I64_extend_i32_u(1-a6)) % 64)
	aN = bX
	aj = cS
	ak = a6
b4:
	if aj <= ak {
		aQ = aN
		a7 = aj
		goto S
	}
	aO = aN
	cV = aj
b5:
	aP = aO - aM
	if aP <= -1 {
		b1 = aO
		goto T
	}
	if aP != 0 {
		b1 = aP
		goto T
	}
	X = base.F64_mul(o, float64(0))
	goto j
bW:
	ec = base.F64_mul(o, float64(0))
	goto bX
R:
	aM = R&4503599627370495 | 4503599627370496
	aN = bW
	aj = cR
	ak = a5
	goto b4
bY:
	bV = E&4503599627370495 | 4503599627370496
	if a5 == 0 {
		bX = bV
		cS = ah
		goto b1
	}
	bW = bV
	cR = ah
	goto R
b2:
	bZ = bY
	cT = 0
b6:
	cU = cT + -1
	b0 = bZ << 1
	if -1 < b0 {
		bZ = b0
		cT = cU
		goto b6
	}
	a6 = cU
	goto b3
S:
	aR = aQ - aM
	if aR <= -1 {
		aa = aQ
		goto U
	}
	if aR != 0 {
		aa = aR
		goto U
	}
	X = base.F64_mul(o, float64(0))
	goto j
b7:
	aQ = b2
	a7 = ak
	goto S
T:
	b2 = b1 << 1
	cW = cV + -1
	if ak < cW {
		aO = b2
		cV = cW
		goto b5
	}
	goto b7
U:
	if 4503599627370495 < uint64(aa) {
		aT = aa
		al = a7
		goto b8
	}
	aS = aa
	cX = a7
b9:
	cY = cX + -1
	b3 = aS << 1
	if uint64(aS) < 2251799813685248 {
		aS = b3
		cX = cY
		goto b9
	}
	aT = b3
	al = cY
b8:
	if al <= 0 {
		goto ca
	}
	b4 = aT + -4503599627370496 | base.I64_extend_i32_u(al)<<52
cb:
	X = base.F64_reinterpret_i64(b4 | E&int64(-9223372036854775807-1))
	goto j
ca:
	b4 = int64(uint64(aT) >> (uint(base.I64_extend_i32_u(1-al)) % 64))
	goto cb
O:
	if base.F64_lt(z, float64(0)) != 0 {
		goto cc
	}
	cZ = 2147483647
cd:
	if base.F64_ne(z, z) != 0 {
		goto ce
	}
	c0 = cZ
cf:
	c1 = c0
	goto bS
bQ:
	z = float64(-1)
	goto bR
cc:
	cZ = -2147483648
	goto cd
ce:
	c0 = 0
	goto cf
P:
	if base.F64_lt(y, float64(0)) != 0 {
		goto cg
	}
	c2 = 2147483647
ch:
	if base.F64_ne(y, y) != 0 {
		goto ci
	}
	c3 = c2
cj:
	a8 = c3
	goto D
cg:
	c2 = -2147483648
	goto ch
ci:
	c3 = 0
	goto cj
E:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ck
	}
	c4 = 2147483647
cl:
	if base.F64_ne(c, c) != 0 {
		goto cm
	}
	c5 = c4
cn:
	a9 = c5
	goto aF
ck:
	c4 = -2147483648
	goto cl
cm:
	c5 = 0
	goto cn
V:
	gk = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(gk+int32(uint32(d)>>4)))) = uint8(g)
	goto b
aJ:
	if d&8191 != 0 {
		goto b
	}
	goto V
aI:
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[82]))
	bb = gf + ba*12
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+2)))
	if gg&8 == ge {
		da = ba
		goto co
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	da = gh
co:
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	gj = base.I32_rem_u_s(d-da<<13, gi)
	if gj == 0 {
		goto V
	}
	goto b
bn:
	if q == 1 {
		goto cp
	}
	if q&-129 == 67 {
		goto h
	}
	if q < 6 {
		goto h
	}
	hF = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(bA&4294967295 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hF) != 0) != 0 {
		goto cq
	}
	goto h
bo:
	eg = float64(1)
	goto bp
bq:
	eh = float64(1)
	goto br
cr:
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eE
	i = gl
	goto g
bs:
	if dc == 0 {
		goto H
	}
	goto cr
cq:
	if q != 72 {
		goto cs
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eM
ct:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 72
	hI = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	dd = base.I32_trunc_sat_f64_u(hI)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(dd)
	gu = *(*int32)(unsafe.Add(a, uint32(f+dd)))
	i = gu
	goto g
cp:
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b6
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b7
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b6
	gn = Fn2086(m, b+640, b+624)
	a = m.M
	if 1 < uint32(gn) {
		goto h
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 1 {
		hG = *(*float64)(unsafe.Add(a, uint32(l2)))
		j = base.F64_trunc(hG)
		goto u
	}
	if base.I32_wrap_i64(b8) != 1 {
		goto cu
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eI
cv:
	hH = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	j = base.F64_trunc(hH)
	goto u
cu:
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eK
	Fn740(m, b+1072, b+608)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto cv
cs:
	gq = *(*int32)(unsafe.Add(a, _consts[83]))
	if gq != 0 {
		ei = float64(62296)
		goto cw
	}
	gr = Fn948(m)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	ei = base.F64_convert_i32_u(gr)
cw:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ei
	b9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b9
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b9
	eN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	Fn693(m, b+1040, b+704, b+688, b+672, b+656)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto ct
bi:
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eR
	Fn740(m, b+1072, b+592)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	hK = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	N = hK
	goto bj
bk:
	ej = float64(0)
	ek = base.F64_trunc(N)
	if base.F64_eq(ek, ej) != 0 {
		O = ej
		goto v
	}
	O = ek
	goto v
bf:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto W
	}
	i = base.I32_trunc_sat_f64_s(j)
	goto g
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 4675309258768646144
	goto bh
W:
	if base.F64_lt(j, float64(0)) != 0 {
		goto cx
	}
	de = 2147483647
cy:
	if base.F64_ne(j, j) != 0 {
		goto cz
	}
	df = de
cA:
	i = df
	goto g
cx:
	de = -2147483648
	goto cy
cz:
	df = 0
	goto cA
a1:
	Fn1983(m, 45, 36680)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	gW = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(gW+int32(uint32(d)>>4)))) = uint8(g)
	goto c
a5:
	if d&8191 != 0 {
		goto c
	}
	goto X
a4:
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[82]))
	be = gR + bd*12
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(be)+2)))
	if gS&8 == gQ {
		dl = bd
		goto cB
	}
	gT = *(*int32)(unsafe.Add(a, uint32(be)+8))
	dl = gT
cB:
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	gV = base.I32_rem_u_s(d-dl<<13, gU)
	if gV == 0 {
		goto X
	}
	goto c
G:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(e)
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cm
	fd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fd
	Fn688(m, b+1024, b+256, b+240)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto t
a9:
	el = base.F64_convert_i32_s(e)
	if -1 < e {
		am = e
		goto cC
	}
	if base.F64_gt(el, float64(0)) != 0 {
		goto cD
	}
	dp = 0
cE:
	am = dp
cC:
	em = float64(0)
	ck = 0
	if base.F64_ne(el, base.F64_convert_i32_u(am)) != 0 {
		aW = ck
		bw = em
		goto Y
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if dq != -1 {
		bg = dq
		goto Z
	}
	ax = float64(0)
	g1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(f+(g1-an)+-4)))
	if ao < 0 {
		l = ax
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < bf {
		goto cF
	}
	if ao < an {
		l = ax
		goto k
	}
	dr = ao - an
	if 0 <= dr {
		ds = dr
		goto aa
	}
	l = ax
k:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto ab
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto ab
	}
	bg = base.I32_trunc_sat_f64_s(l)
Z:
	if uint32(bg) <= uint32(am) {
		aW = ck
		bw = em
		goto Y
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+g2+am)+4)))
	aW = 1
	bw = base.F64_convert_i32_u(g3)
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bw
	goto t
a8:
	bu = base.F64_convert_i32_s(e)
	if -1 < e {
		I = e
		goto cG
	}
	if base.F64_gt(bu, float64(0)) != 0 {
		goto cH
	}
	dn = 0
cI:
	I = dn
cG:
	if 2147483646 < uint32(I) {
		goto ac
	}
	if base.F64_ne(bu, base.F64_convert_i32_u(I)) != 0 {
		goto ac
	}
	bv = float64(0)
	aV = 0
	gX = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(gX) <= uint32(I) {
		G = aV
		P = bv
		goto e
	}
	gY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(gY) <= uint32(I) {
		G = aV
		P = bv
		goto e
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	v = *(*int64)(unsafe.Add(a, uint32(f+gZ+I<<3)))
	if v == 0 {
		G = aV
		P = bv
		goto e
	}
	if 18444492273895866367 < uint64(v) {
		goto cJ
	}
	G = 1
	P = base.F64_reinterpret_i64(v)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = P
	goto t
cH:
	dn = -1
	goto cI
ad:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	hM = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	G = e5
	P = hM
	goto e
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bu
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cj
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cj
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e4
	Fn647(m, b+1072, b+224, b+208)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto ad
cJ:
	if v&4398046511104 != 0 {
		do = b + 1072
		*(*int64)(unsafe.Add(a, uint32(do)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(do))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto ad
	}
	G = int64(uint64(v)>>43) & 255
	P = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto e
cD:
	dp = -1
	goto cE
aa:
	l = base.F64_convert_i32_u(ds)
	goto k
cF:
	if ao < bf+an {
		l = ax
		goto k
	}
	ds = bf
	goto aa
ab:
	if base.F64_lt(l, float64(0)) != 0 {
		goto cK
	}
	dt = 2147483647
cL:
	if base.F64_ne(l, l) != 0 {
		goto cM
	}
	du = dt
cN:
	bg = du
	goto Z
cK:
	dt = -2147483648
	goto cL
cM:
	du = 0
	goto cN
bc:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if fl != 1 {
		goto cO
	}
	hO = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	A = hO
cP:
	en = base.F64_convert_i32_s(e)
	if -1 < e {
		aq = e
		goto cQ
	}
	if base.F64_gt(en, float64(0)) != 0 {
		goto cR
	}
	dx = 0
cS:
	aq = dx
cQ:
	if base.F64_ne(en, base.F64_convert_i32_u(aq)) != 0 {
		goto d
	}
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	dy = f + base.I32_trunc_sat_f64_u(hQ)
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if dz != -1 {
		dI = dz
		goto cT
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fr
	dA = b + 144
	g9 = 0
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	hR = *(*float64)(unsafe.Add(a, uint32(dA)))
	ar = dB + base.I32_trunc_sat_f64_u(hR)
	ha = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dC = ha - as + dB
	hb = *(*int32)(unsafe.Add(a, uint32(dC)))
	if hb&2147483647 == 2147483646 {
		dG = g9
		goto ae
	}
	ay = float64(0)
	at = *(*int32)(unsafe.Add(a, uint32(dC+-4)))
	if at < 0 {
		t = ay
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if -1 < dD {
		bj = dD
		goto af
	}
	fs = *(*int64)(unsafe.Add(a, uint32(dA)+8))
	S = base.I32_wrap_i64(fs)
	if 83 <= S {
		goto cU
	}
	T = 1
x:
	bh = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if -1 < bh {
		goto cV
	}
	if at < as {
		t = ay
		goto l
	}
	az = base.F64_floor(base.F64_div(base.F64_convert_i32_s(at-as), base.F64_convert_i32_u(T)))
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	bi = base.I32_trunc_sat_f64_s(az)
cW:
	if bi < 0 {
		t = ay
		goto l
	}
	bj = bi
af:
	t = base.F64_convert_i32_u(bj)
l:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto ah
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto ah
	}
	dH = base.I32_trunc_sat_f64_s(t)
cX:
	dI = dH
cT:
	if uint32(dI) <= uint32(aq) {
		goto d
	}
	he = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto cY
	}
	dK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
cZ:
	*(*uint8)(unsafe.Add(a, uint32(f+he+aq)+4)) = uint8(dK)
	goto d
ba:
	bx = base.F64_convert_i32_s(e)
	hN = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if -1 < e {
		ap = e
		goto c0
	}
	if base.F64_gt(bx, float64(0)) != 0 {
		goto c1
	}
	dw = 0
c2:
	ap = dw
c0:
	if 2147483646 < uint32(ap) {
		goto ai
	}
	if base.F64_ne(bx, base.F64_convert_i32_u(ap)) != 0 {
		goto ai
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ff
	Fn2059(m, base.I32_trunc_sat_f64_u(hN), ap, b+80)
	a = m.M
	goto d
c1:
	dw = -1
	goto c2
ai:
	cn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cn
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bx
	fg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(l1)))
	fi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cn
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fg
	Fn650(m, b+1072, b+128, b+112, b+96)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto d
cO:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if g7 != 1 {
		goto c3
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fn
c4:
	hP = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	A = hP
	goto cP
c3:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fp
	Fn740(m, b+1072, b+160)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto c4
cR:
	dx = -1
	goto cS
ae:
	dH = dG
	goto cX
cU:
	if !(85 <= uint32(S)) {
		T = 2
		goto x
	}
	if !(87 <= uint32(S)) {
		T = 4
		goto x
	}
	if S == 90 {
		goto c5
	}
	dE = 8
c6:
	if S == 89 {
		goto c7
	}
	dF = dE
c8:
	T = dF
	goto x
c5:
	dE = 4
	goto c6
c7:
	dF = 2
	goto c8
ag:
	hc = Fn1972(m, az)
	a = m.M
	bi = hc
	goto cW
cV:
	if bh*T+as <= at {
		bj = bh
		goto af
	}
	t = ay
	goto l
ah:
	hd = Fn1972(m, t)
	a = m.M
	dG = hd
	goto ae
cY:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		dJ = 0
		goto c9
	}
	eo = float64(4.294967296e+09)
	by = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), eo)), A)
	if base.F64_lt(by, float64(0)) != 0 {
		goto da
	}
	ep = by
db:
	dJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ep))
c9:
	dK = dJ
	goto cZ
da:
	ep = base.F64_add(by, eo)
	goto db
bd:
	bk = 2147483647
	goto be
a0:
	Fn1983(m, 42, 47720)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cp
	goto r
aS:
	if w&4398046511104 != 0 {
		dN = b + 1072
		*(*int64)(unsafe.Add(a, uint32(dN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto r
aV:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fE
	Fn740(m, b+736, b+368)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto aW
aZ:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if fJ != 1 {
		goto dc
	}
	hV = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	B = hV
dd:
	hX = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	dP = f + base.I32_trunc_sat_f64_u(hX)
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if dQ != -1 {
		dZ = dQ
		goto de
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fP
	dR = b + 336
	hp = 0
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	hY = *(*float64)(unsafe.Add(a, uint32(dR)))
	au = dS + base.I32_trunc_sat_f64_u(hY)
	hq = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dT = hq - av + dS
	hr = *(*int32)(unsafe.Add(a, uint32(dT)))
	if hr&2147483647 == 2147483646 {
		dX = hp
		goto aj
	}
	aA = float64(0)
	aw = *(*int32)(unsafe.Add(a, uint32(dT+-4)))
	if aw < 0 {
		u = aA
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	if -1 < dU {
		bp = dU
		goto ak
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(dR)+8))
	U = base.I32_wrap_i64(fQ)
	if 83 <= U {
		goto df
	}
	V = 1
y:
	bn = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if -1 < bn {
		goto dg
	}
	if aw < av {
		u = aA
		goto m
	}
	aB = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aw-av), base.F64_convert_i32_u(V)))
	if base.F64_gt(aB, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(aB, float64(2.147483648e+09)) == 0 {
		goto al
	}
	bo = base.I32_trunc_sat_f64_s(aB)
dh:
	if bo < 0 {
		u = aA
		goto m
	}
	bp = bo
ak:
	u = base.F64_convert_i32_u(bp)
m:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto am
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto am
	}
	dY = base.I32_trunc_sat_f64_s(u)
di:
	dZ = dY
de:
	if uint32(dZ) <= uint32(s) {
		goto s
	}
	hu = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto dj
	}
	d1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
dk:
	*(*uint8)(unsafe.Add(a, uint32(f+(s+hu)+4))) = uint8(d1)
	goto s
aX:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fI
	hU = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	Fn2059(m, base.I32_trunc_sat_f64_u(hU), s, b+320)
	a = m.M
	goto s
dc:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if hn != 1 {
		goto dl
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fL
dm:
	hW = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	B = hW
	goto dd
dl:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fN
	Fn740(m, b+1072, b+352)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto dm
aj:
	dY = dX
	goto di
df:
	if !(85 <= uint32(U)) {
		V = 2
		goto y
	}
	if !(87 <= uint32(U)) {
		V = 4
		goto y
	}
	if U == 90 {
		goto dn
	}
	dV = 8
do:
	if U == 89 {
		goto dp
	}
	dW = dV
dq:
	V = dW
	goto y
dn:
	dV = 4
	goto do
dp:
	dW = 2
	goto dq
al:
	hs = Fn1972(m, aB)
	a = m.M
	bo = hs
	goto dh
dg:
	if bn*V+av <= aw {
		bp = bn
		goto ak
	}
	u = aA
	goto m
am:
	ht = Fn1972(m, u)
	a = m.M
	dX = ht
	goto aj
dj:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		d0 = 0
		goto dr
	}
	eq = float64(4.294967296e+09)
	bz = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), eq)), B)
	if base.F64_lt(bz, float64(0)) != 0 {
		goto ds
	}
	er = bz
dt:
	d0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(er))
dr:
	d1 = d0
	goto dk
ds:
	er = base.F64_add(bz, eq)
	goto dt
}
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, bd, db, dc, dd, de, ay, df, dg, az, dh, di, dj, dk, aA, x int64
	var dl, F, be, bf, dm, dn, do, dp, dq, bg, dr, ds, dt, du, dv, dw int64
	var dx, aB, y, dy, G, bh, bi, dz, dA, dB, dC, dD, bj, dE, dF, dG int64
	var dH, dI, dJ, dK, bk, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, bl, dY, dZ, d0, d1, d2, bm, bn, d3, d4, d5, d6, z, bo int64
	var d7, d8, d9, ea, eb, bp, T, ec, bq, ed, ee, ef, eg, eh, br, ei int64
	var ej, ek, el, em, bs, en, eo, ep, eq, er, aC, es, bt, et, eu, ev int64
	var ew, ex, ey, ez, eA, bu, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, bv, eO, eP, eQ, eR, eS, bw int64
	var eT, b, eU, l, c, N, eV, eW, eX, eY, eZ, bx, e0, g, e, e1 int32
	var by, bz, bA, aD, bB, bC, O, bD, e2, bE, e3, e4, e5, h, e6, e7 int32
	var aE, U, bF, V, W, bG, e8, bH, bI, aF, X, e9, fa, fb, fc, r int32
	var bJ, bK, Y, bL, Z, aG, aH, aI, bM, bN, fd, fe, aJ, bO, bP, s int32
	var aK, ff, fg, fh, bQ, bR, fi, aa, ab, aL, bS, bT, bU, bV, aM, fj int32
	var fk, fl, fm, bW, t, bX, bY, aN, n, fn, fo, fp, bZ, b0, fq, ac int32
	var ad, aO, b1, b2, b3, b4, aP, fr, fs, ft, fu, A, b5, b6, ae, fv int32
	var fw, fx, b7, af, b8, b9, ca, fy, cb, ag, fz, ah, cc, fA, ai, cd int32
	var P, ce, cf, Q, aQ, fB, aR, aS, fC, cg, ch, ci, fD, cj, ck, fE int32
	var cl, fF, fG, fH, fI, fJ, o, fK, fL, aT, cm, fM, fN, fO, cn, co int32
	var aU, cp, cq, fP, fQ, p, cr, cs, ct, u, f, cu, H, fR, fS, fT int32
	var cv, fU, cw, aj, cx, fV, ak, al, aV, cy, cz, cA, cB, aW, fW, fX int32
	var fY, fZ, f0, B, cC, cD, am, f1, f2, f3, cE, an, cF, cG, cH, f4 int32
	var cI, ao, f5, ap, cJ, f6, aq, cK, R, cL, cM, S, aX, f7, aY, aZ int32
	var f8, cN, cO, cP, f9, cQ, cR, ga, cS, a0, gb, gc, gd int32
	var ge, gf, gg, I, a1, cT, cU, a2, d, cV, cW, gh, gi, cX, a3, a4 float64
	var gj, J, ar, i, cY, gk, a5, gl, K, as, j, cZ, a6, gm, gn, gp float64
	var C, c0, gq, gr, at, au, v, c1, a7, c2, gs, gt, gu, L, a8, c3 float64
	var c4, q, a9, c5, c6, av, k, ba, c7, bb, gv, gw, gx, D, c8, gy float64
	var gz, aw, ax, w, c9, bc, da float64
	E = 0
	eT = m.G0
	b = eT - 944
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = E
	eU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eU != 0 {
		goto ac
	}
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(l3))) = bd
ac:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l+-92) <= 4294967283 {
		goto ad
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ge = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = c + base.I32_trunc_sat_f64_u(ge)
	eV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(eV-eW+c)))
	if eX&2147483647 == 2147483646 {
		goto ae
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eY != 1 {
		goto af
	}
	gf = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = gf
ag:
	a1 = float64(0)
	if base.F64_gt(I, a1)|base.F64_lt(I, a1) != 1 {
		d = a1
		goto v
	}
	if base.F64_eq(base.F64_abs(I), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		a2 = I
		goto ah
	}
	cT = float64(0)
	cU = base.F64_trunc(I)
	if base.F64_eq(cU, cT) != 0 {
		d = cT
		goto v
	}
	a2 = cU
ah:
	if base.F64_lt(a2, float64(0)) != 0 {
		goto ai
	}
	d = a2
v:
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = de
	bx = Fn721(m, b+640)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g = base.I32_wrap_i64(ay)
	if 11 < uint32(g+-80) {
		goto aj
	}
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dg
	e = Fn721(m, b+320)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if base.F64_gt(base.F64_add(d, base.F64_convert_i32_u(e)), base.F64_convert_i32_u(bx)) != 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	if uint32(l+-87) < 2 {
		goto al
	}
	cV = float64(0)
am:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cV
	if uint32(g+-87) < 2 {
		goto an
	}
	cW = float64(0)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cW
	az = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = az
	dh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = di
	by = Fn2088(m, b+304, b+288)
	a = m.M
	if by != 2 {
		goto ap
	}
aq:
	Fn1983(m, 42, 42376)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn1983(m, 42, 48824)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1983(m, 42, 48824)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn1983(m, 45, 42352)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	m.G0 = b + 944
	return
aj:
	if ay == 0 {
		goto w
	}
	gs = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = base.I32_trunc_sat_f64_u(gs)
	if ay != 7 {
		goto au
	}
	if o == 0 {
		goto w
	}
au:
	switch g + -67 {
	case 0:
		goto av
	case 1, 2, 3, 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	if g == 195 {
		goto ay
	}
aw:
	aT = 0
	if g&-129 == 67 {
		p = aT
		goto c
	}
	if g < 6 {
		p = aT
		goto c
	}
	cm = 0
	if base.B2i32(g != 7)|base.B2i32(o != cm) == cm {
		p = aT
		goto c
	}
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bm
	bn = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bn
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	Fn647(m, b+912, b+624, b+608)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if fN != 1 {
		goto az
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+912))
	L = gt
aA:
	a8 = float64(0)
	if base.F64_gt(L, a8)|base.F64_lt(L, a8) != 1 {
		q = a8
		goto n
	}
	if base.F64_ne(base.F64_abs(L), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aB
	}
	q = L
n:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto x
	}
	aU = base.I32_trunc_sat_f64_s(q)
aC:
	cp = 0
	if cp < aU {
		goto aD
	}
	cq = cp
aE:
	p = cq
c:
	if base.F64_gt(base.F64_add(d, base.F64_convert_i32_s(p)), base.F64_convert_i32_u(bx)) != 0 {
		goto at
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto y
	}
	ct = base.I32_trunc_sat_f64_s(d)
aF:
	if p < 1 {
		goto b
	}
	u = c + o
	f = 0
aG:
	switch g + -67 {
	case 0:
		goto z
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto aH
	case 5:
		goto aI
	case 14:
		goto aJ
	default:
	}
	if g == 195 {
		goto z
	}
aH:
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(f)
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ed
	Fn647(m, b+928, b+512, b+496)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eh
o:
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	er = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = er
	aC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	es = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = es
	bt = aC & 4294967295
	if 4294967293 < uint32(l+-89) {
		goto A
	}
	if bt != 1 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = c7
aK:
	B = f + ct
	cC = *(*int32)(unsafe.Add(a, uint32(b)+920))
	switch cC + -72 {
	case 0:
		goto aL
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto aM
	case 9:
		goto aN
	default:
	}
	if cC == 0 {
		goto as
	}
aM:
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(B)
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eP = *(*int64)(unsafe.Add(a, uint32(l1)))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bv
	eR = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eO
	Fn650(m, b+928, b+368, b+352, b+336)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
d:
	cS = f + 1
	if cS < f {
		goto aO
	}
	a0 = cS
aP:
	if a0 < p {
		f = a0
		goto aG
	}
	goto b
ad:
	Fn1983(m, 42, 36784)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn1983(m, 42, 42272)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dc
	Fn740(m, b+928, b+656)
	a = m.M
	eZ = m.ExcPending
	if eZ == 0 {
		gg = *(*float64)(unsafe.Add(a, uint32(b)+928))
		I = gg
		goto ag
	}
a:
	return
ai:
	Fn1983(m, 45, 42320)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn1983(m, 45, 42352)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cV = float64(1)
	goto am
an:
	cW = float64(1)
	goto ao
aQ:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto B
	}
	aD = base.I32_trunc_sat_f64_s(d)
aR:
	if g != l {
		goto aS
	}
	if 83 <= uint32(l) {
		goto aT
	}
	O = 1
p:
	bD = O * e
	if bD == 0 {
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bE = 4
	gh = *(*float64)(unsafe.Add(a, uint32(l2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gh))+4))
	base.MemoryCopy(m, c+e2+O*aD+bE, c+e3+bE, bD)
	goto b
ap:
	if by == 0 {
		goto aq
	}
	goto aQ
B:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aU
	}
	bz = 2147483647
aV:
	if base.F64_ne(d, d) != 0 {
		goto aW
	}
	bA = bz
aX:
	aD = bA
	goto aR
aU:
	bz = -2147483648
	goto aV
aW:
	bA = 0
	goto aX
aS:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dk
	e4 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gi = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = c + base.I32_trunc_sat_f64_u(gi)
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e4-e5 != e6-e7 {
		goto aY
	}
	aE = 0
	if aE < e {
		goto aZ
	}
	U = aE
a0:
	bF = 4
	if bF < U {
		goto a1
	}
	V = bF
a2:
	if 16777217 <= U {
		goto a3
	}
	W = V << 3
	bG = W + 16
	if uint32(bG) < 8193 {
		goto a4
	}
	e8 = Fn1985(m, bG, 72)
	a = m.M
	r = e8
C:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = bK + r
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = V
	bL = r + 16
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE
	if W == bJ {
		goto a5
	}
	base.MemoryFill(m, bK+bL, int32(0), W)
a5:
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = Z + r
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(aH) <= uint32(e) {
		aJ = Z
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(aI) <= uint32(e) {
		aJ = Z
		goto D
	}
	if uint32(aH) < uint32(aI) {
		goto a6
	}
	bM = aI
a7:
	bN = (bM - e) << 3
	if bN == 0 {
		goto a8
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	base.MemoryFill(m, Z+fd+e<<3, int32(0), bN)
a8:
	fe = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = fe
D:
	*(*int32)(unsafe.Add(a, uint32(aJ+r))) = e
	cX = base.F64_convert_i32_u(r)
	if e == 0 {
		goto a9
	}
	bO = g & 255
	bP = 0
	s = bP
	aK = bP
	a3 = float64(0)
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cX
	switch bO + -67 {
	case 0:
		goto E
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto bb
	case 5:
		goto bc
	case 14:
		goto bd
	default:
	}
	if bO == 195 {
		goto E
	}
bb:
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(s)
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	do = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dm
	Fn647(m, b+928, b+240, b+224)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dq
q:
	du = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dv
	Fn2059(m, r, s, b+208)
	a = m.M
	bW = s + 1
	if e != bW {
		s = bW
		aK = aK + 8
		a3 = base.F64_add(a3, float64(1))
		goto ba
	}
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cX
aY:
	if e == 0 {
		goto b
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+896))
	t = c + base.I32_trunc_sat_f64_u(gk)
	bX = *(*int32)(unsafe.Add(a, uint32(b)+904))
	bY = 0
	aN = bY
	n = bY
be:
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dx
	switch bX + -67 {
	case 0:
		goto F
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto bf
	case 5:
		goto bg
	case 14:
		goto bh
	default:
	}
	if bX == 195 {
		goto F
	}
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(n)
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	dz = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	dB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dB
	Fn647(m, b+928, b+160, b+144)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dD
r:
	A = aD + n
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+920))
	switch b5 + -72 {
	case 0:
		goto bi
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bj
	case 9:
		goto bk
	default:
	}
	if b5 == 0 {
		goto ar
	}
bj:
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(A)
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dY
	Fn650(m, b+928, b+32, b+16, b)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
e:
	cl = n + 1
	if e != cl {
		aN = aN + 8
		n = cl
		goto be
	}
	goto b
aT:
	if !(85 <= uint32(l)) {
		O = 2
		goto p
	}
	if !(87 <= uint32(l)) {
		O = 4
		goto p
	}
	if l == 90 {
		goto bl
	}
	bB = 8
bm:
	if l == 89 {
		goto bn
	}
	bC = bB
bo:
	O = bC
	goto p
bl:
	bB = 4
	goto bm
bn:
	bC = 2
	goto bo
aZ:
	U = e
	goto a0
a1:
	V = U
	goto a2
a3:
	Fn2052(m, base.I64_extend_i32_u(V))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+23)>>3))+uint32(_consts[80]))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH<<1)+uint32(_consts[4]))))
	aF = bH * 12
	X = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[5])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6])))
	if !(uint32(e9) <= uint32(X)) {
		*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[5]))) = X + bI
		fa = *(*int32)(unsafe.Add(a, _consts[7]))
		fb = 72
		*(*uint8)(unsafe.Add(a, uint32(fa+int32(uint32(X)>>4)))) = uint8(fb)
		r = X
		goto C
	}
	fc = Fn1985(m, bI, 72)
	a = m.M
	r = fc
	goto C
a6:
	bM = aH
	goto a7
E:
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a3
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	Fn688(m, b+880, b+272, b+256)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto q
bd:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if bR != -1 {
		aM = bR
		goto G
	}
	ar = float64(0)
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c+(fi-aa)+-4)))
	if ab < 0 {
		i = ar
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < aL {
		goto bp
	}
	if ab < aa {
		i = ar
		goto h
	}
	bS = ab - aa
	if 0 <= bS {
		bT = bS
		goto H
	}
	i = ar
h:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto I
	}
	aM = base.I32_trunc_sat_f64_s(i)
G:
	if uint32(s) < uint32(aM) {
		goto bq
	}
	be = 0
	cY = float64(0)
br:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cY
	goto q
bc:
	a4 = float64(0)
	aA = 0
	ff = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ff) <= uint32(s) {
		F = aA
		J = a4
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(fg) <= uint32(s) {
		F = aA
		J = a4
		goto f
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int64)(unsafe.Add(a, uint32(c+(aK+fh))))
	if x == 0 {
		F = aA
		J = a4
		goto f
	}
	if 18444492273895866367 < uint64(x) {
		goto bs
	}
	F = 1
	J = base.F64_reinterpret_i64(x)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = J
	goto q
bs:
	if x&4398046511104 != 0 {
		bQ = b + 928
		*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		dl = *(*int64)(unsafe.Add(a, uint32(b)+936))
		gj = *(*float64)(unsafe.Add(a, uint32(b)+928))
		F = dl
		J = gj
		goto f
	}
	F = int64(uint64(x)>>43) & 255
	J = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto f
H:
	i = base.F64_convert_i32_u(bT)
	goto h
bp:
	if ab < aL+aa {
		i = ar
		goto h
	}
	bT = aL
	goto H
I:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bt
	}
	bU = 2147483647
bu:
	if base.F64_ne(i, i) != 0 {
		goto bv
	}
	bV = bU
bw:
	aM = bV
	goto G
bt:
	bU = -2147483648
	goto bu
bv:
	bV = 0
	goto bw
bq:
	fj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c+(s+fj)+4))))
	be = 1
	cY = base.F64_convert_i32_u(fk)
	goto br
F:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(n)
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bj
	dE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	dG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dG
	Fn688(m, b+928, b+192, b+176)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dI
	goto r
bh:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b0 != -1 {
		aP = b0
		goto J
	}
	as = float64(0)
	fq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c+(fq-ac)+-4)))
	if ad < 0 {
		j = as
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if -1 < aO {
		goto bx
	}
	if ad < ac {
		j = as
		goto i
	}
	b1 = ad - ac
	if 0 <= b1 {
		b2 = b1
		goto K
	}
	j = as
i:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aP = base.I32_trunc_sat_f64_s(j)
J:
	if uint32(n) < uint32(aP) {
		goto by
	}
	cZ = float64(0)
	bh = 0
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cZ
	goto r
bg:
	a5 = float64(0)
	aB = 0
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(fn) <= uint32(n) {
		K = a5
		G = aB
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(fo) <= uint32(n) {
		K = a5
		G = aB
		goto g
	}
	fp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+(aN+fp))))
	if y == 0 {
		K = a5
		G = aB
		goto g
	}
	if 18444492273895866367 < uint64(y) {
		goto bA
	}
	K = base.F64_reinterpret_i64(y)
	G = 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = K
	goto r
bA:
	if y&4398046511104 != 0 {
		bZ = b + 928
		*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		dy = *(*int64)(unsafe.Add(a, uint32(b)+936))
		gl = *(*float64)(unsafe.Add(a, uint32(b)+928))
		K = gl
		G = dy
		goto g
	}
	K = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	G = int64(uint64(y)>>43) & 255
	goto g
K:
	j = base.F64_convert_i32_u(b2)
	goto i
bx:
	if ad < aO+ac {
		j = as
		goto i
	}
	b2 = aO
	goto K
L:
	if base.F64_lt(j, float64(0)) != 0 {
		goto bB
	}
	b3 = 2147483647
bC:
	if base.F64_ne(j, j) != 0 {
		goto bD
	}
	b4 = b3
bE:
	aP = b4
	goto J
bB:
	b3 = -2147483648
	goto bC
bD:
	b4 = 0
	goto bE
by:
	fr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(c+(n+fr)+4))))
	cZ = base.F64_convert_i32_u(fs)
	bh = 1
	goto bz
bk:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if dQ != 1 {
		goto bF
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+880))
	C = gn
bG:
	c0 = base.F64_convert_i32_s(A)
	if -1 < A {
		af = A
		goto bH
	}
	if base.F64_gt(c0, float64(0)) != 0 {
		goto bI
	}
	b7 = 0
bJ:
	af = b7
bH:
	if base.F64_ne(c0, base.F64_convert_i32_u(af)) != 0 {
		goto e
	}
	gq = *(*float64)(unsafe.Add(a, uint32(b)+912))
	b8 = c + base.I32_trunc_sat_f64_u(gq)
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if b9 != -1 {
		ci = b9
		goto bK
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dW
	ca = b + 112
	fy = 0
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	gr = *(*float64)(unsafe.Add(a, uint32(ca)))
	ag = cb + base.I32_trunc_sat_f64_u(gr)
	fz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cc = fz - ah + cb
	fA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if fA&2147483647 == 2147483646 {
		cg = fy
		goto M
	}
	at = float64(0)
	ai = *(*int32)(unsafe.Add(a, uint32(cc+-4)))
	if ai < 0 {
		v = at
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if -1 < cd {
		aS = cd
		goto N
	}
	dX = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	P = base.I32_wrap_i64(dX)
	if 83 <= P {
		goto bL
	}
	Q = 1
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if -1 < aQ {
		goto bM
	}
	if ai < ah {
		v = at
		goto j
	}
	au = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ai-ah), base.F64_convert_i32_u(Q)))
	if base.F64_gt(au, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(au, float64(2.147483648e+09)) == 0 {
		goto O
	}
	aR = base.I32_trunc_sat_f64_s(au)
bN:
	if aR < 0 {
		v = at
		goto j
	}
	aS = aR
N:
	v = base.F64_convert_i32_u(aS)
j:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto P
	}
	ch = base.I32_trunc_sat_f64_s(v)
bO:
	ci = ch
bK:
	if uint32(ci) <= uint32(af) {
		goto e
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto bP
	}
	ck = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
bQ:
	*(*uint8)(unsafe.Add(a, uint32(c+fD+af)+4)) = uint8(ck)
	goto e
bi:
	a6 = base.F64_convert_i32_s(A)
	gm = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if -1 < A {
		ae = A
		goto bR
	}
	if base.F64_gt(a6, float64(0)) != 0 {
		goto bS
	}
	b6 = 0
bT:
	ae = b6
bR:
	if 2147483646 < uint32(ae) {
		goto Q
	}
	if base.F64_ne(a6, base.F64_convert_i32_u(ae)) != 0 {
		goto Q
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dK
	Fn2059(m, base.I32_trunc_sat_f64_u(gm), ae, b+48)
	a = m.M
	goto e
bS:
	b6 = -1
	goto bT
Q:
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a6
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	dN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	dO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dL
	Fn650(m, b+928, b+96, b+80, b+64)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto e
bF:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if fw != 1 {
		goto bU
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dS
bV:
	gp = *(*float64)(unsafe.Add(a, uint32(b)+928))
	C = gp
	goto bG
bU:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dU
	Fn740(m, b+928, b+128)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto bV
bI:
	b7 = -1
	goto bJ
M:
	ch = cg
	goto bO
bL:
	if !(85 <= uint32(P)) {
		Q = 2
		goto s
	}
	if !(87 <= uint32(P)) {
		Q = 4
		goto s
	}
	if P == 90 {
		goto bW
	}
	ce = 8
bX:
	if P == 89 {
		goto bY
	}
	cf = ce
bZ:
	Q = cf
	goto s
bW:
	ce = 4
	goto bX
bY:
	cf = 2
	goto bZ
O:
	fB = Fn1972(m, au)
	a = m.M
	aR = fB
	goto bN
bM:
	if aQ*Q+ah <= ai {
		aS = aQ
		goto N
	}
	v = at
	goto j
P:
	fC = Fn1972(m, v)
	a = m.M
	cg = fC
	goto M
bP:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		cj = 0
		goto b0
	}
	c1 = float64(4.294967296e+09)
	a7 = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), c1)), C)
	if base.F64_lt(a7, float64(0)) != 0 {
		goto b1
	}
	c2 = a7
b2:
	cj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c2))
b0:
	ck = cj
	goto bQ
b1:
	c2 = base.F64_add(a7, c1)
	goto b2
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(o)
	fQ = *(*int32)(unsafe.Add(a, uint32(c+o)))
	p = fQ
	goto c
w:
	Fn1983(m, 42, 42416)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(o)
	fL = *(*int32)(unsafe.Add(a, uint32(c+o)))
	p = fL
	goto c
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(o)
	fK = *(*int32)(unsafe.Add(a, uint32(c+o)))
	p = fK
	goto c
az:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d6
	Fn740(m, b+928, b+592)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	gu = *(*float64)(unsafe.Add(a, uint32(b)+928))
	L = gu
	goto aA
aB:
	c3 = float64(0)
	c4 = base.F64_trunc(L)
	if base.F64_eq(c4, c3) != 0 {
		q = c3
		goto n
	}
	q = c4
	goto n
x:
	if base.F64_lt(q, float64(0)) != 0 {
		goto b3
	}
	cn = 2147483647
b4:
	if base.F64_ne(q, q) != 0 {
		goto b5
	}
	co = cn
b6:
	aU = co
	goto aC
b3:
	cn = -2147483648
	goto b4
b5:
	co = 0
	goto b6
aD:
	cq = aU
	goto aE
y:
	if base.F64_lt(d, float64(0)) != 0 {
		goto b7
	}
	cr = 2147483647
b8:
	if base.F64_ne(d, d) != 0 {
		goto b9
	}
	cs = cr
ca:
	ct = cs
	goto aF
b7:
	cr = -2147483648
	goto b8
b9:
	cs = 0
	goto ca
R:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eq
	goto o
k:
	en = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eo
	goto R
t:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bs
	goto k
z:
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(f)
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ei
	Fn688(m, b+928, b+576, b+560)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = em
	goto o
aJ:
	c5 = base.F64_convert_i32_s(f)
	if -1 < f {
		aj = f
		goto cb
	}
	if base.F64_gt(c5, float64(0)) != 0 {
		goto cc
	}
	cw = 0
cd:
	aj = cw
cb:
	bp = 0
	c6 = float64(0)
	if base.F64_ne(c5, base.F64_convert_i32_u(aj)) != 0 {
		ba = c6
		T = bp
		goto S
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if cx != -1 {
		aW = cx
		goto T
	}
	av = float64(0)
	fV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c+(fV-ak)+-4)))
	if al < 0 {
		k = av
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if -1 < aV {
		goto ce
	}
	if al < ak {
		k = av
		goto l
	}
	cy = al - ak
	if 0 <= cy {
		cz = cy
		goto U
	}
	k = av
l:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto V
	}
	aW = base.I32_trunc_sat_f64_s(k)
T:
	if uint32(aW) <= uint32(aj) {
		ba = c6
		T = bp
		goto S
	}
	fW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c+fW+aj)+4)))
	ba = base.F64_convert_i32_u(fX)
	T = 1
S:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = T
	ec = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ec
	goto o
aI:
	a9 = base.F64_convert_i32_s(f)
	if -1 < f {
		H = f
		goto cf
	}
	if base.F64_gt(a9, float64(0)) != 0 {
		goto cg
	}
	cu = 0
ch:
	H = cu
cf:
	if 2147483646 < uint32(H) {
		goto W
	}
	if base.F64_ne(a9, base.F64_convert_i32_u(H)) != 0 {
		goto W
	}
	fR = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(fR) <= uint32(H) {
		goto t
	}
	fS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(fS) <= uint32(H) {
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	z = *(*int64)(unsafe.Add(a, uint32(c+fT+H<<3)))
	if z == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(z) {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = z
	goto k
cg:
	cu = -1
	goto ch
W:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = a9
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d7
	Fn647(m, b+928, b+544, b+528)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eb
	goto R
ci:
	if z&4398046511104 != 0 {
		cv = b + 928
		*(*int64)(unsafe.Add(a, uint32(cv)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto k
cc:
	cw = -1
	goto cd
U:
	k = base.F64_convert_i32_u(cz)
	goto l
ce:
	if al < aV+ak {
		k = av
		goto l
	}
	cz = aV
	goto U
V:
	if base.F64_lt(k, float64(0)) != 0 {
		goto cj
	}
	cA = 2147483647
ck:
	if base.F64_ne(k, k) != 0 {
		goto cl
	}
	cB = cA
cm:
	aW = cB
	goto T
cj:
	cA = -2147483648
	goto ck
cl:
	cB = 0
	goto cm
A:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c7
	if bt != 1 {
		goto cn
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eu
co:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ey
	goto aK
cn:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ew
	Fn740(m, b+704, b+480)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto co
aN:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if eG != 1 {
		goto cp
	}
	gw = *(*float64)(unsafe.Add(a, uint32(b)+880))
	D = gw
cq:
	c8 = base.F64_convert_i32_s(B)
	if -1 < B {
		an = B
		goto cr
	}
	if base.F64_gt(c8, float64(0)) != 0 {
		goto cs
	}
	cE = 0
ct:
	an = cE
cr:
	if base.F64_ne(c8, base.F64_convert_i32_u(an)) != 0 {
		goto d
	}
	gy = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cF = c + base.I32_trunc_sat_f64_u(gy)
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cG != -1 {
		cP = cG
		goto cu
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eM
	cH = b + 448
	f4 = 0
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	gz = *(*float64)(unsafe.Add(a, uint32(cH)))
	ao = cI + base.I32_trunc_sat_f64_u(gz)
	f5 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cJ = f5 - ap + cI
	f6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if f6&2147483647 == 2147483646 {
		cN = f4
		goto X
	}
	aw = float64(0)
	aq = *(*int32)(unsafe.Add(a, uint32(cJ+-4)))
	if aq < 0 {
		w = aw
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if -1 < cK {
		aZ = cK
		goto Y
	}
	eN = *(*int64)(unsafe.Add(a, uint32(cH)+8))
	R = base.I32_wrap_i64(eN)
	if 83 <= R {
		goto cv
	}
	S = 1
u:
	aX = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if -1 < aX {
		goto cw
	}
	if aq < ap {
		w = aw
		goto m
	}
	ax = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aq-ap), base.F64_convert_i32_u(S)))
	if base.F64_gt(ax, float64(-2.147483649e+09)) == 0 {
		goto Z
	}
	if base.F64_lt(ax, float64(2.147483648e+09)) == 0 {
		goto Z
	}
	aY = base.I32_trunc_sat_f64_s(ax)
cx:
	if aY < 0 {
		w = aw
		goto m
	}
	aZ = aY
Y:
	w = base.F64_convert_i32_u(aZ)
m:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	cO = base.I32_trunc_sat_f64_s(w)
cy:
	cP = cO
cu:
	if uint32(cP) <= uint32(an) {
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto cz
	}
	cR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
cA:
	*(*uint8)(unsafe.Add(a, uint32(c+f9+an)+4)) = uint8(cR)
	goto d
aL:
	bb = base.F64_convert_i32_s(B)
	gv = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if -1 < B {
		am = B
		goto cB
	}
	if base.F64_gt(bb, float64(0)) != 0 {
		goto cC
	}
	cD = 0
cD:
	am = cD
cB:
	if 2147483646 < uint32(am) {
		goto ab
	}
	if base.F64_ne(bb, base.F64_convert_i32_u(am)) != 0 {
		goto ab
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eA
	Fn2059(m, base.I32_trunc_sat_f64_u(gv), am, b+384)
	a = m.M
	goto d
cC:
	cD = -1
	goto cD
ab:
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bb
	eB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eC = *(*int64)(unsafe.Add(a, uint32(l1)))
	eD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bu
	eE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eB
	Fn650(m, b+928, b+432, b+416, b+400)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto d
cp:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if f2 != 1 {
		goto cE
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eI
cF:
	gx = *(*float64)(unsafe.Add(a, uint32(b)+928))
	D = gx
	goto cq
cE:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eK
	Fn740(m, b+928, b+464)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto cF
cs:
	cE = -1
	goto ct
X:
	cO = cN
	goto cy
cv:
	if !(85 <= uint32(R)) {
		S = 2
		goto u
	}
	if !(87 <= uint32(R)) {
		S = 4
		goto u
	}
	if R == 90 {
		goto cG
	}
	cL = 8
cH:
	if R == 89 {
		goto cI
	}
	cM = cL
cJ:
	S = cM
	goto u
cG:
	cL = 4
	goto cH
cI:
	cM = 2
	goto cJ
Z:
	f7 = Fn1972(m, ax)
	a = m.M
	aY = f7
	goto cx
cw:
	if aX*S+ap <= aq {
		aZ = aX
		goto Y
	}
	w = aw
	goto m
aa:
	f8 = Fn1972(m, w)
	a = m.M
	cN = f8
	goto X
cz:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		cQ = 0
		goto cK
	}
	c9 = float64(4.294967296e+09)
	bc = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), c9)), D)
	if base.F64_lt(bc, float64(0)) != 0 {
		goto cL
	}
	da = bc
cM:
	cQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(da))
cK:
	cR = cQ
	goto cA
cL:
	da = base.F64_add(bc, c9)
	goto cM
aO:
	a0 = 2147483647
	goto aP
}
func Fn805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, aS, aT int64
	var du, dv, dw, dx, aU, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, aV, dM, dN, aW, d, aX, dO, dP, dQ, dR, aY, aZ, dS int64
	var dT, a0, dU, dV, a1, dW, dX, dY, dZ, d0, a2, d1, d2, d3, a3, d4 int64
	var d5, d6, d7, d8, d9, ea, ab, eb, ec, r, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, ep, eq, a4, a5, a6, a7, er, es, et, eu int64
	var a8, a9, ev, ew, ba, ex, ey, bb, ez, eA, eB, eC, eD, bc, eE, eF int64
	var ac, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, ad, eS, ae int64
	var eT, eU, eV, eW, bd, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, be, fa, fb, fc, fd, fe, ff, fg, fh, fi, bf, fj, fk, fl int64
	var bg, fm, fn, af, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, ag, fy int64
	var fz, fA, fB int64
	var fC, b, i, fD, fE, bh, fF, fG, fH, bi, bj, bk, fI, fJ, fK, fL int32
	var bl, c, j, F, fM, ah, s, bm, bn, bo, bp, G, bq, fN, fO, br int32
	var bs, t, ai, fP, bt, fQ, bu, bv, fR, bw, H, fS, aj, ak, I, bx int32
	var by, fT, J, al, K, fU, bz, u, bA, bB, fV, bC, bD, fW, bE, am int32
	var fX, fY, bF, an, bG, bH, v, bI, fZ, f0, ao, ap, aq, f1, bJ, f2 int32
	var k, f3, bK, f4, f5, f6, L, ar, f7, f8, bL, bM, bN, bO, bP, N int32
	var f9, as, at, ga, bQ, bR, gb, O, bS, gc, bT, bU, gd, bV, bW, au int32
	var bX, ge, gf, gg, bY, gh, bZ, gi, gj, gk, b0, gl, gm, b1, gn, gp int32
	var l, b2, b3, av, n, P, gq, aw, w, b4, Q, b5, gr, gs, b6, b7 int32
	var x, ax, gt, b8, gu, b9, ca, gv, cb, R, gw, ay, az, S, cc, cd int32
	var gx, T, aA, U, gy, ce, y, cf, cg, gz, ch, ci, gA, cj, aB, gB int32
	var gC, ck, aC, cl, cm, z, cn, gD, gE, aD, aE, aF, gF, co, gG, o int32
	var gH, cp, gI, gJ, gK, aG, V, gL, gM, cq, cr, cs, ct, cu, W, gN int32
	var aH, aI, gO, cv, cw, gP, X, cx, gQ, cy, cz, gR, cA, cB, aJ, cC int32
	var gS, gT, gU, cD, gV, cE, gW, gX, cF, cG, Y, gY, cH, aK, cI, gZ int32
	var A, cJ, cK, cL, g0, g1, cM, cN, g2, g3, aL, B, g4, cO, aM, cP int32
	var g5, cQ, cR, cS, g6, g7, cT, cU, g8, cV, g9, aN, ha, hb, hc, Z int32
	var hd, he, hf, hg, hh, C, g, cW, cX, hi, cY, cZ, c0, hj, c1, c2 int32
	var hk, c3, c4, hl, hm, hn, c5, ho, hp, aO, hq, hr, hs, aP, ht, hu int32
	var c6, hv, hw, hx int32
	var hy, e, hz, c7, f, hA, D, p, hB, hC, hD, c8, c9, hE, da, aQ float64
	var hF, E, q, hG, db, hH, hI, hJ, hK, dc, dd, de, df, aR, hL, aa float64
	var hM, dg float64
	h = 0
	fC = m.G0
	b = fC - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 33 {
		goto P
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	Fn656(m, b+944, b+48, b+32, b+16, b)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dq
b:
	m.G0 = b + 960
	return
P:
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ds
	if i != 9 {
		goto e
	}
	fE = *(*int32)(unsafe.Add(a, _consts[0]))
	hy = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = fE + base.I32_trunc_sat_f64_u(hy)
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+20)))
	if fF != 0 {
		goto e
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dt&4294967167 != 67 {
		goto e
	}
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aS
	aT = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aT
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aS
	fG = Fn2075(m, b+832, b+816)
	a = m.M
	if fG == 0 {
		goto e
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fH != 1 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(e, base.F64_trunc(e)) != 0 {
		goto e
	}
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(e, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto Q
	}
	if base.F64_lt(base.F64_div(float64(1), e), float64(0)) != 0 {
		goto e
	}
Q:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto n
	}
	bk = base.I32_trunc_sat_f64_s(e)
R:
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bk
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dx
	goto b
a:
	return
e:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(aU) == 7 {
		aW = aU
		goto o
	}
	if 11 < uint32(i+-80) {
		goto S
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dD
	Fn683(m, l0, b+752, b+736, b+720)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto b
n:
	if base.F64_lt(e, float64(0)) != 0 {
		goto T
	}
	bi = 2147483647
U:
	if base.F64_ne(e, e) != 0 {
		goto V
	}
	bj = bi
W:
	bk = bj
	goto R
T:
	bi = -2147483648
	goto U
V:
	bj = 0
	goto W
o:
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	bl = base.I32_trunc_sat_f64_u(c7)
	if bl == 0 {
		goto X
	}
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	j = c + bl
	F = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if F != 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = c7
	fM = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = fM * 20
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bm = ah + s
	if base.I32_wrap_i64(d) != 5 {
		goto Z
	}
	if ah < 1 {
		goto d
	}
	bn = base.I32_trunc_sat_f64_u(f)
	bo = 2147483647
	if uint32(bn) < uint32(bo) {
		goto aa
	}
	bp = bo
ab:
	G = s
ac:
	bq = c + G
	fN = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	if fN != bp {
		goto ad
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(bq+18))))
	if fO&255 == 5 {
		k = G
		goto h
	}
ad:
	br = G + 20
	if br < bm {
		G = br
		goto ac
	}
d:
	if i != 7 {
		goto ae
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a1
	dW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dW
	bX = base.I32_wrap_i64(a1)
	if bX == 7 {
		goto p
	}
	if bX != 33 {
		goto af
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dY
	Fn655(m, b+928, b+512)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
q:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d3
ag:
	r = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	ed = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ed
	if r == 0 {
		goto g
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if r != 7 {
		goto ah
	}
	if base.I32_trunc_sat_f64_u(c9) == 0 {
		goto g
	}
ah:
	b1 = base.I32_wrap_i64(r)
	if b1 == 7 {
		a4 = r
		da = c9
		goto r
	}
	if b1 != 33 {
		goto ai
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = el
	Fn656(m, b+944, b+480, b+464, b+448, b+432)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = en
	goto b
S:
	if i != 36 {
		goto s
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dH
	Fn951(m, b+848, b+800, b+784)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if fK != 0 {
		goto aj
	}
	hz = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(hz) == 0 {
		goto s
	}
aj:
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dJ
	goto b
s:
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dL
	Fn653(m, b+896, b+768)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(aV) == 7 {
		aW = aV
		goto o
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dN
	goto b
t:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fx
	hM = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = base.I32_trunc_sat_f64_u(hM)
	cW = c + g
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dg = *(*float64)(unsafe.Add(a, uint32(l3)))
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(cW)+6)))
	if hi != 0 {
		goto ak
	}
	cY = c + cX + C*20
	*(*uint8)(unsafe.Add(a, uint32(cY)+17)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(cY)+8)) = dg
al:
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto f
	}
	if g == 0 {
		goto f
	}
	hj = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[38]))
	if c1 == hj {
		goto f
	}
	c2 = int32(uint32(g) >> 4)
	if uint32(g) < uint32(c1) {
		goto am
	}
	hk = *(*int32)(unsafe.Add(a, _consts[40]))
	c3 = int32(uint32(g) >> 5)
	c4 = hk + c3&134217472 + c3&224
	fy = *(*int64)(unsafe.Add(a, uint32(c4)))
	fz = *(*int64)(unsafe.Add(a, uint32(c4)+16))
	if fy&(int64(1)<<(uint(base.I64_extend_i32_u(c2))%64))&(fz^-1) == 0 {
		goto an
	}
am:
	hl = *(*int32)(unsafe.Add(a, _consts[39]))
	hm = 1
	*(*uint8)(unsafe.Add(a, uint32(hl+int32(uint32(g)>>9)))) = uint8(hm)
an:
	hn = *(*int32)(unsafe.Add(a, _consts[7]))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(hn+c2))))
	if c5 == 7 {
		goto f
	}
	if c5 == 246 {
		goto f
	}
	ho = 7
	hp = *(*int32)(unsafe.Add(a, _consts[81]))
	aO = int32(uint32(g) >> 13)
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp+aO))))
	switch hq + -1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
f:
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fB
	goto b
g:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bf
	fj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fj
	cV = base.I32_wrap_i64(bf)
	if cV == 7 {
		goto u
	}
	if cV != 33 {
		goto aq
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fl
	Fn782(m, b+944, b+128)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(bg+-1) {
		goto ar
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+944))
	dd = float64(0)
	aa = base.F64_convert_i32_u(base.F64_gt(dc, dd) | base.F64_lt(dc, dd) ^ 1)
k:
	if base.F64_eq(aa, float64(0)) != 0 {
		goto v
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fr
	goto b
w:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e7
	g4 = *(*int32)(unsafe.Add(a, _consts[69]))
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cO = c + base.I32_trunc_sat_f64_u(hJ)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+6)))
	if aM != 0 {
		goto as
	}
	cP = cO + 12
at:
	g5 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if aM != 0 {
		goto au
	}
	cQ = 20
av:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c+g5+B*cQ+16))))
	if cR&1 == 0 {
		goto aw
	}
	hK = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cS = c + base.I32_trunc_sat_f64_u(hK)
	g6 = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(cS)+6)))
	if g7 != 0 {
		goto ax
	}
	cT = B*20 + 8
ay:
	cU = *(*int32)(unsafe.Add(a, uint32(c+cT+g6)+4))
	if cU != 0 {
		goto az
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e9
	goto b
l:
	B = aL + -1
	goto w
X:
	Fn1983(m, 42, 6328)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eU
	gY = *(*int32)(unsafe.Add(a, _consts[69]))
	hH = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cH = c + base.I32_trunc_sat_f64_u(hH)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(cH)+6)))
	if aK != 0 {
		goto aA
	}
	cI = cH + 12
aB:
	gZ = *(*int32)(unsafe.Add(a, uint32(cI)))
	A = Y + -1
	if aK != 0 {
		goto aC
	}
	cJ = 20
aD:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c+gZ+A*cJ+16))))
	if cK&1 == 0 {
		goto aE
	}
	hI = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cL = c + base.I32_trunc_sat_f64_u(hI)
	g0 = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(cL)+6)))
	if g1 != 0 {
		goto aF
	}
	cM = A*20 + 8
aG:
	cN = *(*int32)(unsafe.Add(a, uint32(c+cM+g0)+4))
	if cN != 0 {
		goto aH
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eW
	goto b
aI:
	Y = ar + 1
	goto j
x:
	if au != 0 {
		Y = au
		goto j
	}
	goto d
y:
	if base.F64_lt(p, float64(0)) != 0 {
		goto aJ
	}
	bV = 2147483647
aK:
	if base.F64_ne(p, p) != 0 {
		goto aL
	}
	bW = bV
aM:
	au = bW
	goto x
Y:
	if base.I32_wrap_i64(d) != 5 {
		goto aN
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if bK == 0 {
		goto d
	}
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[69]))
	f6 = *(*int32)(unsafe.Add(a, uint32(c+f5+F*24)+8))
	L = f6 + c + 17
	ar = f4
aO:
	f7 = *(*int32)(unsafe.Add(a, uint32(L+-5)))
	if f7 != base.I32_trunc_sat_f64_u(f) {
		goto aP
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if f8&255 == 5 {
		goto aI
	}
aP:
	bL = ar + 1
	if bK != bL {
		L = L + 12
		ar = bL
		goto aO
	}
	goto d
h:
	if k == 0 {
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-f3), float64(20)), float64(1))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto y
	}
	au = base.I32_trunc_sat_f64_s(p)
	goto x
Z:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bs&8 != 0 {
		goto aQ
	}
	if ah < 1 {
		goto d
	}
	t = s
aR:
	ai = c + t
	fP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if fP != l4 {
		goto aS
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if bt == base.I32_trunc_sat_f64_u(f) {
		k = t
		goto h
	}
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(ai+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aX
	dO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dP
	fQ = Fn2075(m, b+624, b+608)
	a = m.M
	if fQ != 0 {
		k = t
		goto h
	}
aS:
	bu = t + 20
	if bu < bm {
		t = bu
		goto aR
	}
	goto d
aa:
	bp = bn
	goto ab
aQ:
	if bs&32 == 0 {
		goto aT
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dR
	bv = b + 944
	fR = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	hA = *(*float64)(unsafe.Add(a, uint32(b+672)))
	H = bw + base.I32_trunc_sat_f64_u(hA)
	fS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aj = bw + fS
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+19)))
	I = ak & 31
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	by = int32(1) << (uint(ak) % 32)
	if by < 16 {
		J = fR
		goto z
	}
	if 15 < uint32(I) {
		goto aU
	}
	D = base.F64_convert_i32_u(int32(5) << (uint(I) % 32))
aV:
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto A
	}
	J = base.I32_trunc_sat_f64_s(D)
z:
	al = int32(int64(aj) + int64(int32(20)<<(uint(ak)%32)))
	if J == 0 {
		goto aW
	}
	base.MemoryFill(m, al, int32(0), J)
aW:
	if bx < 1 {
		goto aX
	}
	K = 0
aY:
	fU = *(*int32)(unsafe.Add(a, uint32(aj+K*20)))
	bz = fU
aZ:
	u = bz & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if by < 32769 {
		goto a0
	}
	bA = 2
	bB = al + int32(uint32(u)>>(uint(bA)%32))*20 + u<<(uint(bA)%32)&12
	fV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if fV != 0 {
		goto B
	}
	bC = K + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	am = bC
a1:
	if am != bx {
		K = am
		goto aY
	}
aX:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(bv))) = aY
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = aY
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	fY = fX & 223
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(fY)
aT:
	bF = c + s
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+19)))
	bG = int32(int64(bF) + int64(int32(20)<<(uint(an)%32)))
	bH = l4
a2:
	v = bH & int32(int64(int32(2)<<(uint(an)%32))+int64(int32(-1)))
	if int32(1)<<(uint(an)%32) < 32769 {
		goto a3
	}
	bI = 2
	fZ = *(*int32)(unsafe.Add(a, uint32(bG+int32(uint32(v)>>(uint(bI)%32))*20+v<<(uint(bI)%32)&12)))
	ao = fZ
a4:
	if ao == 0 {
		goto d
	}
	ap = s + -20 + ao*20
	aq = c + ap
	f1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if f1 != l4 {
		goto a5
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bJ == base.I32_trunc_sat_f64_u(f) {
		k = ap
		goto h
	}
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(bJ)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aZ
	dS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dT
	f2 = Fn2075(m, b+656, b+640)
	a = m.M
	if f2 != 0 {
		k = ap
		goto h
	}
a5:
	bH = v + 1
	goto a2
A:
	fT = Fn1972(m, D)
	a = m.M
	J = fT
	goto z
aU:
	D = base.F64_convert_i32_s(int32(10) << (uint(I) % 32))
	goto aV
a6:
	bE = K + 1
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(bE)
	am = bE
	goto a1
B:
	bz = u + 1
	goto aZ
a0:
	bD = al + u>>3*20 + u<<1&14
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if fW == 0 {
		goto a6
	}
	goto B
a3:
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(bG+v>>3*20+v<<1&14))))
	ao = f0
	goto a4
aN:
	if F == 1 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, _consts[69]))
	bN = F * 24
	bO = bM + bN
	bP = c + bO
	N = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+6)))
	if 11 < uint32(N) {
		goto a7
	}
	if N == 0 {
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	as = c + f9 + 8
	at = 0
a8:
	ga = *(*int32)(unsafe.Add(a, uint32(as)))
	if ga == l4 {
		goto a9
	}
	bQ = at + 1
	if N != bQ {
		as = as + 12
		at = bQ
		goto a8
	}
	goto d
C:
	gc = *(*int32)(unsafe.Add(a, uint32(c+bS+bN)+8))
	bT = c + gc + O*12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU == base.I32_trunc_sat_f64_u(f) {
		Y = O
		goto j
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(bT+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(bU)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a0
	dU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dV
	gd = Fn2075(m, b+704, b+688)
	a = m.M
	if gd == 0 {
		goto d
	}
	Y = O
	goto j
a9:
	O = at + 1
	bS = bM
	goto C
a7:
	bR = Fn1179(m, bO, N, l4)
	a = m.M
	if bR == 0 {
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, _consts[69]))
	O = bR
	bS = gb
	goto C
aJ:
	bV = -2147483648
	goto aK
aL:
	bW = 0
	goto aM
ae:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d4
	bZ = base.I32_wrap_i64(a3)
	if bZ == 7 {
		goto D
	}
	if bZ != 33 {
		goto ba
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d6
	Fn655(m, b+928, b+544)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	hC = *(*float64)(unsafe.Add(a, uint32(b)+928))
	ab = d7
	c8 = hC
bb:
	if base.I32_wrap_i64(ab) == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = c8
bc:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ec
	goto ag
p:
	hB = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bY = c + base.I32_trunc_sat_f64_u(hB)
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(bY)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d1
	gh = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_s(gh)
	goto q
af:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d0
	Fn653(m, b+944, b+496)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if gg == 7 {
		goto p
	}
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a2
	goto q
E:
	Fn1030(m, b+944, i)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto bc
D:
	hD = *(*float64)(unsafe.Add(a, uint32(b)+944))
	b0 = c + base.I32_trunc_sat_f64_u(hD)
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(b0)+5)))
	gl = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	ab = ea
	c8 = base.F64_convert_i32_s(gl)
	goto bb
ba:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d9
	Fn653(m, b+944, b+528)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if gk != 7 {
		goto E
	}
	goto D
r:
	l = base.I32_trunc_sat_f64_u(f)
	b2 = 2147483647
	if uint32(l) < uint32(b2) {
		goto bd
	}
	b3 = b2
be:
	a5 = d & 4294967295
	a6 = a4
	aQ = da
bf:
	av = base.I32_trunc_sat_f64_u(aQ)
	if av == 0 {
		goto c
	}
	n = c + av
	P = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if P != 0 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aQ
	gq = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = gq * 20
	w = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b4 = aw + w
	if a5 != 5 {
		goto bh
	}
	if aw < 1 {
		goto c
	}
	Q = w
bi:
	b5 = c + Q
	gr = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	if gr != b3 {
		goto bj
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(b5+18))))
	if gs&255 == 5 {
		o = Q
		goto i
	}
bj:
	b6 = Q + 20
	if b6 < b4 {
		Q = b6
		goto bi
	}
c:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bb
	ez = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ez
	cC = base.I32_wrap_i64(bb)
	if cC == 7 {
		goto F
	}
	if cC != 33 {
		goto bk
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eB
	Fn655(m, b+928, b+240)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
G:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eF
	ac = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ac
	cE = base.I32_wrap_i64(ac)
	if cE == 7 {
		ae = ac
		goto H
	}
	if cE != 33 {
		goto bl
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eN
	Fn656(m, b+944, b+208, b+192, b+176, b+160)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eP
	goto b
ai:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ep
	Fn653(m, b+880, b+416)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	hE = *(*float64)(unsafe.Add(a, uint32(b)+880))
	a4 = eq
	da = hE
	goto r
bd:
	b3 = l
	goto be
I:
	if aJ != 0 {
		aL = aJ
		goto l
	}
	goto c
J:
	if base.F64_lt(q, float64(0)) != 0 {
		goto bm
	}
	cA = 2147483647
bn:
	if base.F64_ne(q, q) != 0 {
		goto bo
	}
	cB = cA
bp:
	aJ = cB
	goto I
bg:
	if a5 != 5 {
		goto bq
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if cp == 0 {
		goto c
	}
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[69]))
	gK = *(*int32)(unsafe.Add(a, uint32(c+gJ+P*24)+8))
	aG = gI
	V = c + 17 + gK
br:
	gL = *(*int32)(unsafe.Add(a, uint32(V+-5)))
	if gL != l {
		goto bs
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if gM&255 == 5 {
		B = aG
		goto w
	}
bs:
	cq = aG + 1
	if cp != cq {
		aG = cq
		V = V + 12
		goto br
	}
	goto c
i:
	if o == 0 {
		goto c
	}
	gH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	q = base.F64_add(base.F64_div(base.F64_convert_i32_s(o-gH), float64(20)), float64(1))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aJ = base.I32_trunc_sat_f64_s(q)
	goto I
bh:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if b7&8 != 0 {
		goto bt
	}
	if aw < 1 {
		goto c
	}
	x = w
bu:
	ax = c + x
	gt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if gt != l4 {
		goto bv
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if b8 == l {
		o = x
		goto i
	}
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(ax+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(b8)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a7
	er = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = es
	gu = Fn2075(m, b+320, b+304)
	a = m.M
	if gu != 0 {
		o = x
		goto i
	}
bv:
	b9 = x + 20
	if b9 < b4 {
		x = b9
		goto bu
	}
	goto c
bt:
	if b7&32 == 0 {
		goto bw
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eu
	ca = b + 944
	gv = 0
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	hF = *(*float64)(unsafe.Add(a, uint32(b+368)))
	R = cb + base.I32_trunc_sat_f64_u(hF)
	gw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ay = cb + gw
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+19)))
	S = az & 31
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	cd = int32(1) << (uint(az) % 32)
	if cd < 16 {
		T = gv
		goto K
	}
	if 15 < uint32(S) {
		goto bx
	}
	E = base.F64_convert_i32_u(int32(5) << (uint(S) % 32))
by:
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto L
	}
	T = base.I32_trunc_sat_f64_s(E)
K:
	aA = int32(int64(ay) + int64(int32(20)<<(uint(az)%32)))
	if T == 0 {
		goto bz
	}
	base.MemoryFill(m, aA, int32(0), T)
bz:
	if cc < 1 {
		goto bA
	}
	U = 0
bB:
	gy = *(*int32)(unsafe.Add(a, uint32(ay+U*20)))
	ce = gy
bC:
	y = ce & int32(int64(int32(2)<<(uint(S)%32))+int64(int32(-1)))
	if cd < 32769 {
		goto bD
	}
	cf = 2
	cg = aA + int32(uint32(y)>>(uint(cf)%32))*20 + y<<(uint(cf)%32)&12
	gz = *(*int32)(unsafe.Add(a, uint32(cg)))
	if gz != 0 {
		goto M
	}
	ch = U + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	aB = ch
bE:
	if aB != cc {
		U = aB
		goto bB
	}
bA:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(ca))) = a8
	*(*int64)(unsafe.Add(a, uint32(ca)+8)) = a8
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	gC = gB & 223
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(gC)
bw:
	ck = c + w
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+19)))
	cl = int32(int64(ck) + int64(int32(20)<<(uint(aC)%32)))
	cm = l4
bF:
	z = cm & int32(int64(int32(2)<<(uint(aC)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aC)%32) < 32769 {
		goto bG
	}
	cn = 2
	gD = *(*int32)(unsafe.Add(a, uint32(cl+int32(uint32(z)>>(uint(cn)%32))*20+z<<(uint(cn)%32)&12)))
	aD = gD
bH:
	if aD == 0 {
		goto c
	}
	aE = w + -20 + aD*20
	aF = c + aE
	gF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if gF != l4 {
		goto bI
	}
	co = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if co == l {
		o = aE
		goto i
	}
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(co)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a9
	ev = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ew
	gG = Fn2075(m, b+352, b+336)
	a = m.M
	if gG != 0 {
		o = aE
		goto i
	}
bI:
	cm = z + 1
	goto bF
L:
	gx = Fn1972(m, E)
	a = m.M
	T = gx
	goto K
bx:
	E = base.F64_convert_i32_s(int32(10) << (uint(S) % 32))
	goto by
bJ:
	cj = U + 1
	*(*uint16)(unsafe.Add(a, uint32(ci))) = uint16(cj)
	aB = cj
	goto bE
M:
	ce = y + 1
	goto bC
bD:
	ci = aA + y>>3*20 + y<<1&14
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if gA == 0 {
		goto bJ
	}
	goto M
bG:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(cl+z>>3*20+z<<1&14))))
	aD = gE
	goto bH
bq:
	if P == 1 {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, _consts[69]))
	cs = P * 24
	ct = cr + cs
	cu = c + ct
	W = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+6)))
	if 11 < uint32(W) {
		goto bK
	}
	if W == 0 {
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	aH = 0
	aI = c + gN + 8
bL:
	gO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if gO == l4 {
		goto bM
	}
	cv = aH + 1
	if W != cv {
		aH = cv
		aI = aI + 12
		goto bL
	}
	goto c
N:
	gQ = *(*int32)(unsafe.Add(a, uint32(c+cx+cs)+8))
	cy = c + gQ + X*12
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz == l {
		aL = X
		goto l
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(cy+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(cz)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ba
	ex = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ey
	gR = Fn2075(m, b+400, b+384)
	a = m.M
	if gR == 0 {
		goto c
	}
	aL = X
	goto l
bM:
	X = aH + 1
	cx = cr
	goto N
bK:
	cw = Fn1179(m, ct, W, l4)
	a = m.M
	if cw == 0 {
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, _consts[69]))
	X = cw
	cx = gP
	goto N
bm:
	cA = -2147483648
	goto bn
bo:
	cB = 0
	goto bp
F:
	hG = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cD = c + base.I32_trunc_sat_f64_u(hG)
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(cD)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eE
	gV = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_s(gV)
	goto G
bk:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eD
	Fn653(m, b+944, b+224)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if gU == 7 {
		goto F
	}
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bc
	goto G
H:
	db = *(*float64)(unsafe.Add(a, uint32(b)+880))
	cF = base.I32_trunc_sat_f64_u(db)
	if cF == av {
		goto g
	}
	cG = 0
	if base.B2i32(ae == 7)&base.B2i32(cF == cG) == cG {
		a6 = ae
		aQ = db
		goto bf
	}
	goto g
bl:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eR
	Fn653(m, b+944, b+144)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ad
	eS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eS
	if ad == 0 {
		goto g
	}
	ae = ad
	goto H
aE:
	if cK&8 != 0 {
		C = A
		goto t
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e5
	goto b
aA:
	cI = c + gY + aK*24 + 8
	goto aB
aC:
	cJ = 12
	goto aD
aF:
	cM = A<<3 + A&-8 + 8
	goto aG
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(cN)
	bd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bd
	eX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e1
	Fn1291(m, b+944, b+592, b+576, b+560)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e3
	goto b
aw:
	if cR&8 != 0 {
		goto g
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fi
	goto b
as:
	cP = c + g4 + aM*24 + 8
	goto at
au:
	cQ = 12
	goto av
ax:
	cT = B<<3 + B&-8 + 8
	goto ay
az:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(cU)
	be = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = be
	fa = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fe
	Fn1291(m, b+944, b+288, b+272, b+256)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fg
	goto b
v:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fv
	hg = Fn710(m, b+80, b+64, l4, 14)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	C = hg
	goto t
u:
	hL = *(*float64)(unsafe.Add(a, uint32(b)+928))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hL))+4)))
	aa = base.F64_convert_i32_u(hf & 1)
	goto k
aq:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fp
	Fn653(m, b+928, b+96)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if he != 7 {
		goto v
	}
	goto u
ar:
	if base.B2i32(bg == 0) != 0 {
		aa = base.F64_convert_i32_u(int32(1))
		goto k
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fn
	aN = b + 112
	af = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if af != 1 {
		goto bN
	}
	de = *(*float64)(unsafe.Add(a, uint32(aN)))
	df = float64(0)
	Z = base.F64_gt(de, df) | base.F64_lt(de, df)
m:
	aa = base.F64_convert_i32_u(base.B2i32(Z == 0))
	goto k
bN:
	aR = *(*float64)(unsafe.Add(a, uint32(aN)))
	if af&-129 == 67 {
		ha = 0
		hb = *(*int32)(unsafe.Add(a, _consts[0]))
		hc = *(*int32)(unsafe.Add(a, uint32(hb+base.I32_trunc_sat_f64_u(aR))))
		Z = base.B2i32(hc != ha)
		goto m
	}
	if af == 4 {
		Z = base.F64_ne(aR, float64(0))
		goto m
	}
	Z = base.B2i32(base.I32_trunc_sat_f64_u(aR) != 0)
	goto m
ak:
	cZ = c + cX
	c0 = C << 3
	*(*float64)(unsafe.Add(a, uint32(cZ+c0+C&-8+8))) = dg
	*(*uint8)(unsafe.Add(a, uint32(cZ+C+c0&-64))) = uint8(ag)
	goto al
O:
	hx = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(hx+int32(uint32(g)>>4)))) = uint8(ho)
	goto f
ap:
	if g&8191 != 0 {
		goto f
	}
	goto O
ao:
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[82]))
	aP = hs + aO*12
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	if ht&8 == hr {
		c6 = aO
		goto bO
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	c6 = hu
bO:
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	hw = base.I32_rem_u_s(g-c6<<13, hv)
	if hw == 0 {
		goto O
	}
	goto f
	goto f
}
func Fn840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, a8, a9, c9, ba, bb, da, db, dc, dd, de, df, bc, dg, dh, di int64
	var w, dj, dk, x, bd, be, dl, dm, ar, dn, bf, y, bg, do, dp, dq int64
	var dr, bh, z, bi, ds, dt, bj, du, dv, dw, bk, dx, dy, dz, dA, as int64
	var bl, ad, bm, V, bn, bo, bp, A, bq, br, dB, dC, dD, bs, dE, dF int64
	var bt, bu, ae, bv, W, bw, bx, by, B, bz, bA, dG, dH, dI, bB, dJ int64
	var dK, bC, bD, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, C, dV, dW int64
	var dX, dY, dZ, d0, bE, d1, d2, bF, D, bG, bH, bI, bJ, bK, bL, E int64
	var bM, bN, bO, bP, bQ, bR, d3, d4, bS, at, F, bT, d5, d6, d7, d8 int64
	var d9, bU, ea, eb, bV, bW, ec, ed, ee, ef, eg, eh, ei, ej, bX, ek int64
	var el, b, bY, bZ, au, af, em, en, eo, ep, c, eq, b0, ag, b1, er int32
	var av, es, et, b2, g, b3, eu, ev, aw, b4, s, f, ax, ay, k, h int32
	var b5, ew, ex, b6, ey, ez, eA, eB, b7, az, eC, eD, eE, ah, eF, eG int32
	var e, b8, aA, eH, eI, eJ, eK, eL, eM, b9, ca, j, eN, eO, eP, cb int32
	var eQ, cc, cd, eR, ce, cf, cg, ch, ci, cj, ck, d, eS, eT, l, cl int32
	var aB, eU, eV, eW, eX, eY, eZ, e0, n, cm, aC, e1, e2, e3, e4, e5 int32
	var ai, cn, aj, e6, N, t, aD, e7, e8, e9, co, fa, G, o, cp, aE int32
	var fb, fc, fd, fe, p, cq, aF, ff, fg, fh, fi, O, aG, cr, cs, ct int32
	var cu, H, cv, cw, cx, fj, cy, X, I, cz, P, fk, fl, fm, cA, fn int32
	var cB, cC, cD, cE, ak, cF, fo, al, cG, aH, fp, cH, cI, Q, am, aI int32
	var aJ, aK, cJ, cK, fq, fr, aL, cL, fs int32
	var ft, fu, fv, i, cM, cN, cO, cP, aM, fw, R, cQ, fx, an, cR, aN float64
	var cS, aO, J, cT, aP, cU, aQ, K, fy, fz, cV, cW, cX, u, Y, cY float64
	var S, fA, fB, aR, fC, fD, aS, aT, Z, aU, aV, v, aa, cZ, c0, T float64
	var q, c1, aW, c2, c3, aX, L, aY, ab, ao, ap, ac, c4, aZ, U, a0 float64
	var c5, aq, a1, c6, c7, a2, a3, a4, a5, c8, a6, a7 float64
	_, _, _ = es, eF, eK
	r = 0
	el = m.G0
	b = el - 1056
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = r
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[4]))))
	au = bY * 12
	af = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[5])))
	em = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6])))
	if uint32(em) <= uint32(af) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[5]))) = af + bZ
	en = *(*int32)(unsafe.Add(a, _consts[7]))
	eo = 72
	*(*uint8)(unsafe.Add(a, uint32(en+int32(uint32(af)>>4)))) = uint8(eo)
	c = af
I:
	eq = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = b0 + c
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 4
	b1 = c + 16
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	base.MemoryFill(m, b0+b1, int32(0), int32(32))
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(c)
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a9
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c9
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ba
	bb = a9 & 4294967295
	if bb == ba {
		aw = 0
		goto J
	}
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = db
	Fn694(m, b+992, b+640)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dd
	av = b + 624
	es = 0
	et = m.G0
	b2 = 48
	g = et - b2
	m.G0 = g
	ft = *(*float64)(unsafe.Add(a, uint32(av)))
	de = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = de
	df = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = df
	b3 = base.I32_trunc_sat_f64_u(ft)
	Fn2059(m, b3, 4, g+16)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, _consts[13]))
	ev = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(eu - ev)
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bc
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bc
	dg = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = dg
	Fn2059(m, b3, 5, g)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, _consts[84])) = dh
	di = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, _consts[85])) = di
	m.G0 = g + b2
	fu = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aw = base.I32_trunc_sat_f64_u(fu)
J:
	b4 = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	f = s + c
	ax = s + aw
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ay = s + base.I32_trunc_sat_f64_u(fv)
	i = float64(0)
	k = b4
	h = b4
n:
	if bb != 72 {
		goto K
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if b5 <= h {
		goto o
	}
	if uint32(b5) <= uint32(h) {
		goto p
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(ew) <= uint32(h) {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	w = *(*int64)(unsafe.Add(a, uint32(s+ex+h<<3)))
	if w == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(w) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = w
q:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d4
	O = h + 1
r:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bS
	at = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = at
	if base.I32_wrap_i64(at) != 1 {
		goto M
	}
	aG = 4
	q = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_ne(q, q) != 0 {
		H = aG
		goto c
	}
	if base.F64_ne(q, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto N
	}
	if k == 3 {
		H = aG
		goto c
	}
	cr = 4
	if k == cr {
		goto O
	}
	cs = 2
P:
	H = cs
c:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	c1 = float64(0)
	if base.F64_eq(q, c1) != 0 {
		goto Q
	}
	aW = c1
R:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aW
	if base.F64_ne(q, float64(0)) != 0 {
		L = aW
		goto S
	}
	c2 = float64(1)
	c3 = float64(0)
	if base.F64_lt(base.F64_div(c2, q), c3) != 0 {
		goto T
	}
	aX = c3
U:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aX
	L = aX
S:
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto z
	}
	cx = base.I32_trunc_sat_f64_s(L)
V:
	if cx|base.B2i32(1 < H) != 0 {
		k = H
		h = O
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)))
	if fj != 0 {
		goto W
	}
	Q = 0
	a6 = i
	a7 = q
X:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = am + c
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(aJ) <= uint32(Q) {
		aL = am
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(aK) <= uint32(Q) {
		aL = am
		goto A
	}
	if uint32(aJ) < uint32(aK) {
		goto Y
	}
	cJ = aK
Z:
	cK = (cJ - Q) << 3
	if cK == 0 {
		goto aa
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	base.MemoryFill(m, am+fq+Q<<3, int32(0), cK)
aa:
	fr = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = fr
A:
	*(*int32)(unsafe.Add(a, uint32(aL+c))) = Q
	cL = 1
	if base.F64_eq(a7, float64(0)) != 0 {
		i = a6
		k = cL
		h = O
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a7
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	ek = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = ek
	Fn2067(m, b+1040, c, b)
	a = m.M
	i = a6
	k = cL
	h = O
	goto n
H:
	ep = Fn1985(m, bZ, 72)
	a = m.M
	c = ep
	goto I
a:
	return
M:
	Fn1983(m, 42, 30312)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bR
	goto q
o:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if dn != 0 {
		goto ab
	}
	if aw == 0 {
		goto ac
	}
ab:
	eF = 0
	eG = m.G0
	e = eG - 16
	m.G0 = e
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	fw = *(*float64)(unsafe.Add(a, _consts[85]))
	aA = b8 + base.I32_trunc_sat_f64_u(fw)
	eH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(eH) < 5 {
		goto ad
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if 4 < uint32(eI) {
		goto ae
	}
ad:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(e))) = bf
g:
	eK = 0
	do = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[84])) = do
	dp = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[85])) = dp
	m.G0 = e + 16
	dq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dr
	Fn841(m, b+1040, b+576)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
ac:
	switch k {
	case 0:
		goto af
	default:
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	}
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	R = base.F64_add(base.F64_convert_i32_u(eM), float64(-1))
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto B
	}
	j = base.I32_trunc_sat_f64_s(R)
aj:
	cQ = float64(0)
	if base.F64_eq(i, cQ) != 0 {
		N = j
		Z = cQ
		goto h
	}
	if j < 0 {
		an = float64(0)
		goto ak
	}
	if j == 2147483647 {
		goto al
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(eN) <= uint32(j) {
		goto am
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(j) < uint32(eO) {
		goto an
	}
am:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bh
i:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dt
ao:
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	an = fx
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = i
	cR = float64(0)
	cc = base.F64_gt(i, cR)
	if cc != 0 {
		goto ap
	}
	aN = cR
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aN
	if cc == 0 {
		J = aN
		goto ar
	}
	cS = float64(0)
	if base.F64_gt(an, cS) != 0 {
		goto as
	}
	aO = cS
at:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aO
	J = aO
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	cT = float64(0)
	cd = base.F64_lt(i, cT)
	if cd != 0 {
		goto au
	}
	aP = cT
av:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aP
	if cd == 0 {
		K = aP
		goto aw
	}
	cU = float64(0)
	if base.F64_lt(an, cU) != 0 {
		goto ax
	}
	aQ = cU
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aQ
	K = aQ
aw:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if bk != 1 {
		goto az
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cV = fy
aA:
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto C
	}
	cg = base.I32_trunc_sat_f64_s(J)
aB:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto D
	}
	cj = base.I32_trunc_sat_f64_s(K)
aC:
	if cg|base.F64_gt(base.F64_abs(cV), float64(1))|cj == 0 {
		goto aD
	}
	if base.F64_gt(i, float64(0)) == 0 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
b:
	m.G0 = b + 1056
	return
K:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dk
	Fn1126(m, b+944, b+608)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ez) < 3 {
		goto s
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(eA) <= 2 {
		goto s
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	x = *(*int64)(unsafe.Add(a, uint32(s+eB)+16))
	if x == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(x) {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = x
t:
	be = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(be+-1) {
		goto aG
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		O = h
		goto r
	}
	goto o
L:
	if w&4398046511104 != 0 {
		b6 = b + 1040
		*(*int64)(unsafe.Add(a, uint32(b6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto q
s:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bd
	goto t
aF:
	if x&4398046511104 != 0 {
		b7 = b + 912
		*(*int64)(unsafe.Add(a, uint32(b7)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto t
aG:
	if be == 0 {
		O = h
		goto r
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dm
	az = b + 592
	ar = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if ar != 1 {
		goto aH
	}
	cO = *(*float64)(unsafe.Add(a, uint32(az)))
	cP = float64(0)
	ah = base.F64_gt(cO, cP) | base.F64_lt(cO, cP)
u:
	if ah == 0 {
		O = h
		goto r
	}
	goto o
aH:
	aM = *(*float64)(unsafe.Add(a, uint32(az)))
	if ar&-129 == 67 {
		eC = 0
		eD = *(*int32)(unsafe.Add(a, _consts[0]))
		eE = *(*int32)(unsafe.Add(a, uint32(eD+base.I32_trunc_sat_f64_u(aM))))
		ah = base.B2i32(eE != eC)
		goto u
	}
	if ar == 4 {
		ah = base.F64_ne(aM, float64(0))
		goto u
	}
	ah = base.B2i32(base.I32_trunc_sat_f64_u(aM) != 0)
	goto u
ae:
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	y = *(*int64)(unsafe.Add(a, uint32(b8+eJ)+32))
	if y == 0 {
		bg = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bg
		*(*int64)(unsafe.Add(a, uint32(e))) = bg
		goto g
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = y
		goto g
	}
	if y&4398046511104 != 0 {
		Fn1964(m, e, y)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto g
ai:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = int64(-9223372036854775807 - 1)
	goto b
B:
	if base.F64_lt(R, float64(0)) != 0 {
		goto aI
	}
	b9 = 2147483647
aJ:
	if base.F64_ne(R, R) != 0 {
		goto aK
	}
	ca = b9
aL:
	j = ca
	goto aj
aI:
	b9 = -2147483648
	goto aJ
aK:
	ca = 0
	goto aL
h:
	if 0 <= N {
		goto aM
	}
	T = Z
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = T
	goto b
al:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(j)
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bj
	du = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	dw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dw
	Fn647(m, b+1008, b+560, b+544)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto ao
an:
	eP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int64)(unsafe.Add(a, uint32(s+eP+j<<3)))
	if z == 0 {
		bi = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bi
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bi
		goto i
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
		goto i
	}
	if z&4398046511104 != 0 {
		cb = b + 1040
		*(*int64)(unsafe.Add(a, uint32(cb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto i
ap:
	aN = float64(1)
	goto aq
as:
	aO = float64(1)
	goto at
au:
	aP = float64(1)
	goto av
ax:
	aQ = float64(1)
	goto ay
az:
	if base.I32_wrap_i64(bk) != 1 {
		goto aN
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dy
aO:
	fz = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	cV = fz
	goto aA
aN:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dA
	Fn740(m, b+1040, b+528)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto aO
C:
	if base.F64_lt(J, float64(0)) != 0 {
		goto aP
	}
	ce = 2147483647
aQ:
	if base.F64_ne(J, J) != 0 {
		goto aR
	}
	cf = ce
aS:
	cg = cf
	goto aB
aP:
	ce = -2147483648
	goto aQ
aR:
	cf = 0
	goto aS
D:
	if base.F64_lt(K, float64(0)) != 0 {
		goto aT
	}
	ch = 2147483647
aU:
	if base.F64_ne(K, K) != 0 {
		goto aV
	}
	ci = ch
aW:
	cj = ci
	goto aC
aT:
	ch = -2147483648
	goto aU
aV:
	ci = 0
	goto aW
aD:
	ck = -2147483648
	if j == ck {
		goto aX
	}
	d = j + -1
aY:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = i
	cW = base.F64_mul(i, float64(8.98846567431158e+307))
	cX = base.F64_mul(an, float64(0.5))
	u = base.F64_add(cW, cX)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = u
	Y = base.F64_add(u, u)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = Y
	cY = base.F64_sub(cX, base.F64_sub(u, cW))
	S = base.F64_add(cY, cY)
	if base.F64_ne(base.F64_abs(Y), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = u
	if base.F64_gt(u, float64(0)) == 0 {
		goto a0
	}
	bl = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bl
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ad
	bm = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	Fn1080(m, b+1040, b+224, b+208)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(u, fA) != 0 {
		goto j
	}
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
	bn = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	bo = 4651743426050523136
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = S
	Fn1080(m, b+1040, b+192, b+176)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(S, base.F64_neg(fB)) != 0 {
		goto j
	}
	if d < 0 {
		goto j
	}
	aR = base.F64_convert_i32_u(d)
	if base.F64_ne(aR, aR) != 0 {
		goto a1
	}
	l = b + 976
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = cl + c
	eU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(eU) <= uint32(d) {
		goto a2
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(d) < uint32(eV) {
		goto a3
	}
a2:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(l))) = bp
e:
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	dE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dF
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	eY = Fn2086(m, b+128, b+112)
	a = m.M
	if eY != -1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405311
	goto b
aE:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
aX:
	d = ck
	goto aY
aZ:
	if base.F64_ne(S, float64(0)) != 0 {
		goto a4
	}
	N = d
	Z = Y
	goto h
a0:
	bu = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bu
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ae
	bv = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	Fn1080(m, b+1040, b+352, b+336)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(u, base.F64_neg(fC)) != 0 {
		goto k
	}
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = W
	bw = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	bx = 4651743426050523136
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = S
	Fn1080(m, b+1040, b+320, b+304)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(S, fD) != 0 {
		goto k
	}
	if d < 0 {
		goto k
	}
	aS = base.F64_convert_i32_u(d)
	if base.F64_ne(aS, aS) != 0 {
		goto a5
	}
	n = b + 976
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = cm + c
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(e1) <= uint32(d) {
		goto a6
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(d) < uint32(e2) {
		goto a7
	}
a6:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(n))) = by
f:
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bB
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dK
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bB
	e5 = Fn2086(m, b+256, b+240)
	a = m.M
	if e5 != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370497
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto b
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aR
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = br
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	dD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	Fn647(m, b+976, b+160, b+144)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto e
a3:
	eW = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	A = *(*int64)(unsafe.Add(a, uint32(cl+eW+d<<3)))
	if A == 0 {
		bq = 0
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = bq
		*(*int64)(unsafe.Add(a, uint32(l))) = bq
		goto e
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l))) = A
		goto e
	}
	if A&4398046511104 != 0 {
		Fn1964(m, l, A)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aS
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bA
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bA
	dI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dI
	Fn647(m, b+976, b+288, b+272)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto f
a7:
	e3 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	B = *(*int64)(unsafe.Add(a, uint32(cm+e3+d<<3)))
	if B == 0 {
		bz = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = bz
		*(*int64)(unsafe.Add(a, uint32(n))) = bz
		goto f
	}
	if !(18444492273895866367 < uint64(B)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = B
		goto f
	}
	if B&4398046511104 != 0 {
		Fn1964(m, n, B)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto f
a4:
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = S
	ai = d + 1
	aT = base.F64_convert_i32_s(ai)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aT
	if -2 < d {
		aj = ai
		goto a8
	}
	if base.F64_gt(aT, float64(0)) != 0 {
		goto a9
	}
	cn = 0
ba:
	aj = cn
a8:
	if 2147483646 < uint32(aj) {
		goto E
	}
	if base.F64_ne(aT, base.F64_convert_i32_u(aj)) != 0 {
		goto E
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dM
	Fn2059(m, c, aj, b+464)
	a = m.M
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dO
	N = ai
	Z = Y
	goto h
a9:
	cn = -1
	goto ba
E:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dU
	Fn650(m, b+976, b+512, b+496, b+480)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	N = ai
	Z = Y
	goto h
aM:
	t = N
	aD = s + N<<3
	aU = Z
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(t)
	if 2147483646 < uint32(t) {
		goto bc
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(e7) <= uint32(t) {
		goto v
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(e8) <= uint32(t) {
		goto v
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int64)(unsafe.Add(a, uint32(aD+e9)))
	if C == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(C) {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = C
w:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d2
be:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	aV = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aV
	G = t + -1
	v = base.F64_add(aU, aV)
	aa = base.F64_sub(aV, base.F64_sub(v, aU))
	if t == 0 {
		goto bf
	}
	if base.F64_eq(aa, float64(0)) != 0 {
		t = G
		aD = aD + -8
		aU = v
		goto bb
	}
bf:
	if t+0 < 1 {
		T = v
		goto d
	}
	if base.F64_lt(aa, float64(0)) == 0 {
		goto bg
	}
	o = b + 1040
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = cp + c
	fb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(fb) <= uint32(G) {
		goto bh
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(G) < uint32(fc) {
		goto bi
	}
bh:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(o))) = bF
l:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bI
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bJ
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bH
	fe = Fn2086(m, b+416, b+400)
	a = m.M
	if fe == -1 {
		goto bj
	}
bg:
	if base.F64_gt(aa, float64(0)) == 0 {
		T = v
		goto d
	}
	p = b + 1040
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = cq + c
	ff = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(ff) <= uint32(G) {
		goto bk
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(G) < uint32(fg) {
		goto bl
	}
bk:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(p))) = bL
m:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bO
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bN
	fi = Fn2086(m, b+384, b+368)
	a = m.M
	if fi != 1 {
		T = v
		goto d
	}
bj:
	cZ = base.F64_add(aa, aa)
	c0 = base.F64_add(v, cZ)
	if base.F64_ne(cZ, base.F64_sub(c0, v)) != 0 {
		T = v
		goto d
	}
	T = c0
	goto d
v:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bE
	goto w
bc:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dY
	Fn647(m, b+1040, b+448, b+432)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d0
	goto be
bd:
	if C&4398046511104 != 0 {
		co = b + 1040
		*(*int64)(unsafe.Add(a, uint32(co)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(co))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto w
bi:
	fd = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cp+fd+G<<3)))
	if D == 0 {
		bG = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bG
		*(*int64)(unsafe.Add(a, uint32(o))) = bG
		goto l
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = D
		goto l
	}
	if D&4398046511104 != 0 {
		Fn1964(m, o, D)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto l
bl:
	fh = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cq+fh+G<<3)))
	if E == 0 {
		bM = 0
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = bM
		*(*int64)(unsafe.Add(a, uint32(p))) = bM
		goto m
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(p))) = E
		goto m
	}
	if E&4398046511104 != 0 {
		Fn1964(m, p, E)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto m
N:
	if base.F64_eq(q, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto bm
	}
	H = k
	goto c
O:
	cs = cr
	goto P
bm:
	if k == 2 {
		H = aG
		goto c
	}
	ct = 4
	if k == ct {
		goto bn
	}
	cu = 3
bo:
	H = cu
	goto c
bn:
	cu = ct
	goto bo
Q:
	aW = float64(1)
	goto R
T:
	aX = c2
	goto U
z:
	if base.F64_lt(L, float64(0)) != 0 {
		goto bp
	}
	cv = 2147483647
bq:
	if base.F64_ne(L, L) != 0 {
		goto br
	}
	cw = cv
bs:
	cx = cw
	goto V
bp:
	cv = -2147483648
	goto bq
br:
	cw = 0
	goto bs
W:
	cy = 0
	X = cy
	aY = i
	I = cy
	ab = q
	ao = float64(0)
bt:
	if -1 < X {
		P = X
		goto bu
	}
	if base.F64_gt(ao, float64(0)) != 0 {
		goto bv
	}
	cz = 0
bw:
	P = cz
bu:
	if 2147483646 < uint32(P) {
		goto F
	}
	if base.F64_ne(ao, base.F64_convert_i32_u(P)) != 0 {
		goto F
	}
	fk = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(fk) <= uint32(P) {
		goto x
	}
	fl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(fl) <= uint32(P) {
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int64)(unsafe.Add(a, uint32(s+fm+P<<3)))
	if F == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(F) {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = F
y:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eb
by:
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bV
	ap = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ac = base.F64_add(ab, ap)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ac
	c4 = base.F64_abs(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c4
	cB = base.F64_lt(c4, base.F64_abs(ap))
	if cB != 0 {
		goto bz
	}
	aZ = ab
bA:
	if cB != 0 {
		goto bB
	}
	U = ap
bC:
	if base.F64_eq(base.F64_abs(ac), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bD
	}
	a2 = aY
	a3 = ac
	a4 = base.F64_sub(U, base.F64_sub(ac, aZ))
bE:
	if base.F64_eq(a4, float64(0)) != 0 {
		al = I
		goto bF
	}
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = a4
	a5 = base.F64_convert_i32_s(I)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a5
	cD = I + 1
	if -1 < I {
		ak = I
		goto bG
	}
	if base.F64_gt(a5, float64(0)) != 0 {
		goto bH
	}
	cE = 0
bI:
	ak = cE
bG:
	if cD < I {
		goto bJ
	}
	cF = cD
bK:
	if 2147483646 < uint32(ak) {
		goto G
	}
	if base.F64_ne(a5, base.F64_convert_i32_u(ak)) != 0 {
		goto G
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	Fn2059(m, c, ak, b+16)
	a = m.M
bL:
	al = cF
bF:
	cG = X + 1
	if cG < X {
		goto bM
	}
	aH = cG
bN:
	c8 = base.F64_convert_i32_s(aH)
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(c8, base.F64_convert_i32_u(fp)) != 0 {
		X = aH
		aY = a2
		I = al
		ab = a3
		ao = c8
		goto bt
	}
	cH = 0
	if cH < al {
		goto bO
	}
	cI = cH
bP:
	Q = cI
	a6 = a2
	a7 = a3
	goto X
bv:
	cz = -1
	goto bw
x:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bU
	goto y
F:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ao
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bT
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d7
	Fn647(m, b+1040, b+96, b+80)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d9
	goto by
bx:
	if F&4398046511104 != 0 {
		cA = b + 1040
		*(*int64)(unsafe.Add(a, uint32(cA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto y
bz:
	aZ = ap
	goto bA
bB:
	U = ab
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	if base.F64_lt(ac, float64(0)) != 0 {
		goto bQ
	}
	a0 = float64(1)
bR:
	c5 = base.F64_mul(a0, float64(-8.98846567431158e+307))
	aq = base.F64_add(c5, base.F64_add(c5, aZ))
	cC = base.F64_lt(base.F64_abs(aq), base.F64_abs(U))
	if cC != 0 {
		goto bS
	}
	a1 = U
bT:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = a1
	c6 = base.F64_add(U, aq)
	if cC != 0 {
		goto bU
	}
	c7 = aq
bV:
	a2 = base.F64_add(aY, a0)
	a3 = c6
	a4 = base.F64_sub(a1, base.F64_sub(c6, c7))
	goto bE
bQ:
	a0 = float64(-1)
	goto bR
bS:
	a1 = aq
	goto bT
bU:
	c7 = U
	goto bV
bH:
	cE = -1
	goto bI
bJ:
	cF = 2147483647
	goto bK
G:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ej
	Fn650(m, b+1040, b+64, b+48, b+32)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto bL
bM:
	aH = 2147483647
	goto bN
bO:
	cI = al
	goto bP
Y:
	cJ = aJ
	goto Z
}
func Fn862(m *base.Module) int32 {
	a := m.M
	var aD, aE, b, T, c, U, e, d, V, aF, i, aG, k, aH, aI, W int32
	var X, A, aJ, Y, l, aK, aL, aM, Z, aN, aO, aP, aa, aQ, j, n int32
	var B, C, D, ab, ac, aR, aS, E, f, o, F, G, H, ad, ae, aT int32
	var aU, I, aV, J, af, ag, p, aW, aX, aY, ah, aZ, q, ai, a0, aj int32
	var a1, a2, ak, a3, a4, al, r, K, a5, a6, s, am, a7, L, a8, an int32
	var a9, ba, ao, ap, N, bb, aq, t, bc, bd, be, ar, bf, as, u, bg int32
	var bh, bi, at, bj, bk, au, g, v, O, P, Q, av, aw, bl, bm, R int32
	var ax, ay, S int32
	var w, x, bn, az, bo, aA, bp, bq, br, bs, bt int64
	var bu, bv, aB, bw, y, bx, by, bz, aC, h, bA, bB, bC, bD, z float64
	_, _, _, _, _, _, _ = aG, aM, aY, a0, a8, be, bi
	aD = 0
	aE = m.G0
	b = aE - 192
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = T + 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 72
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	bu = *(*float64)(unsafe.Add(a, _consts[88]))
	c = base.I32_trunc_sat_f64_u(bu)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(T)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	bn = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	U = b + 176
	Fn2067(m, U, c, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn2067(m, U, c, b+64)
	a = m.M
	e = Fn861(m, 9, aD)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, _consts[89]))
	aF = *(*int32)(unsafe.Add(a, _consts[90]))
	if aF <= V {
		goto c
	}
	i = V
n:
	aG = 0
	bv = *(*float64)(unsafe.Add(a, _consts[91]))
	k = d + base.I32_trunc_sat_f64_u(bv)
	aB = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(aB, float64(0)) != 0 {
		goto o
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(k+i<<1)+4)))
	W = aH
p:
	X = W & 65535
	if X == 41 {
		goto d
	}
	if X == 124 {
		goto d
	}
	A = Fn927(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, _consts[93]))
	Y = base.I32_trunc_sat_f64_u(bw)
	l = d + e*24 + Y
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aK != -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
r:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	aM = 0
	Z = *(*int32)(unsafe.Add(a, _consts[89]))
	aN = *(*int32)(unsafe.Add(a, _consts[90]))
	if Z < aN {
		i = Z
		goto n
	}
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(d+c)))
	y = base.F64_add(base.F64_convert_i32_u(aQ), float64(-2))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto e
	}
	j = base.I32_trunc_sat_f64_u(y)
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	B = n + c
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) <= uint32(j) {
		E = n
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(D) <= uint32(j) {
		E = n
		goto f
	}
	if uint32(C) < uint32(D) {
		goto s
	}
	ab = D
t:
	ac = (ab - j) << 3
	if ac == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	base.MemoryFill(m, n+aR+j<<3, int32(0), ac)
u:
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aS
f:
	*(*int32)(unsafe.Add(a, uint32(E+c))) = j
	S = e
g:
	m.G0 = b + 192
	return S
v:
	aV = 0
	J = Fn861(m, 8, aV)
	a = m.M
	af = d + J*24
	bx = *(*float64)(unsafe.Add(a, _consts[93]))
	ag = base.I32_trunc_sat_f64_u(bx)
	p = af + ag
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aW != -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
x:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = e
	aY = 0
	ah = *(*int32)(unsafe.Add(a, _consts[89]))
	aZ = *(*int32)(unsafe.Add(a, _consts[90]))
	if aZ <= ah {
		goto h
	}
	q = ah
	ai = 0
y:
	a0 = 0
	by = *(*float64)(unsafe.Add(a, _consts[91]))
	aj = d + base.I32_trunc_sat_f64_u(by)
	bz = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto z
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(aj+q<<1)+4)))
	ak = a1
A:
	if ak != 124 {
		goto h
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = q + 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(d+c)))
	aC = float64(-1)
	h = base.F64_add(base.F64_convert_i32_u(a4), aC)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	if base.F64_gt(h, aC) == a3 {
		goto i
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto i
	}
	r = base.I32_trunc_sat_f64_u(h)
B:
	K = ai + 1
	if 2147483646 < uint32(r) {
		goto j
	}
	if base.F64_ne(h, base.F64_convert_i32_u(r)) != 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(K)
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	bo = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn2059(m, c, r, b)
	a = m.M
C:
	a6 = 0
	s = Fn861(m, 9, a6)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[89]))
	a7 = *(*int32)(unsafe.Add(a, _consts[90]))
	if a7 <= am {
		goto b
	}
	L = am
D:
	a8 = 0
	bA = *(*float64)(unsafe.Add(a, _consts[91]))
	an = d + base.I32_trunc_sat_f64_u(bA)
	bB = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bB, float64(0)) != 0 {
		goto E
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(an+L<<1)+4)))
	ao = a9
F:
	ap = ao & 65535
	if ap == 41 {
		goto b
	}
	if ap == 124 {
		goto b
	}
	N = Fn927(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, _consts[93]))
	aq = base.I32_trunc_sat_f64_u(bC)
	t = d + s*24 + aq
	bc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bc != -1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = N
H:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = N
	be = 0
	ar = *(*int32)(unsafe.Add(a, _consts[89]))
	bf = *(*int32)(unsafe.Add(a, _consts[90]))
	if ar < bf {
		L = ar
		goto D
	}
b:
	bD = *(*float64)(unsafe.Add(a, _consts[93]))
	as = base.I32_trunc_sat_f64_u(bD)
	u = af + as
	bg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bg != -1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
J:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	bi = 0
	at = *(*int32)(unsafe.Add(a, _consts[89]))
	bj = *(*int32)(unsafe.Add(a, _consts[90]))
	if at < bj {
		q = at
		ai = K
		goto y
	}
h:
	bk = *(*int32)(unsafe.Add(a, uint32(d+c)))
	z = base.F64_add(base.F64_convert_i32_u(bk), float64(-2))
	if base.F64_gt(z, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto k
	}
	g = base.I32_trunc_sat_f64_u(z)
K:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	O = v + c
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(P) <= uint32(g) {
		R = v
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(Q) <= uint32(g) {
		R = v
		goto l
	}
	if uint32(P) < uint32(Q) {
		goto L
	}
	av = Q
M:
	aw = (av - g) << 3
	if aw == 0 {
		goto N
	}
	bl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	base.MemoryFill(m, v+bl+g<<3, int32(0), aw)
N:
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	R = bm
l:
	*(*int32)(unsafe.Add(a, uint32(R+c))) = g
	ax = Fn913(m, J)
	a = m.M
	if ax == -1 {
		goto O
	}
	ay = ax
P:
	S = ay
	goto g
Q:
	if base.F64_eq(aB, float64(0)) != 0 {
		goto R
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(k+i<<1)+4)))
	aa = aO
S:
	if aa == 124 {
		goto v
	}
	goto c
o:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k+i)+4)))
	W = aI
	goto p
d:
	goto Q
a:
	return 0
q:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(d+aL*24+Y)+16)) = A
	goto r
R:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k+i)+4)))
	aa = aP
	goto S
e:
	if base.F64_gt(y, float64(0)) != 0 {
		goto T
	}
	f = 0
U:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	F = o + c
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(G) <= uint32(f) {
		I = o
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(H) <= uint32(f) {
		I = o
		goto m
	}
	if uint32(G) < uint32(H) {
		goto V
	}
	ad = H
W:
	ae = (ad - f) << 3
	if ae == 0 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	base.MemoryFill(m, o+aT+f<<3, int32(0), ae)
X:
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aU
m:
	*(*int32)(unsafe.Add(a, uint32(I+c))) = f
	S = e
	goto g
s:
	ab = C
	goto t
T:
	f = -1
	goto U
V:
	ad = G
	goto W
w:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(d+aX*24+ag)+16)) = e
	goto x
z:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+q)+4)))
	ak = a2
	goto A
i:
	if base.F64_gt(h, float64(0)) != 0 {
		goto Y
	}
	al = 0
Z:
	r = al
	goto B
Y:
	al = -1
	goto Z
j:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(K)
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	bp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	bt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	Fn650(m, b+176, b+48, b+32, b+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto C
E:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(an+L)+4)))
	ao = ba
	goto F
G:
	bd = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(d+bd*24+aq)+16)) = N
	goto H
I:
	bh = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(d+bh*24+as)+16)) = s
	goto J
k:
	if base.F64_gt(z, float64(0)) != 0 {
		goto aa
	}
	au = 0
ab:
	g = au
	goto K
aa:
	au = -1
	goto ab
L:
	av = P
	goto M
O:
	ay = J
	goto P
}
func Fn927(m *base.Module) int32 {
	a := m.M
	var ef, eg, b, l, c, g, eh, ei, ej, ek, el, em, Q, ax, bg, en int32
	var bh, eo, R, ep, eq, er, es, et, eu, S, bi, bj, ev, ew, ex, ey int32
	var ez, eA, T, eB, eC, bk, eD, eE, bl, eF, bm, f, t, eG, bn, eH int32
	var eI, ay, U, az, eJ, bo, V, eK, eL, eM, W, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, bp, bq, eV, eW, eX, eY, X, eZ, e0, e1, e2, e3, e4 int32
	var e5, br, Y, e6, e7, bs, aA, aB, e8, bt, Z, e9, fa, fb, aa, fc int32
	var fd, fe, ff, fg, fh, fi, fj, bu, bv, fk, fl, fm, fn, fo, fp, aC int32
	var fq, fr, bw, bx, aD, fs, by, ab, ft, fu, fv, A, fw, fx, fy, fz int32
	var fA, fB, fC, fD, bz, bA, fE, fF, fG, fH, ac, bB, i, B, C, fI int32
	var fJ, ad, n, o, fK, fL, bC, bD, bE, bF, ae, j, bG, bH, bI, bJ int32
	var bK, aE, fM, af, fN, fO, bL, bM, fP, aF, fQ, bN, ag, fR, ah, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, bO, bP, f0, f1, f2, f3, f4, aG, f5 int32
	var f6, f7, bQ, bR, f8, f9, ga, bS, gb, gc, gd, ge, gf, gg, aH, gh int32
	var gi, gj, gk, gl, gm, gn, d, bT, bU, aI, gp, bV, p, gq, bW, ai int32
	var aJ, u, gr, gs, gt, gu, gv, gw, gx, D, bX, aK, gy, gz, bY, bZ int32
	var gA, gB, E, gC, b0, b1, b2, gD, b3, b4, b5, aL, gE, b6, q, gF int32
	var b7, aj, aM, v, gG, gH, gI, gJ, gK, gL, gM, F, b8, aN, gN, gO int32
	var b9, ca, gP, gQ, gR, cb, cc, cd, gS, ce, cf, cg, aO, gT, ch, r int32
	var gU, ci, ak, aP, w, gV, gW, gX, gY, gZ, g0, g1, G, cj, aQ, g2 int32
	var g3, ck, cl, g4, g5, g6, cm, cn, co, g7, g8, cp, g9, aR, aS, cq int32
	var x, aT, cr, ha, cs, H, ct, cu, cv, cw, cx, cy, cz, hb, cA, cB int32
	var aU, cC, cD, cE, cF, cG, aV, hc, al, am, cH, an, y, cI, aW, aX int32
	var cJ, cK, cL, hd, cM, cN, cO, cP, cQ, cR, cS, cT, I, cU, aY, aZ int32
	var he, hf, ao, a0, hg, cV, ap, a1, a2, cW, cX, cY, hh, hi, cZ, c0 int32
	var c1, c2, c3, hj, hk, c4, aq, c5, c6, a3, ar, a4, hl, hm, hn, c7 int32
	var c8, c9, da, ho, hp, db, dc, a5, dd, de, df, hq, dg, dh, hr, hs int32
	var ht, hu, di, hv, hw, hx, hy, hz, hA, k, a6, hB, hC, a7, a8, hD int32
	var hE, hF, hG, hH, hI, a9, dj, h, J, hJ, hK, ba, hL, hM, hN, as int32
	var at, hO, dk, dl, dm, dn, hP, hQ, bb, hR, do, dp, hS, hT, hU, dq int32
	var dr, ds, hV, dt, du, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var s, h7, au, h8, dv, dw, dx, bc, h9, dy, av, ia, ib, ic, K, id int32
	var ie, dz, ig, ih, dA, ii, ij, e, ik int32
	var dB, il, im, dC, dD, in, io, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5 int64
	var ip, iq, ir, is, it, iu, aw, d6, d7, bd, iv, iw, ix, iy, iz, iA float64
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, z, be, d8, d9, L, iL float64
	var iM, iN, iO, iP, N, ea, iQ, O, eb, iR, P, ec, iS, iT, iU, iV float64
	var bf, ed, ee, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8 float64
	var i9, ja, jb, jc, jd float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ef, eh, ek, ep, es, eC, eE, eG, eM, eP, eS, eV, e0, e3, e6, fb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fe, fh, fk, fm, fp, fv, fy, fB, fE, fM, fO, fR, fU, fX, f0, f6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f7, gn, gA, gB, gD, gP, gQ, gS, g4, g5, g7, g9, hc, hh, hj, hl
	_, _, _, _, _, _, _, _, _ = ho, hv, hy, hD, hG, hJ, hN, ic, ie
	ef = 0
	dB = 0
	eg = m.G0
	b = eg - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dB
	l = *(*int32)(unsafe.Add(a, _consts[94]))
	c = *(*int32)(unsafe.Add(a, _consts[89]))
	g = *(*int32)(unsafe.Add(a, _consts[90]))
	if g <= c {
		Q = -1
		goto j
	}
	ip = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(ip, float64(0)) != 0 {
		goto Q
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	iq = *(*float64)(unsafe.Add(a, _consts[91]))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(ei+base.I32_trunc_sat_f64_u(iq)+c<<1)+4)))
	Q = ej
j:
	ax = l & 144
	bg = l << 2 & 16
	switch Q + -36 {
	case 0:
		goto R
	default:
	case 4:
		goto S
	case 6, 7, 27:
		goto T
	case 10:
		goto U
	case 55:
		goto V
	case 56:
		goto W
	case 58:
		goto X
	case 87:
		goto Y
	}
	if ax == 0 {
		goto k
	}
	if Q&-33 == 93 {
		goto Z
	}
k:
	di = *(*int32)(unsafe.Add(a, _consts[90]))
	if di <= c {
		k = -1
		goto l
	}
	i0 = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(i0, float64(0)) != 0 {
		goto aa
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[0]))
	i1 = *(*float64)(unsafe.Add(a, _consts[91]))
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(hw+base.I32_trunc_sat_f64_u(i1)+c<<1)+4)))
	k = hx
l:
	a6 = 1
	*(*int32)(unsafe.Add(a, _consts[95])) = a6
	if k&-1024 != 55296 {
		h = k
		J = a6
		goto d
	}
	hB = 0
	hC = *(*int32)(unsafe.Add(a, _consts[94]))
	if hC&144 == hB {
		h = k
		J = a6
		goto d
	}
	a7 = 1
	a8 = c + a7
	if di <= a8 {
		h = k
		J = a7
		goto d
	}
	i3 = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(i3, float64(0)) != 0 {
		goto ab
	}
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[0]))
	i4 = *(*float64)(unsafe.Add(a, _consts[91]))
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(hE+base.I32_trunc_sat_f64_u(i4)+a8<<1)+4)))
	a9 = hF
ac:
	if a9&64512 != 56320 {
		h = k
		J = a7
		goto d
	}
	dj = 2
	*(*int32)(unsafe.Add(a, _consts[95])) = dj
	h = k<<10 + a9 + -56613888
	J = dj
d:
	hJ = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = J + c
	hK = m.G0
	ba = hK - 16
	m.G0 = ba
	hL = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if hL&2 != 0 {
		goto ad
	}
	hM = *(*int32)(unsafe.Add(a, _consts[0]))
	ds = hM
ae:
	hV = 0
	dt = Fn861(m, 1, hV)
	a = m.M
	i9 = *(*float64)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(ds+dt*24+base.I32_trunc_sat_f64_u(i9))+4)) = h
	du = dt
af:
	m.G0 = ba + 16
	hW = Fn925(m, du)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	e = hW
b:
	m.G0 = b + 464
	return e
Q:
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[0]))
	ir = *(*float64)(unsafe.Add(a, _consts[91]))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el+base.I32_trunc_sat_f64_u(ir)+c)+4)))
	Q = em
	goto j
m:
	d4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d4
	d5 = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d4
	Fn893(m, K, b+144)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h8 = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = T
	dv = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = dv + 1
	dw = Fn861(m, 6, h8)
	a = m.M
	dx = au + dw*24
	ja = *(*float64)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(dx+base.I32_trunc_sat_f64_u(ja))+4)) = dv
	bc = Fn862(m)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	jb = *(*float64)(unsafe.Add(a, _consts[93]))
	dy = base.I32_trunc_sat_f64_u(jb)
	av = dx + dy
	ia = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if ia != -1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bc
ah:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = bc
	ic = 0
	K = *(*int32)(unsafe.Add(a, _consts[89]))
	id = *(*int32)(unsafe.Add(a, _consts[90]))
	if id <= K {
		goto m
	}
	ie = 0
	jc = *(*float64)(unsafe.Add(a, _consts[91]))
	dz = au + base.I32_trunc_sat_f64_u(jc)
	jd = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(jd, float64(0)) != 0 {
		goto ai
	}
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(dz+K<<1)+4)))
	dA = ig
aj:
	if dA != 41 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = K + 1
	ii = Fn925(m, dw)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	e = ii
	goto b
c:
	d2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d2
	d3 = 4673795231257198592
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	Fn893(m, s, b+16)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	d0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d0
	d1 = 4673885391210676224
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d1
	*(*int64)(unsafe.Add(a, uint32(b))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d0
	Fn893(m, c, b)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dY
	dZ = 4673874396094398464
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dY
	Fn893(m, c, b+224)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dW
	dX = 4673885391210676224
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dW
	Fn893(m, c, b+208)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dU
	dV = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dU
	Fn893(m, ag, b+32)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dS
	dT = 4673817221489754112
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	Fn893(m, aE, b+48)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dQ
	dR = 4673804027350220800
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dQ
	Fn893(m, j, b+64)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dO
	dP = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dO
	Fn893(m, A, b+96)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dM
	dN = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dM
	Fn893(m, aA, b+128)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dK
	dL = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	Fn893(m, U, b+80)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if ax != 0 {
		goto al
	}
	Fn926(m, b+448)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(iZ, float64(0)) != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = c
	goto k
T:
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dI
	dJ = 4673874396094398464
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dI
	Fn893(m, c, b+192)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	gj = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = c + 1
	if l&8 == gj {
		goto ao
	}
	gk = Fn861(m, 3, 0)
	a = m.M
	gl = Fn925(m, gk)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	e = gl
	goto b
V:
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = c + 1
	if l&128 == f4 {
		goto ap
	}
	aG = Fn922(m)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
	dD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dD
	f6 = 0
	in = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = in
	f7 = 8
	io = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dC
	iP = *(*float64)(unsafe.Add(a, _consts[97]))
	dE = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	bQ = Fn2088(m, b+176, b+160)
	a = m.M
	if bQ != 2 {
		bS = bQ
		goto aq
	}
	if dE == 2 {
		goto s
	}
	if dE&4294967167 != 67 {
		goto s
	}
	bR = base.I32_trunc_sat_f64_u(iP)
	if bR == 0 {
		aH = aG
		goto f
	}
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ga = *(*int32)(unsafe.Add(a, uint32(f9+bR)))
	bS = base.B2i32(ga == f8)
aq:
	if bS != 0 {
		aH = aG
		goto f
	}
s:
	gb = Fn872(m, aG)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = Fn925(m, gb)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	e = gd
	goto b
S:
	T = c + 1
	if T < g {
		goto ar
	}
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	au = eB
	goto n
W:
	R = c + 1
	if g <= R {
		S = -1
		goto t
	}
	is = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(is, float64(0)) != 0 {
		goto as
	}
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	it = *(*float64)(unsafe.Add(a, _consts[91]))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(eq+base.I32_trunc_sat_f64_u(it)+R<<1)+4)))
	S = er
t:
	bi = l << 3 & 16
	if S == 66 {
		goto at
	}
	if S != 98 {
		goto au
	}
	bj = 2
	*(*int32)(unsafe.Add(a, _consts[89])) = c + bj
	ev = Fn861(m, 4, bi|bj)
	a = m.M
	e = ev
	goto b
R:
	bh = 1
	*(*int32)(unsafe.Add(a, _consts[89])) = c + bh
	eo = Fn861(m, 4, bg|bh)
	a = m.M
	e = eo
	goto b
X:
	*(*int32)(unsafe.Add(a, _consts[89])) = c + 1
	en = Fn861(m, 4, bg)
	a = m.M
	e = en
	goto b
as:
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[0]))
	iu = *(*float64)(unsafe.Add(a, _consts[91]))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et+base.I32_trunc_sat_f64_u(iu)+R)+4)))
	S = eu
	goto t
au:
	*(*int32)(unsafe.Add(a, _consts[89])) = R
	ex = Fn916(m)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = Fn925(m, ex)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	e = ez
	goto b
at:
	*(*int32)(unsafe.Add(a, _consts[89])) = c + 2
	ew = Fn861(m, 4, bi|3)
	a = m.M
	e = ew
	goto b
a:
	return 0
ar:
	aw = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(aw, float64(0)) != 0 {
		goto av
	}
	eC = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	d6 = *(*float64)(unsafe.Add(a, _consts[91]))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(d6)+T<<1)+4)))
	bm = eD
	f = bk
	bd = d6
aw:
	if bm != 63 {
		au = f
		goto n
	}
	t = c + 2
	eG = base.B2i32(g <= t)
	if g <= t {
		goto ax
	}
	bn = f + base.I32_trunc_sat_f64_u(bd)
	if base.F64_eq(aw, float64(0)) != 0 {
		goto ay
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(bn+t<<1)+4)))
	ay = eH
az:
	switch ay + -33 {
	case 0, 28:
		goto aA
	default:
	case 27:
		goto aB
	}
ax:
	if g <= t {
		s = c
		goto c
	}
	ac = f + base.I32_trunc_sat_f64_u(bd)
	bB = 0
	i = t
	B = bB
	C = bB
	z = float64(0)
aC:
	if base.F64_ne(aw, float64(0)) != 0 {
		goto aD
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(ac+i)+4)))
	ad = fI
aE:
	n = 8
	switch ad + -105 {
	case 0:
		bE = i
		d8 = z
		goto u
	case 1, 2, 3, 5, 6, 7, 8, 9:
		goto aF
	case 4:
		bF = i
		d9 = z
		goto v
	case 10:
		ae = i
		j = n
		L = z
		goto e
	default:
	}
	if ad == 58 {
		goto aG
	}
aF:
	if base.F64_ne(z, float64(0)) != 0 {
		s = n
		goto c
	}
	if ad != 45 {
		s = n
		goto c
	}
	o = i + 1
	if g <= o {
		s = n
		goto c
	}
	if base.F64_eq(aw, float64(0)) != 0 {
		goto aH
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(ac+o<<1)+4)))
	bC = fK
aI:
	be = float64(1)
	bD = bC & 65535
	switch bD + -105 {
	case 0:
		bE = o
		d8 = be
		goto u
	case 1, 2, 3, 5, 6, 7, 8, 9:
		s = n
		goto c
	case 4:
		bF = o
		d9 = be
		goto v
	case 10:
		ae = o
		j = n
		L = be
		goto e
	default:
	}
	if bD == 58 {
		goto aJ
	}
	s = n
	goto c
av:
	eE = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	d7 = *(*float64)(unsafe.Add(a, _consts[91]))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bl+base.I32_trunc_sat_f64_u(d7)+T)+4)))
	bm = eF
	f = bl
	bd = d7
	goto aw
ay:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bn+t)+4)))
	ay = eI
	goto az
aB:
	X = c + 3
	if g <= X {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[90]))
	if eZ <= X {
		br = -1
		goto x
	}
	iz = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(iz, float64(0)) != 0 {
		goto aK
	}
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[0]))
	iA = *(*float64)(unsafe.Add(a, _consts[91]))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(e1+base.I32_trunc_sat_f64_u(iA)+X<<1)+4)))
	Y = e2
aL:
	if Y == 61 {
		goto aM
	}
	if Y != 33 {
		goto w
	}
aM:
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = e7 + 4
	if Y == 33 {
		goto aN
	}
	bs = 2
aO:
	aA = Fn861(m, 7, bs)
	a = m.M
	aB = Fn862(m)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	iC = *(*float64)(unsafe.Add(a, _consts[93]))
	bt = base.I32_trunc_sat_f64_u(iC)
	Z = f + aA*24 + bt
	e9 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if e9 != -1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aB
aQ:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aB
	fb = 0
	aa = *(*int32)(unsafe.Add(a, _consts[89]))
	fc = *(*int32)(unsafe.Add(a, _consts[90]))
	if fc <= aa {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, _consts[90]))
	if fd <= aa {
		bu = -1
		goto y
	}
	iD = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(iD, float64(0)) != 0 {
		goto aR
	}
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[0]))
	iE = *(*float64)(unsafe.Add(a, _consts[91]))
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(ff+base.I32_trunc_sat_f64_u(iE)+aa<<1)+4)))
	bv = fg
aS:
	if bv != 41 {
		goto q
	}
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = fl + 1
	e = aA
	goto b
aA:
	*(*int32)(unsafe.Add(a, _consts[89])) = c + 3
	U = Fn861(m, 7, base.B2i32(ay == 33))
	a = m.M
	az = Fn862(m)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	iv = *(*float64)(unsafe.Add(a, _consts[93]))
	bo = base.I32_trunc_sat_f64_u(iv)
	V = f + U*24 + bo
	eK = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if eK != -1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = az
aU:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = az
	eM = 0
	W = *(*int32)(unsafe.Add(a, _consts[89]))
	eN = *(*int32)(unsafe.Add(a, _consts[90]))
	if eN <= W {
		goto r
	}
	eO = *(*int32)(unsafe.Add(a, _consts[90]))
	if eO <= W {
		bp = -1
		goto z
	}
	iw = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(iw, float64(0)) != 0 {
		goto aV
	}
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[0]))
	ix = *(*float64)(unsafe.Add(a, _consts[91]))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(eQ+base.I32_trunc_sat_f64_u(ix)+W<<1)+4)))
	bq = eR
aW:
	if bq != 41 {
		goto r
	}
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = eW + 1
	if ax != 0 {
		e = U
		goto b
	}
	eX = Fn925(m, U)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	e = eX
	goto b
aT:
	eL = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(f+eL*24+bo)+16)) = az
	goto aU
z:
	bq = bp
	goto aW
aV:
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[0]))
	iy = *(*float64)(unsafe.Add(a, _consts[91]))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT+base.I32_trunc_sat_f64_u(iy)+W)+4)))
	bp = eU
	goto z
w:
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = fn + 2
	Fn917(m, b+432)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = 0
	aC = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = aC + 1
	il = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = im
	Fn892(m, b+448, b+112, aC)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = 0
	bw = Fn861(m, 6, fr)
	a = m.M
	bx = f + bw*24
	iG = *(*float64)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_trunc_sat_f64_u(iG))+4)) = aC
	aD = Fn862(m)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	iH = *(*float64)(unsafe.Add(a, _consts[93]))
	by = base.I32_trunc_sat_f64_u(iH)
	ab = bx + by
	ft = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ft != -1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aD
aY:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = aD
	fv = 0
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	fw = *(*int32)(unsafe.Add(a, _consts[90]))
	if fw <= A {
		goto p
	}
	fx = *(*int32)(unsafe.Add(a, _consts[90]))
	if fx <= A {
		bz = -1
		goto A
	}
	iI = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(iI, float64(0)) != 0 {
		goto aZ
	}
	fy = 0
	fz = *(*int32)(unsafe.Add(a, _consts[0]))
	iJ = *(*float64)(unsafe.Add(a, _consts[91]))
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(fz+base.I32_trunc_sat_f64_u(iJ)+A<<1)+4)))
	bA = fA
a0:
	if bA != 41 {
		goto p
	}
	fE = 0
	fF = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = fF + 1
	fG = Fn925(m, bw)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	e = fG
	goto b
x:
	Y = br
	goto aL
aK:
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[0]))
	iB = *(*float64)(unsafe.Add(a, _consts[91]))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+base.I32_trunc_sat_f64_u(iB)+X)+4)))
	br = e5
	goto x
aN:
	bs = 3
	goto aO
aP:
	fa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	*(*int32)(unsafe.Add(a, uint32(f+fa*24+bt)+16)) = aB
	goto aQ
y:
	bv = bu
	goto aS
aR:
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[0]))
	iF = *(*float64)(unsafe.Add(a, _consts[91]))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi+base.I32_trunc_sat_f64_u(iF)+aa)+4)))
	bu = fj
	goto y
aX:
	fu = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	*(*int32)(unsafe.Add(a, uint32(f+fu*24+by)+16)) = aD
	goto aY
A:
	bA = bz
	goto a0
aZ:
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[0]))
	iK = *(*float64)(unsafe.Add(a, _consts[91]))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fC+base.I32_trunc_sat_f64_u(iK)+A)+4)))
	bz = fD
	goto A
B:
	if aE != 0 {
		goto C
	}
	if C != 0 {
		goto C
	}
	if B == 0 {
		goto am
	}
C:
	fM = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = bK + 1
	*(*int32)(unsafe.Add(a, _consts[94])) = (l | C) & (B ^ -1)
	af = Fn862(m)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = l
	iL = *(*float64)(unsafe.Add(a, _consts[93]))
	bL = base.I32_trunc_sat_f64_u(iL)
	bM = f + af*24 + bL
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if fP != 9 {
		ag = af
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if aF == -1 {
		ag = af
		goto D
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(f+aF*24+bL)+16))
	if fQ == -1 {
		goto a1
	}
	bN = af
a2:
	ag = bN
D:
	fR = 0
	ah = *(*int32)(unsafe.Add(a, _consts[89]))
	fS = *(*int32)(unsafe.Add(a, _consts[90]))
	if fS <= ah {
		goto o
	}
	fT = *(*int32)(unsafe.Add(a, _consts[90]))
	if fT <= ah {
		bO = -1
		goto E
	}
	iM = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(iM, float64(0)) != 0 {
		goto a3
	}
	fU = 0
	fV = *(*int32)(unsafe.Add(a, _consts[0]))
	iN = *(*float64)(unsafe.Add(a, _consts[91]))
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(fV+base.I32_trunc_sat_f64_u(iN)+ah<<1)+4)))
	bP = fW
a4:
	if bP != 41 {
		goto o
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = f1 + 1
	f2 = Fn925(m, ag)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	e = f2
	goto b
aJ:
	bK = o
	aE = 0
	goto B
aG:
	bK = i
	aE = base.F64_eq(z, float64(0))
	goto B
aD:
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(ac+i<<1)+4)))
	ad = fJ
	goto aE
e:
	if j&(B|C) != 0 {
		goto an
	}
	bG = base.F64_ne(L, float64(0))
	if bG != 0 {
		goto a5
	}
	bH = 0
a6:
	if bG != 0 {
		goto a7
	}
	bI = j
a8:
	bJ = ae + 1
	if bJ < g {
		i = bJ
		B = bH | B
		C = bI | C
		z = L
		goto aC
	}
	s = j
	goto c
v:
	ae = bF
	j = 4
	L = d9
	goto e
u:
	ae = bE
	j = 2
	L = d8
	goto e
aH:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ac+o)+4)))
	bC = fL
	goto aI
a5:
	bH = j
	goto a6
a7:
	bI = 0
	goto a8
a1:
	bN = aF
	goto a2
E:
	bP = bO
	goto a4
a3:
	fX = 0
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	iO = *(*float64)(unsafe.Add(a, _consts[91]))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+base.I32_trunc_sat_f64_u(iO)+ah)+4)))
	bO = fZ
	goto E
f:
	gh = Fn925(m, aH)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	e = gh
	goto b
ap:
	gf = Fn918(m)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	aH = gf
	goto f
ao:
	gn = 0
	d = *(*int32)(unsafe.Add(a, _consts[99]))
	bT = b + 448
	bU = (d + 1) << 3
	aI = *(*int32)(unsafe.Add(a, _consts[100]))
	if bU <= aI {
		goto a9
	}
	if aI != 0 {
		goto ba
	}
	N = float64(4096)
bb:
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto F
	}
	bV = base.I32_trunc_sat_f64_s(N)
bc:
	p = bV
bd:
	if p < bU {
		p = p << 1
		goto bd
	}
	if uint32(p) < 8193 {
		goto be
	}
	gq = Fn1985(m, p, 0)
	a = m.M
	D = gq
g:
	bX = 2147483647
	if uint32(D) < uint32(bX) {
		goto bf
	}
	aK = bX
bg:
	ea = *(*float64)(unsafe.Add(a, _consts[101]))
	if base.F64_eq(ea, float64(0)) != 0 {
		goto G
	}
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[99]))
	bY = gz << 3
	if bY == gy {
		goto G
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, bZ+aK, bZ+base.I32_trunc_sat_f64_u(ea), bY)
G:
	*(*int64)(unsafe.Add(a, _consts[102])) = 195
	gA = 0
	*(*float64)(unsafe.Add(a, _consts[101])) = base.F64_convert_i32_u(aK)
	*(*int32)(unsafe.Add(a, _consts[100])) = p
a9:
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = dF
	*(*int64)(unsafe.Add(a, uint32(bT))) = dF
	gB = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	gC = *(*int32)(unsafe.Add(a, _consts[99]))
	iQ = *(*float64)(unsafe.Add(a, _consts[101]))
	b0 = gC<<3 + base.I32_trunc_sat_f64_u(iQ)
	b1 = 2147483647
	if uint32(b0) < uint32(b1) {
		goto bh
	}
	b2 = b1
bi:
	*(*int64)(unsafe.Add(a, uint32(E+b2))) = 42949672970
	gD = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = b3 + 1
	b4 = b + 448
	b5 = (b3 + 2) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[100]))
	if b5 <= aL {
		goto bj
	}
	if aL != 0 {
		goto bk
	}
	O = float64(4096)
bl:
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto H
	}
	b6 = base.I32_trunc_sat_f64_s(O)
bm:
	q = b6
bn:
	if q < b5 {
		q = q << 1
		goto bn
	}
	if uint32(q) < 8193 {
		goto bo
	}
	gF = Fn1985(m, q, 0)
	a = m.M
	F = gF
h:
	b8 = 2147483647
	if uint32(F) < uint32(b8) {
		goto bp
	}
	aN = b8
bq:
	eb = *(*float64)(unsafe.Add(a, _consts[101]))
	if base.F64_eq(eb, float64(0)) != 0 {
		goto I
	}
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[99]))
	b9 = gO << 3
	if b9 == gN {
		goto I
	}
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ca+aN, ca+base.I32_trunc_sat_f64_u(eb), b9)
I:
	*(*int64)(unsafe.Add(a, _consts[102])) = 195
	gP = 0
	*(*float64)(unsafe.Add(a, _consts[101])) = base.F64_convert_i32_u(aN)
	*(*int32)(unsafe.Add(a, _consts[100])) = q
bj:
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(b4))) = dG
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[99]))
	iR = *(*float64)(unsafe.Add(a, _consts[101]))
	cb = gR<<3 + base.I32_trunc_sat_f64_u(iR)
	cc = 2147483647
	if uint32(cb) < uint32(cc) {
		goto br
	}
	cd = cc
bs:
	*(*int64)(unsafe.Add(a, uint32(E+cd))) = 55834574861
	gS = 0
	ce = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = ce + 1
	cf = b + 448
	cg = (ce + 2) << 3
	aO = *(*int32)(unsafe.Add(a, _consts[100]))
	if cg <= aO {
		goto bt
	}
	if aO != 0 {
		goto bu
	}
	P = float64(4096)
bv:
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto J
	}
	ch = base.I32_trunc_sat_f64_s(P)
bw:
	r = ch
bx:
	if r < cg {
		r = r << 1
		goto bx
	}
	if uint32(r) < 8193 {
		goto by
	}
	gU = Fn1985(m, r, 0)
	a = m.M
	G = gU
i:
	cj = 2147483647
	if uint32(G) < uint32(cj) {
		goto bz
	}
	aQ = cj
bA:
	ec = *(*float64)(unsafe.Add(a, _consts[101]))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto K
	}
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[99]))
	ck = g3 << 3
	if ck == g2 {
		goto K
	}
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cl+aQ, cl+base.I32_trunc_sat_f64_u(ec), ck)
K:
	*(*int64)(unsafe.Add(a, _consts[102])) = 195
	g4 = 0
	*(*float64)(unsafe.Add(a, _consts[101])) = base.F64_convert_i32_u(aQ)
	*(*int32)(unsafe.Add(a, _consts[100])) = r
bt:
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(cf)+8)) = dH
	*(*int64)(unsafe.Add(a, uint32(cf))) = dH
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[99]))
	iS = *(*float64)(unsafe.Add(a, _consts[101]))
	cm = g6<<3 + base.I32_trunc_sat_f64_u(iS)
	cn = 2147483647
	if uint32(cm) < uint32(cn) {
		goto bB
	}
	co = cn
bC:
	*(*int64)(unsafe.Add(a, uint32(E+co))) = 35360465756200
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = g8 + 1
	cp = 3 + d
	g9 = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	iT = *(*float64)(unsafe.Add(a, _consts[101]))
	aS = base.I32_trunc_sat_f64_u(iT)
	cq = aR + aS
	x = d + 1
bD:
	aT = x << 3
	cr = cq + aT
	ha = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if x <= d {
		aU = aT
		goto L
	}
	H = aT
	ct = x + -1
bE:
	cu = cq + H
	cv = *(*int32)(unsafe.Add(a, uint32(cu+-8)))
	if cv <= cs {
		aU = H
		goto L
	}
	cw = aS + H
	cx = 2147483647
	if uint32(cw) < uint32(cx) {
		goto bF
	}
	cy = cx
bG:
	cz = aR + cy
	hb = *(*int32)(unsafe.Add(a, uint32(cu+-4)))
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = hb
	*(*int32)(unsafe.Add(a, uint32(cz))) = cv
	cA = H + -8
	cB = ct + -1
	if d <= cB {
		H = cA
		ct = cB
		goto bE
	}
	aU = cA
L:
	cC = aU + aS
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto bH
	}
	cE = cD
bI:
	cF = aR + cE
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = ha
	*(*int32)(unsafe.Add(a, uint32(cF))) = cs
	cG = x + 1
	if cG < x {
		goto bJ
	}
	aV = cG
bK:
	if aV < cp {
		x = aV
		goto bD
	}
	hc = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	iU = *(*float64)(unsafe.Add(a, _consts[101]))
	am = base.I32_trunc_sat_f64_u(iU)
	cH = al + am
	an = al + (am + d<<3)
	y = d
	cI = d
bL:
	aW = y << 3
	aX = *(*int32)(unsafe.Add(a, uint32(an+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if y <= d {
		goto M
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cH+aW+-4)))
	if cK+1 < cJ {
		goto M
	}
	if aX <= cK {
		I = y
		goto N
	}
	cL = aW + -8
	hd = *(*int32)(unsafe.Add(a, uint32(cH+cL)))
	cM = cL + am
	cN = 2147483647
	if uint32(cM) < uint32(cN) {
		goto bM
	}
	cO = cN
bN:
	cP = al + cO
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cP))) = hd
	I = y
N:
	cU = cI + 1
	if cU < cp {
		an = an + 8
		y = I
		cI = cU
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = I
	aY = I - d
	aZ = 1114111
	he = 0
	hf = m.G0
	ao = hf - 16
	m.G0 = ao
	a0 = *(*int32)(unsafe.Add(a, _consts[99]))
	if aY < 1 {
		ar = he
		a4 = a0
		goto O
	}
	hg = 0
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	iV = *(*float64)(unsafe.Add(a, _consts[101]))
	ap = cV + d<<3
	a1 = d + 1
	a2 = hg
	cW = a0
	bf = iV
bO:
	cX = base.I32_trunc_sat_f64_u(bf)
	cY = *(*int32)(unsafe.Add(a, uint32(ap+cX)))
	if cY <= a2 {
		aq = cW
		ee = bf
		c5 = cX
		goto bP
	}
	Fn863(m, ao, 1)
	a = m.M
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[99]))
	ed = *(*float64)(unsafe.Add(a, _consts[101]))
	cZ = base.I32_trunc_sat_f64_u(ed)
	c0 = hi<<3 + cZ
	c1 = 2147483647
	if uint32(c0) < uint32(c1) {
		goto bQ
	}
	c2 = c1
bR:
	c3 = cV + c2
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = a2
	hj = 0
	hk = *(*int32)(unsafe.Add(a, _consts[99]))
	c4 = hk + 1
	*(*int32)(unsafe.Add(a, _consts[99])) = c4
	aq = c4
	ee = ed
	c5 = cZ
bP:
	c6 = *(*int32)(unsafe.Add(a, uint32(ap+c5+4)))
	a3 = c6 + 1
	if aZ <= c6 {
		ar = a3
		a4 = aq
		goto O
	}
	if a1 < aY+d {
		ap = ap + 8
		a1 = a1 + 1
		a2 = a3
		cW = aq
		bf = ee
		goto bO
	}
	ar = a3
	a4 = aq
O:
	if aZ < ar {
		dc = a4
		goto bS
	}
	Fn863(m, ao, 1)
	a = m.M
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[0]))
	hn = *(*int32)(unsafe.Add(a, _consts[99]))
	iW = *(*float64)(unsafe.Add(a, _consts[101]))
	c7 = hn<<3 + base.I32_trunc_sat_f64_u(iW)
	c8 = 2147483647
	if uint32(c7) < uint32(c8) {
		goto bT
	}
	c9 = c8
bU:
	da = hm + c9
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(da))) = ar
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[99]))
	db = hp + 1
	*(*int32)(unsafe.Add(a, _consts[99])) = db
	dc = db
bS:
	m.G0 = ao + 16
	a5 = dc - a0
	dd = a5 << 3
	if dd == 0 {
		goto bV
	}
	iX = *(*float64)(unsafe.Add(a, _consts[101]))
	de = E + base.I32_trunc_sat_f64_u(iX)
	df = 3
	base.MemoryCopy(m, de+d<<(uint(df)%32), de+(aY+d)<<(uint(df)%32), dd)
bV:
	hq = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = a5 + d
	dg = Fn861(m, 2, hq)
	a = m.M
	iY = *(*float64)(unsafe.Add(a, _consts[93]))
	dh = E + dg*24 + base.I32_trunc_sat_f64_u(iY)
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = d
	hr = Fn925(m, dg)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	e = hr
	goto b
F:
	gp = Fn1972(m, N)
	a = m.M
	bV = gp
	goto bc
ba:
	N = base.F64_convert_i32_s(aI)
	goto bb
be:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[80]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[4]))))
	aJ = bW * 12
	u = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5])))
	gr = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
	if uint32(gr) <= uint32(u) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5]))) = u + ai
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[7]))
	gu = 254
	*(*uint8)(unsafe.Add(a, uint32(gt+int32(uint32(u)>>4)))) = uint8(gu)
	if ai == gs {
		D = u
		goto g
	}
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gw+u, gv, ai)
	D = u
	goto g
bW:
	gx = Fn1985(m, ai, 0)
	a = m.M
	D = gx
	goto g
bf:
	aK = D
	goto bg
bh:
	b2 = b0
	goto bi
H:
	gE = Fn1972(m, O)
	a = m.M
	b6 = gE
	goto bm
bk:
	O = base.F64_convert_i32_s(aL)
	goto bl
bo:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[80]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<1)+uint32(_consts[4]))))
	aM = b7 * 12
	v = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[5])))
	gG = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[6])))
	if uint32(gG) <= uint32(v) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[5]))) = v + aj
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[7]))
	gJ = 254
	*(*uint8)(unsafe.Add(a, uint32(gI+int32(uint32(v)>>4)))) = uint8(gJ)
	if aj == gH {
		F = v
		goto h
	}
	gK = 0
	gL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gL+v, gK, aj)
	F = v
	goto h
bX:
	gM = Fn1985(m, aj, 0)
	a = m.M
	F = gM
	goto h
bp:
	aN = F
	goto bq
br:
	cd = cb
	goto bs
J:
	gT = Fn1972(m, P)
	a = m.M
	ch = gT
	goto bw
bu:
	P = base.F64_convert_i32_s(aO)
	goto bv
by:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[80]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[4]))))
	aP = ci * 12
	w = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
	gV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6])))
	if uint32(gV) <= uint32(w) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5]))) = w + ak
	gW = 0
	gX = *(*int32)(unsafe.Add(a, _consts[7]))
	gY = 254
	*(*uint8)(unsafe.Add(a, uint32(gX+int32(uint32(w)>>4)))) = uint8(gY)
	if ak == gW {
		G = w
		goto i
	}
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g0+w, gZ, ak)
	G = w
	goto i
bY:
	g1 = Fn1985(m, ak, 0)
	a = m.M
	G = g1
	goto i
bz:
	aQ = G
	goto bA
bB:
	co = cm
	goto bC
bF:
	cy = cw
	goto bG
bH:
	cE = cC
	goto bI
bJ:
	aV = 2147483647
	goto bK
M:
	cQ = aW + am
	cR = 2147483647
	if uint32(cQ) < uint32(cR) {
		goto bZ
	}
	cS = cR
b0:
	cT = al + cS
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cT))) = cJ
	I = y + 1
	goto N
bM:
	cO = cM
	goto bN
bZ:
	cS = cQ
	goto b0
bQ:
	c2 = c0
	goto bR
bT:
	c9 = c7
	goto bU
aa:
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[0]))
	i2 = *(*float64)(unsafe.Add(a, _consts[91]))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz+base.I32_trunc_sat_f64_u(i2)+c)+4)))
	k = hA
	goto l
ab:
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[0]))
	i5 = *(*float64)(unsafe.Add(a, _consts[91]))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH+base.I32_trunc_sat_f64_u(i5)+a8)+4)))
	a9 = hI
	goto ac
ad:
	hN = 0
	as = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn863(m, ba, 1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	hO = *(*int32)(unsafe.Add(a, _consts[99]))
	i6 = *(*float64)(unsafe.Add(a, _consts[101]))
	dk = hO<<3 + base.I32_trunc_sat_f64_u(i6)
	dl = 2147483647
	if uint32(dk) < uint32(dl) {
		goto b1
	}
	dm = dl
b2:
	dn = at + dm
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(dn))) = h
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[99]))
	bb = 1
	*(*int32)(unsafe.Add(a, _consts[99])) = hQ + bb
	hR = *(*int32)(unsafe.Add(a, _consts[94]))
	do = Fn897(m, as, bb, base.B2i32(hR&144 == hP))
	a = m.M
	if bb < do {
		goto P
	}
	i7 = *(*float64)(unsafe.Add(a, _consts[101]))
	dp = at + base.I32_trunc_sat_f64_u(i7) + as<<3
	hS = *(*int32)(unsafe.Add(a, uint32(dp)))
	if hS != h {
		goto P
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if hT == h {
		goto b3
	}
P:
	hU = 0
	dq = Fn861(m, 2, hU)
	a = m.M
	i8 = *(*float64)(unsafe.Add(a, _consts[93]))
	dr = at + dq*24 + base.I32_trunc_sat_f64_u(i8)
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = as
	du = dq
	goto af
b1:
	dm = dk
	goto b2
b3:
	*(*int32)(unsafe.Add(a, _consts[99])) = as
	ds = at
	goto ae
ag:
	ib = *(*int32)(unsafe.Add(a, uint32(av)+20))
	*(*int32)(unsafe.Add(a, uint32(au+ib*24+dy)+16)) = bc
	goto ah
ai:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(dz+K)+4)))
	dA = ih
	goto aj
}
func Fn1119(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
