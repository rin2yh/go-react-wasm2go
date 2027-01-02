package p148

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p147"
	"unsafe"
)

func Fn2892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cF, b, cG, cH, cI, aG, c, o, cJ, p, ae, cK, aH, aI, aJ, cL int32
	var cM, aK, d, cN, q, af, cO, aL, aM, aN, cP, cQ, cR, r, ag, cS int32
	var aO, aP, aQ, cT, cU, cV, s, ah, cW, aR, aS, aT, cX, cY, cZ, t int32
	var ai, c0, aU, aV, aW, c1, c2, c3, u, aj, c4, aX, aY, aZ, c5, c6 int32
	var v, a0, c7, w, ak, c8, a1, a2, a3, c9, da, db, x, al, dc, a4 int32
	var a5, a6, dd, de, y, a7, df, z, am, dg, a8, a9, ba, dh, di, dj int32
	var A, an, dk, bb, bc, bd, dl, dm, dn, B, ao, do, be, bf, bg, dp int32
	var dq, bh, i, dr, bi, ds, dt, du, C, ap, dv, bj, bk, bl, bm, dw int32
	var D, bn, dx, E, aq, dy, bo, bp, bq, dz, dA, br, F, dB, G, ar int32
	var dC, bs, bt, bu, dD, dE, H, bv, dF, I, as, dG, bw, bx, by, dH int32
	var dI, bz, J, dJ, K, at, dK, bA, bB, bC, dL, dM, bD, L, dN, N int32
	var au, dO, bE, bF, bG, dP, dQ, bH, j, dR, O, av, dS, bI, bJ, bK int32
	var dT, bL, dU, bM, P, dV, Q, aw, dW, bN, bO, bP, dX, dY, bQ, R int32
	var dZ, S, ax, d0, bR, bS, bT, d1, d2, bU, k, d3, T, ay, d4, bV int32
	var bW, bX, d5, d6, bY, l, d7, U, az, d8, bZ, b0, b1, d9, ea, b2 int32
	var aA, eb, b3, ec, b4, ed, V, aB, ee, b5, b6, b7, ef, eg, b8, n int32
	var eh, W, aC, ei, b9, ca, cb, ej, ek, el, em, X, aD, en, cc, cd int32
	var ce, cf, eo, cg, Y, ep, Z, aE, eq, ch, ci, cj, er, es, et, eu int32
	var g, ck, ev, ew, e, ex, ey, ez, eA, eB, cl, eC, eD, eE, eF, aa int64
	var eG, eH, eI, eJ, ab, eK, eL, eM, eN, ac, eO, eP, eQ, eR, ad, eS int64
	var eT, eU, eV, cm, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, cn, co int64
	var fm, fn, fo, cp, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA int64
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, cq int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, cr int64
	var f5, f6, f7, f8, f9, cs, ga, gb, gc, gd, ge, ct, gf, gg, gh, gi int64
	var gj, gk, gl, cu, gm, gn, gp, gq, gr, cv, cw, h, cx, aF, gs, gt int64
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int64
	var cy, cz, gE, f, cA, cB, gF, gG, cC, gH, cD, gI, gJ, gK, gL, gM float64
	var gN, gO, gP, cE, gQ, gR, gS float64
	cF = m.G0
	b = cF - 3168
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cG-(b+1072)) < 131073 {
		goto b
	}
	Fn8678(m, b+1072)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ck+-1) {
		goto H
	}
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto c
	}
d:
	Fn10017(m, 42, 263704)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(e) == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4647714815446351872
	aG = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	gE = *(*float64)(unsafe.Add(a, uint32(l3)))
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ex == 7 {
		goto J
	}
	o = aG
K:
	if o == 0 {
		p = aG
		goto L
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cJ
L:
	if p == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[2])))
	if int32(uint32(ae)>>16) != p {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aH = c + cK
	aI = ae & 65535
	aJ = aI << 3
	*(*int64)(unsafe.Add(a, uint32(aH+aJ+ae&65528)+8)) = 4647714815446351872
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))) = uint8(cL)
M:
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = f
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e
	aK = 0
	if e == 7 {
		goto N
	}
	d = aK
O:
	if d == 0 {
		q = aK
		goto P
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	q = cN
P:
	if q == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[3])))
	if int32(uint32(af)>>16) != q {
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aL = c + cO
	aM = af & 65535
	aN = aM << 3
	*(*int64)(unsafe.Add(a, uint32(aL+aN+af&65528)+8)) = 0
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))) = uint8(cP)
Q:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aa
	if d != 0 {
		goto R
	}
	r = 0
S:
	if r == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[4])))
	if int32(uint32(ag)>>16) != r {
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aO = c + cS
	aP = ag & 65535
	aQ = aP << 3
	*(*int64)(unsafe.Add(a, uint32(aO+aQ+ag&65528)+8)) = 0
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))) = uint8(cT)
T:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ab
	if d != 0 {
		goto U
	}
	s = 0
V:
	if s == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[5])))
	if int32(uint32(ah)>>16) != s {
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aR = c + cW
	aS = ah & 65535
	aT = aS << 3
	*(*int64)(unsafe.Add(a, uint32(aR+aT+ah&65528)+8)) = 0
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))) = uint8(cX)
W:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ac
	if d != 0 {
		goto X
	}
	t = 0
Y:
	if t == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[6])))
	if int32(uint32(ai)>>16) != t {
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aU = c + c0
	aV = ai & 65535
	aW = aV << 3
	*(*int64)(unsafe.Add(a, uint32(aU+aW+ai&65528)+8)) = 0
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))) = uint8(c1)
Z:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ad
	if d != 0 {
		goto aa
	}
	u = 0
ab:
	if u == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[7])))
	if int32(uint32(aj)>>16) != u {
		goto j
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aX = c + c4
	aY = aj & 65535
	aZ = aY << 3
	*(*int64)(unsafe.Add(a, uint32(aX+aZ+aj&65528)+8)) = 0
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))) = uint8(c5)
ac:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cm
	v = 0
	a0 = Fn10106(m, v, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+a0))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 72
	cA = base.F64_convert_i32_u(a0)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = f
	if d == v {
		w = v
		goto ad
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = c7
ad:
	if w == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[8])))
	if int32(uint32(ak)>>16) != w {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	a1 = c + c8
	a2 = ak & 65535
	a3 = a2 << 3
	*(*float64)(unsafe.Add(a, uint32(a1+a3+ak&65528)+8)) = cA
	c9 = 72
	*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))) = uint8(c9)
	Fn10056(m, d)
	a = m.M
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = -4616189618054758400
	if d != 0 {
		goto af
	}
	x = 0
ag:
	if x == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[9])))
	if int32(uint32(al)>>16) != x {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	a4 = c + dc
	a5 = al & 65535
	a6 = a5 << 3
	*(*int64)(unsafe.Add(a, uint32(a4+a6+al&65528)+8)) = -4616189618054758400
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))) = uint8(dd)
ah:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e5
	y = 0
	a7 = Fn10106(m, y, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+a7))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 72
	cB = base.F64_convert_i32_u(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = f
	if d == y {
		z = y
		goto ai
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	z = df
ai:
	if z == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[10])))
	if int32(uint32(am)>>16) != z {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	a8 = c + dg
	a9 = am & 65535
	ba = a9 << 3
	*(*float64)(unsafe.Add(a, uint32(a8+ba+am&65528)+8)) = cB
	dh = 72
	*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))) = uint8(dh)
	Fn10056(m, d)
	a = m.M
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = -4616189618054758400
	if d != 0 {
		goto ak
	}
	A = 0
al:
	if A == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[11])))
	if int32(uint32(an)>>16) != A {
		goto n
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bb = c + dk
	bc = an & 65535
	bd = bc << 3
	*(*int64)(unsafe.Add(a, uint32(bb+bd+an&65528)+8)) = -4616189618054758400
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))) = uint8(dl)
am:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = -4616189618054758400
	if d != 0 {
		goto an
	}
	B = 0
ao:
	if B == 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[12])))
	if int32(uint32(ao)>>16) != B {
		goto o
	}
	do = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	be = c + do
	bf = ao & 65535
	bg = bf << 3
	*(*int64)(unsafe.Add(a, uint32(be+bg+ao&65528)+8)) = -4616189618054758400
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))) = uint8(dp)
ap:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fl
	bh = 2
	Fn9120(m, b+1056, bh)
	a = m.M
	gF = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	i = c + base.I32_trunc_sat_f64_u(gF)
	dr = 1793
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(dr)
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cn
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cn
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if bi != 0 {
		goto aq
	}
	ds = Fn10115(m, 263184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(ds)
	co = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = co
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fo
	Fn9394(m, b+3152, b+576, 2210568, b+560)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = f
	if d != 0 {
		goto as
	}
	C = 0
at:
	if C == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[14])))
	if int32(uint32(ap)>>16) != C {
		goto p
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	dv = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bj = c + dv
	bk = ap & 65535
	bl = 3
	bm = bk << (uint(bl) % 32)
	gG = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(bj+bm+ap&65528)+8)) = gG
	*(*uint8)(unsafe.Add(a, uint32(bj+bk+bm&524224))) = uint8(cp)
	if uint32(base.I32_wrap_i64(cp)) < uint32(bl) {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	D = 0
	bn = Fn10106(m, D, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bn))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 72
	cC = base.F64_convert_i32_u(bn)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = f
	if d == D {
		E = D
		goto au
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	E = dx
au:
	if E == 0 {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[15])))
	if int32(uint32(aq)>>16) != E {
		goto r
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bo = c + dy
	bp = aq & 65535
	bq = bp << 3
	*(*float64)(unsafe.Add(a, uint32(bo+bq+aq&65528)+8)) = cC
	dz = 72
	*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))) = uint8(dz)
	Fn10056(m, d)
	a = m.M
av:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	br = 0
	gH = *(*float64)(unsafe.Add(a, uint32(l3)))
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fx == 7 {
		goto aw
	}
	F = br
ax:
	if F == 0 {
		G = br
		goto ay
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = dB
ay:
	if G == 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[16])))
	if int32(uint32(ar)>>16) != G {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bs = c + dC
	bt = ar & 65535
	bu = bt << 3
	*(*int64)(unsafe.Add(a, uint32(bs+bu+ar&65528)+8)) = 0
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))) = uint8(dD)
az:
	H = 0
	bv = Fn10106(m, H, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bv))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 72
	cD = base.F64_convert_i32_u(bv)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = f
	if d == H {
		I = H
		goto aA
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	I = dF
aA:
	if I == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[17])))
	if int32(uint32(as)>>16) != I {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bw = c + dG
	bx = as & 65535
	by = bx << 3
	*(*float64)(unsafe.Add(a, uint32(bw+by+as&65528)+8)) = cD
	dH = 72
	*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))) = uint8(dH)
	Fn10056(m, d)
	a = m.M
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	bz = 0
	gI = *(*float64)(unsafe.Add(a, uint32(l3)))
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fG == 7 {
		goto aC
	}
	J = bz
aD:
	if J == 0 {
		K = bz
		goto aE
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = dJ
aE:
	if K == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[18])))
	if int32(uint32(at)>>16) != K {
		goto u
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bA = c + dK
	bB = at & 65535
	bC = bB << 3
	*(*int64)(unsafe.Add(a, uint32(bA+bC+at&65528)+8)) = 0
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))) = uint8(dL)
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4639165013028765696
	bD = 0
	gJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fL == 7 {
		goto aG
	}
	L = bD
aH:
	if L == 0 {
		N = bD
		goto aI
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = dN
aI:
	if N == 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[19])))
	if int32(uint32(au)>>16) != N {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bE = c + dO
	bF = au & 65535
	bG = bF << 3
	*(*int64)(unsafe.Add(a, uint32(bE+bG+au&65528)+8)) = 4639165013028765696
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(bE+bF+bG&524224))) = uint8(dP)
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	cq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cq
	bH = 0
	gK = *(*float64)(unsafe.Add(a, uint32(l3)))
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fQ == cq {
		goto aK
	}
	j = bH
aL:
	if j == 0 {
		O = bH
		goto aM
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	O = dR
aM:
	if O == 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[20])))
	if int32(uint32(av)>>16) != O {
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	bI = c + dS
	bJ = av & 65535
	bK = bJ << 3
	*(*int64)(unsafe.Add(a, uint32(bI+bK+av&65528)+8)) = 0
	dT = 7
	*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))) = uint8(dT)
	Fn10056(m, j)
	a = m.M
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	bM = 0
	gL = *(*float64)(unsafe.Add(a, uint32(l3)))
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fV == 7 {
		goto aO
	}
	P = bM
aP:
	if P == 0 {
		Q = bM
		goto aQ
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = dV
aQ:
	if Q == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[21])))
	if int32(uint32(aw)>>16) != Q {
		goto x
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bN = c + dW
	bO = aw & 65535
	bP = bO << 3
	*(*int64)(unsafe.Add(a, uint32(bN+bP+aw&65528)+8)) = 0
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))) = uint8(dX)
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	bQ = 0
	gM = *(*float64)(unsafe.Add(a, uint32(l3)))
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f0 == 7 {
		goto aS
	}
	R = bQ
aT:
	if R == 0 {
		S = bQ
		goto aU
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = dZ
aU:
	if S == 0 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[22])))
	if int32(uint32(ax)>>16) != S {
		goto y
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	bR = c + d0
	bS = ax & 65535
	bT = bS << 3
	*(*int64)(unsafe.Add(a, uint32(bR+bT+ax&65528)+8)) = 0
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))) = uint8(d1)
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	cr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cr
	bU = 0
	gN = *(*float64)(unsafe.Add(a, uint32(l3)))
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f5 == cr {
		goto aW
	}
	k = bU
aX:
	if k == 0 {
		T = bU
		goto aY
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	T = d3
aY:
	if T == 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[23])))
	if int32(uint32(ay)>>16) != T {
		goto z
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	bV = c + d4
	bW = ay & 65535
	bX = bW << 3
	*(*int64)(unsafe.Add(a, uint32(bV+bX+ay&65528)+8)) = 0
	d5 = 7
	*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))) = uint8(d5)
	Fn10056(m, k)
	a = m.M
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	cs = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cs
	bY = 0
	gO = *(*float64)(unsafe.Add(a, uint32(l3)))
	ga = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ga == cs {
		goto a0
	}
	l = bY
a1:
	if l == 0 {
		U = bY
		goto a2
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	U = d7
a2:
	if U == 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[24])))
	if int32(uint32(az)>>16) != U {
		goto A
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bZ = c + d8
	b0 = az & 65535
	b1 = b0 << 3
	*(*int64)(unsafe.Add(a, uint32(bZ+b1+az&65528)+8)) = 0
	d9 = 7
	*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b1&524224))) = uint8(d9)
	Fn10056(m, l)
	a = m.M
a3:
	b2 = 0
	aA = Fn10106(m, b2, 2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	eb = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	b3 = c + eb
	gP = *(*float64)(unsafe.Add(a, uint32(b3)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = gP
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(b3)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ct
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gf
	Fn10157(m, b+1024, b+192, 245976, 2996808)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gh
	b4 = 0
	Fn10112(m, aA, b4, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aA))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 72
	cE = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = cE
	if d == b4 {
		V = b2
		goto a4
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	V = ed
a4:
	if V == 0 {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[25])))
	if int32(uint32(aB)>>16) != V {
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	b5 = c + ee
	b6 = aB & 65535
	b7 = b6 << 3
	*(*float64)(unsafe.Add(a, uint32(b5+b7+aB&65528)+8)) = cE
	ef = 72
	*(*uint8)(unsafe.Add(a, uint32(b5+b6+b7&524224))) = uint8(ef)
	Fn10056(m, d)
	a = m.M
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	cu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cu
	b8 = 0
	gQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gm == cu {
		goto a6
	}
	n = b8
a7:
	if n == 0 {
		W = b8
		goto a8
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	W = eh
a8:
	if W == 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[26])))
	if int32(uint32(aC)>>16) != W {
		goto C
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	b9 = c + ei
	ca = aC & 65535
	cb = ca << 3
	*(*int64)(unsafe.Add(a, uint32(b9+cb+aC&65528)+8)) = 0
	ej = 7
	*(*uint8)(unsafe.Add(a, uint32(b9+ca+cb&524224))) = uint8(ej)
	Fn10056(m, n)
	a = m.M
a9:
	cv = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cv
	cw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cw
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h
	cx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	Fn9121(m, b+3152, b+96, b+80, b+64)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aF
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = f
	if d != 0 {
		goto ba
	}
	X = 0
bb:
	if X == 0 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[27])))
	if int32(uint32(aD)>>16) != X {
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cc = c + en
	cd = aD & 65535
	ce = 3
	cf = cd << (uint(ce) % 32)
	gR = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(cc+cf+aD&65528)+8)) = gR
	*(*uint8)(unsafe.Add(a, uint32(cc+cd+cf&524224))) = uint8(aF)
	if uint32(base.I32_wrap_i64(aF)) < uint32(ce) {
		goto E
	}
	Fn10056(m, d)
	a = m.M
E:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	cg = 0
	gS = *(*float64)(unsafe.Add(a, uint32(l3)))
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gx == 7 {
		goto bc
	}
	Y = cg
bd:
	if Y == 0 {
		Z = cg
		goto be
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = ep
be:
	if Z == 0 {
		goto F
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[28])))
	if int32(uint32(aE)>>16) != Z {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	ch = c + eq
	ci = aE & 65535
	cj = ci << 3
	*(*int64)(unsafe.Add(a, uint32(ch+cj+aE&65528)+8)) = 0
	er = 1
	*(*uint8)(unsafe.Add(a, uint32(ch+ci+cj&524224))) = uint8(er)
G:
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gD
	m.G0 = b + 3168
	return
H:
	if ck == 0 {
		goto d
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ew
	cI = Fn10003(m, b+944)
	a = m.M
	if cI == 0 {
		goto d
	}
	goto c
I:
	Fn10017(m, 42, 96824)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	o = base.I32_trunc_sat_f64_u(gE)
	goto K
e:
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eB
	Fn9166(m, b+3152, b+928, 46304, b+912, 2995224, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto M
N:
	d = base.I32_trunc_sat_f64_u(f)
	goto O
f:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eF
	Fn9166(m, b+3152, b+896, 262312, b+880, 2995296, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto Q
R:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	r = cR
	goto S
g:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eJ
	Fn9166(m, b+3152, b+864, 125896, b+848, 2995368, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto T
U:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	s = cV
	goto V
h:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eN
	Fn9166(m, b+3152, b+832, 125880, b+816, 2995440, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto W
X:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	t = cZ
	goto Y
i:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eR
	Fn9166(m, b+3152, b+800, 262944, b+784, 2995512, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto Z
aa:
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	u = c3
	goto ab
j:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eV
	Fn9166(m, b+3152, b+768, 262960, b+752, 2995584, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ac
k:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eZ
	Fn9166(m, b+3152, b+736, 262976, b+720, 2995656, 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto ae
af:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	x = db
	goto ag
l:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e3
	Fn9166(m, b+3152, b+704, 262992, b+688, 2995728, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto ah
m:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e9
	Fn9166(m, b+3152, b+672, 263016, b+656, 2995800, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aj
ak:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	A = dj
	goto al
n:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fd
	Fn9166(m, b+3152, b+640, 263048, b+624, 2995872, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto am
an:
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	B = dn
	goto ao
o:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fj
	Fn9166(m, b+3152, b+608, 263088, b+592, 2995944, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto ap
aq:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(bi)
	goto ar
as:
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	C = du
	goto at
p:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fs
	Fn9166(m, b+3152, b+544, 263112, b+528, 2996016, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto q
r:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fw
	Fn9166(m, b+3152, b+512, 263216, b+496, 2996088, 1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto av
aw:
	F = base.I32_trunc_sat_f64_u(gH)
	goto ax
s:
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fB
	Fn9166(m, b+3152, b+480, 262416, b+464, 2996160, 1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto az
t:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fF
	Fn9166(m, b+3152, b+448, 262456, b+432, 2996232, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto aB
aC:
	J = base.I32_trunc_sat_f64_u(gI)
	goto aD
u:
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fK
	Fn9166(m, b+3152, b+416, 125312, b+400, 2996304, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aF
aG:
	L = base.I32_trunc_sat_f64_u(gJ)
	goto aH
v:
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fP
	Fn9166(m, b+3152, b+384, 97528, b+368, 2996376, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto aJ
aK:
	j = base.I32_trunc_sat_f64_u(gK)
	goto aL
w:
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fU
	bL = 3152
	Fn9166(m, b+bL, b+352, bL, b+336, 2996448, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto aN
aO:
	P = base.I32_trunc_sat_f64_u(gL)
	goto aP
x:
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fZ
	Fn9166(m, b+3152, b+320, 128016, b+304, 2996520, 1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto aR
aS:
	R = base.I32_trunc_sat_f64_u(gM)
	goto aT
y:
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f4
	Fn9166(m, b+3152, b+288, 128040, b+272, 2996592, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto aV
aW:
	k = base.I32_trunc_sat_f64_u(gN)
	goto aX
z:
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f9
	Fn9166(m, b+3152, b+256, 245768, b+240, 2996664, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto aZ
a0:
	l = base.I32_trunc_sat_f64_u(gO)
	goto a1
A:
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ge
	Fn9166(m, b+3152, b+224, 245552, b+208, 2996736, 1)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto a3
B:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gl
	Fn9166(m, b+3152, b+160, 263232, b+144, 2996880, 1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto a5
a6:
	n = base.I32_trunc_sat_f64_u(gQ)
	goto a7
C:
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gr
	Fn9166(m, b+3152, b+128, 263248, b+112, 2996952, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto a9
ba:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	X = em
	goto bb
D:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gw
	Fn9166(m, b+3152, b+48, 263288, b+32, 2997024, 1)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto E
bc:
	Y = base.I32_trunc_sat_f64_u(gS)
	goto bd
F:
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gB
	Fn9166(m, b+3152, b+16, 263304, b, 2997096, 1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto G
	goto G
}
func Fn2964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cF, b, cG, cH, ai, c, g, cI, h, J, cJ, aj, ak, al, cK, cL int32
	var cM, am, i, cN, j, K, cO, an, ao, ap, cP, cQ, cR, cS, aq, k int32
	var cT, l, L, cU, ar, as, at, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, au, n, c5, o, N, c6, av, aw, ax, c7, ay, p, c8, q, O int32
	var c9, az, aA, aB, da, db, e, dc, dd, de, df, dg, dh, di, aC, r int32
	var dj, s, P, dk, aD, aE, aF, dl, dm, aG, t, dn, u, Q, do, aH int32
	var aI, aJ, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, v, w, x int32
	var y, z, A, dA, dB, aK, f, dC, B, R, dD, aL, aM, aN, aO, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var d, dP, dQ, dR, dS, S, dT, dU, dV, aP, aQ, dW, dX, dY, dZ, d0 int64
	var d1, aR, aS, d2, d3, aT, d4, d5, aU, aV, d6, d7, d8, d9, ea, eb int64
	var aW, aX, T, ec, ed, aY, ee, ef, aZ, a0, eg, eh, a1, a2, ei, ej int64
	var ek, el, a3, a4, em, en, a5, a6, eo, ep, eq, er, a7, a8, es, et int64
	var eu, ev, ew, ex, ey, ez, a9, eA, eB, ba, bb, eC, eD, eE, eF, eG int64
	var eH, bc, bd, eI, eJ, eK, eL, U, eM, eN, eO, be, eP, eQ, bf, eR int64
	var eS, bg, bh, bi, bj, bk, bl, eT, eU, eV, eW, bm, bn, bo, bp, bq int64
	var br, eX, eY, eZ, e0, e1, e2, bs, bt, bu, bv, e3, e4, e5, e6, e7 int64
	var e8, bw, e9, fa, fb, fc, fd, fe, ff, fg, V, W, bx, by, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, X, Y, bz, bA, fB, fC, fD, fE, bB, fF, bC, bD, fG, fH int64
	var bE, bF, fI, fJ, bG, bH, fK, fL, fM, fN, fO, fP, C, fQ, fR, bI int64
	var bJ, bK, bL, fS, Z, fT, fU, bM, bN, bO, bP, fV, aa, fW, fX, bQ int64
	var bR, bS, bT, fY, ab, fZ, f0, bU, bV, bW, bX, f1, ac, f2, f3, bY int64
	var bZ, b0, b1, f4, ad, f5, f6, b2, b3, b4, b5, f7, ae, f8, f9, ga int64
	var gb, gc, gd, ge, b6, gf, gg, gh, gi, gj, gk, gl, gm, b7, gn, gp int64
	var b8, gq, gr, b9, ca, af, ag, cb, cc, gs, gt, gu, gv, gw, gx, gy int64
	var gz, cd, ce, gA, gB, gC, gD, gE, gF, gG, gH, cf, cg, ch, ci, gI int64
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, cj, ck, gY, gZ, cl, cm, g0, g1, g2, cn, co, cp, cq, g3 float64
	var g4, g5, g6, cr, cs, ah, g7, ct, cu, cv, cw, g8, g9, ha, hb, hc float64
	var D, hd, cx, E, he, cy, F, hf, cz, G, hg, cA, H, hh, cB, I float64
	var hi, cC, hj, hk, hl, cD, cE float64
	cF = m.G0
	b = cF - 4208
	m.G0 = b
	if 33030144 <= uint32(b+2144) {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cG-(b+2144)) < 131073 {
		goto h
	}
	Fn8678(m, b+2144)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
h:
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
	ai = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	gW = *(*float64)(unsafe.Add(a, uint32(l3)))
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dP == 7 {
		goto S
	}
	g = ai
T:
	if g == 0 {
		h = ai
		goto U
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = cI
U:
	if h == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[31])))
	if int32(uint32(J)>>16) != h {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aj = c + cJ
	ak = J & 65535
	al = ak << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dQ
	gX = *(*float64)(unsafe.Add(a, uint32(aj+al+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gX
V:
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = S
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dT
	if 1 < uint64(S+-1) {
		goto W
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		goto d
	}
X:
	am = 0
	gY = *(*float64)(unsafe.Add(a, uint32(l3)))
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dY == 7 {
		goto Y
	}
	i = am
Z:
	if i == 0 {
		j = am
		goto aa
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = cN
aa:
	if j == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[32])))
	if int32(uint32(K)>>16) != j {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	an = c + cO
	ao = K & 65535
	ap = ao << 3
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dZ
	gZ = *(*float64)(unsafe.Add(a, uint32(an+ap+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gZ
ab:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aR
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d3
	Fn9881(m, b+1872, b+1520, b+1504)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(aT+-1) {
		goto ac
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto k
	}
l:
	aq = 0
	g0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d8 == 7 {
		goto ad
	}
	k = aq
ae:
	if k == 0 {
		l = aq
		goto af
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cT
af:
	if l == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[33])))
	if int32(uint32(L)>>16) != l {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ar = c + cU
	as = L & 65535
	at = as << 3
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d9
	g1 = *(*float64)(unsafe.Add(a, uint32(ar+at+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g1
ag:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aW
	Fn10157(m, b+2112, b+1424, 429320, 4198056)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if T == 0 {
		goto c
	}
	if T != 7 {
		goto ah
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	if base.I32_trunc_sat_f64_u(g2) == 0 {
		goto c
	}
ah:
	if base.I32_wrap_i64(T) != 6 {
		goto ai
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ed
	Fn8778(m, b+1840, b+1328)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(aY+-1) {
		goto aj
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto n
	}
o:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a7
	es = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ev
	Fn9870(m, b+4192, b+1216, b+1200, b+1184)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ex
ak:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ez
al:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if 1 < uint64(a9+-1) {
		goto am
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) == 1 {
		goto p
	}
c:
	au = 0
	g3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eE == 7 {
		goto an
	}
	n = au
ao:
	if n == 0 {
		o = au
		goto ap
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = c5
ap:
	if o == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[34])))
	if int32(uint32(N)>>16) != o {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	av = c + c6
	aw = N & 65535
	ax = aw << 3
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eF
	g4 = *(*float64)(unsafe.Add(a, uint32(av+ax+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g4
aq:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bc
	ay = 0
	g5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eI == 7 {
		goto ar
	}
	p = ay
as:
	if p == 0 {
		q = ay
		goto at
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = c8
at:
	if q == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[35])))
	if int32(uint32(O)>>16) != q {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	az = c + c9
	aA = O & 65535
	aB = aA << 3
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eJ
	g6 = *(*float64)(unsafe.Add(a, uint32(az+aB+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g6
au:
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = U
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eM
	if 1 < uint64(U+-1) {
		goto av
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) != 1 {
		goto e
	}
f:
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fc
	aC = 0
	g8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fd == 7 {
		goto aw
	}
	r = aC
ax:
	if r == 0 {
		s = aC
		goto ay
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = dj
ay:
	if s == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[36])))
	if int32(uint32(P)>>16) != s {
		goto s
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aD = c + dk
	aE = P & 65535
	aF = aE << 3
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fe
	g9 = *(*float64)(unsafe.Add(a, uint32(aD+aF+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g9
az:
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = V
	bx = 4691743521630060544
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bx
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = W
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bx
	Fn9870(m, b+4192, b+800, b+784, b+768)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aG = 0
	ha = *(*float64)(unsafe.Add(a, uint32(l3)))
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fj == 7 {
		goto aA
	}
	t = aG
aB:
	if t == 0 {
		u = aG
		goto aC
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = dn
aC:
	if u == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[37])))
	if int32(uint32(Q)>>16) != u {
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aH = c + do
	aI = Q & 65535
	aJ = aI << 3
	fk = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fk
	hb = *(*float64)(unsafe.Add(a, uint32(aH+aJ+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = hb
aD:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fo
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dq == 0 {
		goto aE
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fs
	Fn10004(m, l0, b+736, b+720)
	a = m.M
b:
	m.G0 = b + 4208
	return
a:
	return
S:
	g = base.I32_trunc_sat_f64_u(gW)
	goto T
i:
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dS
	Fn9162(m, b+4192, b+1568, 214592, 4197840)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto V
d:
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cM == 0 {
		goto aF
	}
	aP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dX
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
W:
	if S == 0 {
		goto d
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dV
	cL = Fn10003(m, b+1552)
	a = m.M
	if cL != 0 {
		goto X
	}
	goto d
aF:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
Y:
	i = base.I32_trunc_sat_f64_u(gY)
	goto Z
j:
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d1
	Fn9162(m, b+4192, b+1536, 463496, 4197912)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto ab
k:
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cS == 0 {
		goto aG
	}
	aU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aU
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aU
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d7
	Fn10004(m, l0, b+1472, b+1456)
	a = m.M
	goto b
ac:
	if aT == 0 {
		goto l
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d5
	cR = Fn10003(m, b+1488)
	a = m.M
	if cR == 0 {
		goto l
	}
	goto k
aG:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ad:
	k = base.I32_trunc_sat_f64_u(g0)
	goto ae
m:
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eb
	Fn9162(m, b+4192, b+1440, 455032, 4197984)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto ag
ai:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a3
	Fn10157(m, b+2000, b+1408, 96720, 6237456)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = en
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a5
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = er
	Fn9876(m, b+2096, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto al
n:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aZ
	Fn10157(m, b+2048, b+1296, 96720, 4198128)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eh
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a1
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = el
	Fn9876(m, b+2080, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto ak
aj:
	if aY == 0 {
		goto o
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ef
	cX = Fn10003(m, b+1312)
	a = m.M
	if cX == 0 {
		goto o
	}
	goto n
p:
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c4 == 0 {
		goto aH
	}
	ba = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ba
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ba
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eD
	Fn10004(m, l0, b+1152, b+1136)
	a = m.M
	goto b
am:
	if a9 == 0 {
		goto c
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eB
	c3 = Fn10003(m, b+1168)
	a = m.M
	if c3 == 0 {
		goto c
	}
	goto p
aH:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
an:
	n = base.I32_trunc_sat_f64_u(g3)
	goto ao
q:
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eH
	Fn9162(m, b+4192, b+1120, 263232, 4198200)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto aq
ar:
	p = base.I32_trunc_sat_f64_u(g5)
	goto as
r:
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eL
	Fn9162(m, b+4192, b+1104, 429320, 4198272)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto au
g:
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fy
	Fn2963(m, b+4192, b+704, b+688)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fA
	Fn10155(m, b+4192, b+672, 455776, 4198992, 1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = Y
	bz = 4691743796507967488
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = X
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = X
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fB
	Fn9870(m, b+4192, b+656, b+640, b+624)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ah
	fD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fE
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	hc = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fF
	Fn10157(m, b+4192, b+608, 430616, 4199064)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bC
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fH
	Fn10155(m, b+4192, b+592, 214592, 4199136, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bE
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fJ
	Fn10155(m, b+4192, b+576, 455032, 4199208, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bG
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fL
	Fn10155(m, b+1968, b+560, 268120, 4199280, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fN
	Fn10155(m, b+1952, b+544, 245536, 4199352, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fP
	Fn10155(m, b+1936, b+528, 429368, 4199424, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = C
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fR
	v = b + 512
	bI = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bJ = bI + -1
	if 3 < uint64(bJ) {
		goto u
	}
	switch base.I32_wrap_i64(bJ) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto aI
	}
	bK = *(*int64)(unsafe.Add(a, uint32(v)))
	if 18444492273895866367 < uint64(bK) {
		goto aJ
	}
	bL = bK
aK:
	Z = bL
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = Z
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fU
	w = b + 496
	bM = *(*int64)(unsafe.Add(a, uint32(w)+8))
	bN = bM + -1
	if 3 < uint64(bN) {
		goto w
	}
	switch base.I32_wrap_i64(bN) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto aL
	}
	bO = *(*int64)(unsafe.Add(a, uint32(w)))
	if 18444492273895866367 < uint64(bO) {
		goto aM
	}
	bP = bO
aN:
	aa = bP
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aa
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fX
	x = b + 480
	bQ = *(*int64)(unsafe.Add(a, uint32(x)+8))
	bR = bQ + -1
	if 3 < uint64(bR) {
		goto y
	}
	switch base.I32_wrap_i64(bR) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto aO
	}
	bS = *(*int64)(unsafe.Add(a, uint32(x)))
	if 18444492273895866367 < uint64(bS) {
		goto aP
	}
	bT = bS
aQ:
	ab = bT
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ab
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f0
	y = b + 464
	bU = *(*int64)(unsafe.Add(a, uint32(y)+8))
	bV = bU + -1
	if 3 < uint64(bV) {
		goto A
	}
	switch base.I32_wrap_i64(bV) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto aR
	}
	bW = *(*int64)(unsafe.Add(a, uint32(y)))
	if 18444492273895866367 < uint64(bW) {
		goto aS
	}
	bX = bW
aT:
	ac = bX
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ac
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f3
	z = b + 448
	bY = *(*int64)(unsafe.Add(a, uint32(z)+8))
	bZ = bY + -1
	if 3 < uint64(bZ) {
		goto C
	}
	switch base.I32_wrap_i64(bZ) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto aU
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(z)))
	if 18444492273895866367 < uint64(b0) {
		goto aV
	}
	b1 = b0
aW:
	ad = b1
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ad
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f6
	A = b + 432
	b2 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	b3 = b2 + -1
	if 3 < uint64(b3) {
		goto E
	}
	switch base.I32_wrap_i64(b3) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto aX
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(A)))
	if 18444492273895866367 < uint64(b4) {
		goto aY
	}
	b5 = b4
aZ:
	ae = b5
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ae
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gd
	Fn9895(m, b+1920, b+416, b+400, b+384, 6, b+1648)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+2136))
	if dB == 0 {
		goto a0
	}
	aK = 0
	hj = *(*float64)(unsafe.Add(a, uint32(l3)))
	ge = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ge == 7 {
		goto a1
	}
	f = aK
a2:
	if f == 0 {
		B = aK
		goto a3
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	B = dC
a3:
	if B == 0 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[38])))
	if int32(uint32(R)>>16) != B {
		goto G
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	dD = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	aL = c + dD
	aM = R & 65535
	aN = 3
	aO = aM << (uint(aN) % 32)
	hk = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(aL+aO+R&65528)+8)) = hk
	*(*uint8)(unsafe.Add(a, uint32(aL+aM+aO&524224))) = uint8(b6)
	if uint32(base.I32_wrap_i64(b6)) < uint32(aN) {
		goto H
	}
	Fn10056(m, f)
	a = m.M
H:
	gj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gm
	Fn2963(m, b+4192, b+336, b+320)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = ah
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = b7
	hl = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hl
	if b7 != 6 {
		goto a4
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gp
	Fn8778(m, b+1632, b+224)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(b8+-1) {
		goto a5
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto I
	}
J:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cg
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ch
	ci = 4686613062935904256
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cf
	gI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gI
	Fn9870(m, b+4192, b+112, b+96, b+80)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gL
a6:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gN
a7:
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gP
	Fn10155(m, b+2128, b+64, 463320, 4199640, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dO == 0 {
		goto a8
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gT
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	ah = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ah
	e = c + l1
	be = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = be
	g7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = g7
	if be != 6 {
		goto a9
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eQ
	Fn8778(m, b+1808, b+992)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(bf+-1) {
		goto ba
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) == 1 {
		goto K
	}
L:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bu
	bv = 4686611688546369536
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bs
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e3
	Fn9870(m, b+4192, b+880, b+864, b+848)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e6
bb:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e8
bc:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(bw+-1) {
		goto bd
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) == 1 {
		goto f
	}
	goto g
av:
	if U == 0 {
		goto e
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eO
	db = Fn10003(m, b+1088)
	a = m.M
	if db != 0 {
		goto f
	}
	goto e
a9:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bm
	Fn10157(m, b+1984, b+1072, 96720, 6237528)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bp
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bq
	br = 4686611688546369536
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bo
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eZ
	Fn9876(m, b+4192, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e2
	goto bc
K:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bg
	Fn10157(m, b+2032, b+960, 96720, 4198344)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bi = 4686611688546369536
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bl
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eV
	Fn9876(m, b+2064, b+944, b+928, b+912, b+896)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto bb
ba:
	if bf == 0 {
		goto L
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eS
	dc = Fn10003(m, b+976)
	a = m.M
	if dc == 0 {
		goto L
	}
	goto K
bd:
	if bw == 0 {
		goto g
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fa
	di = Fn10003(m, b+832)
	a = m.M
	if di == 0 {
		goto g
	}
	goto f
aw:
	r = base.I32_trunc_sat_f64_u(g8)
	goto ax
s:
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fg
	Fn9162(m, b+4192, b+816, 455776, 4198416)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto az
aA:
	t = base.I32_trunc_sat_f64_u(ha)
	goto aB
t:
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fm
	Fn9162(m, b+4192, b+752, 463320, 4198488)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto aD
aE:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fu
	goto b
M:
	Z = bI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(cx)) | -2251799813685248
	goto v
u:
	hd = *(*float64)(unsafe.Add(a, uint32(v)))
	cx = hd
	goto M
aI:
	D = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_ge(D, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		cx = D
		goto M
	}
be:
	fS = Fn9997(m, D)
	a = m.M
	Z = fS
	goto v
aJ:
	bL = 9221120237041090560
	goto aK
N:
	aa = bM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(cy)) | -2251799813685248
	goto x
w:
	he = *(*float64)(unsafe.Add(a, uint32(w)))
	cy = he
	goto N
aL:
	E = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_ge(E, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		cy = E
		goto N
	}
bf:
	fV = Fn9997(m, E)
	a = m.M
	aa = fV
	goto x
aM:
	bP = 9221120237041090560
	goto aN
O:
	ab = bQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(cz)) | -2251799813685248
	goto z
y:
	hf = *(*float64)(unsafe.Add(a, uint32(x)))
	cz = hf
	goto O
aO:
	F = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_ge(F, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		cz = F
		goto O
	}
bg:
	fY = Fn9997(m, F)
	a = m.M
	ab = fY
	goto z
aP:
	bT = 9221120237041090560
	goto aQ
P:
	ac = bU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(cA)) | -2251799813685248
	goto B
A:
	hg = *(*float64)(unsafe.Add(a, uint32(y)))
	cA = hg
	goto P
aR:
	G = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_ge(G, float64(0)) == 0 {
		goto bh
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		cA = G
		goto P
	}
bh:
	f1 = Fn9997(m, G)
	a = m.M
	ac = f1
	goto B
aS:
	bX = 9221120237041090560
	goto aT
Q:
	ad = bY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(cB)) | -2251799813685248
	goto D
C:
	hh = *(*float64)(unsafe.Add(a, uint32(z)))
	cB = hh
	goto Q
aU:
	H = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_ge(H, float64(0)) == 0 {
		goto bi
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		cB = H
		goto Q
	}
bi:
	f4 = Fn9997(m, H)
	a = m.M
	ad = f4
	goto D
aV:
	b1 = 9221120237041090560
	goto aW
R:
	ae = b2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(cC)) | -2251799813685248
	goto F
E:
	hi = *(*float64)(unsafe.Add(a, uint32(A)))
	cC = hi
	goto R
aX:
	I = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_ge(I, float64(0)) == 0 {
		goto bj
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		cC = I
		goto R
	}
bj:
	f7 = Fn9997(m, I)
	a = m.M
	ae = f7
	goto F
aY:
	b5 = 9221120237041090560
	goto aZ
a0:
	Fn10017(m, 42, 96824)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	f = base.I32_trunc_sat_f64_u(hj)
	goto a2
G:
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gi
	Fn9166(m, b+4192, b+368, 463320, b+352, 4199496, 1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto H
a4:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gz
	Fn10157(m, b+1904, b+304, 96720, 6237600)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cd
	ce = 4686613062935904256
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ce
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gE
	Fn9876(m, b+4192, b+288, b+272, b+256, b+240)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gH
	goto a7
I:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b9
	Fn10157(m, b+4192, b+192, 96720, 4199568)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = af
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cb
	cc = 4686613062935904256
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cc
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	Fn9876(m, b+4192, b+176, b+160, b+144, b+128)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gx
	goto a6
a5:
	if b8 == 0 {
		goto J
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gr
	dG = Fn10003(m, b+208)
	a = m.M
	if dG == 0 {
		goto J
	}
	goto I
a8:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gV
	goto b
}
func Fn3578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, az, B, e, h, aA, C, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, i, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, x, y, by, bz, D, d, E, bA, bB, bC, j int32
	var k, F, bD, bE, bF, bG int32
	var c, G, bH, bI, bJ, H, I, bK, bL, bM, bN, g, f, l, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, J, n, ca, K, o, cb, cc, cd, ce, cf, L, N int64
	var cg, ch, p, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, O, P, q, cA, cB, cC, cD, cE, cF, cG, cH int64
	var Q, R, cI, cJ, cK, cL, S, T, cM, cN, U, V, r, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, W, X, cW, cX, cY, cZ, c0, c1, c2, c3, Y int64
	var Z, s, c4, c5, c6, c7, c8, c9, da, db, aa, ab, dc, dd, de, df int64
	var ac, ad, dg, dh, ae, af, t, di, dj, dk, dl, dm, dn, do, dp, ag int64
	var ah, dq, dr, ds, dt, ai, du, dv, aj, ak, z, A, u, dw, dx, al int64
	var am, v, dy, dz, dA, dB, dC, dD, w, an, dE, dF, dG, dH, dI, dJ int64
	var dK, ao, ap, dL, dM, dN, dO, dP, dQ, dR, dS, aq, ar, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, as, d1, d2, d3, d4, d5, at, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, au int64
	var ef, eg, eh, av, aw, ei, ej, ek, el, em, en, eo float64
	ax = m.G0
	b = ax - 3904
	m.G0 = b
	if 33030144 <= uint32(b+1856) {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+1856)) < 131073 {
		goto b
	}
	Fn8678(m, b+1856)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	B = 2
	Fn9120(m, b+1824, B)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	h = e + base.I32_trunc_sat_f64_u(ef)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aA)
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	if C != 0 {
		goto e
	}
	aB = Fn10115(m, 318520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(aB)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = G
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bJ
	Fn9394(m, b+1840, b+1216, 2229144, b+1200)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = H
	I = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = I
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = H
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bN
	Fn9304(m, b+1840, b+1184, b+1168, b+1152)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = g
	if base.I32_wrap_i64(f) == 0 {
		goto g
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = l
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = l
	Fn9166(m, b+1744, b+1136, 6328, b+1120, 3670800, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if aF == 0 {
		goto h
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bT
	Fn9166(m, b+1728, b+1104, 133880, b+1088, 3670872, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	if aH == 0 {
		goto i
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bX
	Fn9166(m, b+1712, b+1072, 134064, b+1056, 3670944, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if aJ == 0 {
		goto j
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b1
	Fn9166(m, b+1696, b+1040, 220904, b+1024, 3671016, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if aL == 0 {
		goto k
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b5
	Fn9166(m, b+1680, b+1008, 220888, b+992, 3671088, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if aN == 0 {
		goto l
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b9
	Fn9166(m, b+1664, b+976, 220872, b+960, 3671160, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	i = e + l1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1680)))
	eg = *(*float64)(unsafe.Add(a, uint32(i)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = eg
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = n
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ca
	Fn9881(m, b+1648, b+944, b+928)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	K = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1696)))
	eh = *(*float64)(unsafe.Add(a, uint32(i)+1688))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = eh
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cb
	Fn9881(m, b+1632, b+912, b+896)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cf
	Fn10157(m, b+1424, b+880, 6328, 3671232)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = L
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ch
	Fn10157(m, b+1792, b+864, 220904, 3671304)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = p
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cl
	Fn9870(m, b+1776, b+848, b+832, b+816)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if aU == 0 {
		goto m
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cp
	Fn9166(m, b+1760, b+800, 220904, b+784, 3671376, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cv
	Fn10157(m, b+1424, b+768, 6328, 3671448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cz
	Fn10157(m, b+1424, b+752, 220888, 3671520)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = P
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = P
	Fn9870(m, b+1424, b+736, b+720, b+704)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cD
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if aZ == 0 {
		goto n
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cH
	Fn9166(m, b+1424, b+688, 220888, b+672, 3671592, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Q
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cL
	Fn10157(m, b+1424, b+656, 6328, 3671664)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = S
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cN
	Fn10157(m, b+1424, b+640, 220872, 3671736)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = V
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	Fn9870(m, b+1424, b+624, b+608, b+592)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cR
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if a4 == 0 {
		goto o
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cV
	Fn9166(m, b+1424, b+576, 220872, b+560, 3671808, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = W
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cZ
	Fn10157(m, b+1424, b+544, 6328, 3671880)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c3
	Fn10157(m, b+1424, b+528, 133880, 3671952)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = Z
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	Fn9870(m, b+1424, b+512, b+496, b+480)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c7
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if a9 == 0 {
		goto p
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = db
	Fn9166(m, b+1424, b+464, 133880, b+448, 3672024, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aa
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = df
	Fn10157(m, b+1424, b+432, 6328, 3672096)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ac
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dh
	Fn10157(m, b+1424, b+416, 134064, 3672168)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = af
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	di = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	Fn9870(m, b+1424, b+400, b+384, b+368)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dl
	be = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if be == 0 {
		goto q
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dp
	Fn9166(m, b+1424, b+352, 134064, b+336, 3672240, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ag
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dr
	bg = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if bg != 6 {
		goto r
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dt
	Fn8778(m, b+1328, b+256)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(ai+-1) {
		goto s
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto c
	}
d:
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	x = Fn10049(m, bx, 72)
	a = m.M
	y = e + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(x)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = w
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	Fn9302(m, b+1808, b+160, b+144, b+128)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
t:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dI
u:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dK
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ap
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+1424, b+112, 317152, 3672384)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aq
	D = 6
	Fn9120(m, b+1424, D)
	a = m.M
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dU
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	d = e + base.I32_trunc_sat_f64_u(ei)
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ej
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(dV)
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ek
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(dW)
	el = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = el
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(dX)
	em = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = em
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(dY)
	en = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = en
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(dZ)
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = eo
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(d0)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if E != 0 {
		goto v
	}
	bA = Fn10115(m, 318544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(bA)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d3
	Fn9394(m, b+1424, b+96, 2229216, b+80)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
w:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	j = Fn10049(m, bC, 72)
	a = m.M
	k = e + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	F = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	Fn10109(m, j, F, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(j)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d8
	Fn9309(m, b+1424, b+48, b+32)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ea
	bE = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if bE == 0 {
		goto x
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b))) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ee
	Fn9166(m, b+1536, b+16, 6328, b, 3672456, 1)
	a = m.M
	bF = m.ExcPending
	if bF == 0 {
		au = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
		*(*int64)(unsafe.Add(a, uint32(l0))) = au
		m.G0 = b + 3904
		return
	}
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(C)
	goto f
q:
	Fn10017(m, 42, 96824)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	Fn10157(m, b+1520, b+320, 207472, 6212184)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dB
	Fn9870(m, b+1424, b+304, b+288, b+272)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dD
	goto u
c:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	Fn10157(m, b+1424, b+224, 207472, 3672312)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = A
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dx
	Fn9870(m, b+1808, b+208, b+192, b+176)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto t
s:
	if ai == 0 {
		goto d
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dv
	bh = Fn10003(m, b+240)
	a = m.M
	if bh == 0 {
		goto d
	}
	goto c
v:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(E)
	goto w
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var by, b, bz, bA, d, e, bB, bC, ab, f, bD, g, H, bE, ac, ad int32
	var ae, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, h, bS int32
	var bT, af, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, ag, I, b5 int32
	var b6, ah, J, b7, b8, b9, ca, cb, cc, cd, i, j, ai, ce, cf, cg int32
	var ch, aj, k, ci, l, K, cj, ak, al, am, ck, cl, cm, cn, co, an int32
	var n, cp, o, L, cq, ao, ap, aq, cr, cs, ct, cu, cv, p, q, ar int32
	var cw, as, r, cx, s, N, cy, at, au, av, cz, cA, cB, cC, cD, cE int32
	var c, aw, cF, cG, cH, ax, cI, cJ, cK, cL, cM, cN, cO, cP, ay, az int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, aA, cY, cZ, aB, c0, c1, c2, c3 int64
	var O, P, aC, aD, aE, aF, c4, c5, aG, c6, c7, c8, c9, da, db, dc int64
	var dd, aH, t, de, df, dg, aI, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, aJ, ds, dt, du, dv, u, dw, dx, dy, dz, dA, aK, dB, dC int64
	var dD, Q, aL, v, dE, aM, aN, w, aO, aP, aQ, dF, x, dG, dH, dI int64
	var dJ, dK, dL, y, aR, aS, aT, dM, z, dN, dO, dP, dQ, dR, dS, A int64
	var aU, aV, aW, dT, B, dU, dV, dW, dX, dY, dZ, d0, d1, C, aX, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, aY, ed, ee, aZ, a0, a1 int64
	var a2, a3, D, ef, eg, eh, ei, ej, ek, el, em, en, a4, E, eo, ep int64
	var eq, er, es, et, eu, a5, ev, ew, ex, a6, ey, ez, a7, a8, a9, ba int64
	var eA, eB, eC, eD, bb, bc, bd, be, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bf, bg, R, S, T, U int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, bh, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, bi, bj, V, W, X, Y, fe, ff, fg, fh, bk, bl, F int64
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int64
	var fu, bm, bn, fv, fw, fx, bo, bp, bq, br, fy, bs, bt, fz, fA, Z float64
	var bu, bv, fB, aa, fC, fD, fE, fF, fG, fH, fI, fJ, G, bw, bx, fK float64
	var fL, fM, fN, fO, fP, fQ, fR float64
	by = m.G0
	b = by - 4656
	m.G0 = b
	if 33030144 <= uint32(b+2608) {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bz-(b+2608)) < 131073 {
		goto f
	}
	Fn8678(m, b+2608)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(e)+416)))
	fu = *(*float64)(unsafe.Add(a, uint32(e)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	cG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cH
	Fn9870(m, b+2160, b+1728, b+1712, b+1696)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(ax+-1) {
		goto q
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		goto g
	}
b:
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+560)))
	fy = *(*float64)(unsafe.Add(a, uint32(e)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = fy
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = t
	de = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dg
	Fn9870(m, b+2080, b+1424, b+1408, b+1392)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(aI+-1) {
		goto r
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto h
	}
i:
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(e)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dp
	fz = *(*float64)(unsafe.Add(a, uint32(e)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = fz
	dq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dr
	Fn9120(m, b+2544, 2)
	a = m.M
	fA = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	h = d + base.I32_trunc_sat_f64_u(fA)
	bS = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bS)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4683291163430486016
	bT = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bT)
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if af != 0 {
		goto s
	}
	bU = Fn10115(m, 435472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(bU)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aJ
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = du
	Fn9394(m, b+2128, b+1328, 2256072, b+1312)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
t:
	Z = base.F64_convert_i32_u(l1)
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dv
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = u
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = u
	dx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dx
	Fn9876(m, b+2032, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(aK+-1) {
		goto u
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto j
	}
k:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aY
	ah = 0
	J = Fn10106(m, ah, 2)
	a = m.M
	ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ee
	Fn10109(m, J, ah, b+720)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+J))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(J)
	b7 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	switch b7 + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
x:
	G = float64(348448)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = G
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(a6+-1) {
		goto y
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l6)))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto l
	}
e:
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+880)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e9
	fP = *(*float64)(unsafe.Add(a, uint32(e)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = fP
	as = 0
	fQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fa == 7 {
		goto z
	}
	r = as
A:
	if r == 0 {
		s = as
		goto B
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = cx
B:
	if s == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+s<<2&28)+uint32(_consts[43])))
	if int32(uint32(N)>>16) != s {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	at = d + cy
	au = N & 65535
	av = au << 3
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fb
	fR = *(*float64)(unsafe.Add(a, uint32(at+av+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = fR
C:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	Fn10157(m, b+2128, b+160, 430896, 3743160)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	Fn10157(m, b+2128, b+144, 435528, 3743232)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fh
	Fn9870(m, b+2128, b+128, b+112, b+96)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bl
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fl
	Fn9876(m, b+2128, b+80, b+64, b+48, b+32)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fn
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cE == 0 {
		goto D
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fr
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 4656
	return
a:
	return
g:
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cL
	ab = 0
	fv = *(*float64)(unsafe.Add(a, uint32(l3)))
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cM == 7 {
		goto E
	}
	f = ab
F:
	if f == 0 {
		g = ab
		goto G
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = bD
G:
	if g == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[44])))
	if int32(uint32(H)>>16) != g {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	ac = d + bE
	ad = H & 65535
	ae = ad << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cN
	fw = *(*float64)(unsafe.Add(a, uint32(ac+ae+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = fw
H:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ay
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cR
	Fn10157(m, b+2512, b+1648, 368, 3742224)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cU
	Fn9870(m, b+2576, b+1632, b+1616, b+1600)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if aA == 0 {
		goto b
	}
	if aA != 7 {
		goto I
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.I32_trunc_sat_f64_u(fx) == 0 {
		goto b
	}
I:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cZ
	Fn10157(m, b+2560, b+1584, 431160, 3742296)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if 1 < uint64(aB+-1) {
		goto J
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		goto b
	}
K:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c3
	Fn10157(m, b+2128, b+1552, 430584, 3742368)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = O
	Fn10157(m, b+2528, b+1536, 435448, 3742440)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aC = 4676845276512649216
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aE
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c5
	Fn9870(m, b+2112, b+1520, b+1504, b+1488)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(aG+-1) {
		goto L
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) != 1 {
		goto b
	}
M:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bO == 0 {
		goto N
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = db
	Fn10004(m, l0, b+1456, b+1440)
	a = m.M
	goto c
q:
	if ax == 0 {
		goto b
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cJ
	bC = Fn10003(m, b+1680)
	a = m.M
	if bC == 0 {
		goto b
	}
	goto g
E:
	f = base.I32_trunc_sat_f64_u(fv)
	goto F
n:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cP
	Fn9162(m, b+2128, b+1664, 433120, 3742152)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto H
J:
	if aB == 0 {
		goto b
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c1
	bJ = Fn10003(m, b+1568)
	a = m.M
	if bJ == 0 {
		goto b
	}
	goto K
L:
	if aG == 0 {
		goto b
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c7
	bN = Fn10003(m, b+1472)
	a = m.M
	if bN == 0 {
		goto b
	}
	goto M
N:
	dc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dd
	goto c
h:
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bR == 0 {
		goto O
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dm
	Fn10004(m, l0, b+1360, b+1344)
	a = m.M
	goto c
r:
	if aI == 0 {
		goto i
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = di
	bQ = Fn10003(m, b+1376)
	a = m.M
	if bQ == 0 {
		goto i
	}
	goto h
O:
	dn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = do
	goto c
s:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(af)
	goto t
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = Z
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(e)+880)))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dD
	fB = *(*float64)(unsafe.Add(a, uint32(e)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = fB
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+896)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Q
	aa = *(*float64)(unsafe.Add(a, uint32(e)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = aa
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+336)))
	fC = *(*float64)(unsafe.Add(a, uint32(e)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aL
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aL
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dE
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aM
	aN = 4676845276512649216
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = v
	Fn9870(m, b+2384, b+1216, b+1200, b+1184)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	fD = *(*float64)(unsafe.Add(a, uint32(e)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = fD
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = w
	aO = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aP
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aP
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dF
	Fn9870(m, b+2352, b+1168, b+1152, b+1136)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = x
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dL
	Fn9876(m, b+2336, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	fE = *(*float64)(unsafe.Add(a, uint32(e)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = fE
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = y
	aR = 4691225376775471104
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aS
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(e)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aS
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dM
	Fn9870(m, b+2304, b+1056, b+1040, b+1024)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = z
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dS
	Fn9876(m, b+2288, b+1008, b+992, b+976, b+960)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	fF = *(*float64)(unsafe.Add(a, uint32(e)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = fF
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = A
	aU = 4681382961000480768
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aV
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(e)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aV
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dT
	Fn9870(m, b+2256, b+944, b+928, b+912)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = B
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dZ
	Fn9876(m, b+2240, b+896, b+880, b+864, b+848)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ag = 0
	I = Fn10106(m, ag, 2)
	a = m.M
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d1
	Fn10109(m, I, ag, b+832)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+I))) = 1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(I)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aX
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d6
	Fn9876(m, b+2208, b+816, b+800, b+784, b+768)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b6 == 0 {
		goto P
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ea
	Fn10004(m, l0, b+752, b+736)
	a = m.M
	goto c
u:
	if aK == 0 {
		goto k
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dC
	bX = Fn10003(m, b+1232)
	a = m.M
	if bX == 0 {
		goto k
	}
	goto j
P:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ec
	goto c
w:
	fJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(fJ) == 1 {
		G = float64(376592)
		goto d
	}
	goto x
v:
	fG = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	b8 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fG))+12))
	if b8 == 0 {
		goto Q
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aZ
	Fn10157(m, b+2128, b+704, 111680, 3742512)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = a2
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+912)))
	fH = *(*float64)(unsafe.Add(a, uint32(e)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = fH
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a3
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	eg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eh
	Fn9870(m, b+2480, b+688, b+672, b+656)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = en
	Fn9870(m, b+2592, b+640, b+624, b+608)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	G = float64(373080)
	goto d
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = Z
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+912)))
	fI = *(*float64)(unsafe.Add(a, uint32(e)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = a4
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eq
	Fn9870(m, b+2128, b+592, b+576, b+560)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = es
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	i = Fn10049(m, cd, 72)
	a = m.M
	j = d + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	et = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eu
	Fn10109(m, i, ai, b+544)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(i)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a5
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ex
	Fn9301(m, b+2592, b+528, b+512)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	G = float64(373080)
	goto d
l:
	fK = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	cg = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fK))+12))
	if cg == 0 {
		goto R
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	Fn10157(m, b+2128, b+480, 435512, 3742584)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a9
	aj = 0
	fL = *(*float64)(unsafe.Add(a, uint32(l3)))
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eA == 7 {
		goto S
	}
	k = aj
T:
	if k == 0 {
		l = aj
		goto U
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = ci
U:
	if l == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[45])))
	if int32(uint32(K)>>16) != l {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	ak = d + cj
	al = K & 65535
	am = al << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eB
	fM = *(*float64)(unsafe.Add(a, uint32(ak+am+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = fM
V:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	Fn10157(m, b+2496, b+448, 430896, 3742728)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	Fn10157(m, b+2464, b+432, 435528, 3742800)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eJ
	Fn9870(m, b+2432, b+416, b+400, b+384)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eP
	Fn9870(m, b+2128, b+368, b+352, b+336)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eR
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 4689906787455860736
	goto e
y:
	if a6 == 0 {
		goto e
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ez
	cf = Fn10003(m, b+496)
	a = m.M
	if cf == 0 {
		goto e
	}
	goto l
R:
	an = 0
	fN = *(*float64)(unsafe.Add(a, uint32(l3)))
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eS == 7 {
		goto X
	}
	n = an
Y:
	if n == 0 {
		o = an
		goto Z
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = cp
Z:
	if o == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[46])))
	if int32(uint32(L)>>16) != o {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	ao = d + cq
	ap = L & 65535
	aq = ap << 3
	eT = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eT
	fO = *(*float64)(unsafe.Add(a, uint32(ao+aq+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = fO
aa:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	Fn10157(m, b+2128, b+304, 430896, 3742944)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	Fn10157(m, b+2128, b+288, 435528, 3743016)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eZ
	Fn9870(m, b+2128, b+272, b+256, b+240)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e1
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	p = Fn10049(m, cv, 72)
	a = m.M
	q = d + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e3
	Fn10109(m, p, ar, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(p)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e6
	Fn8742(m, b+2128, b+208, b+192)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e8
	goto W
S:
	k = base.I32_trunc_sat_f64_u(fL)
	goto T
o:
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eD
	Fn9162(m, b+2128, b+464, 430584, 3742656)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto V
X:
	n = base.I32_trunc_sat_f64_u(fN)
	goto Y
p:
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eV
	Fn9162(m, b+2128, b+320, 430584, 3742872)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto aa
z:
	r = base.I32_trunc_sat_f64_u(fQ)
	goto A
m:
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fd
	Fn9162(m, b+2128, b+176, 430584, 3743088)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto C
D:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ft
	goto c
}
func Fn6923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a1, b, a2, a3, a4, a5, a6, L, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, N, O, f, P, bh, bi, bj, Q, R, g, bk, S, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, T, bI, bJ, bK, bL, bM, U, k, d, V, bN int32
	var W, bO, bP, bQ, bR, bS, bT, r, s, X, bU, bV, bW, t, Y, h int32
	var bX, Z, bY, bZ, b0, b1, aa, b2, b3, b4, b5, b6, ab, l, e, b7 int32
	var b8, ac, b9, ca, cb, cc, cd, ce, u, v, ad, cf, cg, ch, ae, i int32
	var ci, af, cj, ck, cl int32
	var c, cm, cn, ag, ah, n, co, cp, w, cq, cr, cs, ai, aj, ct, cu int64
	var ak, cv, cw, cx, cy, cz, cA, al, x, am, an, ao, cB, cC, ap, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, aq, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, ar, c7 int64
	var c8, c9, da, db, dc, dd, de, df, dg, dh, as, di, dj, j, at, dk int64
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, au, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG, av, aw, ax, ay, az, aA, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, aB, aC, o, aD, dT, dU, A int64
	var dV, dW, B, dX, aE, aF, dY, dZ, aG, d0, d1, d2, p, aH, d3, d4 int64
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, C, ef, eg, eh, ei, ej int64
	var ek, el, y, D, em, aI, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	var ex, ey, ez, aJ, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, aK, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, q, aL, e6, e7, aM, e8, e9, fa, fb, fc, aN int64
	var aO, aP, fd, fe, ff, fg, fh, z, E, aQ, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, aR, fv, fw, fx, fy, fz, fA, fB, fC int64
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, aS, fQ, fR int64
	var fS, fT, fU, fV, fW int64
	var F, fX, G, aT, aU, aV, aW, fY, fZ, f0, f1, f2, f3, f4, aX, aY float64
	var aZ, a0, f5, f6, f7, f8, H, I, f9, ga, gb, gc, gd, ge, gf, J float64
	var K, gg, gh, gi, gj float64
	a1 = m.G0
	b = a1 - 4416
	m.G0 = b
	if 33030144 <= uint32(b+2368) {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a2-(b+2368)) < 131073 {
		goto e
	}
	Fn8678(m, b+2368)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
e:
	c = 0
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
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cn
	Fn10157(m, b+2336, b+1456, 214592, 4574688)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ag
	Fn10157(m, b+1968, b+1440, 128032, 4574760)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = n
	co = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = co
	if n == 0 {
		goto t
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if n != 7 {
		w = n
		G = F
		goto f
	}
	if base.I32_trunc_sat_f64_u(F) != 0 {
		w = n
		G = F
		goto f
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(l1)
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	L = a6 + l1
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[47]))))
	fX = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[48])))
	w = cp
	G = fX
f:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = w
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cs
	Fn10157(m, b+1968, b+1424, 105264, 4574832)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ai
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cu
	Fn9881(m, b+1952, b+1408, b+1392)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(ak+-1) {
		goto u
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto g
	}
h:
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dd
	Fn10157(m, b+2304, b+1088, 105288, 4575048)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dh
	Fn9881(m, b+1856, b+1072, b+1056)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(as+-1) {
		goto v
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto i
	}
j:
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dq
	Fn10157(m, b+2288, b+944, 105320, 4576056)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = du
	Fn9881(m, b+1808, b+928, b+912)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(au+-1) {
		goto w
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto k
	}
l:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e5
	Fn10157(m, b+1968, b+336, 262976, 4576848)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = q
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aL
	if q == 0 {
		goto x
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	aa = base.I32_trunc_sat_f64_u(ge)
	if q != 7 {
		goto m
	}
	if aa != 0 {
		goto m
	}
x:
	Fn10017(m, 42, 97192)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 4416
	return
g:
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cy
	Fn10157(m, b+2304, b+1360, 214592, 4574904)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cA
	Fn10157(m, b+2288, b+1344, 368, 4574976)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	al = 4693433471001952256
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = al
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = x
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = x
	Fn9329(m, b+1968, b+1328, b+1312)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ao
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = an
	Fn9906(m, b+1904, b+1296, b+1280)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(ap+-1) {
		goto y
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto n
	}
o:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c4
	Q = 3
	Fn9120(m, b+2240, Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	g = R + base.I32_trunc_sat_f64_u(f2)
	bk = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bk)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693433952038289408
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = f3
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(c5)
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = f4
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(c6)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Q)
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[49])))
	if S != 0 {
		goto z
	}
	bl = Fn10115(m, 603832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(bl)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ar
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c9
	Fn9394(m, b+1968, b+1120, 2358960, b+1104)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
A:
	da = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	goto b
u:
	if ak == 0 {
		goto h
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cw
	a9 = Fn10003(m, b+1376)
	a = m.M
	if a9 == 0 {
		goto h
	}
	goto g
n:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cI
	Fn6924(m, b+2272, b+1248, b+1232)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cQ
	Fn6925(m, b+2240, l1, b+1216, b+1200)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cS
	N = 3
	Fn9120(m, b+2208, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	fY = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	f = O + base.I32_trunc_sat_f64_u(fY)
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = fZ
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cT)
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = f0
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cU)
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = f1
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(cV)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(N)
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[50])))
	if P != 0 {
		goto B
	}
	bh = Fn10115(m, 603776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(bh)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aq
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cY
	Fn9394(m, b+1968, b+1184, 2358888, b+1168)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
C:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c2
	Fn6919(m, l0, l1, b+1152, b+1136)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
y:
	if ap == 0 {
		goto o
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cE
	be = Fn10003(m, b+1264)
	a = m.M
	if be == 0 {
		goto o
	}
	goto n
B:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(P)
	goto C
z:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(S)
	goto A
i:
	bq = *(*int32)(unsafe.Add(a, _consts[51]))
	br = Fn10113(m, bq+7511, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(br)
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = j
	at = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = do
	Fn4002(m, l0, b+1024, l1, b+1008, b+992, b+976, b+960)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
v:
	if as == 0 {
		goto j
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dj
	bp = Fn10003(m, b+1040)
	a = m.M
	if bp == 0 {
		goto j
	}
	goto i
k:
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dy
	Fn10157(m, b+2256, b+880, 214592, 4576128)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dA
	Fn10157(m, b+2240, b+864, 165592, 4576200)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dC
	Fn10157(m, b+2224, b+848, 368, 4576272)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dG
	Fn10157(m, b+1968, b+832, 214592, 4576344)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	Fn10157(m, b+1968, b+816, 368, 4576416)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ax
	Fn10157(m, b+1968, b+800, 368, 4576488)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = az
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if dH&4294967167 != 67 {
		goto D
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dJ
E:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if dO&4294967167 != 67 {
		goto F
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dQ
G:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aC
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = o
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aD
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = o
	A = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = o
	Fn10143(m, b+2144, 5, b+1728)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dW
	Fn9879(m, b+1968, b+752, b+736)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = B
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dX
	if B == 1 {
		goto H
	}
	if base.I32_wrap_i64(B) == 1 {
		goto p
	}
c:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d2
	Fn10157(m, b+1968, b+688, 262976, 4576560)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = p
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aH
	if p == 0 {
		goto I
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	T = base.I32_trunc_sat_f64_u(f7)
	if p != 7 {
		goto q
	}
	if T != 0 {
		goto q
	}
I:
	Fn10017(m, 42, 97192)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if au == 0 {
		goto l
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dw
	bv = Fn10003(m, b+896)
	a = m.M
	if bv == 0 {
		goto l
	}
	goto k
D:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dL
	Fn9072(m, b+1968, b+784)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto E
F:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dS
	Fn9072(m, b+1968, b+768)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto G
d:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eS
	Y = 3
	Fn9120(m, b+2208, Y)
	a = m.M
	gb = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	h = t + base.I32_trunc_sat_f64_u(gb)
	bX = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bX)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693366194634227712
	gc = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = gc
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(eT)
	gd = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = gd
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(eU)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	if Z != 0 {
		goto J
	}
	bY = Fn10115(m, 604280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(bY)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eX
	Fn9394(m, b+1968, b+400, 2359392, b+384)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
K:
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e1
	Fn6919(m, b+2000, l1, b+368, b+352)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e3
	goto b
p:
	aE = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aF
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	Fn9879(m, b+1968, b+720, b+704)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aG
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d0
	if aG != 1 {
		goto c
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_ne(f6, float64(-1)) != 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	t = bG
	goto d
H:
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.F64_ne(f5, float64(-1)) != 0 {
		goto c
	}
	goto p
q:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if d3&4294967167 != 67 {
		goto L
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d5
M:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if ea&4294967167 != 67 {
		goto N
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ec
O:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = 4693437181853696000
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 4681425292198150144
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eh
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = 4693437319292649472
	Fn10143(m, b+2128, 5, b+1616)
	a = m.M
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ej
	Fn10157(m, b+2112, b+640, 214592, 4576632)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = el
	Fn10157(m, b+1968, b+624, 128032, 4576704)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if y == 0 {
		goto P
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if y != 7 {
		D = y
		I = H
		goto r
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		D = y
		I = H
		goto r
	}
P:
	D = 7
	I = float64(0)
r:
	U = 5
	Fn9120(m, b+2080, U)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	d = k + base.I32_trunc_sat_f64_u(f9)
	V = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693436494658928640
	ga = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ga
	em = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(em)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(V)
	bN = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bN)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693351213788299264
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(U)
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	if W != 0 {
		goto Q
	}
	bO = Fn10115(m, 604224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(bO)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	en = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ep
	Fn9394(m, b+1968, b+608, 2359320, b+592)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
R:
	if base.I32_wrap_i64(p) != 72 {
		goto S
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k+T)+12))
	if bQ == 0 {
		goto T
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = er
	Fn10157(m, b+2016, b+512, 111680, 4576776)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ex
	Fn9870(m, b+2048, b+496, b+480, b+464)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
U:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eE
	t = k
	goto d
L:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d7
	Fn9072(m, b+1968, b+672)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto M
N:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ee
	Fn9072(m, b+1968, b+656)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto O
Q:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(W)
	goto R
S:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eG
	Fn10157(m, b+1984, b+576, 111680, 6261792)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eM
	Fn9870(m, b+2064, b+560, b+544, b+528)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	t = k
	goto d
T:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	r = Fn10049(m, bT, 72)
	a = m.M
	s = k + r
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r + 16
	X = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ez
	Fn10109(m, r, X, b+448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(r)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eC
	Fn9301(m, b+2048, b+432, b+416)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto U
J:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(Z)
	goto K
m:
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e7
	Fn10157(m, b+1968, b+320, 97528, 4576920)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aM
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = e8
	if aM&4294967167 != 67 {
		goto V
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fa
W:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = 4693438281365323776
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = 4693438693682184192
	Fn10143(m, b+1968, 3, b+1520)
	a = m.M
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ff
	Fn10157(m, b+2128, b+288, 214592, 4576992)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fh
	Fn10157(m, b+2112, b+272, 128032, 4577064)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if z == 0 {
		goto X
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	if z != 7 {
		E = z
		K = J
		goto s
	}
	if base.I32_trunc_sat_f64_u(J) != 0 {
		E = z
		K = J
		goto s
	}
X:
	E = 7
	K = float64(0)
s:
	ab = 4
	Fn9120(m, b+2096, ab)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	gg = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	e = l + base.I32_trunc_sat_f64_u(gg)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(fd)
	b7 = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(b7)
	b8 = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4693368118779576320
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = gf
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	if ac != 0 {
		goto Y
	}
	b9 = Fn10115(m, 604384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(b9)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fk
	Fn9394(m, b+1968, b+256, 2359464, b+240)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
Z:
	if base.I32_wrap_i64(q) != 72 {
		goto aa
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l+aa)+12))
	if cb == 0 {
		goto ab
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fm
	Fn10157(m, b+2032, b+160, 111680, 4577136)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fs
	Fn9870(m, b+2064, b+144, b+128, b+112)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
ac:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fz
ad:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fN
	ae = 3
	Fn9120(m, b+2208, ae)
	a = m.M
	gh = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	i = l + base.I32_trunc_sat_f64_u(gh)
	ci = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693352519458357248
	gi = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = gi
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(fO)
	gj = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = gj
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(fP)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	if af != 0 {
		goto ae
	}
	cj = Fn10115(m, 604432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(cj)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fS
	Fn9394(m, b+1968, b+48, 2359536, b+32)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
af:
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fW
	Fn6919(m, l0, l1, b+16, b)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
V:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fc
	Fn9072(m, b+1968, b+304)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto W
Y:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ac)
	goto Z
aa:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fB
	Fn10157(m, b+1984, b+224, 111680, 6261864)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fH
	Fn9870(m, b+2080, b+208, b+192, b+176)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto ad
ab:
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	u = Fn10049(m, ce, 72)
	a = m.M
	v = l + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + 16
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fu
	Fn10109(m, u, ad, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(u)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fx
	Fn9301(m, b+2064, b+80, b+64)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto ac
ae:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(af)
	goto af
}
func Fn7100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ca, b, cb, cc, ao, c, s, cd, t, R, ce, ap, aq, ar, cf, cg int32
	var ch, as, u, ci, v, S, cj, at, au, av, ck, aw, w, cl, x, T int32
	var cm, ax, ay, az, cn, aA, y, co, z, U, cp, aB, aC, aD, cq, cr int32
	var aE, V, cs, ct, aF, A, cu, B, W, cv, aG, aH, aI, cw, cx, C int32
	var D, aJ, E, cy, F, X, cz, aK, aL, aM, cA, cB, cC, cD, cE, cF int32
	var G, Y, cG, aN, aO, aP, cH, aQ, aR, f, aS, Z, cI, cJ, cK, aT int32
	var cL, cM, cN, cO, cP, H, aa, cQ, aU, aV, aW, cR, aX, ab, cS, cT int32
	var aY, I, cU, J, ac, cV, aZ, a0, a1, cW, cX, a2, K, a3, a4, L int32
	var N, k, a5, ad, cY, cZ, a6, c0, c1, O, ae, c2, a7, a8, a9, c3 int32
	var ba, bb, g, bc, af, c4, c5, c6, bd, c7, c8, c9, da, db, P, ag int32
	var dc, be, bf, bg, dd, bh, ah, de, df, bi, dg, dh, di, dj, dk, dl int32
	var dm, bj, bk, dn, bl, l, do, Q, ai, dp, bm, bn, bo, dq, dr, ds int32
	var dt, bp, du, dv, dw, dx, dy, dz, dA, dB int32
	var d, dC, dD, dE, dF, aj, dG, dH, dI, dJ, dK, bq, dL, dM, dN, dO int64
	var br, bs, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, bt, bu, dZ, d0 int64
	var bv, bw, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, bx, by int64
	var ed, ee, ef, eg, eh, bz, ei, ej, ek, el, em, en, eo, ep, eq, er int64
	var es, bA, et, h, eu, ak, bB, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, eH, eI, n, eJ, eK, eL, al, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, bC, bD, eZ, i, bE, bF, e0, bG, e1 int64
	var bH, bI, e2, e3, e4, bJ, e5, e6, j, e7, am, bK, e8, e9, fa, fb int64
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, o, fn, fo, fp, an int64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, bL, fz, fA, bM, fB, fC, fD int64
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, bN, bO, f5, f6, f7 int64
	var f8, f9, ga, gb, bP, bQ, gc, gd, bR, ge, gf, gg, gh, bS, gi, gj int64
	var gk, gl, gm, gn, gp, gq, gr, bT, gs, gt, gu, gv, gw, gx, gy, bU int64
	var gz, gA, gB, gC, gD, gE, gF, bV, gG, gH, bW int64
	var gI, gJ, bX, bY, gK, gL, gM, gN, gO, gP, bZ, b0, gQ, gR, b1, gS float64
	var gT, e, gU, gV, gW, gX, gY, gZ, g0, b2, g1, p, g2, b3, g3, g4 float64
	var g5, g6, g7, q, g8, g9, b4, ha, r, hb, b5, hc, b6, b7, hd, he float64
	var b8, b9 float64
	ca = m.G0
	b = ca - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1536) {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cb-(b+1536)) < 131073 {
		goto r
	}
	Fn8678(m, b+1536)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	ao = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	gI = *(*float64)(unsafe.Add(a, uint32(l3)))
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dC == 7 {
		goto R
	}
	s = ao
S:
	if s == 0 {
		t = ao
		goto T
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cd
T:
	if t == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[56])))
	if int32(uint32(R)>>16) != t {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ap = c + ce
	aq = R & 65535
	ar = aq << 3
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dD
	gJ = *(*float64)(unsafe.Add(a, uint32(ap+ar+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gJ
U:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aj
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dG
	if 1 < uint64(aj+-1) {
		goto V
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) != 1 {
		goto l
	}
W:
	as = 0
	gK = *(*float64)(unsafe.Add(a, uint32(l3)))
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dL == 7 {
		goto X
	}
	u = as
Y:
	if u == 0 {
		v = as
		goto Z
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = ci
Z:
	if v == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[57])))
	if int32(uint32(S)>>16) != v {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	at = c + cj
	au = S & 65535
	av = au << 3
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dM
	gL = *(*float64)(unsafe.Add(a, uint32(at+av+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gL
aa:
	br = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = br
	aw = 0
	gM = *(*float64)(unsafe.Add(a, uint32(l3)))
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dP == 7 {
		goto ab
	}
	w = aw
ac:
	if w == 0 {
		x = aw
		goto ad
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cl
ad:
	if x == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[58])))
	if int32(uint32(T)>>16) != x {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	ax = c + cm
	ay = T & 65535
	az = ay << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dQ
	gN = *(*float64)(unsafe.Add(a, uint32(ax+az+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gN
ae:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dU
	aA = 0
	gO = *(*float64)(unsafe.Add(a, uint32(l3)))
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dV == 7 {
		goto af
	}
	y = aA
ag:
	if y == 0 {
		z = aA
		goto ah
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = co
ah:
	if z == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[59])))
	if int32(uint32(U)>>16) != z {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aB = c + cp
	aC = U & 65535
	aD = aC << 3
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dW
	gP = *(*float64)(unsafe.Add(a, uint32(aB+aD+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gP
ai:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bu
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bt
	Fn9878(m, b+1328, b+1152, b+1136)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if bw != 1 {
		goto aj
	}
	if bv != 1 {
		goto d
	}
	if base.F64_eq(bZ, b0) != 0 {
		goto f
	}
d:
	aF = 0
	gQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d9 == 7 {
		goto ak
	}
	A = aF
al:
	if A == 0 {
		B = aF
		goto am
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cu
am:
	if B == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[60])))
	if int32(uint32(W)>>16) != B {
		goto w
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aG = c + cv
	aH = W & 65535
	aI = aH << 3
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ea
	gR = *(*float64)(unsafe.Add(a, uint32(aG+aI+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gR
an:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bx
	Fn8719(m, b+3600, b+1040)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	b1 = float64(0)
	gS = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	if base.F64_eq(gS, b1) != 0 {
		goto ao
	}
	gT = *(*float64)(unsafe.Add(a, uint32(l3)))
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ed == 7 {
		goto ap
	}
	C = 0
aq:
	D = c + C
	e = b1
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = e
	aJ = 0
	gU = *(*float64)(unsafe.Add(a, uint32(l3)))
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ee == 7 {
		goto as
	}
	E = aJ
at:
	if E == 0 {
		F = aJ
		goto au
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = cy
au:
	if F == 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+4188840+F<<2&28)))
	if int32(uint32(X)>>16) != F {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	aK = c + cz
	aL = X & 65535
	aM = aL << 3
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ef
	gV = *(*float64)(unsafe.Add(a, uint32(aK+aM+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gV
av:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bz
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ei
	if base.I32_wrap_i64(bz) != 72 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 1
	gW = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	cB = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gW))))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(cB)
ax:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if el != 1 {
		goto ay
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	if base.F64_lt(e, gX) != 0 {
		goto y
	}
m:
	dn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dn == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = 0
	bO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bO
	bl = 0
	hd = *(*float64)(unsafe.Add(a, uint32(l3)))
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f5 == bO {
		goto aA
	}
	l = bl
aB:
	if l == 0 {
		Q = bl
		goto aC
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	Q = do
aC:
	if Q == 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[61])))
	if int32(uint32(ai)>>16) != Q {
		goto z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bm = c + dp
	bn = ai & 65535
	bo = bn << 3
	*(*int64)(unsafe.Add(a, uint32(bm+bo+ai&65528)+8)) = 0
	dq = 7
	*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))) = uint8(dq)
	Fn10056(m, l)
	a = m.M
aD:
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ds == 0 {
		goto aE
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gb
b:
	m.G0 = b + 3616
	return
a:
	return
R:
	s = base.I32_trunc_sat_f64_u(gI)
	goto S
s:
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dF
	Fn9162(m, b+3600, b+1232, 430904, 4188480)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto U
l:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ch == 0 {
		goto aF
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
	goto b
V:
	if aj == 0 {
		goto l
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dI
	cg = Fn10003(m, b+1216)
	a = m.M
	if cg != 0 {
		goto W
	}
	goto l
aF:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto b
X:
	u = base.I32_trunc_sat_f64_u(gK)
	goto Y
t:
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dO
	Fn9162(m, b+3600, b+1200, 214592, 4188552)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto aa
ab:
	w = base.I32_trunc_sat_f64_u(gM)
	goto ac
u:
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dS
	Fn9162(m, b+3600, b+1184, 430904, 4188624)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto ae
af:
	y = base.I32_trunc_sat_f64_u(gO)
	goto ag
v:
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dY
	Fn9162(m, b+3600, b+1168, 130592, 4188696)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto ai
f:
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dB == 0 {
		goto aG
	}
	gG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gH
	goto b
aj:
	aE = base.I32_wrap_i64(bv)
	V = base.I32_wrap_i64(bw)
	if V&-129 != 67 {
		goto aH
	}
	if aE&-129 == 67 {
		goto aI
	}
aH:
	if V != aE {
		goto d
	}
	if V != 4 {
		goto aJ
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d4
	cs = Fn10146(m, b+1120, b+1104)
	a = m.M
	if cs == 0 {
		goto f
	}
	goto d
aJ:
	if base.I32_trunc_sat_f64_u(bZ) == base.I32_trunc_sat_f64_u(b0) {
		goto f
	}
	goto d
aI:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d8
	ct = Fn10130(m, b+1088, b+1072)
	a = m.M
	if ct == 0 {
		goto d
	}
	goto f
ak:
	A = base.I32_trunc_sat_f64_u(gQ)
	goto al
w:
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ec
	Fn9162(m, b+3600, b+1056, 430904, 4188768)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto an
g:
	bp = c + l1
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bQ
	he = *(*float64)(unsafe.Add(a, uint32(bp)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = he
	if bQ != 6 {
		goto aK
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gd
	Fn8778(m, b+1296, b+144)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(bR+-1) {
		goto aL
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto A
	}
B:
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = e
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gC = *(*int64)(unsafe.Add(a, uint32(l3)))
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b))) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gB
	Fn9870(m, b+3600, b+32, b+16, b)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
C:
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dA == 0 {
		goto aM
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gF
	goto b
ao:
	aY = 0
	g3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eV == 7 {
		goto aN
	}
	I = aY
aO:
	if I == 0 {
		J = aY
		goto aP
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = cU
aP:
	if J == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[62])))
	if int32(uint32(ac)>>16) != J {
		goto D
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	aZ = c + cV
	a0 = ac & 65535
	a1 = a0 << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eW
	g4 = *(*float64)(unsafe.Add(a, uint32(aZ+a1+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = g4
aQ:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bC
	Fn9551(m, b+1488, b+1008)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	a2 = base.I32_trunc_sat_f64_u(g5)
	K = c + a2
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a3 < 1 {
		goto m
	}
	a4 = 0
	g6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eZ == 7 {
		goto aR
	}
	L = a4
aS:
	N = c + L
	k = a4
	a5 = a3
	ad = c
aT:
	if uint32(a5) <= uint32(k) {
		goto n
	}
	cY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cY) <= uint32(k) {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i = *(*int64)(unsafe.Add(a, uint32(ad+cZ)))
	if i == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(i) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = i
o:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bF
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e0
	if base.I32_wrap_i64(bF) != 0 {
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(a2)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bG
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e1
	Fn9424(m, b+1456, b+992, k)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
aV:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bH
	if L != 0 {
		goto aW
	}
	O = 0
aX:
	if O == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+4189704+O<<2&28)))
	if int32(uint32(ae)>>16) != O {
		goto E
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	a7 = c + c2
	a8 = ae & 65535
	a9 = a8 << 3
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = e2
	g7 = *(*float64)(unsafe.Add(a, uint32(a7+a9+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = g7
aY:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bJ
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e5
	ba = base.I32_wrap_i64(bJ)
	if ba != 72 {
		goto aZ
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if e6 != 1 {
		goto p
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.F64_gt(q, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto F
	}
	g = base.I32_trunc_sat_f64_u(q)
a0:
	if 2147483646 < uint32(g) {
		goto G
	}
	if base.F64_ne(q, base.F64_convert_i32_u(g)) != 0 {
		goto G
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	bc = base.I32_trunc_sat_f64_u(g8)
	af = c + bc
	c4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(c4) <= uint32(g) {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(c5) <= uint32(g) {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+c6+g<<3)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto a1
	}
	o = 1
	r = base.F64_reinterpret_i64(j)
H:
	if L != 0 {
		goto a2
	}
	P = 0
a3:
	if P == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+4189776+P<<2&28)))
	if int32(uint32(ag)>>16) != P {
		goto I
	}
	dc = *(*int32)(unsafe.Add(a, uint32(N)+12))
	be = c + dc
	bf = ag & 65535
	bg = bf << 3
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fn
	hb = *(*float64)(unsafe.Add(a, uint32(be+bg+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = hb
a4:
	an = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = an
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fq
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = o
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	if o != 1 {
		goto a5
	}
	if an != 1 {
		goto c
	}
	if base.F64_ne(r, b5) != 0 {
		goto c
	}
q:
	bi = c + l1
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(bi)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bL
	hc = *(*float64)(unsafe.Add(a, uint32(bi)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = hc
	if bL != 6 {
		goto a6
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fA
	Fn8778(m, b+1248, b+688)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(bM+-1) {
		goto a7
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto J
	}
K:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fZ
	Fn9870(m, b+3600, b+576, b+560, b+544)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
L:
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dm == 0 {
		goto a8
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f4
	goto b
ap:
	C = base.I32_trunc_sat_f64_u(gT)
	goto aq
as:
	E = base.I32_trunc_sat_f64_u(gU)
	goto at
x:
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eh
	Fn9162(m, b+3600, b+528, 430904, 4188840)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto av
aw:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ek
	Fn9872(m, b+1472, b+512)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto ax
y:
	if C != 0 {
		goto a9
	}
	G = 0
ba:
	if G == 0 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4188912+G<<2&28)))
	if int32(uint32(Y)>>16) != G {
		goto M
	}
	cG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aN = c + cG
	aO = Y & 65535
	aP = aO << 3
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eq
	gY = *(*float64)(unsafe.Add(a, uint32(aN+aP+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = gY
bb:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bA
	et = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = e
	aQ = base.I32_wrap_i64(bA)
	if aQ != 72 {
		goto bc
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto N
	}
	f = base.I32_trunc_sat_f64_u(e)
bd:
	if 2147483646 < uint32(f) {
		goto O
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto O
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aS = base.I32_trunc_sat_f64_u(gZ)
	Z = c + aS
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(cI) <= uint32(f) {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(cJ) <= uint32(f) {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+cK+f<<3)))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto be
	}
	n = 1
	p = base.F64_reinterpret_i64(h)
P:
	if C != 0 {
		goto bf
	}
	H = 0
bg:
	if H == 0 {
		goto Q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+4188984+H<<2&28)))
	if int32(uint32(aa)>>16) != H {
		goto Q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aU = c + cQ
	aV = aa & 65535
	aW = aV << 3
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eJ
	g2 = *(*float64)(unsafe.Add(a, uint32(aU+aW+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = g2
bh:
	al = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = al
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eM
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = n
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	if n != 1 {
		goto bi
	}
	if al != 1 {
		goto e
	}
	if base.F64_eq(p, b3) != 0 {
		goto g
	}
e:
	e = base.F64_add(e, float64(1))
	goto ar
ay:
	em = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ep
	cD = Fn10149(m, b+496, b+480)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != -1 {
		goto m
	}
	goto y
a9:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	G = cF
	goto ba
M:
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = es
	Fn9162(m, b+3600, b+432, 430904, 4188912)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto bb
j:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	n = eI
	p = g1
	goto P
bc:
	if aQ&-129 != 67 {
		goto bj
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eD
	Fn9060(m, b+3600, b+384, b+368)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto j
N:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bk
	}
	aR = 0
bl:
	f = aR
	goto bd
bk:
	aR = -1
	goto bl
O:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ez
	Fn9878(m, b+3600, b+352, b+336)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto j
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(aS)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bB
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ev
	Fn9424(m, b+3600, b+320, f)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto j
be:
	if h&4398046511104 == 0 {
		goto bm
	}
	aT = b + 3600
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	ak = eu
	b2 = g0
bn:
	if base.I32_wrap_i64(ak) != 0 {
		n = ak
		p = b2
		goto P
	}
	goto i
bm:
	ak = int64(uint64(h)>>43) & 255
	b2 = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto bn
bj:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eH
	Fn9878(m, b+3600, b+416, b+400)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto j
bf:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	H = cP
	goto bg
Q:
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eL
	Fn9162(m, b+3600, b+304, 214592, 4188984)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto bh
bi:
	aX = base.I32_wrap_i64(al)
	ab = base.I32_wrap_i64(n)
	if ab&-129 != 67 {
		goto bo
	}
	if aX&-129 == 67 {
		goto bp
	}
bo:
	if ab != aX {
		goto e
	}
	if ab != 4 {
		goto bq
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eQ
	cS = Fn10146(m, b+288, b+272)
	a = m.M
	if cS == 0 {
		goto g
	}
	goto e
bq:
	if base.I32_trunc_sat_f64_u(p) == base.I32_trunc_sat_f64_u(b3) {
		goto g
	}
	goto e
bp:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eU
	cT = Fn10130(m, b+256, b+240)
	a = m.M
	if cT == 0 {
		goto e
	}
	goto g
aN:
	I = base.I32_trunc_sat_f64_u(g3)
	goto aO
D:
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eY
	Fn9162(m, b+3600, b+1024, 430904, 4189632)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aQ
aR:
	L = base.I32_trunc_sat_f64_u(g6)
	goto aS
n:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bE
	goto o
aU:
	if i&4398046511104 != 0 {
		a6 = b + 3600
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto o
aW:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	O = c1
	goto aX
E:
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e4
	Fn9162(m, b+3600, b+976, 430904, 4189704)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto aY
k:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	ha = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	o = fm
	r = ha
	goto H
p:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fl
	Fn9878(m, b+3600, b+928, b+912)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto k
aZ:
	if ba&-129 != 67 {
		goto p
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if fd != 1 {
		goto p
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fh
	Fn9060(m, b+3600, b+960, b+944)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto k
F:
	if base.F64_gt(q, float64(0)) != 0 {
		goto br
	}
	bb = 0
bs:
	g = bb
	goto a0
br:
	bb = -1
	goto bs
G:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fc
	Fn9878(m, b+3600, b+896, b+880)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto k
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(bc)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bK
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e8
	Fn9424(m, b+3600, b+864, g)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto k
a1:
	if j&4398046511104 == 0 {
		goto bt
	}
	bd = b + 3600
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	am = e7
	b4 = g9
bu:
	if base.I32_wrap_i64(am) != 0 {
		o = am
		r = b4
		goto H
	}
	goto h
bt:
	am = int64(uint64(j)>>43) & 255
	b4 = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto bu
a2:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	P = db
	goto a3
I:
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fp
	Fn9162(m, b+3600, b+848, 214592, 4189776)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto a4
c:
	bj = k + 1
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if bj < bk {
		k = bj
		a5 = bk
		ad = ad + 8
		goto aT
	}
	goto m
a5:
	bh = base.I32_wrap_i64(an)
	ah = base.I32_wrap_i64(o)
	if ah&-129 != 67 {
		goto bv
	}
	if bh&-129 == 67 {
		goto bw
	}
bv:
	if ah != bh {
		goto c
	}
	if ah != 4 {
		goto bx
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fu
	de = Fn10146(m, b+832, b+816)
	a = m.M
	if de != 0 {
		goto c
	}
	goto q
bx:
	if base.I32_trunc_sat_f64_u(r) != base.I32_trunc_sat_f64_u(b5) {
		goto c
	}
	goto q
bw:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fy
	df = Fn10130(m, b+800, b+784)
	a = m.M
	if df != 0 {
		goto q
	}
	goto c
a6:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fO
	Fn10157(m, b+1376, b+768, 96720, 6236520)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fU = *(*int64)(unsafe.Add(a, uint32(l3)))
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fT
	Fn9876(m, b+3600, b+752, b+736, b+720, b+704)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto L
J:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fE
	Fn10157(m, b+1392, b+656, 96720, 4189848)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fJ
	Fn9876(m, b+3600, b+640, b+624, b+608, b+592)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto L
a7:
	if bM == 0 {
		goto K
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fC
	dg = Fn10003(m, b+672)
	a = m.M
	if dg == 0 {
		goto K
	}
	goto J
a8:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto b
az:
	Fn10017(m, 42, 96824)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	l = base.I32_trunc_sat_f64_u(hd)
	goto aB
z:
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f9
	Fn9166(m, b+3600, b+464, 130592, b+448, 4189920, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aD
aE:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto b
aK:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gr
	Fn10157(m, b+1376, b+224, 96720, 6236448)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bT
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = e
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gw
	Fn9876(m, b+3600, b+208, b+192, b+176, b+160)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto C
A:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gh
	Fn10157(m, b+1392, b+112, 96720, 4189560)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = e
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gm
	Fn9876(m, b+3600, b+96, b+80, b+64, b+48)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto C
aL:
	if bR == 0 {
		goto B
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gf
	du = Fn10003(m, b+128)
	a = m.M
	if du == 0 {
		goto B
	}
	goto A
aM:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto b
aG:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(l0))) = bW
	goto b
}
func Fn7831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ck, b, cl, cm, ak, al, cn, co, cp, d, u, o, v, cq, e, am int32
	var cr, cs, ct, cu, cv, cw, cx, w, an, ao, ap, aq, S, T, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, x, cM, ar, U int32
	var cN, as, cO, cP, y, at, V, cQ, cR, p, au, av, cS, cT, cU, aw int32
	var ax, ay, az, aA, cV, aB, aC, cW, cX, aD, W, cY, cZ, q, aE, aF int32
	var c0, c1, c2, aG, aH, aI, aJ, aK, c3, aL, aM, c4, c5, c6, c7, c8 int32
	var c9, da, db, aN, aO, aP, aQ, aR, aS, dc, aT, aU, X, z, dd, de int32
	var df, dg, f, aV, dh, A, B, di, aW, dj, dk, dl, aX, aY, Y, C int32
	var dm, dn, do, dp, g, aZ, dq, D, E, dr, a0, a1, ds, dt, a2, a3 int32
	var a4, du, dv, dw, dx, dy, F, G, a5, dz, dA, dB, dC, dD, dE, dF int32
	var dG, H, I, a6, dH, dI, dJ, dK, J, K, a7, dL, dM, dN, dO, a8 int32
	var dP, dQ, dR, dS, dT, dU, dV, dW int32
	var c, Z, dX, dY, dZ, a9, ba, d0, d1, d2, d3, d4, bb, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, bc, bd, be, bf, ed, aa, bg, bh, ee, ef, bi int64
	var bj, ab, eg, eh, bk, ei, ej, ek, el, em, en, eo, ep, eq, bl, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, bm, eN, eO, bn, bo, eP, eQ, bp, bq, eR, eS int64
	var eT, eU, eV, eW, eX, eY, k, eZ, e0, br, bs, e1, e2, bt, bu, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int64
	var fk, fl, fm, fn, bv, bw, fo, fp, fq, fr, fs, ft, bx, by, fu, fv int64
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, bz, bA, bB, fI int64
	var fJ, fK, fL, fM, fN, L, fO, fP, fQ, N, O, fR, fS, fT, fU, fV int64
	var fW, fX, fY, P, fZ, f0, f1, Q, R, f2, f3, ac, f4, f5, f6, f7 int64
	var f8, f9, bC, ga, gb, gc, gd, ge, gf, bD, bE, bF, bG, gg, gh, gi int64
	var gj, gk, gl, gm, gn, bH, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int64
	var gz, bI, gA, gB, gC, gD, gE, gF, gG, gH, bJ, bK, bL, bM, bN, bO int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, bP, gQ, gR, gS, gT, gU, bQ, bR int64
	var bS, bT, bU, bV, gV, gW, gX, gY, gZ, g0, g1, g2, bW, g3, g4, g5 int64
	var g6, g7, r, g8, g9, bX, bY, ad, bZ, ha, hb, b0, b1, hc, hd, he int64
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int64
	var hs, ht, b2, hu, hv, b3, b4, s, b5, b6, hw, hx, b7, b8, l, hy float64
	var hz, h, hA, hB, b9, ae, ca, hC, hD, i, hE, cb, af, cc, hF, n float64
	var cd, ag, ce, cf, j, ah, ai, aj, hG, cg, ch, ci, cj, t, hH, hI float64
	ck = m.G0
	b = ck - 4288
	m.G0 = b
	if 33030144 <= uint32(b+2224) {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cl-(b+2224)) < 131073 {
		goto g
	}
	Fn8678(m, b+2224)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
g:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if Z == c {
		goto h
	}
	hs = *(*float64)(unsafe.Add(a, uint32(l4)))
	ak = base.I32_trunc_sat_f64_u(hs)
	if Z != 7 {
		goto u
	}
	if ak == 0 {
		goto h
	}
u:
	if base.I32_wrap_i64(Z) != 72 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = *(*int32)(unsafe.Add(a, uint32(al+ak)))
	d = al
	b2 = base.F64_convert_i32_u(cn)
	a9 = 1
w:
	u = d + l1
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(u)+304)))
	hu = *(*float64)(unsafe.Add(a, uint32(u)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ba
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d0
	o = b + 1920
	v = b + 1608
	cq = m.G0
	e = cq - 48
	m.G0 = e
	am = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if am == 6 {
		goto x
	}
	if am != 33 {
		goto y
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d2
	Fn8721(m, e+32, e+16)
	a = m.M
	d3 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = d4
	Fn8779(m, o, e)
	a = m.M
i:
	m.G0 = e + 48
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(bb+-1) {
		goto z
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243456)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	dV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dV == 0 {
		goto A
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hp
	Fn10004(m, l0, b+1432, b+1416)
	a = m.M
B:
	m.G0 = b + 4288
	return
h:
	Fn10017(m, 42, 96968)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dY
	Fn9872(m, b+4272, b+1624)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	ht = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	d = cp
	b2 = ht
	a9 = dZ
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	hv = *(*float64)(unsafe.Add(a, uint32(v)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+base.I32_trunc_sat_f64_u(hv))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[65]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(ct)>>4) & 1)
	goto i
y:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto i
j:
	Fn9120(m, b+2160, 4)
	a = m.M
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d8
	Fn10157(m, b+2144, b+1576, 376, 3746328)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ec
	Fn9306(m, b+4272, b+1560, b+1544)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bd = bc + -1
	if 3 < uint64(bd) {
		goto d
	}
	switch base.I32_wrap_i64(bd) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto C
	}
	be = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(be) {
		goto D
	}
	bf = be
E:
	aa = bf
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aa
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bh
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bh
	Fn9895(m, b+2192, b+1528, b+1512, b+1496, 1, b+1912)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	w = 0
	an = 2
	ao = Fn10106(m, w, an)
	a = m.M
	ap = d + ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = w
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(ao)
	aq = Fn10106(m, w, an)
	a = m.M
	S = d + aq
	*(*int32)(unsafe.Add(a, uint32(S))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bi
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(aq)
	T = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	b5 = float64(0)
	ab = bj
F:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eh
	Fn10157(m, b+4272, b+1480, 125312, 3746400)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = b6
	if bk != 1 {
		goto n
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if ei != 1 {
		goto n
	}
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.F64_lt(b6, hw) != 0 {
		goto o
	}
	goto l
z:
	if bb == 0 {
		goto k
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d6
	cu = Fn10003(m, b+1592)
	a = m.M
	if cu == 0 {
		goto k
	}
	goto j
d:
	aa = bc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto m
C:
	if base.F64_ge(s, float64(0)) == 0 {
		goto G
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto d
	}
G:
	ed = Fn9997(m, s)
	a = m.M
	aa = ed
	goto m
D:
	bf = 9221120237041090560
	goto E
H:
	Fn10017(m, 42, 96824)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	en = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eo
	Fn7828(m, b+2176, l1, b+1400)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eq
	Fn7829(m, b+2160, b+1384)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if ab&4294967167 != 67 {
		goto J
	}
	if bl&4294967167 != 67 {
		goto e
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eu
	Fn10122(m, b+4272, b+1336, b+1320)
	a = m.M
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ew
p:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eG
	Fn7828(m, b+2176, l1, b+1304)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eI
	Fn7829(m, b+2032, b+1288)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eM
	Fn7830(m, b+4272, l1, b+1272, b+1256)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if 1 < uint64(bm+-1) {
		goto K
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) != 1 {
		goto f
	}
L:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fB
	Fn7828(m, b+2176, l1, b+1224)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fD
	Fn7829(m, b+2000, b+1208)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fF
	Fn7828(m, b+2176, l1, b+1192)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fH
	Fn7829(m, b+1984, b+1176)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if base.I32_wrap_i64(bz) != 4 {
		goto M
	}
	bA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bA
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bB
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bB
	Fn9070(m, b+4272, 6, b+1144, b+1128)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fL
	hF = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	j = hF
N:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aS = base.I32_trunc_sat_f64_s(j)
O:
	if aS == 0 {
		goto P
	}
	dc = 6
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[67]))))
	X = aT * 12
	z = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[68])))
	dd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[69])))
	if uint32(dd) <= uint32(z) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[68]))) = z + aU
	de = *(*int32)(unsafe.Add(a, _consts[70]))
	df = 72
	*(*uint8)(unsafe.Add(a, uint32(de+int32(uint32(z)>>4)))) = uint8(df)
	f = z
R:
	aV = 0
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	A = dh + f
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	L = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if L&-129 != 67 {
		goto S
	}
	B = -32
T:
	di = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[71])))
	if di != base.I32_trunc_sat_f64_u(ah) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[72]))) = 0
U:
	aW = B + 4
	if aW != 0 {
		B = aW
		goto T
	}
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1832)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = L
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fO
	Fn10112(m, f, 0, b+1112)
	a = m.M
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fQ
	Fn10112(m, f, 1, b+1096)
	a = m.M
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = N
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = N
	Fn10112(m, f, 2, b+1080)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = N
	Fn10112(m, f, 3, b+1064)
	a = m.M
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fS
	Fn10112(m, f, 4, b+1048)
	a = m.M
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fU
	Fn7828(m, b+2160, l1, b+1032)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fW
	Fn7829(m, b+1784, b+1016)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fY
	Fn10112(m, f, 5, b+1000)
	a = m.M
	a1 = f
	aj = ah
	ac = L
V:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f4
	f5 = int64(*(*uint8)(unsafe.Add(a, uint32(u)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f5
	hG = *(*float64)(unsafe.Add(a, uint32(u)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hG
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f9
	Fn7830(m, b+4272, l1, b+904, b+888)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if 1 < uint64(bC+-1) {
		goto W
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto r
	}
b:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if dC == 0 {
		goto I
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gF
	Fn9166(m, b+4272, b+664, 435976, b+648, 3746688, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gH
	dE = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if dE == 0 {
		goto X
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bK
	bL = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bL
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bM
	Fn9303(m, b+4272, b+632, b+616, -378767545)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bN
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gL
	Fn9870(m, b+4272, b+600, b+584, b+568)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gN
Y:
	dI = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if dI == 0 {
		goto Z
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bR
	bS = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bT
	Fn9303(m, b+4272, b+504, b+488, -378767545)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gY
	Fn9870(m, b+4272, b+472, b+456, b+440)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g0
	t = aj
	r = ac
c:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g9
	Fn10157(m, b+4272, b+104, 125312, 3746472)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	Fn9067(m, b+4272, b+88)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ad
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bZ
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ad
	if base.I32_wrap_i64(ad) != 4 {
		goto aa
	}
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = b0
	b1 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	Fn9085(m, b+2064, b+72)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	a8 = base.B2i32(hc == 1)
ab:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if hd != 1 {
		goto s
	}
	if a8 == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
	hH = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	hI = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_add(hH, hI)
ac:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if dQ == 0 {
		goto H
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hl
	Fn9166(m, b+4272, b+24, 125312, b+8, 3746544, 1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	b5 = t
	ab = r
	goto F
n:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = em
	cz = Fn10149(m, b+1464, b+1448)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != -1 {
		goto l
	}
	goto o
e:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eA
	Fn9559(m, b+4272, b+1368, b+1352)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eC
	goto p
J:
	if ab != 1 {
		goto e
	}
	if bl != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	hx = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_add(b5, hx)
	goto p
f:
	cI = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if cI == 0 {
		goto ad
	}
	bn = 4686542969069633536
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bo
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bo
	Fn9303(m, b+4272, b+376, b+360, 394662465)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bp
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eS
	Fn9881(m, b+2176, b+344, b+328)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
ae:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eY
	l = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if k&-129 != 67 {
		goto af
	}
	x = -32
ag:
	cM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71])))
	if cM != base.I32_trunc_sat_f64_u(l) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72]))) = 0
ah:
	ar = x + 4
	if ar != 0 {
		x = ar
		goto ag
	}
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = l
	U = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if U == 72 {
		goto ai
	}
	if U == 81 {
		goto aj
	}
	if U != 0 {
		goto ak
	}
	Fn10017(m, 42, 96824)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if bm == 0 {
		goto f
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eO
	cH = Fn10003(m, b+1240)
	a = m.M
	if cH != 0 {
		goto L
	}
	goto f
ad:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eU
	Fn8734(m, b+4272, b+312)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eW
	goto ae
ak:
	bv = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bv
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bw
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fr
	Fn9292(m, b+4272, b+200, b+184, b+168)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ft
	bx = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bx
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fx
	Fn9292(m, b+4272, b+152, b+136, b+120)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fz
	t = l
	r = k
	goto c
aj:
	if k == 1 {
		h = l
		goto al
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	if cO != 1 {
		goto am
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e4
an:
	hz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	h = hz
al:
	hA = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	y = d + base.I32_trunc_sat_f64_u(hA)
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at != -1 {
		aA = at
		goto ao
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e8
	V = b + 280
	cQ = 0
	cR = m.G0
	p = cR - 16
	m.G0 = p
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	hB = *(*float64)(unsafe.Add(a, uint32(V)))
	av = au + base.I32_trunc_sat_f64_u(hB)
	cS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(av)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(cS-cT+au)))
	if cU&2147483647 == 2147483646 {
		az = cQ
		goto ap
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(p))) = fa
	aw = Fn9061(m, p)
	a = m.M
	ax = 0
	if ax < aw {
		goto aq
	}
	ay = ax
ar:
	az = ay
ap:
	m.G0 = p + 16
	aA = az
ao:
	if uint32(aA) < 3 {
		goto as
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
au:
	*(*uint8)(unsafe.Add(a, uint32(d+cV+6))) = uint8(aC)
as:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if fd != 1 {
		goto av
	}
	hC = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	i = hC
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if aD != -1 {
		aK = aD
		goto ax
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fj
	W = b + 248
	cY = 0
	cZ = m.G0
	q = cZ - 16
	m.G0 = q
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	hE = *(*float64)(unsafe.Add(a, uint32(W)))
	aF = aE + base.I32_trunc_sat_f64_u(hE)
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(c0-c1+aE)))
	if c2&2147483647 == 2147483646 {
		aJ = cY
		goto ay
	}
	fk = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fl
	aG = Fn9061(m, q)
	a = m.M
	aH = 0
	if aH < aG {
		goto az
	}
	aI = aH
aA:
	aJ = aI
ay:
	m.G0 = q + 16
	aK = aJ
ax:
	if uint32(aK) < 4 {
		goto aB
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto aC
	}
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
aD:
	*(*uint8)(unsafe.Add(a, uint32(d+c3+7))) = uint8(aM)
aB:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fn
	t = l
	r = k
	goto c
ai:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e0
	hy = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	as = base.I32_trunc_sat_f64_u(hy)
	Fn10112(m, as, 2, b+232)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = br
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e2
	Fn10112(m, as, 3, b+216)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bt
	t = l
	r = k
	goto c
am:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e6
	Fn9062(m, b+4272, b+296)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto an
aq:
	ay = aw
	goto ar
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aB = 0
		goto aE
	}
	b9 = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), b9)), h)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto aF
	}
	ca = ae
aG:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ca))
aE:
	aC = aB
	goto au
aF:
	ca = base.F64_add(ae, b9)
	goto aG
av:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if cW != 1 {
		goto aH
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ff
aI:
	hD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	i = hD
	goto aw
aH:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fh
	Fn9062(m, b+4272, b+264)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aI
az:
	aI = aG
	goto aA
aC:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aL = 0
		goto aJ
	}
	cb = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cb)), i)
	if base.F64_lt(af, float64(0)) != 0 {
		goto aK
	}
	cc = af
aL:
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cc))
aJ:
	aM = aL
	goto aD
aK:
	cc = base.F64_add(af, cb)
	goto aL
M:
	if bz == 1 {
		aN = b + 1984
		goto aM
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fN
	Fn9067(m, b+4272, b+1160)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aN = b + 4272
aM:
	n = *(*float64)(unsafe.Add(a, uint32(aN)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aN
	}
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	cf = base.F64_convert_i32_u(aP & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = cf
	j = cf
	goto N
aN:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aO = 0
		goto aP
	}
	cd = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cd)), n)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto aQ
	}
	ce = ag
aR:
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
aP:
	aP = aO
	goto aO
aQ:
	ce = base.F64_add(ag, cd)
	goto aR
q:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aS
	}
	aQ = 2147483647
aT:
	if base.F64_ne(j, j) != 0 {
		goto aU
	}
	aR = aQ
aV:
	aS = aR
	goto O
aS:
	aQ = -2147483648
	goto aT
aU:
	aR = 0
	goto aV
P:
	dl = 5
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[67]))))
	Y = aX * 12
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[68])))
	dm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[69])))
	if uint32(dm) <= uint32(C) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[68]))) = C + aY
	dn = *(*int32)(unsafe.Add(a, _consts[70]))
	do = 72
	*(*uint8)(unsafe.Add(a, uint32(dn+int32(uint32(C)>>4)))) = uint8(do)
	g = C
aX:
	aZ = 0
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	D = dq + g
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	ai = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	P = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if P&-129 != 67 {
		goto aY
	}
	E = -32
aZ:
	dr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	if dr != base.I32_trunc_sat_f64_u(ai) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72]))) = 0
a0:
	a0 = E + 4
	if a0 != 0 {
		E = a0
		goto aZ
	}
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+1768)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = P
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fZ
	Fn10112(m, g, 0, b+984)
	a = m.M
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f1
	Fn10112(m, g, 1, b+968)
	a = m.M
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Q
	Fn10112(m, g, 2, b+952)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Q
	Fn10112(m, g, 3, b+936)
	a = m.M
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f3
	Fn10112(m, g, 4, b+920)
	a = m.M
	a1 = g
	aj = ai
	ac = P
	goto V
Q:
	dg = Fn10019(m, aU, 72)
	a = m.M
	f = dg
	goto R
aW:
	dp = Fn10019(m, aY, 72)
	a = m.M
	g = dp
	goto aX
r:
	a2 = 0
	a3 = Fn10106(m, a2, 2)
	a = m.M
	a4 = d + a3
	*(*int32)(unsafe.Add(a, uint32(a4))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(a3)
t:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gd
	Fn7828(m, b+2176, l1, b+856)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gf
	Fn7829(m, b+1936, b+840)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if dw == 0 {
		goto a1
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bD
	Fn10157(m, b+2080, b+824, 111680, 3746616)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bF
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gj
	Fn9870(m, b+4272, b+808, b+792, b+776)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gl
a2:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gz
	Fn7830(m, b+4272, l1, b+712, b+696)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if 1 < uint64(bI+-1) {
		goto a3
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto t
	}
	goto b
W:
	if bC == 0 {
		goto b
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gb
	dt = Fn10003(m, b+872)
	a = m.M
	if dt == 0 {
		goto b
	}
	goto r
a1:
	F = Fn10049(m, T, 72)
	a = m.M
	G = d + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F + 16
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gn
	Fn10109(m, F, a5, b+760)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1720)) = base.F64_convert_i32_u(F)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bH
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gr
	Fn9301(m, b+4272, b+744, b+728)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gt
	goto a2
a3:
	if bI == 0 {
		goto b
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gB
	dB = Fn10003(m, b+680)
	a = m.M
	if dB != 0 {
		goto t
	}
	goto b
X:
	H = Fn10049(m, T, 72)
	a = m.M
	I = d + H
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H + 16
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gP
	Fn10109(m, H, a6, b+552)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1688)) = base.F64_convert_i32_u(H)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gS
	Fn9301(m, b+4272, b+536, b+520)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gU
	goto Y
Z:
	J = Fn10049(m, T, 72)
	a = m.M
	K = d + J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J + 16
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g2
	Fn10109(m, J, a7, b+424)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1656)) = base.F64_convert_i32_u(J)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bW
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g5
	Fn9301(m, b+4272, b+408, b+392)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g7
	t = aj
	r = ac
	goto c
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = 4607182418800017408
	a8 = 1
	goto ab
s:
	he = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hh
	Fn9558(m, b+2048, b+56, b+40)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto ac
A:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hr
	goto B
}
func Fn8280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cy, b, cz, cA, cB, ar, c, s, cC, t, V, cD, as, at, au, cE int32
	var cF, av, u, cG, v, W, cH, aw, ax, ay, cI, cJ, az, w, cK, x int32
	var X, cL, aA, aB, aC, cM, cN, aD, y, cO, z, Y, cP, aE, aF, aG int32
	var cQ, cR, aH, A, cS, B, Z, cT, aI, aJ, aK, cU, cV, aL, C, cW int32
	var D, aa, cX, aM, aN, aO, cY, cZ, aP, E, c0, F, ab, c1, aQ, aR int32
	var aS, c2, c3, aT, G, c4, H, ac, c5, aU, aV, aW, c6, c7, aX, I int32
	var c8, J, ad, c9, aY, aZ, a0, da, db, a1, K, dc, L, ae, dd, a2 int32
	var a3, a4, de, df, a5, N, dg, O, af, dh, a6, a7, a8, di, dj, dk int32
	var ag, dl, a9, dm, dn, do, ba, ah, dp, dq, dr, bb, ds, dt, bc, g int32
	var du, dv, dw, bd, dx, dy, dz, be, l, dA, P, ai, dB, bf, bg, bh int32
	var bi, dC, dD, bj, n, dE, Q, aj, dF, bk, bl, bm, bn, dG, bo, o int32
	var dH, R, ak, dI, bp, bq, br, bs, dJ, dK, dL, bt, p, dM, S, al int32
	var dN, bu, bv, bw, bx, dO, by, T, dP, U, am, dQ, bz, bA, bB, dR int32
	var dS, dT, bC, e, dU, dV, bD, dW, dX, dY, bE, f, dZ, d0, bF, d1 int32
	var d2, bG, h, bH, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, el int32
	var d, bI, em, en, bJ, eo, bK, ep, eq, er, es, et, eu, bL, bM, ev int64
	var ew, ex, ey, ez, eA, bN, bO, eB, eC, eD, eE, eF, eG, bP, bQ, eH int64
	var eI, eJ, eK, eL, eM, bR, bS, eN, eO, eP, eQ, eR, eS, bT, bU, eT int64
	var eU, eV, eW, eX, eY, bV, bW, eZ, e0, e1, e2, e3, e4, bX, bY, e5 int64
	var e6, e7, e8, e9, fa, bZ, b0, fb, fc, fd, fe, ff, fg, b1, b2, fh int64
	var fi, fj, fk, fl, fm, b3, b4, fn, fo, fp, fq, fr, b5, fs, ft, fu int64
	var fv, b6, fw, fx, fy, fz, fA, an, b7, fB, fC, fD, q, b8, fE, fF int64
	var fG, fH, fI, fJ, fK, fL, b9, fM, ca, cb, fN, fO, fP, fQ, fR, fS int64
	var cc, fT, fU, fV, cd, ce, fW, fX, fY, fZ, f0, f1, cf, f2, cg, f3 int64
	var f4, f5, f6, f7, f8, f9, ch, ga, gb, gc, gd, ge, gf, gg, ci, gh int64
	var gi, gj, gk, gl, gm, cj, ck, i, cl, ao, gn, gp, gq, gr, gs, gt int64
	var gu, gv, gw, gx, gy, gz, gA, gB, j, cm, gC, gD, gE, ap, cn, gF int64
	var gG, gH, gI, gJ, k, co, gK, gL, aq, gM, cp, gN, gO, gP, gQ, gR int64
	var cq, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int64
	var cr, cs, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, ct, hh float64
	var cu, hi, hj, r, cv, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu float64
	var cw, hv, hw, hx, hy, cx, hz, hA, hB float64
	cy = m.G0
	b = cy - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1376) {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cz-(b+1376)) < 131073 {
		goto d
	}
	Fn8678(m, b+1376)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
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
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(bI+-1) {
		goto E
	}
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 435312)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bJ
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eo
	if base.I32_wrap_i64(bJ) == 0 {
		goto F
	}
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bK
	ar = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	g5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ep == 7 {
		goto G
	}
	s = ar
H:
	if s == 0 {
		t = ar
		goto I
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cC
I:
	if t == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[74])))
	if int32(uint32(V)>>16) != t {
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	as = c + cD
	at = V & 65535
	au = at << 3
	*(*int64)(unsafe.Add(a, uint32(as+au+V&65528)+8)) = 0
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))) = uint8(cE)
J:
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eu
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bL
	if base.I32_wrap_i64(bL) == 0 {
		goto K
	}
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bM
	av = 0
	g6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ev == 7 {
		goto L
	}
	u = av
M:
	if u == 0 {
		v = av
		goto N
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cG
N:
	if v == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[75])))
	if int32(uint32(W)>>16) != v {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aw = c + cH
	ax = W & 65535
	ay = ax << 3
	*(*int64)(unsafe.Add(a, uint32(aw+ay+W&65528)+8)) = 0
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))) = uint8(cI)
O:
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eA
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bN
	if base.I32_wrap_i64(bN) == 0 {
		goto P
	}
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bO
	az = 0
	g7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eB == 7 {
		goto Q
	}
	w = az
R:
	if w == 0 {
		x = az
		goto S
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cK
S:
	if x == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[76])))
	if int32(uint32(X)>>16) != x {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aA = c + cL
	aB = X & 65535
	aC = aB << 3
	*(*int64)(unsafe.Add(a, uint32(aA+aC+X&65528)+8)) = 0
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))) = uint8(cM)
T:
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eG
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bP
	if base.I32_wrap_i64(bP) == 0 {
		goto U
	}
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bQ
	aD = 0
	g8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eH == 7 {
		goto V
	}
	y = aD
W:
	if y == 0 {
		z = aD
		goto X
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cO
X:
	if z == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[77])))
	if int32(uint32(Y)>>16) != z {
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aE = c + cP
	aF = Y & 65535
	aG = aF << 3
	*(*int64)(unsafe.Add(a, uint32(aE+aG+Y&65528)+8)) = 0
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))) = uint8(cQ)
Y:
	eM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eM
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bR
	if base.I32_wrap_i64(bR) == 0 {
		goto Z
	}
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bS
	aH = 0
	g9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eN == 7 {
		goto aa
	}
	A = aH
ab:
	if A == 0 {
		B = aH
		goto ac
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cS
ac:
	if B == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[78])))
	if int32(uint32(Z)>>16) != B {
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aI = c + cT
	aJ = Z & 65535
	aK = aJ << 3
	*(*int64)(unsafe.Add(a, uint32(aI+aK+Z&65528)+8)) = 0
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))) = uint8(cU)
ad:
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bT
	if base.I32_wrap_i64(bT) == 0 {
		goto ae
	}
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bU
	aL = 0
	ha = *(*float64)(unsafe.Add(a, uint32(l3)))
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eT == 7 {
		goto af
	}
	C = aL
ag:
	if C == 0 {
		D = aL
		goto ah
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cW
ah:
	if D == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[79])))
	if int32(uint32(aa)>>16) != D {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	aM = c + cX
	aN = aa & 65535
	aO = aN << 3
	*(*int64)(unsafe.Add(a, uint32(aM+aO+aa&65528)+8)) = 0
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))) = uint8(cY)
ai:
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eY
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bV
	if base.I32_wrap_i64(bV) == 0 {
		goto aj
	}
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bW
	aP = 0
	hb = *(*float64)(unsafe.Add(a, uint32(l3)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eZ == 7 {
		goto ak
	}
	E = aP
al:
	if E == 0 {
		F = aP
		goto am
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = c0
am:
	if F == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[80])))
	if int32(uint32(ab)>>16) != F {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	aQ = c + c1
	aR = ab & 65535
	aS = aR << 3
	*(*int64)(unsafe.Add(a, uint32(aQ+aS+ab&65528)+8)) = 0
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))) = uint8(c2)
an:
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e4
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bX
	if base.I32_wrap_i64(bX) == 0 {
		goto ao
	}
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bY
	aT = 0
	hc = *(*float64)(unsafe.Add(a, uint32(l3)))
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e5 == 7 {
		goto ap
	}
	G = aT
aq:
	if G == 0 {
		H = aT
		goto ar
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = c4
ar:
	if H == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[81])))
	if int32(uint32(ac)>>16) != H {
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	aU = c + c5
	aV = ac & 65535
	aW = aV << 3
	*(*int64)(unsafe.Add(a, uint32(aU+aW+ac&65528)+8)) = 0
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))) = uint8(c6)
as:
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fa
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bZ
	if base.I32_wrap_i64(bZ) == 0 {
		goto at
	}
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = b0
	aX = 0
	hd = *(*float64)(unsafe.Add(a, uint32(l3)))
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fb == 7 {
		goto au
	}
	I = aX
av:
	if I == 0 {
		J = aX
		goto aw
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = c8
aw:
	if J == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[82])))
	if int32(uint32(ad)>>16) != J {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	aY = c + c9
	aZ = ad & 65535
	a0 = aZ << 3
	*(*int64)(unsafe.Add(a, uint32(aY+a0+ad&65528)+8)) = 0
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))) = uint8(da)
ax:
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fg
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b1
	if base.I32_wrap_i64(b1) == 0 {
		goto ay
	}
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = b2
	a1 = 0
	he = *(*float64)(unsafe.Add(a, uint32(l3)))
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fh == 7 {
		goto az
	}
	K = a1
aA:
	if K == 0 {
		L = a1
		goto aB
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = dc
aB:
	if L == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[83])))
	if int32(uint32(ae)>>16) != L {
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	a2 = c + dd
	a3 = ae & 65535
	a4 = a3 << 3
	*(*int64)(unsafe.Add(a, uint32(a2+a4+ae&65528)+8)) = 0
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))) = uint8(de)
aC:
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fm
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b3
	if base.I32_wrap_i64(b3) == 0 {
		goto aD
	}
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = b4
	a5 = 0
	hf = *(*float64)(unsafe.Add(a, uint32(l3)))
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fn == 7 {
		goto aE
	}
	N = a5
aF:
	if N == 0 {
		O = a5
		goto aG
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = dg
aG:
	if O == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[84])))
	if int32(uint32(af)>>16) != O {
		goto q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	a6 = c + dh
	a7 = af & 65535
	a8 = a7 << 3
	*(*int64)(unsafe.Add(a, uint32(a6+a8+af&65528)+8)) = 0
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))) = uint8(di)
aH:
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if b5 == 0 {
		goto r
	}
	if b5 != 7 {
		goto aI
	}
	hg = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(hg) == 0 {
		goto r
	}
aI:
	fs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ft
	Fn10157(m, b+1360, b+688, 214592, 3711840)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	ct = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ct
	ag = c + l1
	dl = *(*int32)(unsafe.Add(a, uint32(ag)))
	a9 = c + dl
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(a9)+288)))
	hh = *(*float64)(unsafe.Add(a, uint32(a9)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b6
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fw
	Fn10157(m, b+1296, b+672, 268120, 3711912)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fA
	Fn9900(m, b+1328, b+656, b+640)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	an = 0
	cu = float64(0)
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if b7 == an {
		q = an
		r = cu
		goto s
	}
	if b7 != 7 {
		goto aJ
	}
	hi = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(hi) == 0 {
		q = an
		r = cu
		goto s
	}
aJ:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fC
	Fn10157(m, b+3472, b+624, 430584, 3711984)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	hj = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	q = fD
	r = hj
s:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = q
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(l4)))
	if q != 1 {
		goto aK
	}
	if b8 != 1 {
		goto b
	}
	if base.F64_eq(r, cv) != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ct
	dr = *(*int32)(unsafe.Add(a, uint32(ag)))
	bb = c + dr
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(bb)+288)))
	hk = *(*float64)(unsafe.Add(a, uint32(bb)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b9
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fM
	Fn10157(m, b+3472, b+512, 268120, 3712056)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ca
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fQ
	Fn9901(m, b+3472, b+496, b+480, b+464)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fS
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	g = c + bc
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(g)+304)))
	hl = *(*float64)(unsafe.Add(a, uint32(g)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cc
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fT
	Fn9067(m, b+1312, b+448)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fV
	dv = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if dv != 4 {
		goto aL
	}
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cd
	ce = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cd
	Fn9085(m, b+1264, b+432)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	bd = base.B2i32(fW == 1)
aM:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if fX != 1 {
		goto t
	}
	if bd == 0 {
		goto t
	}
	hm = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	hn = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+304)) = uint8(dx)
	*(*float64)(unsafe.Add(a, uint32(g)+296)) = base.F64_add(hn, hm)
u:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if dz == 0 {
		goto aN
	}
	be = 0
	hp = *(*float64)(unsafe.Add(a, uint32(l3)))
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f2 == 7 {
		goto aO
	}
	l = be
aP:
	if l == 0 {
		P = be
		goto aQ
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	P = dA
aQ:
	if P == 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[85])))
	if int32(uint32(ai)>>16) != P {
		goto v
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	dB = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bf = c + dB
	bg = ai & 65535
	bh = 3
	bi = bg << (uint(bh) % 32)
	hq = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(bf+bi+ai&65528)+8)) = hq
	*(*uint8)(unsafe.Add(a, uint32(bf+bg+bi&524224))) = uint8(cg)
	if uint32(base.I32_wrap_i64(cg)) < uint32(bh) {
		goto w
	}
	Fn10056(m, l)
	a = m.M
w:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f8
	dD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dD == 0 {
		goto aR
	}
	bj = 0
	hr = *(*float64)(unsafe.Add(a, uint32(l3)))
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f9 == 7 {
		goto aS
	}
	n = bj
aT:
	if n == 0 {
		Q = bj
		goto aU
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	Q = dE
aU:
	if Q == 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[86])))
	if int32(uint32(aj)>>16) != Q {
		goto x
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	dF = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	bk = c + dF
	bl = aj & 65535
	bm = 3
	bn = bl << (uint(bm) % 32)
	hs = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(bk+bn+aj&65528)+8)) = hs
	*(*uint8)(unsafe.Add(a, uint32(bk+bl+bn&524224))) = uint8(ch)
	if uint32(base.I32_wrap_i64(ch)) < uint32(bm) {
		goto y
	}
	Fn10056(m, n)
	a = m.M
y:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gf
	bo = 0
	ht = *(*float64)(unsafe.Add(a, uint32(l3)))
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gg == 7 {
		goto aV
	}
	o = bo
aW:
	if o == 0 {
		R = bo
		goto aX
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	R = dH
aX:
	if R == 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[87])))
	if int32(uint32(ak)>>16) != R {
		goto z
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	bp = c + dI
	bq = ak & 65535
	br = 3
	bs = bq << (uint(br) % 32)
	hu = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(bp+bs+ak&65528)+8)) = hu
	*(*uint8)(unsafe.Add(a, uint32(bp+bq+bs&524224))) = uint8(ci)
	if uint32(base.I32_wrap_i64(ci)) < uint32(br) {
		goto A
	}
	Fn10056(m, o)
	a = m.M
A:
	gl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gm
	cj = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cj
	ck = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ck
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = i
	cl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	Fn9121(m, b+3472, b+288, b+272, b+256)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if dL == 0 {
		goto aY
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = cw
	bt = 0
	hv = *(*float64)(unsafe.Add(a, uint32(l3)))
	gn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gn == 7 {
		goto aZ
	}
	p = bt
a0:
	if p == 0 {
		S = bt
		goto a1
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	S = dM
a1:
	if S == 0 {
		goto B
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[88])))
	if int32(uint32(al)>>16) != S {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	bu = c + dN
	bv = al & 65535
	bw = 3
	bx = bv << (uint(bw) % 32)
	*(*float64)(unsafe.Add(a, uint32(bu+bx+al&65528)+8)) = cw
	*(*uint8)(unsafe.Add(a, uint32(bu+bv+bx&524224))) = uint8(ao)
	if uint32(base.I32_wrap_i64(ao)) < uint32(bw) {
		goto C
	}
	Fn10056(m, p)
	a = m.M
C:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = 0
	by = 0
	hw = *(*float64)(unsafe.Add(a, uint32(l3)))
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gv == 7 {
		goto a2
	}
	T = by
a3:
	if T == 0 {
		U = by
		goto a4
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = dP
a4:
	if U == 0 {
		goto D
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[89])))
	if int32(uint32(am)>>16) != U {
		goto D
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	bz = c + dQ
	bA = am & 65535
	bB = bA << 3
	*(*int64)(unsafe.Add(a, uint32(bz+bB+am&65528)+8)) = 0
	dR = 2
	*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))) = uint8(dR)
a5:
	gA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gB
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = j
	cm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	Fn9311(m, b+3472, b+176, b+160)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	hx = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	bC = 4
	Fn9120(m, b+3472, bC)
	a = m.M
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gE
	hy = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	e = c + base.I32_trunc_sat_f64_u(hy)
	dU = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(dU)
	dV = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(dV)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(gC)
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ap
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = hx
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	if bD != 0 {
		goto a6
	}
	dW = Fn10115(m, 433400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(dW)
	cn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gH
	Fn9394(m, b+3472, b+144, 2254488, b+128)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
a7:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gJ
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = k
	co = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	Fn9311(m, b+1280, b+112, b+96)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bE = 4
	Fn9120(m, b+3472, bE)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gL
	cx = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	f = c + base.I32_trunc_sat_f64_u(cx)
	aq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aq
	dZ = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(dZ)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aq
	d0 = 514
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(d0)
	hz = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = hz
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(gM)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	if bF != 0 {
		goto a8
	}
	d1 = Fn10115(m, 433448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(d1)
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gP
	Fn9394(m, b+3472, b+80, 2254560, b+64)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
a9:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	bG = 2
	Fn9120(m, b+1248, bG)
	a = m.M
	hA = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	h = c + base.I32_trunc_sat_f64_u(hA)
	hB = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = hB
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(gR)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(gQ)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = cx
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	if bH != 0 {
		goto ba
	}
	d3 = Fn10115(m, 433504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(d3)
	cq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gU
	Fn9394(m, b+3472, b+48, 2254632, b+32)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
bb:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b))) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gY
	Fn9139(m, b+3472, b+16, b)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g0
bc:
	m.G0 = b + 3488
	return
E:
	if bI == 0 {
		goto f
	}
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = en
	cB = Fn10003(m, b+1056)
	a = m.M
	if cB == 0 {
		goto f
	}
	goto e
c:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g4
	Fn10004(m, l0, b+544, b+528)
	a = m.M
	goto bc
aY:
	Fn10017(m, 42, 96824)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn10017(m, 42, 96824)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn10017(m, 42, 96824)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96968)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn10017(m, 42, 96824)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn10017(m, 42, 96824)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn10017(m, 42, 96824)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn10017(m, 42, 96824)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn10017(m, 42, 96824)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn10017(m, 42, 96824)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 42, 96824)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn10017(m, 42, 96824)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	s = base.I32_trunc_sat_f64_u(g5)
	goto H
g:
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = et
	Fn9166(m, b+3472, b+1040, 211608, b+1024, 3711048, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto J
L:
	u = base.I32_trunc_sat_f64_u(g6)
	goto M
h:
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ez
	Fn9166(m, b+3472, b+1008, 430584, b+992, 3711120, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto O
Q:
	w = base.I32_trunc_sat_f64_u(g7)
	goto R
i:
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eF
	Fn9166(m, b+3472, b+976, 142488, b+960, 3711192, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto T
V:
	y = base.I32_trunc_sat_f64_u(g8)
	goto W
j:
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eL
	Fn9166(m, b+3472, b+944, 433320, b+928, 3711264, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto Y
aa:
	A = base.I32_trunc_sat_f64_u(g9)
	goto ab
k:
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eR
	Fn9166(m, b+3472, b+912, 263216, b+896, 3711336, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto ad
af:
	C = base.I32_trunc_sat_f64_u(ha)
	goto ag
l:
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eX
	Fn9166(m, b+3472, b+880, 430656, b+864, 3711408, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto ai
ak:
	E = base.I32_trunc_sat_f64_u(hb)
	goto al
m:
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e3
	Fn9166(m, b+3472, b+848, 433336, b+832, 3711480, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto an
ap:
	G = base.I32_trunc_sat_f64_u(hc)
	goto aq
n:
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e9
	Fn9166(m, b+3472, b+816, 318968, b+800, 3711552, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto as
au:
	I = base.I32_trunc_sat_f64_u(hd)
	goto av
o:
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ff
	Fn9166(m, b+3472, b+784, 433360, b+768, 3711624, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto ax
az:
	K = base.I32_trunc_sat_f64_u(he)
	goto aA
p:
	fi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fl
	Fn9166(m, b+3472, b+752, 433376, b+736, 3711696, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto aC
aE:
	N = base.I32_trunc_sat_f64_u(hf)
	goto aF
q:
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fr
	Fn9166(m, b+3472, b+720, 433384, b+704, 3711768, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto aH
aK:
	ba = base.I32_wrap_i64(b8)
	ah = base.I32_wrap_i64(q)
	if ah&-129 != 67 {
		goto bd
	}
	if ba&-129 == 67 {
		goto be
	}
bd:
	if ah != ba {
		goto b
	}
	if ah != 4 {
		goto bf
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fH
	dp = Fn10146(m, b+608, b+592)
	a = m.M
	if dp == 0 {
		goto c
	}
	goto b
bf:
	if base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(cv) {
		goto c
	}
	goto b
be:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fL
	dq = Fn10130(m, b+576, b+560)
	a = m.M
	if dq == 0 {
		goto b
	}
	goto c
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 4607182418800017408
	bd = 1
	goto aM
t:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f1
	Fn9558(m, b+3472, b+416, b+400)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ho = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*uint8)(unsafe.Add(a, uint32(g)+304)) = uint8(cf)
	*(*float64)(unsafe.Add(a, uint32(g)+296)) = ho
	if uint32(base.I32_wrap_i64(cf)) < 3 {
		goto u
	}
	Fn10056(m, bc)
	a = m.M
	goto u
aO:
	l = base.I32_trunc_sat_f64_u(hp)
	goto aP
v:
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f6
	Fn9166(m, b+3472, b+384, 211608, b+368, 3712128, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto w
aS:
	n = base.I32_trunc_sat_f64_u(hr)
	goto aT
x:
	ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gd
	Fn9166(m, b+3472, b+352, 142488, b+336, 3712200, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto y
aV:
	o = base.I32_trunc_sat_f64_u(ht)
	goto aW
z:
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gk
	Fn9166(m, b+3472, b+320, 430584, b+304, 3712272, 1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto A
aZ:
	p = base.I32_trunc_sat_f64_u(hv)
	goto a0
B:
	gp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gs
	Fn9166(m, b+3472, b+240, 263216, b+224, 3712344, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto C
a2:
	T = base.I32_trunc_sat_f64_u(hw)
	goto a3
D:
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gz
	Fn9166(m, b+3472, b+208, 433320, b+192, 3712416, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto a5
a6:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bD)
	goto a7
a8:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bF)
	goto a9
ba:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bH)
	goto bb
}
func Fn9801(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bv, b, bw, bx, by, bz, bA, bB, bC, bD, bE, e, f, bF, bG, bH int32
	var bI, bJ, bK, Z, g, aa, I, bL, bM, bN, ab, bO, bP, bQ, bR, bS int32
	var ac, h, ad, J, bT, bU, bV, ae, bW, bX, bY, bZ, b0, B, af, i int32
	var ag, K, b1, b2, b3, ah, b4, b5, b6, b7, b8, b9, L, ca, ai, C int32
	var cb, cc, cd, aj, D, ak, al, N, ce, cf, u, am, an, cg, ch, ci int32
	var ao, ap, aq, ar, as, cj, at, au, ck, cl, cm, av, j, aw, O, cn int32
	var co, cp, ax, cq, cr, cs, ct, cu, cv, ay, az, P, E, cw, cx, cy int32
	var cz, r, aA, cA, F, aB, aC, k, aD, Q, cB, cC, cD, aE, cE, cF int32
	var cG, cH, cI, cJ, cK, aF, cL, R, cM, aG, G, cN, cO, cP, aH, H int32
	var aI, aJ, S, cQ, cR, v, aK, aL, cS, cT, cU, aM, aN, aO, aP, aQ int32
	var cV, aR, aS, cW, cX, cY int32
	var c, cZ, c0, aT, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var aU, dd, de, aV, df, dg, dh, T, di, dj, dk, dl, dm, l, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, aW, aX int64
	var dD, aY, dE, dF, dG, aZ, dH, dI, a0, n, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, a1, a2, d1, a3 int64
	var d2, d3, d4, d5, d6, a4, d7, d8, a5, U, d9, w, V, ea, eb, o int64
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int64
	var a6, a7, es, a8, et, eu, ev, ew, ex, a9, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, ba, bb int64
	var e8, e9, p, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, bc, bd, fs, be, ft, fu, fv, fw, fx, bf, bg int64
	var fy, fz, fA, fB, fC, fD, bh, fE, bi, q, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, bj, bk, fX, bl int64
	var fY, fZ, f0, f1, f2, f3, bm, bn, f4, f5, f6, f7, f8, f9, ga, gb int64
	var bo, bp, gc, gd, ge, gf, bq, gg, gh, gi, gj, gk, gl, gm, gn, gp int64
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI int64
	var d, gJ, gK, W, gL, gM, gN, gO, gP, gQ, gR, x, s, y, gS, gT float64
	var br, X, bs, gU, gV, gW, gX, gY, z, t, A, gZ, g0, bt, Y, bu float64
	_, _, _, _ = by, bz, bF, bG
	bv = m.G0
	b = bv - 3904
	m.G0 = b
	if 33030144 <= uint32(b+1840) {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bw-(b+1840)) < 131073 {
		goto s
	}
	Fn8678(m, b+1840)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
s:
	c = 0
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
	by = 8
	cZ = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cZ
	bz = 0
	c0 = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	aT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	c1 = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c1
	c2 = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	Fn9870(m, l0, b+1344, b+1328, b+1312)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bB != 1 {
		goto P
	}
	c3 = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c3
	c4 = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c6
	Fn9290(m, b+1824, b+1264, b+1248)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
Q:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aU
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = de
	aV = 4697488263726759936
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aU
	Fn9644(m, b+1808, b+1232, b+1216)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	bF = base.B2i32(f != 72)
	bG = base.B2i32(f&-129 != 67)
	d = float64(0)
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = d
	if f != 72 {
		goto S
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	bH = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(gJ))))
	W = base.F64_convert_i32_u(bH)
	T = 1
T:
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = W
	di = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if di != 1 {
		goto t
	}
	if T != 1 {
		goto t
	}
	gL = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.F64_lt(gL, W) != 0 {
		goto u
	}
U:
	m.G0 = b + 3904
	return
a:
	return
P:
	c7 = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c7
	c8 = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = da
	Fn9290(m, b+3888, b+1296, b+1280)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dc
	goto Q
V:
	Fn10017(m, 42, 1103048)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dg
	Fn9872(m, b+3888, b+1200)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	gK = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	W = gK
	T = dh
	goto T
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = d
	if f != 72 {
		goto W
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto v
	}
	g = base.I32_trunc_sat_f64_u(d)
X:
	if 2147483646 < uint32(g) {
		goto w
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto w
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	aa = base.I32_trunc_sat_f64_u(gM)
	I = e + aa
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(bL) <= uint32(g) {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(bM) <= uint32(g) {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+bN+g<<3)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = l
d:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aX
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dD
	if base.I32_wrap_i64(aX) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(aa)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aY
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dE
	Fn9424(m, b+1744, b+1056, g)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
Z:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dG
e:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aZ
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dI
	a0 = 4697488538604666880
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aZ
	Fn9879(m, b+1792, b+1040, b+1024)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = d
	if f != 72 {
		goto aa
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto x
	}
	h = base.I32_trunc_sat_f64_u(d)
ab:
	if 2147483646 < uint32(h) {
		goto y
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto y
	}
	gN = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ad = base.I32_trunc_sat_f64_u(gN)
	J = e + ad
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(bT) <= uint32(h) {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(bU) <= uint32(h) {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+bV+h<<3)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = n
g:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a2
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d1
	if base.I32_wrap_i64(a2) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(ad)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a3
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d2
	Fn9424(m, b+3888, b+912, h)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d4
ad:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d6
h:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a4
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d8
	a5 = 4697527811785621504
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a4
	Fn9879(m, b+1728, b+896, b+880)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = U
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d9
	if U == 1 {
		goto ae
	}
	if base.I32_wrap_i64(U) != 1 {
		goto z
	}
	B = b + 1728
A:
	w = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = w
	V = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = w
	if w == 1 {
		goto af
	}
	if base.I32_wrap_i64(w) == 1 {
		goto B
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d
	e8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e9
	if f != 72 {
		goto ah
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto C
	}
	j = base.I32_trunc_sat_f64_u(d)
ai:
	if 2147483646 < uint32(j) {
		goto D
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto D
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	aw = base.I32_trunc_sat_f64_u(gU)
	O = e + aw
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(cn) <= uint32(j) {
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(co) <= uint32(j) {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(O)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+cp+j<<3)))
	if p == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(p) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = p
j:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bd
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fs
	if base.I32_wrap_i64(bd) != 0 {
		goto ak
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(aw)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = be
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ft
	Fn9424(m, b+3888, b+464, j)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fv
ak:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fx
k:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bf
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bg
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bg
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fB
	Fn9874(m, b+3888, b+448, b+432, b+416)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fD
	cv = 2
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[67]))))
	P = ay * 12
	E = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[68])))
	cw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
	if uint32(cw) <= uint32(E) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[68]))) = E + az
	cx = *(*int32)(unsafe.Add(a, _consts[70]))
	cy = 72
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(E)>>4)))) = uint8(cy)
	r = E
am:
	aA = 0
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	F = cA + r
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = aA
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	aB = e + r
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fE
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if bh == 1 {
		goto an
	}
	bi = -2234207627640831
ao:
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bh
	if f != 72 {
		goto ap
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto E
	}
	k = base.I32_trunc_sat_f64_u(d)
aq:
	if 2147483646 < uint32(k) {
		goto F
	}
	if base.F64_ne(d, base.F64_convert_i32_u(k)) != 0 {
		goto F
	}
	gW = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	aD = base.I32_trunc_sat_f64_u(gW)
	Q = e + aD
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(cB) <= uint32(k) {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cC) <= uint32(k) {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+cD+k<<3)))
	if q == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(q) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = q
m:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bk
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fX
	if base.I32_wrap_i64(bk) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(aD)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fY
	Fn9424(m, b+3888, b+304, k)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f0
as:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = f2
n:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if f3 != 1 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_add(gX, float64(1))
au:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gb
	Fn9877(m, b+1600, b+256, b+240)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bo
	bp = 4697495994667892736
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gd
	Fn9644(m, b+1376, b+224, b+208)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gf
	aF = 1
	Fn10112(m, r, aF, b+192)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(r)
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1768)))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if cL != aF {
		goto av
	}
	R = base.I32_wrap_i64(bq)
	if R == 72 {
		goto aw
	}
	if R == 81 {
		goto ax
	}
	if R != 0 {
		goto ay
	}
	Fn10017(m, 42, 1103048)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dm
	bJ = Fn10149(m, b+1184, b+1168)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != -1 {
		goto U
	}
	goto u
c:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = aW
	goto d
W:
	if f&-129 != 67 {
		goto az
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = du
	Fn9060(m, b+3888, b+1120, b+1104)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dw
	goto e
v:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aA
	}
	Z = 0
aB:
	g = Z
	goto X
aA:
	Z = -1
	goto aB
w:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dq
	Fn9878(m, b+1760, b+1088, b+1072)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto e
Y:
	if l&4398046511104 != 0 {
		ab = b + 3888
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto d
az:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dA
	Fn9878(m, b+3888, b+1152, b+1136)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dC
	goto e
f:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = a1
	goto g
aa:
	if f&-129 != 67 {
		goto aC
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dS
	Fn9060(m, b+3888, b+976, b+960)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dU
	goto h
x:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aD
	}
	ac = 0
aE:
	h = ac
	goto ab
aD:
	ac = -1
	goto aE
y:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dM
	Fn9878(m, b+3888, b+944, b+928)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dO
	goto h
ac:
	if n&4398046511104 != 0 {
		ae = b + 3888
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
aC:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dY
	Fn9878(m, b+3888, b+1008, b+992)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d0
	goto h
z:
	B = b + 1792
	goto A
ae:
	gO = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.F64_ne(gO, float64(-1)) != 0 {
		goto z
	}
	B = b + 1728
	goto A
b:
	d = base.F64_add(d, float64(1))
	goto R
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eb
	if f != 72 {
		goto aF
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto G
	}
	i = base.I32_trunc_sat_f64_u(d)
aG:
	if 2147483646 < uint32(i) {
		goto H
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto H
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ag = base.I32_trunc_sat_f64_u(gQ)
	K = e + ag
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(b1) <= uint32(i) {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(b2) <= uint32(i) {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+b3+i<<3)))
	if o == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(o) {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = o
p:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a7
	es = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = es
	if base.I32_wrap_i64(a7) != 0 {
		goto aI
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(ag)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a8
	et = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = et
	Fn9424(m, b+1680, b+768, i)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
aI:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ev
q:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ex
	b8 = Fn10115(m, 1112256)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(b8)
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1768)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if b9 != 1 {
		goto aJ
	}
	L = base.I32_wrap_i64(a9)
	if L == 72 {
		goto aK
	}
	if L == 81 {
		goto aL
	}
	if L != 0 {
		goto aM
	}
	Fn10017(m, 42, 1103048)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	gP = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.F64_ne(gP, float64(-1)) != 0 {
		goto ag
	}
	goto B
o:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = a6
	goto p
aF:
	if f&-129 != 67 {
		goto aN
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ej
	Fn9060(m, b+3888, b+832, b+816)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = el
	goto q
G:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aO
	}
	af = 0
aP:
	i = af
	goto aG
aO:
	af = -1
	goto aP
H:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ef
	Fn9878(m, b+1696, b+800, b+784)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto q
aH:
	if o&4398046511104 != 0 {
		ah = b + 3888
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto p
aN:
	em = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ep
	Fn9878(m, b+3888, b+864, b+848)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = er
	goto q
aJ:
	if a9 == 0 {
		goto aQ
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e7
	Fn9292(m, b+3888, b+752, b+736, b+720)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ba
	goto b
r:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e1
	goto b
aM:
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eZ
	Fn9292(m, b+1632, b+608, b+592, b+576)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto r
aL:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if cc != 1 {
		goto aR
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = eL
aS:
	s = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	y = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto I
	}
	D = base.I32_trunc_sat_f64_u(y)
aT:
	if base.F64_ne(y, base.F64_convert_i32_u(D)) != 0 {
		goto J
	}
	gS = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	ak = e + base.I32_trunc_sat_f64_u(gS)
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != -1 {
		as = al
		goto aU
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eP
	N = b + 688
	ce = 0
	cf = m.G0
	u = cf - 16
	m.G0 = u
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	gT = *(*float64)(unsafe.Add(a, uint32(N)))
	an = am + base.I32_trunc_sat_f64_u(gT)
	cg = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(cg-ch+am)))
	if ci&2147483647 == 2147483646 {
		ar = ce
		goto aV
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(u))) = eR
	ao = Fn9061(m, u)
	a = m.M
	ap = 0
	if ap < ao {
		goto aW
	}
	aq = ap
aX:
	ar = aq
aV:
	m.G0 = u + 16
	as = ar
aU:
	if uint32(as) <= uint32(D) {
		goto J
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aY
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aZ:
	*(*uint8)(unsafe.Add(a, uint32(e+cj+D)+4)) = uint8(au)
J:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eT
	goto r
aK:
	gR = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	x = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto K
	}
	C = base.I32_trunc_sat_f64_u(x)
a0:
	if 2147483646 < uint32(C) {
		goto L
	}
	if base.F64_ne(x, base.F64_convert_i32_u(C)) != 0 {
		goto L
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ez
	Fn10112(m, base.I32_trunc_sat_f64_u(gR), C, b+624)
	a = m.M
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eB
a1:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eJ
	goto r
K:
	if base.F64_gt(x, float64(0)) != 0 {
		goto a2
	}
	ai = 0
a3:
	C = ai
	goto a0
a2:
	ai = -1
	goto a3
L:
	eC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eH
	Fn9292(m, b+1616, b+672, b+656, b+640)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto a1
aR:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eN
	Fn9062(m, b+3888, b+704)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto aS
I:
	if base.F64_gt(y, float64(0)) != 0 {
		goto a4
	}
	aj = 0
a5:
	D = aj
	goto aT
a4:
	aj = -1
	goto a5
aW:
	aq = ao
	goto aX
aY:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		at = 0
		goto a6
	}
	br = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), br)), s)
	if base.F64_lt(X, float64(0)) != 0 {
		goto a7
	}
	bs = X
a8:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bs))
a6:
	au = at
	goto aZ
a7:
	bs = base.F64_add(X, br)
	goto a8
aQ:
	Fn10017(m, 42, 1103048)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = bc
	goto j
ah:
	if f&-129 != 67 {
		goto a9
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fj
	Fn9060(m, b+3888, b+528, b+512)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fl
	goto k
C:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ba
	}
	av = 0
bb:
	j = av
	goto ai
ba:
	av = -1
	goto bb
D:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fd
	Fn9878(m, b+3888, b+496, b+480)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ff
	goto k
aj:
	if p&4398046511104 != 0 {
		ax = b + 3888
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto j
a9:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fp
	Fn9878(m, b+3888, b+560, b+544)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fr
	goto k
al:
	cz = Fn10019(m, az, 72)
	a = m.M
	r = cz
	goto am
an:
	bi = base.I64_extend_i32_u(base.F64_ne(gV, float64(-1))) | -2234207627640832
	goto ao
l:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = bj
	goto m
ap:
	if f&-129 != 67 {
		goto bc
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fO
	Fn9060(m, b+3888, b+368, b+352)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fQ
	goto n
E:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bd
	}
	aC = 0
be:
	k = aC
	goto aq
bd:
	aC = -1
	goto be
F:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fI
	Fn9878(m, b+3888, b+336, b+320)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fK
	goto n
ar:
	if q&4398046511104 != 0 {
		aE = b + 3888
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto m
bc:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fU
	Fn9878(m, b+3888, b+400, b+384)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fW
	goto n
at:
	bm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bn
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	Fn9558(m, b+3888, b+288, b+272)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f7
	goto au
av:
	if bq == 0 {
		goto V
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gI
	Fn9292(m, b+3888, b+176, b+160, b+144)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
ay:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b))) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gC
	Fn9292(m, b+3888, b+32, b+16, b)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
ax:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if cO != 1 {
		goto bf
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = gq
bg:
	t = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	A = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.F64_gt(A, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto M
	}
	H = base.I32_trunc_sat_f64_u(A)
bh:
	if base.F64_ne(A, base.F64_convert_i32_u(H)) != 0 {
		goto b
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	aI = e + base.I32_trunc_sat_f64_u(gZ)
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != -1 {
		aQ = aJ
		goto bi
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gu
	S = b + 112
	cQ = 0
	cR = m.G0
	v = cR - 16
	m.G0 = v
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	g0 = *(*float64)(unsafe.Add(a, uint32(S)))
	aL = aK + base.I32_trunc_sat_f64_u(g0)
	cS = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(cS-cT+aK)))
	if cU&2147483647 == 2147483646 {
		aP = cQ
		goto bj
	}
	gv = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(v))) = gw
	aM = Fn9061(m, v)
	a = m.M
	aN = 0
	if aN < aM {
		goto bk
	}
	aO = aN
bl:
	aP = aO
bj:
	m.G0 = v + 16
	aQ = aP
bi:
	if uint32(aQ) <= uint32(H) {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto bm
	}
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
bn:
	*(*uint8)(unsafe.Add(a, uint32(e+cV+H)+4)) = uint8(aS)
	goto b
aw:
	gY = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	z = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.F64_gt(z, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto N
	}
	G = base.I32_trunc_sat_f64_u(z)
bo:
	if 2147483646 < uint32(G) {
		goto O
	}
	if base.F64_ne(z, base.F64_convert_i32_u(G)) != 0 {
		goto O
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gh
	Fn10112(m, base.I32_trunc_sat_f64_u(gY), G, b+48)
	a = m.M
	goto b
N:
	if base.F64_gt(z, float64(0)) != 0 {
		goto bp
	}
	aG = 0
bq:
	G = aG
	goto bo
bp:
	aG = -1
	goto bq
O:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gn
	Fn9292(m, b+3888, b+96, b+80, b+64)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
bf:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gs
	Fn9062(m, b+3888, b+128)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto bg
M:
	if base.F64_gt(A, float64(0)) != 0 {
		goto br
	}
	aH = 0
bs:
	H = aH
	goto bh
br:
	aH = -1
	goto bs
bk:
	aO = aM
	goto bl
bm:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aR = 0
		goto bt
	}
	bt = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), bt)), t)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto bu
	}
	bu = Y
bv:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bu))
bt:
	aS = aR
	goto bn
bu:
	bu = base.F64_add(Y, bt)
	goto bv
}
func Fn9820(m *base.Module, l0 int32) {
	Fn8702(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
