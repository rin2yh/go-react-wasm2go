package p72

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p71"
	"unsafe"
)

func Fn427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bI, b, bJ, bK, bL, bM, al, am, bN, an, ao, bO, ap, c, d, bP int32
	var j, N, bQ, aq, ar, as, bR, bS, bT, k, O, bU, at, au, av, bV int32
	var bW, bX, l, P, bY, aw, ax, ay, bZ, b0, b1, n, Q, b2, az, aA int32
	var aB, b3, b4, b5, o, R, b6, aC, aD, aE, b7, b8, b9, p, S, ca int32
	var aF, aG, aH, cb, cc, cd, q, T, ce, aI, aJ, aK, cf, cg, ch, r int32
	var U, ci, aL, aM, aN, cj, ck, cl, s, V, cm, aO, aP, aQ, cn, co int32
	var cp, cq, cr, t, W, cs, aR, aS, aT, aU, ct, cu, cv, u, X, cw int32
	var aV, aW, aX, aY, cx, cy, cz, v, Y, cA, aZ, a0, a1, a2, cB, cC int32
	var cD, w, Z, cE, a3, a4, a5, a6, cF, cG, cH, cI, x, aa, cJ, a7 int32
	var a8, a9, ba, cK, cL, cM, y, ab, cN, bb, bc, bd, be, cO, cP, cQ int32
	var z, ac, cR, bf, bg, bh, bi, cS, bj, h, cT, A, ad, cU, bk, bl int32
	var bm, bn, cV, bo, i, cW, B, ae, cX, bp, bq, br, bs, cY, cZ, c0 int32
	var g, bt, c1, c2, bu, c3, c4, c5, C, bv, c6, c7, c8, e, bw, c9 int64
	var da, db, dc, D, dd, de, df, dg, E, dh, di, dj, dk, F, dl, dm int64
	var dn, do, G, dp, dq, dr, ds, H, dt, du, dv, dw, I, dx, dy, dz int64
	var dA, J, dB, dC, dD, dE, K, dF, dG, dH, dI, dJ, dK, af, dL, dM int64
	var dN, dO, dP, bx, dQ, dR, dS, dT, dU, dV, dW, dX, ag, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, ah, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var ai, eg, eh, ei, ej, ek, el, em, en, eo, L, by, ep, eq, er, es int64
	var bz, et, eu, ev, ew, ex, ey, ez, eA, aj, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, ak, eK, eL, eM, eN, eO, eP, eQ, eR, bA, eS, eT, eU int64
	var eV, eW, bB, eX, eY, eZ, e0, e1, e2 int64
	var bC, bD, e3, f, bE, bF, e4, e5, e6, e7, bG, bH, e8, e9, fa, fb float64
	var fc, fd, fe float64
	bI = m.G0
	b = bI - 2976
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bJ-(b+880)) < 131073 {
		goto e
	}
	Fn8678(m, b+880)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(bt+-1) {
		goto J
	}
	bC = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 485024)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	bM = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if bM != 0 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	am = al + l1
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	e3 = *(*float64)(unsafe.Add(a, uint32(am)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bu
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c3
	Fn10157(m, b+848, b+768, 484776, 4338600)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c5
	an = 0
	ao = Fn10106(m, an, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al+ao))) = an
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ao)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bv
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = C
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c8
	Fn9870(m, l7, b+752, b+736, b+720)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
K:
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(e) == 0 {
		goto L
	}
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = f
	ap = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if e == 7 {
		goto M
	}
	d = ap
N:
	if d == 0 {
		j = ap
		goto O
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = bP
O:
	if j == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[2])))
	if int32(uint32(N)>>16) != j {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aq = c + bQ
	ar = N & 65535
	as = ar << 3
	*(*int64)(unsafe.Add(a, uint32(aq+as+N&65528)+8)) = 0
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))) = uint8(bR)
P:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = D
	if d != 0 {
		goto Q
	}
	k = 0
R:
	if k == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[3])))
	if int32(uint32(O)>>16) != k {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	at = c + bU
	au = O & 65535
	av = au << 3
	*(*int64)(unsafe.Add(a, uint32(at+av+O&65528)+8)) = 0
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))) = uint8(bV)
S:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = E
	if d != 0 {
		goto T
	}
	l = 0
U:
	if l == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[4])))
	if int32(uint32(P)>>16) != l {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aw = c + bY
	ax = P & 65535
	ay = ax << 3
	*(*int64)(unsafe.Add(a, uint32(aw+ay+P&65528)+8)) = 0
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))) = uint8(bZ)
V:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = F
	if d != 0 {
		goto W
	}
	n = 0
X:
	if n == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[5])))
	if int32(uint32(Q)>>16) != n {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	az = c + b2
	aA = Q & 65535
	aB = aA << 3
	*(*int64)(unsafe.Add(a, uint32(az+aB+Q&65528)+8)) = 0
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))) = uint8(b3)
Y:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = G
	if d != 0 {
		goto Z
	}
	o = 0
aa:
	if o == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[6])))
	if int32(uint32(R)>>16) != o {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aC = c + b6
	aD = R & 65535
	aE = aD << 3
	*(*int64)(unsafe.Add(a, uint32(aC+aE+R&65528)+8)) = 0
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))) = uint8(b7)
ab:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = H
	if d != 0 {
		goto ac
	}
	p = 0
ad:
	if p == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[7])))
	if int32(uint32(S)>>16) != p {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aF = c + ca
	aG = S & 65535
	aH = aG << 3
	*(*int64)(unsafe.Add(a, uint32(aF+aH+S&65528)+8)) = 0
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))) = uint8(cb)
ae:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = I
	if d != 0 {
		goto af
	}
	q = 0
ag:
	if q == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[8])))
	if int32(uint32(T)>>16) != q {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aI = c + ce
	aJ = T & 65535
	aK = aJ << 3
	*(*int64)(unsafe.Add(a, uint32(aI+aK+T&65528)+8)) = 0
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))) = uint8(cf)
ah:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = J
	if d != 0 {
		goto ai
	}
	r = 0
aj:
	if r == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[9])))
	if int32(uint32(U)>>16) != r {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aL = c + ci
	aM = U & 65535
	aN = aM << 3
	*(*int64)(unsafe.Add(a, uint32(aL+aN+U&65528)+8)) = 0
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))) = uint8(cj)
ak:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = K
	if d != 0 {
		goto al
	}
	s = 0
am:
	if s == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[10])))
	if int32(uint32(V)>>16) != s {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aO = c + cm
	aP = V & 65535
	aQ = aP << 3
	*(*int64)(unsafe.Add(a, uint32(aO+aQ+V&65528)+8)) = 0
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))) = uint8(cn)
an:
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dK
	Fn10157(m, b+864, b+416, 368, 4339320)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	dL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dL
	if 1 < uint64(af+-1) {
		goto ao
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+864))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto b
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	if d != 0 {
		goto ap
	}
	t = 0
aq:
	if t == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[11])))
	if int32(uint32(W)>>16) != t {
		goto r
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	cs = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aR = c + cs
	aS = W & 65535
	aT = 3
	aU = aS << (uint(aT) % 32)
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(aR+aU+W&65528)+8)) = e4
	*(*uint8)(unsafe.Add(a, uint32(aR+aS+aU&524224))) = uint8(bx)
	if uint32(base.I32_wrap_i64(bx)) < uint32(aT) {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dX
	Fn10157(m, b+2960, b+352, 484920, 4339464)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	if d != 0 {
		goto ar
	}
	u = 0
as:
	if u == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[12])))
	if int32(uint32(X)>>16) != u {
		goto t
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aV = c + cw
	aW = X & 65535
	aX = 3
	aY = aW << (uint(aX) % 32)
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(aV+aY+X&65528)+8)) = e5
	*(*uint8)(unsafe.Add(a, uint32(aV+aW+aY&524224))) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < uint32(aX) {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d6
	Fn10157(m, b+2960, b+304, 484944, 4339608)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ah
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	if d != 0 {
		goto at
	}
	v = 0
au:
	if v == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[13])))
	if int32(uint32(Y)>>16) != v {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aZ = c + cA
	a0 = Y & 65535
	a1 = 3
	a2 = a0 << (uint(a1) % 32)
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(aZ+a2+Y&65528)+8)) = e6
	*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a2&524224))) = uint8(ah)
	if uint32(base.I32_wrap_i64(ah)) < uint32(a1) {
		goto w
	}
	Fn10056(m, d)
	a = m.M
w:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ef
	Fn10157(m, b+2960, b+256, 468256, 4339752)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ai
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	if d != 0 {
		goto av
	}
	w = 0
aw:
	if w == 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[14])))
	if int32(uint32(Z)>>16) != w {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	a3 = c + cE
	a4 = Z & 65535
	a5 = 3
	a6 = a4 << (uint(a5) % 32)
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(a3+a6+Z&65528)+8)) = e7
	*(*uint8)(unsafe.Add(a, uint32(a3+a4+a6&524224))) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < uint32(a5) {
		goto y
	}
	Fn10056(m, d)
	a = m.M
y:
	el = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eo
	Fn10157(m, b+2960, b+208, 129664, 4339896)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = L
	by = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = L
	if 1 < uint64(L+-1) {
		goto ax
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+864))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto c
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	if d != 0 {
		goto ay
	}
	x = 0
az:
	if x == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[15])))
	if int32(uint32(aa)>>16) != x {
		goto A
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	cJ = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	a7 = c + cJ
	a8 = aa & 65535
	a9 = 3
	ba = a8 << (uint(a9) % 32)
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(a7+ba+aa&65528)+8)) = e8
	*(*uint8)(unsafe.Add(a, uint32(a7+a8+ba&524224))) = uint8(bz)
	if uint32(base.I32_wrap_i64(bz)) < uint32(a9) {
		goto B
	}
	Fn10056(m, d)
	a = m.M
B:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eA
	Fn10157(m, b+2960, b+144, 484952, 4340040)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	if d != 0 {
		goto aA
	}
	y = 0
aB:
	if y == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[16])))
	if int32(uint32(ab)>>16) != y {
		goto C
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bb = c + cN
	bc = ab & 65535
	bd = 3
	be = bc << (uint(bd) % 32)
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(bb+be+ab&65528)+8)) = e9
	*(*uint8)(unsafe.Add(a, uint32(bb+bc+be&524224))) = uint8(aj)
	if uint32(base.I32_wrap_i64(aj)) < uint32(bd) {
		goto D
	}
	Fn10056(m, d)
	a = m.M
D:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eJ
	Fn10157(m, b+2960, b+96, 484976, 4340184)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ak
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	if d != 0 {
		goto aC
	}
	z = 0
aD:
	if z == 0 {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[17])))
	if int32(uint32(ac)>>16) != z {
		goto E
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bf = c + cR
	bg = ac & 65535
	bh = 3
	bi = bg << (uint(bh) % 32)
	fa = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(bf+bi+ac&65528)+8)) = fa
	*(*uint8)(unsafe.Add(a, uint32(bf+bg+bi&524224))) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < uint32(bh) {
		goto F
	}
	Fn10056(m, d)
	a = m.M
F:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eQ
	bj = 0
	fb = *(*float64)(unsafe.Add(a, uint32(l3)))
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eR == 7 {
		goto aE
	}
	h = bj
aF:
	if h == 0 {
		A = bj
		goto aG
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	A = cT
aG:
	if A == 0 {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[18])))
	if int32(uint32(ad)>>16) != A {
		goto G
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	bk = c + cU
	bl = ad & 65535
	bm = 3
	bn = bl << (uint(bm) % 32)
	fc = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(bk+bn+ad&65528)+8)) = fc
	*(*uint8)(unsafe.Add(a, uint32(bk+bl+bn&524224))) = uint8(bA)
	if uint32(base.I32_wrap_i64(bA)) < uint32(bm) {
		goto H
	}
	Fn10056(m, h)
	a = m.M
H:
	bo = 0
	fd = *(*float64)(unsafe.Add(a, uint32(l3)))
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eW == 7 {
		goto aH
	}
	i = bo
aI:
	if i == 0 {
		B = bo
		goto aJ
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	B = cW
aJ:
	if B == 0 {
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[19])))
	if int32(uint32(ae)>>16) != B {
		goto I
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	bp = c + cX
	bq = ae & 65535
	br = 3
	bs = bq << (uint(br) % 32)
	fe = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(bp+bs+ae&65528)+8)) = fe
	*(*uint8)(unsafe.Add(a, uint32(bp+bq+bs&524224))) = uint8(bB)
	if uint32(base.I32_wrap_i64(bB)) < uint32(br) {
		goto d
	}
	Fn10056(m, i)
	a = m.M
d:
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e2
	m.G0 = b + 2976
	return
J:
	if bt == 0 {
		goto g
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c2
	bL = Fn10003(m, b+784)
	a = m.M
	if bL == 0 {
		goto g
	}
	goto f
L:
	Fn10017(m, 42, 96824)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	d = base.I32_trunc_sat_f64_u(f)
	goto N
h:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dc
	Fn9166(m, b+2960, b+704, 130592, b+688, 4338672, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto P
Q:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = bT
	goto R
i:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dg
	Fn9166(m, b+2960, b+672, 484920, b+656, 4338744, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto S
T:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	l = bX
	goto U
j:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dk
	Fn9166(m, b+2960, b+640, 484944, b+624, 4338816, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto V
W:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	n = b1
	goto X
k:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = do
	Fn9166(m, b+2960, b+608, 468256, b+592, 4338888, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto Y
Z:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	o = b5
	goto aa
l:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ds
	Fn9166(m, b+2960, b+576, 129664, b+560, 4338960, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto ab
ac:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	p = b9
	goto ad
m:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dw
	Fn9166(m, b+2960, b+544, 484952, b+528, 4339032, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto ae
af:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	q = cd
	goto ag
n:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dA
	Fn9166(m, b+2960, b+512, 484976, b+496, 4339104, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ah
ai:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	r = ch
	goto aj
o:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dE
	Fn9166(m, b+2960, b+480, 149184, b+464, 4339176, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto ak
al:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	s = cl
	goto am
p:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dI
	Fn9166(m, b+2960, b+448, 485000, b+432, 4339248, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto an
b:
	dO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dP
	goto q
ao:
	if af == 0 {
		goto b
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dN
	cq = Fn10003(m, b+400)
	a = m.M
	if cq != 0 {
		goto q
	}
	goto b
ap:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	t = cr
	goto aq
r:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dT
	Fn9166(m, b+2960, b+384, 130592, b+368, 4339392, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto s
ar:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	u = cv
	goto as
t:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d2
	Fn9166(m, b+2960, b+336, 484920, b+320, 4339536, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto u
at:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	v = cz
	goto au
v:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eb
	Fn9166(m, b+2960, b+288, 484944, b+272, 4339680, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto w
av:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = cD
	goto aw
x:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ek
	Fn9166(m, b+2960, b+240, 468256, b+224, 4339824, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto y
c:
	Fn9120(m, b+832, 2)
	a = m.M
	er = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = es
	goto z
ax:
	if L == 0 {
		goto c
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eq
	cH = Fn10003(m, b+192)
	a = m.M
	if cH != 0 {
		goto z
	}
	goto c
ay:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	x = cI
	goto az
A:
	et = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ew
	Fn9166(m, b+2960, b+176, 129664, b+160, 4339968, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto B
aA:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	y = cM
	goto aB
C:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eF
	Fn9166(m, b+2960, b+128, 484952, b+112, 4340112, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto D
aC:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	z = cQ
	goto aD
E:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eO
	Fn9166(m, b+2960, b+80, 484976, b+64, 4340256, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto F
aE:
	h = base.I32_trunc_sat_f64_u(fb)
	goto aF
G:
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eV
	Fn9166(m, b+2960, b+48, 149184, b+32, 4340328, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto H
aH:
	i = base.I32_trunc_sat_f64_u(fd)
	goto aI
I:
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e0
	Fn9166(m, b+2960, b+16, 485000, b, 4340400, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var fh, a, fi, fj, d, ar, n, j, fk, fl, fm, fn, fo, fp, as, S int32
	var at, h, au, fq, fr, fs, T, ft, fu, fv, fw, fx, fy, fz, I, G int32
	var fA, av, fB, fC, aw, U, fD, fE, fF, fG, fH, fI, ax, fJ, fK, ay int32
	var az, fL, aA, A, fM, aB, fN, fO, fP, fQ, fR, fS, fT, V, fU, aC int32
	var aD, o, aE, W, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, g, e int32
	var f5, f6, f7, aF, aG, f8, f9, aH, aI, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, aJ, aK, gk, gl, gm, gn, gp, gq, gr, gs, aL, aM, gt int32
	var gu, gv, gw, gx, gy, aN, gz, gA, gB, aO, aP, gC, gD, gE, gF, aQ int32
	var aR, gG, gH, gI, gJ, gK, gL, gM, aS, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, aT, gY, gZ, g0, aU, aV, g1, g2, g3, g4, g5, g6 int32
	var g7, aW, g8, g9, ha, aX, hb, hc, hd, he, aY, hf, hg, hh, hi, hj int32
	var hk, hl, hm, hn, ho, hp, hq, hr, hs, aZ, a0, ht, a1, B, hu, a2 int32
	var hv, hw, hx, hy, hz, hA, J, K, a3, hB, hC, hD, hE, hF, hG, a4 int32
	var hH, X, Y, a5, Z, i, a6, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var L, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, a7, h2, h3, h4 int32
	var h5, h6, h7, a8, a9, aa, h8, h9, ia, ib, ic, id, ie, ig, ih, ii int32
	var ij, ik, il, im, in, io, ba, bb, ip, iq, bc, bd, ir, is, it, iu int32
	var iv, be, bf, p, bg, ab, iw, ix, iy, iz, iA, iB, iC, iD, iE, bh int32
	var bi, q, bj, ac, iF, iG, iH, iI, iJ, iK, iL, N, O, bk, bl, iM int32
	var iN, iO, iP, iQ, iR int32
	var c, bm, bn, bo, C, bp, bq, br, iS, iT, iU, iV, bs, bt, iW, iX int64
	var iY, iZ, r, i0, i1, i2, i3, s, bu, bv, i4, i5, i6, i7, i8, i9 int64
	var ja, bw, bx, by, jb, bz, jc, jd, ad, bA, bB, je, jf, bC, bD, ae int64
	var bE, jg, jh, ji, jj, jk, P, t, af, bF, jl, jm, bG, bH, bI, jn int64
	var jo, jp, jq, bJ, bK, jr, bL, js, jt, ju, ag, jv, bM, bN, jw, jx int64
	var bO, D, bP, bQ, bR, E, bS, bT, jy, jz, jA, bU, jB, jC, jD, jE int64
	var jF, jG, jH, bV, jI, jJ, jK, ah, jL, bW, bX, jM, jN, jO, jP, jQ int64
	var jR, jS, jT, bY, jU, u, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int64
	var j5, j6, j7, j8, j9, ka, kb, kc, bZ, b0, kd, b1, ke, kf, kg, ai int64
	var kh, ki, kj, b2, b3, kk, kl, b4, b5, km, kn, b6, ko, b7, kp, kq int64
	var b8, kr, ks, b9, ca, kt, ku, k, kv, kw, kx, ky, kz, kA, cb, kB int64
	var kC, cc, cd, kD, kE, ce, cf, kF, kG, cg, ch, kH, kI, ci, cj, kJ int64
	var kK, ck, cl, kL, kM, cm, cn, kN, kO, co, cp, kP, kQ, cq, cr, kR int64
	var kS, cs, ct, kT, kU, cu, cv, kV, kW, cw, cx, kX, kY, cy, cz, kZ int64
	var k0, cA, cB, k1, k2, cC, cD, k3, k4, cE, cF, k5, k6, cG, cH, k7 int64
	var k8, cI, cJ, k9, la, cK, cL, lb, lc, cM, cN, ld, le, cO, cP, lf int64
	var lg, cQ, cR, lh, li, cS, cT, lj, lk, cU, cV, ll, lm, cW, cX, ln int64
	var lo, cY, cZ, lp, lq, c0, c1, lr, ls, c2, c3, lt, lu, c4, c5, lv int64
	var lw, c6, c7, lx, ly, c8, c9, lz, lA, da, db, lB, lC, dc, dd, lD int64
	var lE, de, df, lF, lG, dg, dh, lH, lI, di, dj, lJ, lK, dk, dl, lL int64
	var lM, dm, dn, lN, lO, do, dp, lP, lQ, dq, lR, lS, dr, lT, lU, ds int64
	var dt, du, dv, lV, lW, lX, lY, lZ, l7, l8, l9, ma, mb, mc, md, me int64
	var mf, mg, mh, dw, mi, mj, dx, mk, ml, mm, mn, mo, mp, dy, dz, dA int64
	var dB, mq, mr, dC, ms, mt, mu, mv, mw, mx, dD, F, dE, dF, my, mz int64
	var mA, dG, mB, mC, mD, mE, mF, mG, mH, dH, mI, dI, dJ, aj, ak, mJ int64
	var mK, mL, mM, mN, mO, mP, mQ, dK, mR, mS, mT, mU, mV, mW, mX, dL int64
	var dM, dN, dO, mY, mZ, m0, m1, m2, m3, m4, m5, al, m6, m7, m8, m9 int64
	var na, am, dP, dQ, dR, nb, nc, dS, dT, v, nd, ne, nf, ng, w, dU int64
	var dV, nh, ni, nj, nk, nl, dW, dX, nm, dY, nn, no, np, dZ, d0, nq int64
	var nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, d1, nC, nD, d2, nE int64
	var nF, d3, d4, d5, d6, nG, nH, nI, nJ, nK, nL, d7, nM, nN, d8, d9 int64
	var nO, nP, nQ, nR, nS, ea, eb, ec, x, ed, ee, ef, eg, eh, nT, nU int64
	var nV, nW, nX, nY, nZ, n0, ei, n1, n2, n3, n4, n5, n6, n7, ej, n8 int64
	var n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ek, el, ol, om int64
	var em, en, eo, ep, eq, er, on, oo, op, oq, or, os, ot, ou, ov, ow int64
	var ox, oy, es, oz, oA, oB, oC, et, oD, oE, eu, ev, ew, ex, ey, ez int64
	var oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, eA, eB, eC, eD int64
	var oR, oS, eE, oT, oU, oV, Q, eF, oW, oX, oY, oZ, o0, o1, o2, eG int64
	var o3, o4, o5, R, eH, o6, o7, o8, o9, pa, pb, pc, eI, eJ, eK, eL int64
	var pd, pe, pf, pg, eM, ph, y, pi, an, eN, pj, pk, ao, pl, pm, pn int64
	var po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD int64
	var pE, pF, pG, pH, pI, pJ, pK, pL, pM, eO, pN, z, pO, pP, pQ, pR int64
	var pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, eP, eQ int64
	var p6, eR, p7, p8, p9, qa, qb, qc, qd, eS, qe, qf, qg, qh, qi, qj int64
	var qk, ql, qm, qn, qo, qp, qq int64
	var qr, qs, qt, qu, qv, eT, eU, qw, qx, qy, qz, qA, eV, eW, qB, qC float64
	var qD, qE, qF, eX, ap, l, qG, qH, qI, eY, eZ, e0, e1, e2, qJ, qK float64
	var qL, e3, e4, qM, qN, e5, e6, e7, qO, f, qP, qQ, qR, H, e8, e9 float64
	var fa, fb, fc, fd, fe, ff, qS, qT, fg, qU, aq, qV float64
	fh = m.G0
	a = fh - 8240
	m.G0 = a
	if 33030144 <= uint32(a+6128) {
		goto E
	}
	fi = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(fi-(a+6128)) < 131073 {
		goto E
	}
	Fn8678(m, a+6128)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
E:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = c
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	ar = 3
	n = Fn10114(m, l2, ar)
	b = m.M
	j = d + n
	qr = *(*float64)(unsafe.Add(b, uint32(l5)))
	*(*float64)(unsafe.Add(b, uint32(j)+8)) = qr
	bm = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(bm)
	if uint32(base.I32_wrap_i64(bm)) < uint32(ar) {
		goto ad
	}
	Fn10056(m, n)
	b = m.M
ad:
	qs = *(*float64)(unsafe.Add(b, uint32(l6)))
	*(*float64)(unsafe.Add(b, uint32(j)+40)) = qs
	bn = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*uint8)(unsafe.Add(b, uint32(j)+48)) = uint8(bn)
	if uint32(base.I32_wrap_i64(bn)) < 3 {
		goto ae
	}
	Fn10056(m, n)
	b = m.M
ae:
	bo = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = bo
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = C
	bp = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = C
	bq = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = C
	Fn9121(m, a+6112, a+4256, a+4240, a+4224)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	qt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(b, uint32(j)+24)) = qt
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*uint8)(unsafe.Add(b, uint32(j)+32)) = uint8(br)
	if uint32(base.I32_wrap_i64(br)) < 3 {
		goto af
	}
	Fn10056(m, n)
	b = m.M
af:
	iS = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = iT
	Fn10157(m, a+6096, a+4208, 127048, 5102016)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = iV
	Fn10157(m, a+6080, a+4192, 622128, 5102088)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bs = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = bs
	qu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	bt = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))))
	if bt == 72 {
		goto ag
	}
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = iX
	Fn9115(m, a+6064, a+4176)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = iZ
	Fn10116(m, a+4160)
	b = m.M
ag:
	fo = 0
	fp = *(*int32)(unsafe.Add(b, _consts[90]))
	as = base.I32_trunc_sat_f64_u(qu)
	S = d + as
	at = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
	h = fo
ah:
	if bt != 72 {
		goto ai
	}
	au = *(*int32)(unsafe.Add(b, uint32(S)))
	if au <= h {
		goto g
	}
	if uint32(au) <= uint32(h) {
		goto h
	}
	fq = *(*int32)(unsafe.Add(b, uint32(S)+8))
	if uint32(fq) <= uint32(h) {
		goto h
	}
	fr = *(*int32)(unsafe.Add(b, uint32(S)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+fr+h<<3)))
	if r == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(r) {
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = r
i:
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = by
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = jb
	if base.I32_wrap_i64(by) != 0 {
		goto ak
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = base.F64_convert_i32_u(as)
	bz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = bz
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = jc
	Fn9424(m, a+6032, a+4096, h)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
ak:
	I = h + 1
j:
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = jd
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = ad
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = bA
	G = base.I32_wrap_i64(bA)
	if uint32(G+-80) < 12 {
		af = ad
		goto F
	}
	qx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	bB = 0
	if G == 72 {
		P = bB
		goto k
	}
	if G == 195 {
		P = bB
		goto k
	}
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = jf
	Fn9115(m, a+8224, a+4080)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bC
	Fn10116(m, a+4064)
	b = m.M
	qy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	av = base.I32_trunc_sat_f64_u(qy)
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	bE = ae & 4294967295
	if bE != 0 {
		goto al
	}
	if av == 0 {
		P = ae
		goto k
	}
al:
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = jh
	Fn8912(m, a+8224, a+4032)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = jj
	Fn9207(m, a+8224, a+4016)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	qz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	ax = base.B2i32(bE == 0) | base.B2i32(av != 0)
	bM = jk
	eV = qz
	bN = ae
am:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = bM
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = eV
	if bN != 0 {
		goto an
	}
	if ax == 0 {
		goto ao
	}
an:
	Fn10117(m)
	b = m.M
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = jx
	Fn9116(m, a+8224, a+3936)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
ao:
	bO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = bO
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = D
	bP = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = D
	bQ = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = D
	Fn9121(m, a+5968, a+3920, a+3904, a+3888)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	ay = 0
	az = Fn10106(m, ay, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+az))) = ay
	bR = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = bR
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 72
	eW = base.F64_convert_i32_u(az)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = eW
	bS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = bS
	bT = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = E
	Fn8869(m, a+8224, a+3872, a+3856, a+3840)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = jz
	aA = 2
	Fn9120(m, a+5936, aA)
	b = m.M
	qB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	A = d + base.I32_trunc_sat_f64_u(qB)
	fM = 72
	*(*uint8)(unsafe.Add(b, uint32(A)+16)) = uint8(fM)
	*(*float64)(unsafe.Add(b, uint32(A)+24)) = eW
	qC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(b, uint32(A)+32)) = qC
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*uint8)(unsafe.Add(b, uint32(A)+17)) = uint8(jA)
	*(*uint16)(unsafe.Add(b, uint32(A))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[110])))
	if aB != 0 {
		goto ap
	}
	fN = Fn10115(m, 674016)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_convert_i32_u(fN)
	bU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bU
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = jD
	Fn9394(m, a+8224, a+3824, 2429016, a+3808)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
aq:
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = jH
	Fn10157(m, a+8224, a+3792, 622176, 5102160)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bV
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = jI
	if base.I32_wrap_i64(bV) != 72 {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = 1
	qD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	fQ = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(qD))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = base.F64_convert_i32_u(fQ)
	V = a + 5984
G:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = 1
	qF = *(*float64)(unsafe.Add(b, uint32(V)))
	eX = base.F64_add(qF, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = eX
	ap = eX
as:
	if base.F64_ge(ap, float64(0)) == 0 {
		goto H
	}
	l = ap
at:
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = jT
	Fn10157(m, a+8224, a+3712, 622176, 5102232)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bY
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = jU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = l
	aC = base.I32_wrap_i64(bY)
	if aC != 72 {
		goto au
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto I
	}
	o = base.I32_trunc_sat_f64_u(l)
av:
	if 2147483646 < uint32(o) {
		goto J
	}
	if base.F64_ne(l, base.F64_convert_i32_u(o)) != 0 {
		goto J
	}
	qG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	aE = base.I32_trunc_sat_f64_u(qG)
	W = d + aE
	fV = *(*int32)(unsafe.Add(b, uint32(W)))
	if uint32(fV) <= uint32(o) {
		goto l
	}
	fW = *(*int32)(unsafe.Add(b, uint32(W)+8))
	if uint32(fW) <= uint32(o) {
		goto l
	}
	fX = *(*int32)(unsafe.Add(b, uint32(W)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+fX+o<<3)))
	if u == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(u) {
		goto aw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = u
m:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = b0
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = kd
	if base.I32_wrap_i64(b0) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = base.F64_convert_i32_u(aE)
	b1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = b1
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = ke
	Fn9424(m, a+5904, a+3600, o)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
ax:
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = kg
n:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = ai
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = kh
	if ai == 0 {
		goto K
	}
	if ai != 7 {
		goto ay
	}
	qH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	if base.I32_trunc_sat_f64_u(qH) == 0 {
		goto K
	}
ay:
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = kj
	Fn10157(m, a+8224, a+3584, 3152, 5102304)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = b2
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = kl
	Fn10157(m, a+8224, a+3568, 594632, 5102376)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = b4
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = kn
	Fn10157(m, a+8224, a+3552, 139696, 5102448)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = b6
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ko
	g = base.I32_wrap_i64(b6)
	if g|128 != 195 {
		goto b
	}
	qI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	e = d + base.I32_trunc_sat_f64_u(qI)
	f5 = *(*int32)(unsafe.Add(b, uint32(e)))
	switch f5 + -5 {
	case 0:
		goto az
	default:
	case 2:
		goto aA
	case 3:
		goto aB
	case 4:
		goto aC
	case 5:
		goto aD
	case 6:
		goto aE
	case 7:
		goto aF
	case 8:
		goto aG
	case 9:
		goto aH
	case 10:
		goto aI
	case 11:
		goto aJ
	case 13:
		goto aK
	case 19:
		goto aL
	}
b:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = d9
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = nO
	if d9&4294967167 != 67 {
		goto aM
	}
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = nP
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = nQ
aN:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = eb
	ec = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = 4694051671414669312
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = ec
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = x
	a7 = a + 8224
	Fn10143(m, a7, 3, a+4528)
	b = m.M
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = ee
	ef = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ef
	eg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = x
	eh = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = x
	Fn9118(m, a7, a+1168, a+1152, a+1136, a+1120)
	b = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = nT
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = nU
	Fn10015(m, a+1104)
	b = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	bx = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = bx
	goto i
g:
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	if i6 != 0 {
		goto aO
	}
	qw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	if base.I32_trunc_sat_f64_u(qw) == 0 {
		goto aP
	}
aO:
	Fn10117(m)
	b = m.M
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = i8
	Fn9116(m, a+8224, a+4112)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
aP:
	fy = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if fy == 0 {
		goto aQ
	}
	i9 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ja
aR:
	m.G0 = a + 8240
	return
ai:
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = i1
	Fn9207(m, a+8224, a+4144)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = i3
	qv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	T = d + base.I32_trunc_sat_f64_u(qv)
	ft = *(*int32)(unsafe.Add(b, uint32(T)))
	if uint32(ft) < 3 {
		goto o
	}
	fu = *(*int32)(unsafe.Add(b, uint32(T)+8))
	if uint32(fu) <= 2 {
		goto o
	}
	fv = *(*int32)(unsafe.Add(b, uint32(T)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+fv)+16))
	if s == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(s) {
		goto aS
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = s
p:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	if 1 < uint64(bv+-1) {
		goto aT
	}
	eT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	eU = float64(0)
	if base.F64_gt(eT, eU)|base.F64_lt(eT, eU) != 1 {
		I = h
		goto j
	}
	goto g
aj:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto i
o:
	bu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = bu
	goto p
aS:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto p
aT:
	if bv == 0 {
		I = h
		goto j
	}
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = i5
	fw = Fn10003(m, a+4128)
	b = m.M
	if fw == 0 {
		I = h
		goto j
	}
	goto g
aQ:
	bw = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bw
	*(*int64)(unsafe.Add(b, uint32(l0))) = bw
	goto aR
q:
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	qA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	ax = 0
	bM = jv
	eV = qA
	bN = ag
	goto am
d:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = bK
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = jr
	if base.I32_wrap_i64(bK) != 0 {
		goto aU
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_convert_i32_u(aw)
	bL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bL
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = js
	Fn9424(m, a+5984, a+4048, 1)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
aU:
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ju
	ag = P
	goto q
r:
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = bJ
	goto d
F:
	if G&-129 != 67 {
		goto aV
	}
	bF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = bF
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = jm
	bG = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = bF
	Fn9060(m, a+6000, a+3968, a+3952)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	ag = af
	goto q
k:
	if G != 72 {
		af = P
		goto F
	}
	aw = base.I32_trunc_sat_f64_u(qx)
	U = d + aw
	fD = *(*int32)(unsafe.Add(b, uint32(U)))
	if uint32(fD) < 2 {
		goto r
	}
	fE = *(*int32)(unsafe.Add(b, uint32(U)+8))
	if uint32(fE) <= 1 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(b, uint32(U)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+fF)+8))
	if t == 0 {
		goto r
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = t
		goto d
	}
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto d
aV:
	bH = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = bH
	bI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = bI
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = jo
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bI
	Fn9878(m, a+8224, a+4000, a+3984)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = jq
	ag = af
	goto q
ap:
	*(*uint16)(unsafe.Add(b, uint32(A)+6)) = uint16(aB)
	goto aq
ar:
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = jK
	Fn9872(m, a+8224, a+3776)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = ah
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = jL
	if base.I32_wrap_i64(ah) != 4 {
		goto aW
	}
	bW = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = bW
	bX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = bX
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = jN
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bX
	Fn9070(m, a+8224, 1, a+3744, a+3728)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = jP
	qE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	ap = qE
	goto as
aW:
	if ah == 1 {
		V = a + 5984
		goto G
	}
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = jR
	Fn9067(m, a+8224, a+3760)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	V = a + 8224
	goto G
H:
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = nV
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = nW
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = nX
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = nY
	Fn1180(m, a+8224, n, a+1088, a+1072)
	b = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = n0
	Fn8760(m, a+4512, a+1056)
	b = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = 0
	ei = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = ei
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	if n1 != ei {
		goto aX
	}
	qO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	if base.F64_gt(qO, float64(0)) != 0 {
		goto L
	}
M:
	iQ = *(*int32)(unsafe.Add(b, uint32(j)))
	qp = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = qp
	qq = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = qq
	Fn5665(m, a+8224, iQ, a+912)
	b = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	h = I
	goto ah
l:
	bZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = bZ
	goto m
au:
	if aC&-129 != 67 {
		goto aY
	}
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = j4
	Fn9060(m, a+8224, a+3664, a+3648)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = j6
	goto n
I:
	if base.F64_gt(l, float64(0)) != 0 {
		goto aZ
	}
	aD = 0
a0:
	o = aD
	goto av
aZ:
	aD = -1
	goto a0
J:
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = jY
	Fn9878(m, a+8224, a+3632, a+3616)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = j0
	goto n
aw:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto m
aY:
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = ka
	Fn9878(m, a+8224, a+3696, a+3680)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = kc
	goto n
c:
	e7 = base.F64_add(l, float64(-1))
	if base.F64_ge(e7, float64(0)) != 0 {
		l = e7
		goto at
	}
	goto H
a1:
	d7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = d7
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = nM
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = nN
	d8 = 4693360284759228416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = d7
	h0 = Fn10130(m, a+1520, a+1504)
	b = m.M
	if h0 != 0 {
		goto c
	}
	goto b
s:
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = nE
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = nF
	Fn10157(m, a+8224, a+1264, 183536, 5102664)
	b = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d3
	Fn10157(m, a+8224, a+1248, 111736, 5102736)
	b = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = d6
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = nH
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = d5
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = nJ
	Fn8759(m, a+8224, a+1232, a+1216, a+1200)
	b = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = nK
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = nL
	goto c
a2:
	if aG == 83 {
		goto a1
	}
	goto b
a3:
	d1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = d1
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = nC
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = nD
	d2 = 4693396568642945024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = d1
	hW = Fn10130(m, a+1488, a+1472)
	b = m.M
	if hW == 0 {
		goto b
	}
	goto c
K:
	Fn10017(m, 42, 96968)
	b = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	dw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = dw
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = mi
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = mj
	dx = 4693453537089159168
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = dw
	hm = Fn10130(m, a+2352, a+2336)
	b = m.M
	if hm == 0 {
		goto b
	}
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = mk
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ml
	Fn10157(m, a+8224, a+2320, 164720, 5102952)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = mm
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = mo
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = mp
	Fn10157(m, a+8224, a+2304, 183536, 5103024)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = dy
	Fn10157(m, a+8224, a+2288, 111736, 5103096)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = dB
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = mq
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = mr
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = dA
	Fn9886(m, a+4688, a+2272, a+2256)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	if 1 < uint64(dC+-1) {
		goto a5
	}
	e0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) != 1 {
		goto t
	}
N:
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = mG
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = mH
	Fn10157(m, a+8224, a+2112, 280936, 5111664)
	b = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = dH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = mI
	if base.I32_wrap_i64(dH) != 72 {
		goto a6
	}
	qL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	hy = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(qL))+12))
	if hy == 0 {
		goto a7
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dI
	Fn10157(m, a+8224, a+2032, 111680, 5111736)
	b = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aj
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = mM
	Fn9870(m, a+8224, a+2016, a+2000, a+1984)
	b = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = mO
a8:
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = mW
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = mX
a9:
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = m4
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = m5
	Fn10157(m, a+8224, a+1920, 164720, 5111808)
	b = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = al
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = m6
	if 1 < uint64(al+-1) {
		goto ba
	}
	e3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	e4 = float64(0)
	if base.F64_gt(e3, e4)|base.F64_lt(e3, e4) == 1 {
		goto O
	}
	goto c
bb:
	dp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = dp
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = lQ
	dq = 4693365232561553408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dp
	hg = Fn10130(m, a+1456, a+1440)
	b = m.M
	if hg == 0 {
		goto b
	}
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = lS
	Fn8778(m, a+4752, a+1424)
	b = m.M
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155])))
	if 1 < uint64(dr+-1) {
		goto bc
	}
	eY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	eZ = float64(0)
	if base.F64_gt(eY, eZ)|base.F64_lt(eY, eZ) == 1 {
		goto P
	}
	goto s
aL:
	if g != 195 {
		goto bd
	}
	hd = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	aY = hd
be:
	if aY != 84 {
		goto b
	}
	dn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = dn
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = lO
	do = 4681776036407410688
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = do
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = dn
	hf = Fn10130(m, a+3536, a+3520)
	b = m.M
	if hf == 0 {
		goto b
	}
	goto c
aC:
	if g != 195 {
		goto bf
	}
	g9 = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	aX = g9
bg:
	switch aX&65535 + -76 {
	case 0:
		goto bh
	default:
		goto b
	case 4:
		goto bi
	}
aA:
	if g != 195 {
		goto bj
	}
	g6 = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	aW = g6
bk:
	if aW != 74 {
		goto b
	}
	dh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = dh
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = lI
	di = 4681907428046929920
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = di
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = dh
	g8 = Fn10130(m, a+3440, a+3424)
	b = m.M
	if g8 == 0 {
		goto b
	}
	goto c
aE:
	if g != 195 {
		goto bl
	}
	gZ = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	aU = gZ
bm:
	aV = aU & 65535
	switch aV + -68 {
	case 0:
		goto bn
	case 1, 2, 4, 5, 7:
		goto b
	case 3:
		goto bo
	case 6:
		goto bp
	case 8:
		goto bq
	default:
	}
	if aV != 83 {
		goto b
	}
	df = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = df
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = lF
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = lG
	dg = 4693355817993240576
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = df
	g5 = Fn10130(m, a+3408, a+3392)
	b = m.M
	if g5 == 0 {
		goto b
	}
	goto c
aB:
	if g != 195 {
		goto br
	}
	gW = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	aT = gW
bs:
	if aT != 68 {
		goto b
	}
	c5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = c5
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = lv
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = lw
	c6 = 4693564450324611072
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = c5
	gY = Fn10130(m, a+3248, a+3232)
	b = m.M
	if gY == 0 {
		goto b
	}
	goto c
aF:
	if g != 195 {
		goto bt
	}
	gL = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	aS = gL
bu:
	switch aS&65535 + -67 {
	case 0:
		goto bv
	case 1:
		goto bw
	default:
		goto b
	case 6:
		goto bx
	case 10:
		goto by
	case 12:
		goto bz
	case 13:
		goto bA
	case 16:
		goto bB
	}
aH:
	if g != 195 {
		goto bC
	}
	gE = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	aQ = gE
bD:
	aR = aQ & 65535
	switch aR + -67 {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
	}
	switch aR + -78 {
	case 0:
		goto bG
	default:
		goto b
	case 2:
		goto bH
	}
aJ:
	if g != 195 {
		goto bI
	}
	gA = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	aO = gA
bJ:
	aP = aO & 65535
	if aP == 79 {
		goto bK
	}
	if aP != 66 {
		goto b
	}
	cz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = cz
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = k0
	cA = 4681477519000469504
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = cz
	gC = Fn10130(m, a+2736, a+2720)
	b = m.M
	if gC == 0 {
		goto b
	}
	goto c
az:
	if g != 195 {
		goto bL
	}
	gx = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	aN = gx
bM:
	if aN != 65 {
		goto b
	}
	cx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = cx
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = kY
	cy = 4693469136410378240
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = cx
	gz = Fn10130(m, a+2704, a+2688)
	b = m.M
	if gz == 0 {
		goto b
	}
	goto c
aI:
	if g != 195 {
		goto bN
	}
	gr = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	aL = gr
bO:
	aM = aL & 65535
	switch aM + -84 {
	case 0:
		goto bP
	case 1:
		goto bQ
	default:
	}
	if aM != 65 {
		goto b
	}
	cp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = cp
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = kQ
	cq = 4681450031209775104
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = cp
	gt = Fn10130(m, a+2576, a+2560)
	b = m.M
	if gt == 0 {
		goto b
	}
	goto c
aG:
	if g != 195 {
		goto bR
	}
	gi = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	aJ = gi
bS:
	aK = aJ & 65535
	switch aK + -74 {
	case 0:
		goto a4
	case 1, 2, 3, 5, 7:
		goto b
	case 4:
		goto bT
	case 6:
		goto bU
	case 8:
		goto bV
	default:
	}
	switch aK + -67 {
	case 0:
		goto bW
	default:
		goto b
	case 3:
		goto bX
	}
aK:
	if g != 195 {
		goto bY
	}
	f8 = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	aH = f8
bZ:
	aI = aH & 65535
	if aI == 84 {
		goto b0
	}
	if aI != 70 {
		goto b
	}
	b7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = b7
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = kq
	b8 = 4681508855081861120
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = b7
	ga = Fn10130(m, a+1664, a+1648)
	b = m.M
	if ga == 0 {
		goto b
	}
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ks
	Fn10157(m, a+8224, a+1632, 597000, 5102808)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = b9
	Fn10157(m, a+8224, a+1616, 596928, 5102880)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = ku
	gd = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	if gd == 6 {
		goto b1
	}
	ge = Fn10113(m, fp+8430, n)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = base.F64_convert_i32_u(ge)
b1:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = k
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = k
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = k
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = k
	gf = *(*int32)(unsafe.Add(b, uint32(j)))
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ky
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = k
	kz = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = kA
	Fn1179(m, a+8224, a+1600, gf, a+1584, a+1568, a+1552, a+1536)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto c
aD:
	if g != 195 {
		goto b2
	}
	f6 = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	aF = f6
b3:
	aG = aF & 65535
	switch aG + -76 {
	case 0:
		goto bb
	case 1:
		goto a3
	default:
		goto a2
	}
b2:
	f7 = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	aF = f7
	goto b3
bY:
	f9 = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	aH = f9
	goto bZ
b0:
	cb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = cb
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = kC
	cc = 4681758444221366272
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cb
	gh = Fn10130(m, a+1696, a+1680)
	b = m.M
	if gh == 0 {
		goto b
	}
	goto c
bR:
	gj = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	aJ = gj
	goto bS
bV:
	cn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = cn
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = kO
	co = 4681763941779505152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = co
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = cn
	gq = Fn10130(m, a+2544, a+2528)
	b = m.M
	if gq == 0 {
		goto b
	}
	goto c
bU:
	cj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = cj
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = kK
	ck = 4693483842378399744
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = cj
	gn = Fn10130(m, a+2512, a+2496)
	b = m.M
	if gn != 0 {
		goto c
	}
	cl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = cl
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = kM
	cm = 4693429622711255040
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = cl
	gp = Fn10130(m, a+2480, a+2464)
	b = m.M
	if gp == 0 {
		goto b
	}
	goto c
bT:
	ch = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = ch
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = kI
	ci = 4681765591046946816
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ch
	gm = Fn10130(m, a+2448, a+2432)
	b = m.M
	if gm == 0 {
		goto b
	}
	goto c
bX:
	cf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = cf
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = kG
	cg = 4693596817198153728
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = cf
	gl = Fn10130(m, a+2416, a+2400)
	b = m.M
	if gl == 0 {
		goto b
	}
	goto c
bW:
	cd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = cd
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = kE
	ce = 4693430309906022400
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cd
	gk = Fn10130(m, a+2384, a+2368)
	b = m.M
	if gk == 0 {
		goto b
	}
	goto c
bN:
	gs = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	aL = gs
	goto bO
bQ:
	ct = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = ct
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = kU
	cu = 4693352519458357248
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ct
	gv = Fn10130(m, a+2672, a+2656)
	b = m.M
	if gv != 0 {
		goto c
	}
	cv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = cv
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = kV
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = kW
	cw = 4681728207651602432
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = cv
	gw = Fn10130(m, a+2640, a+2624)
	b = m.M
	if gw == 0 {
		goto b
	}
	goto c
bP:
	cr = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = cr
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = kR
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = kS
	cs = 4681729856919044096
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = cr
	gu = Fn10130(m, a+2608, a+2592)
	b = m.M
	if gu == 0 {
		goto b
	}
	goto c
bL:
	gy = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	aN = gy
	goto bM
bI:
	gB = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	aO = gB
	goto bJ
bK:
	cB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = cB
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = k2
	cC = 4681739752523694080
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = cB
	gD = Fn10130(m, a+2768, a+2752)
	b = m.M
	if gD == 0 {
		goto b
	}
	goto c
bC:
	gF = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	aQ = gF
	goto bD
bH:
	cL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = cL
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = lc
	cM = 4693464257327529984
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = cL
	gK = Fn10130(m, a+2928, a+2912)
	b = m.M
	if gK == 0 {
		goto b
	}
	goto c
bG:
	cJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = cJ
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = la
	cK = 4693560670753390592
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = cJ
	gJ = Fn10130(m, a+2896, a+2880)
	b = m.M
	if gJ == 0 {
		goto b
	}
	goto c
bF:
	cH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = cH
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = k8
	cI = 4693529472110952448
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = cH
	gI = Fn10130(m, a+2864, a+2848)
	b = m.M
	if gI == 0 {
		goto b
	}
	goto c
bE:
	cD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = cD
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = k4
	cE = 4681533044337672192
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = cD
	gG = Fn10130(m, a+2832, a+2816)
	b = m.M
	if gG != 0 {
		goto c
	}
	cF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = cF
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = k6
	cG = 4693464875802820608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = cF
	gH = Fn10130(m, a+2800, a+2784)
	b = m.M
	if gH == 0 {
		goto b
	}
	goto c
bt:
	gM = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	aS = gM
	goto bu
bB:
	c1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = c1
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = ls
	c2 = 4693597229515014144
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = c1
	gU = Fn10130(m, a+3216, a+3200)
	b = m.M
	if gU != 0 {
		goto c
	}
	c3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = c3
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = lu
	c4 = 4693359460125507584
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = c3
	gV = Fn10130(m, a+3184, a+3168)
	b = m.M
	if gV == 0 {
		goto b
	}
	goto c
bA:
	cX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = cX
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = lo
	cY = 4693483086464155648
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = cX
	gS = Fn10130(m, a+3152, a+3136)
	b = m.M
	if gS != 0 {
		goto c
	}
	cZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = cZ
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = lq
	c0 = 4693390796206899200
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = cZ
	gT = Fn10130(m, a+3120, a+3104)
	b = m.M
	if gT == 0 {
		goto b
	}
	goto c
bz:
	cV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = cV
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = lm
	cW = 4681506106302791680
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = cV
	gR = Fn10130(m, a+3088, a+3072)
	b = m.M
	if gR == 0 {
		goto b
	}
	goto c
by:
	cT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = cT
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = lk
	cU = 4681773837384155136
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = cT
	gQ = Fn10130(m, a+3056, a+3040)
	b = m.M
	if gQ == 0 {
		goto b
	}
	goto c
bx:
	cR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = cR
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = li
	cS = 4693555860390019072
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = cR
	gP = Fn10130(m, a+3024, a+3008)
	b = m.M
	if gP == 0 {
		goto b
	}
	goto c
bw:
	cP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = cP
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = lg
	cQ = 4693547751491764224
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = cP
	gO = Fn10130(m, a+2992, a+2976)
	b = m.M
	if gO == 0 {
		goto b
	}
	goto c
bv:
	cN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = cN
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = le
	cO = 4693393338827538432
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = cN
	gN = Fn10130(m, a+2960, a+2944)
	b = m.M
	if gN == 0 {
		goto b
	}
	goto c
br:
	gX = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	aT = gX
	goto bs
bl:
	g0 = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	aU = g0
	goto bm
bq:
	dd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = dd
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = lE
	de = 4693365713597890560
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = de
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = dd
	g4 = Fn10130(m, a+3376, a+3360)
	b = m.M
	if g4 == 0 {
		goto b
	}
	goto c
bp:
	db = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = db
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = lB
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = lC
	dc = 4693454636600786944
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = db
	g3 = Fn10130(m, a+3344, a+3328)
	b = m.M
	if g3 == 0 {
		goto b
	}
	goto c
bo:
	c9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = c9
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = lz
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = lA
	da = 4693554760878391296
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = c9
	g2 = Fn10130(m, a+3312, a+3296)
	b = m.M
	if g2 == 0 {
		goto b
	}
	goto c
bn:
	c7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = c7
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ly
	c8 = 4693421032776663040
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = c7
	g1 = Fn10130(m, a+3280, a+3264)
	b = m.M
	if g1 == 0 {
		goto b
	}
	goto c
bj:
	g7 = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	aW = g7
	goto bk
bf:
	ha = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	aX = ha
	goto bg
bi:
	dl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = dl
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = lM
	dm = 4693366194634227712
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = dl
	hc = Fn10130(m, a+3504, a+3488)
	b = m.M
	if hc == 0 {
		goto b
	}
	goto c
bh:
	dj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = dj
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = lJ
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = lK
	dk = 4693353069214171136
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = dj
	hb = Fn10130(m, a+3472, a+3456)
	b = m.M
	if hb == 0 {
		goto b
	}
	goto c
bd:
	he = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	aY = he
	goto be
P:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dt
	du = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = du
	dv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dv
	Fn9303(m, a+8224, a+1392, a+1376, 1512546099)
	b = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = lY
	Fn10157(m, a+5856, a+1360, 183536, 5102520)
	b = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = lZ
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = l7
	Fn10157(m, a+5840, a+1344, 111736, 5102592)
	b = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = mc
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = md
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = me
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = mf
	Fn9876(m, a+8224, a+1328, a+1312, a+1296, a+1280)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = mh
	goto c
bc:
	if dr == 0 {
		goto s
	}
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = lU
	hh = Fn10003(m, a+1408)
	b = m.M
	if hh == 0 {
		goto s
	}
	goto P
t:
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = mu
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = mw
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = mx
	Fn1180(m, a+8224, n, a+2224, a+2208)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	aZ = 0
	a0 = Fn10106(m, aZ, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+a0))) = aZ
	dD = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = dD
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = 72
	e2 = base.F64_convert_i32_u(a0)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = e2
	dE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = dE
	dF = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = F
	Fn8869(m, a+8224, a+2192, a+2176, a+2160)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = my
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = mz
	a1 = 2
	Fn9120(m, a+5808, a1)
	b = m.M
	qJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	B = d + base.I32_trunc_sat_f64_u(qJ)
	hu = 72
	*(*uint8)(unsafe.Add(b, uint32(B)+16)) = uint8(hu)
	*(*float64)(unsafe.Add(b, uint32(B)+24)) = e2
	qK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(b, uint32(B)+32)) = qK
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*uint8)(unsafe.Add(b, uint32(B)+17)) = uint8(mA)
	*(*uint16)(unsafe.Add(b, uint32(B))) = uint16(a1)
	a2 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[247])))
	if a2 != 0 {
		goto b4
	}
	hv = Fn10115(m, 675696)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = base.F64_convert_i32_u(hv)
	dG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = dG
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = mC
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = mD
	Fn9394(m, a+8224, a+2144, 2431752, a+2128)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
b5:
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = mE
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = mF
	goto N
a5:
	if dC == 0 {
		goto t
	}
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ms
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = mt
	hr = Fn10003(m, a+2240)
	b = m.M
	if hr != 0 {
		goto N
	}
	goto t
b4:
	*(*uint16)(unsafe.Add(b, uint32(B)+6)) = uint16(a2)
	goto b5
a6:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dL
	Fn10157(m, a+5792, a+2096, 111680, 6278640)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dN
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = mZ
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = m0
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = m1
	Fn9870(m, a+8224, a+2080, a+2064, a+2048)
	b = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = m3
	goto a9
a7:
	J = Fn10049(m, at, 72)
	b = m.M
	K = d + J
	*(*int64)(unsafe.Add(b, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(K)+4)) = J + 16
	a3 = 0
	*(*int32)(unsafe.Add(b, uint32(K))) = a3
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = mP
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = mQ
	Fn10109(m, J, a3, a+1968)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(K))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = base.F64_convert_i32_u(J)
	dK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dK
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = mR
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = mT
	Fn9301(m, a+8224, a+1952, a+1936)
	b = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = mV
	goto a8
O:
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = na
	Fn10157(m, a+8224, a+1888, 164720, 5111880)
	b = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = am
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dP
	dQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = am
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = dP
	a4 = 0
	dR = am & 4294967295
	if dR == 72 {
		X = a4
		goto b6
	}
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = nc
	Fn9115(m, a+8224, a+1872)
	b = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dS
	Fn10116(m, a+1856)
	b = m.M
	qM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	X = base.I32_trunc_sat_f64_u(qM)
b6:
	Y = d + X
	qN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	a5 = base.I32_trunc_sat_f64_u(qN)
	Z = d + a5
	i = a4
b7:
	if dR != 72 {
		goto b8
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(Z)))
	if a6 <= i {
		goto u
	}
	if uint32(a6) <= uint32(i) {
		goto v
	}
	hI = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	if uint32(hI) <= uint32(i) {
		goto v
	}
	hJ = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+hJ+i<<3)))
	if v == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(v) {
		goto b9
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = v
w:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = dX
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = nm
	if base.I32_wrap_i64(dX) != 0 {
		goto ca
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = base.F64_convert_i32_u(a5)
	dY = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dY
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = nn
	Fn9424(m, a+8224, a+1792, i)
	b = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = no
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = np
ca:
	L = i + 1
x:
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = dZ
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = nq
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = nr
	Fn10157(m, a+8224, a+1776, 164720, 5111952)
	b = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = ns
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = nu
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = nv
	Fn10157(m, a+5776, a+1760, 183536, 5112024)
	b = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = nw
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = nx
	Fn10157(m, a+5760, a+1744, 111736, 5112096)
	b = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ny
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = nz
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = nA
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = nB
	Fn9887(m, a+8224, a+1728, a+1712)
	b = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	i = L
	goto b7
ba:
	if al == 0 {
		goto c
	}
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = m7
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = m8
	hF = Fn10003(m, a+1904)
	b = m.M
	if hF == 0 {
		goto c
	}
	goto O
v:
	dW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = dW
	goto w
u:
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	if nj != 0 {
		goto cb
	}
	if X == 0 {
		goto c
	}
cb:
	Fn10117(m)
	b = m.M
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = nk
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = nl
	Fn9116(m, a+8224, a+1808)
	b = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto c
b8:
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ne
	Fn9207(m, a+8224, a+1840)
	b = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = ng
	hL = *(*int32)(unsafe.Add(b, uint32(Y)))
	if uint32(hL) < 3 {
		goto y
	}
	hM = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	if uint32(hM) <= 2 {
		goto y
	}
	hN = *(*int32)(unsafe.Add(b, uint32(Y)+4))
	w = *(*int64)(unsafe.Add(b, uint32(d+hN)+16))
	if w == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(w) {
		goto cc
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = w
z:
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	if 1 < uint64(dV+-1) {
		goto cd
	}
	e5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	e6 = float64(0)
	if base.F64_gt(e5, e6)|base.F64_lt(e5, e6) != 1 {
		L = i
		goto x
	}
	goto u
b9:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto w
y:
	dU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = dU
	goto z
cc:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto z
cd:
	if dV == 0 {
		L = i
		goto x
	}
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ni
	hO = Fn10003(m, a+1824)
	b = m.M
	if hO == 0 {
		L = i
		goto x
	}
	goto u
aM:
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = nR
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = nS
	Fn9072(m, a+8224, a+1184)
	b = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto aN
L:
	a8 = 0
	a9 = Fn10106(m, a8, 2)
	b = m.M
	aa = d + a9
	*(*int32)(unsafe.Add(b, uint32(aa))) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = base.F64_convert_i32_u(a9)
	f = float64(0)
e:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = f
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = n6
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = n7
	Fn10157(m, a+8224, a+1008, 622176, 5112168)
	b = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = ej
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = n8
	if base.I32_wrap_i64(ej) != 72 {
		goto ce
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = 1
	qP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	h9 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(qP))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = base.F64_convert_i32_u(h9)
cf:
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	if od != 1 {
		goto Q
	}
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	if oe != 1 {
		goto Q
	}
	qQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	qR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	if base.F64_lt(qQ, qR) != 0 {
		goto R
	}
cg:
	iN = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	if iN == 0 {
		goto ch
	}
	qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = qj
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = qk
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ql
	qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = qm
	Fn9166(m, a+8224, a+944, 622176, a+928, 5112384, 1)
	b = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = qn
	qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = qo
	goto M
aX:
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = n2
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = n3
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = n4
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = n5
	h6 = Fn10149(m, a+1040, a+1024)
	b = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if h6 != 1 {
		goto M
	}
	goto L
ce:
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = n9
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = oa
	Fn9872(m, a+8224, a+992)
	b = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = ob
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = oc
	goto cf
R:
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = oj
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ok
	H = base.F64_add(f, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = H
	ek = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = ek
	Fn8778(m, a+4496, a+896)
	b = m.M
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	if uint64(ek) < uint64(el+-1) {
		goto ci
	}
	e8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	e9 = float64(0)
	if base.F64_gt(e8, e9)|base.F64_lt(e8, e9) == 1 {
		goto S
	}
T:
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ot
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ou
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ov
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ow
	Fn8758(m, a+8224, a+784, a+768)
	b = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = ox
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = oy
cj:
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	if 1 < uint64(es+-1) {
		goto ck
	}
	fa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	fb = float64(0)
	if base.F64_gt(fa, fb)|base.F64_lt(fa, fb) == 1 {
		goto U
	}
V:
	it = *(*int32)(unsafe.Add(b, uint32(aa)+12))
	if it == 0 {
		goto cl
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = eJ
	eK = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = eK
	eL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eI
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = eL
	Fn9303(m, a+8224, a+368, a+352, -378767545)
	b = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = pd
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = pe
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = pf
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = pg
	Fn10157(m, a+8224, a+336, 622176, 5112240)
	b = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = eM
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = ph
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = f
	be = base.I32_wrap_i64(eM)
	if be != 72 {
		goto cm
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto W
	}
	p = base.I32_trunc_sat_f64_u(f)
cn:
	if 2147483646 < uint32(p) {
		goto X
	}
	if base.F64_ne(f, base.F64_convert_i32_u(p)) != 0 {
		goto X
	}
	qS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	bg = base.I32_trunc_sat_f64_u(qS)
	ab = d + bg
	iw = *(*int32)(unsafe.Add(b, uint32(ab)))
	if uint32(iw) <= uint32(p) {
		goto f
	}
	ix = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	if uint32(ix) <= uint32(p) {
		goto f
	}
	iy = *(*int32)(unsafe.Add(b, uint32(ab)+4))
	y = *(*int64)(unsafe.Add(b, uint32(d+iy+p<<3)))
	if y == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(y) {
		goto co
	}
	ao = 1
	aq = base.F64_reinterpret_i64(y)
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = ao
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = aq
A:
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = pD
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = pE
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = pF
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = pG
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = pH
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = pI
	Fn9870(m, a+8224, a+208, a+192, a+176)
	b = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = pJ
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = pK
	f = H
	goto e
Q:
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = of
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = og
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = oh
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = oi
	ib = Fn10149(m, a+976, a+960)
	b = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	if ib != -1 {
		goto cg
	}
	goto R
S:
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = en
	eo = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = eo
	ep = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ep
	Fn9303(m, a+8224, a+864, a+848, -1535856657)
	b = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = er
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = er
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = eq
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = on
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = oo
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = op
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = oq
	Fn9870(m, a+8224, a+832, a+816, a+800)
	b = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = or
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = os
	goto cj
ci:
	if el == 0 {
		goto T
	}
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ol
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = om
	id = Fn10003(m, a+880)
	b = m.M
	if id == 0 {
		goto T
	}
	goto S
U:
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = oB
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = oC
	Fn8778(m, a+4464, a+736)
	b = m.M
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262])))
	if 1 < uint64(et+-1) {
		goto cp
	}
	fc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	fd = float64(0)
	if base.F64_gt(fc, fd)|base.F64_lt(fc, fd) == 1 {
		goto Z
	}
aa:
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = oL
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = oM
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = oN
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = oO
	Fn8757(m, a+8224, a+624, a+608)
	b = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = oP
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = oQ
cq:
	in = *(*int32)(unsafe.Add(b, uint32(aa)+12))
	if in == 0 {
		goto cr
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = eB
	eC = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = eC
	eD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = eC
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = eD
	Fn9303(m, a+8224, a+592, a+576, -378767545)
	b = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = oR
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = oS
	ba = 0
	bb = Fn10106(m, ba, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+bb))) = ba
	fe = base.F64_convert_i32_u(bb)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = fe
	eE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = eE
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = oT
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = oU
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = oV
	Fn9212(m, a+8224, a+560, a+544)
	b = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = fe
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = Q
	eF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eF
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = oW
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = oX
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = oY
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = o0
	Fn9894(m, a+8224, a+528, a+512, a+496, a+480)
	b = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = o1
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = o2
	f = H
	goto e
ck:
	if es == 0 {
		goto V
	}
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = oz
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = oA
	ii = Fn10003(m, a+752)
	b = m.M
	if ii == 0 {
		goto V
	}
	goto U
Z:
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = ev
	ew = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = ew
	ex = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ex
	Fn9303(m, a+8224, a+704, a+688, -1892672149)
	b = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ey
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = oF
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = oG
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = oH
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = oI
	Fn9870(m, a+8224, a+672, a+656, a+640)
	b = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = oJ
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = oK
	goto cq
cp:
	if et == 0 {
		goto aa
	}
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = oE
	ij = Fn10003(m, a+720)
	b = m.M
	if ij == 0 {
		goto aa
	}
	goto Z
cr:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = 4680794722279620608
	bc = 0
	bd = Fn10106(m, bc, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+bd))) = bc
	ff = base.F64_convert_i32_u(bd)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = ff
	eG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = eG
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = o3
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = o4
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = o5
	Fn9212(m, a+8224, a+464, a+448)
	b = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = ff
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = R
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = R
	eH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = eH
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eH
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = o6
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = o7
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = o8
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = o9
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = pa
	Fn9894(m, a+8224, a+432, a+416, a+400, a+384)
	b = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = pb
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = pc
	f = H
	goto e
cl:
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = pL
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = pM
	Fn10157(m, a+8224, a+160, 622176, 5112312)
	b = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = eO
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = pN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = f
	bh = base.I32_wrap_i64(eO)
	if bh != 72 {
		goto cs
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	q = base.I32_trunc_sat_f64_u(f)
ct:
	if 2147483646 < uint32(q) {
		goto ac
	}
	if base.F64_ne(f, base.F64_convert_i32_u(q)) != 0 {
		goto ac
	}
	qV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	bj = base.I32_trunc_sat_f64_u(qV)
	ac = d + bj
	iF = *(*int32)(unsafe.Add(b, uint32(ac)))
	if uint32(iF) <= uint32(q) {
		goto B
	}
	iG = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	if uint32(iG) <= uint32(q) {
		goto B
	}
	iH = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	z = *(*int64)(unsafe.Add(b, uint32(d+iH+q<<3)))
	if z == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(z) {
		goto cu
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = z
C:
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = eQ
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = p6
	if base.I32_wrap_i64(eQ) != 0 {
		goto cv
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = base.F64_convert_i32_u(bj)
	eR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eR
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p7
	Fn9424(m, a+8224, a+48, q)
	b = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = p8
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = p9
cv:
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = qa
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = qb
D:
	N = Fn10049(m, at, 72)
	b = m.M
	O = d + N
	*(*int64)(unsafe.Add(b, uint32(O)+8)) = 2
	bk = 16
	*(*int32)(unsafe.Add(b, uint32(O)+4)) = N + bk
	bl = 0
	*(*int32)(unsafe.Add(b, uint32(O))) = bl
	qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = qc
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = qd
	Fn10109(m, N, bl, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(O))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = base.F64_convert_i32_u(N)
	eS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eS
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = qe
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = qf
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(b, uint32(a))) = qg
	Fn9301(m, a+8224, a+bk, a)
	b = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = qh
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = qi
	f = H
	goto e
cm:
	if be&-129 != 67 {
		goto cw
	}
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = pr
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ps
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = pt
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = pu
	Fn9060(m, a+8224, a+288, a+272)
	b = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = pv
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = pw
	goto A
W:
	if base.F64_gt(f, float64(0)) != 0 {
		goto cx
	}
	bf = 0
cy:
	p = bf
	goto cn
cx:
	bf = -1
	goto cy
X:
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = pl
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = pm
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = pn
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = po
	Fn9878(m, a+8224, a+256, a+240)
	b = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = pp
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = pq
	goto A
f:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = base.F64_convert_i32_u(bg)
	eN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[285]))) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eN
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = pj
	Fn9424(m, a+8224, a+224, p)
	b = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	qU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	ao = pk
	aq = qU
	goto Y
co:
	if y&4398046511104 == 0 {
		goto cz
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	qT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	an = pi
	fg = qT
cA:
	if base.I32_wrap_i64(an) != 0 {
		ao = an
		aq = fg
		goto Y
	}
	goto f
cz:
	an = int64(uint64(y)>>43) & 255
	fg = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto cA
cw:
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = px
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = py
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = pz
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = pA
	Fn9878(m, a+8224, a+320, a+304)
	b = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = pB
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = pC
	goto A
B:
	eP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = eP
	goto C
cs:
	if bh&-129 != 67 {
		goto cB
	}
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = pU
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = pV
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = pW
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = pX
	Fn9060(m, a+8224, a+112, a+96)
	b = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = pY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = pZ
	goto D
ab:
	if base.F64_gt(f, float64(0)) != 0 {
		goto cC
	}
	bi = 0
cD:
	q = bi
	goto ct
cC:
	bi = -1
	goto cD
ac:
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = pO
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = pQ
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = pR
	Fn9878(m, a+8224, a+80, a+64)
	b = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = pS
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = pT
	goto D
cu:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto C
cB:
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = p0
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = p1
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = p2
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = p3
	Fn9878(m, a+8224, a+144, a+128)
	b = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = p4
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = p5
	goto D
ch:
	Fn10017(m, 42, 96824)
	b = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var fY, b, fZ, f0, f1, f2, f3, f4, f5, f6, f7, ap, f8, f9, ga, gb int32
	var gc, gd, ge, c, h, bq, f, gf, gg, br, bs, l, bt, aq, gh, gi int32
	var gj, gk, gl, gm, gn, bu, w, gp, x, ar, gq, bv, bw, bx, gr, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, by, gC, bz, y, gD, z, as int32
	var gE, bA, bB, bC, gF, gG, gH, gI, gJ, gK, bD, at, gL, gM, gN, gO int32
	var bE, gP, bF, g, gQ, gR, gS, bG, A, gT, B, au, gU, bH, bI, bJ int32
	var gV, gW, bK, C, gX, D, av, gY, bL, bM, bN, gZ, g0, g1, g2, bO int32
	var g3, bP, E, r, bQ, g4, g5, bR, F, g6, G, aw, g7, bS, bT, bU int32
	var g8, g9, ax, ha, hb, bV, hc, bW, hd, he, hf, bX, H, hg, I, ay int32
	var hh, bY, bZ, b0, hi, hj, b1, J, hk, K, az, hl, b2, b3, b4, hm int32
	var hn, ho, hp, b5, hq, b6, L, s, b7, hr, hs, b8, N, ht, O, aA int32
	var hu, b9, ca, cb, hv, hw, hx, hy, cc, hz, cd, P, hA, hB, ce, hC int32
	var cf, hD, hE, hF, cg, Q, hG, R, aB, hH, ch, ci, cj, hI, hJ, ck int32
	var S, hK, T, aC, hL, cl, cm, cn, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, co, aD, hW, hX, t, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, aE, h8, h9, aF, ia, ib, ic, aG, id, ie, ig, aH, ih, ii, ij int32
	var aI, ik, cp, U, il, V, aJ, im, cq, cr, cs, in, io, ip, iq, ir int32
	var is, it, iu, ct, aK, iv, iw, ix, iy, cu, W, iz, X, aL, iA, cv int32
	var cw, cx, iB, iC, cy, Y, iD, Z, aM, iE, cz, cA, cB, iF, iG, iH int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, cC, aa, iS, ab, aN, iT int32
	var cD, cE, cF, iU, iV, iW, iX, cG, ac, iY, ad, aO, iZ, cH, cI, cJ int32
	var i0, i1, j, i2, cK, i3, i4, cL, ae, u, i5, af, aP, i6, cM, cN int32
	var cO, cP, i7, i8 int32
	var d, i9, ja, cQ, cR, jb, jc, jd, je, jf, jg, cS, jh, ji, jj, jk int64
	var jl, jm, cT, cU, jn, jo, cV, cW, cX, cY, cZ, c0, jp, jq, c1, c2 int64
	var jr, js, c3, c4, jt, ju, c5, c6, c7, jv, jw, jx, jy, jz, n, jA int64
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ int64
	var jR, c8, c9, jS, da, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3 int64
	var j4, j5, aQ, aR, j6, j7, j8, j9, ka, kb, o, kc, kd, ke, aS, kf int64
	var kg, kh, ki, kj, db, dc, dd, de, df, dg, kk, kl, dh, di, dj, dk int64
	var dl, dm, ag, km, kn, ko, kp, dn, do, dp, dq, kq, kr, dr, ks, kt int64
	var ku, kv, ds, dt, du, dv, kw, kx, ky, kz, kA, kB, kC, kD, dw, dx int64
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, dy, kS int64
	var kT, kU, kV, kW, dz, kX, kY, kZ, k0, k1, k2, k3, k4, aT, aU, k5 int64
	var k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, aV, aW, dA, dB, lh int64
	var li, lj, lk, ll, dC, dD, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv int64
	var lw, lx, dE, dF, ly, dG, lz, lA, lB, lC, lD, lE, lF, lG, aX, aY int64
	var lH, lI, lJ, lK, lL, lM, lN, lO, aZ, lP, lQ, a0, lR, lS, lT, lU int64
	var lV, lW, lX, lY, lZ, l9, dH, ma, mb, mc, dI, md, me, mf, mg, dJ int64
	var mh, mi, mj, mk, ml, mm, mn, mo, a1, a2, mp, mq, mr, ms, mt, mu int64
	var mv, mw, mx, my, mz, mA, a3, a4, dK, dL, mB, mC, mD, mE, mF, dM int64
	var dN, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, dO, mS, dP int64
	var mT, mU, mV, mW, mX, mY, mZ, m0, a5, a6, m1, m2, m3, m4, m5, m6 int64
	var m7, m8, m9, na, dQ, dR, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk int64
	var a7, nl, dS, nm, nn, no, np, nq, nr, ns, nt, nu, nv, dT, nw, nx int64
	var ny, dU, nz, nA, nB, nC, dV, nD, nE, nF, nG, nH, nI, nJ, nK, a8 int64
	var a9, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, ba, bb, dW int64
	var dX, nX, nY, nZ, n0, ah, n1, n2, bc, n3, n4, n5, n6, n7, dY, dZ int64
	var n8, n9, oa, ob, oc, od, oe, of, og, oh, d0, d1, oi, oj, ok, ol int64
	var om, on, oo, op, d2, oq, or, d3, os, ot, d4, d5, d6, d7, ou, ov int64
	var ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL int64
	var oM, oN, oO, oP, d8, d9, oQ, oR, oS, oT, oU, oV, ea, oW, oX, bd int64
	var eb, ec, ai, oY, oZ, o0, ed, o1, o2, be, o3, o4, o5, ee, aj, o6 int64
	var o7, o8, ef, o9, pa, bf, pb, pc, pd, eg, ak, pe, pf, pg, eh, ph int64
	var pi, bg, pj, pk, pl, ei, al, pm, pn, po, ej, pp, pq, pr, ps, v int64
	var pt, pu, pv, pw, px, py, ek, el, pz, pA, em, pB, pC, pD, pE, en int64
	var eo, ep, pF, pG, eq, am, pH, pI, pJ, er, pK, pL, pM, pN, bh, pO int64
	var es, pP, pQ, pR, pS, pT, pU, pV, pW, et, pX, pY, pZ, p0, p1, p2 int64
	var p3, eu, p4, p5, p6, p7, p8, p9, qa, qb, bi, bj, ev, ew, qc, qd int64
	var qe, qf, qg, qh, qi, qj, qk, ql, bk, bl, ex, ey, qm, qn, qo, qp int64
	var ez, qq, qr, eA, eB, qs, qt, eC, qu, qv, qw, qx, qy, eD, qz, qA int64
	var qB, qC, qD, qE, qF, eE, eF, qG, qH, eG, eH, qI, qJ, qK, qL, qM int64
	var qN, eI, eJ, qO, qP, eK, eL, qQ, qR, qS, qT, qU, qV, eM, qW, qX int64
	var qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, bm, bn, eN int64
	var eO, rb, rc, rd, re, eP, eQ, rf, rg, rh, eR, ri, rj, rk, rl int64
	var rm, eS, eT, eU, eV, eW, rn, p, e, i, ro, rp, rq, rr, q, eX float64
	var eY, eZ, e0, e1, bo, rs, rt, e2, e3, e4, e5, ru, rv, rw, e6, e7 float64
	var rx, ry, rz, rA, rB, rC, rD, rE, e8, e9, rF, rG, rH, rI, rJ, fa float64
	var fb, rK, rL, rM, rN, rO, rP, rQ, rR, fc, fd, rS, rT, rU, rV, rW float64
	var rX, rY, fe, ff, rZ, r0, r1, r2, fg, bp, fh, fi, fj, fk, r3, fl float64
	var fm, fn, fo, an, fp, r4, fq, fr, fs, ft, r5, fu, fv, fw, fx, r6 float64
	var fy, fz, fA, fB, r7, fC, fD, ao, r8, r9, fE, fF, fG, fH, sa, fI float64
	var fJ, fK, fL, fM, fN, fO, sb, sc, sd, se, fP, sf, sg, sh, si, sj float64
	var sk, fQ, fR, fS, fT, sl, sm, k, fU, fV, fW, fX, sn, so float64
	_, _ = gC, ik
	fY = m.G0
	b = fY - 6464
	m.G0 = b
	if 33030144 <= uint32(b+4400) {
		goto E
	}
	fZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fZ-(b+4400)) < 131073 {
		goto E
	}
	Fn8678(m, b+4400)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
E:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = d
	f1 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if f1 != 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
aJ:
	i9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ja
	Fn10157(m, b+6448, b+3552, 128032, 4025616)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = cQ
	f3 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f3 != 72 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = 1
	f4 = *(*int32)(unsafe.Add(a, _consts[1]))
	rm = *(*float64)(unsafe.Add(a, uint32(l4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+base.I32_trunc_sat_f64_u(rm))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = base.F64_convert_i32_u(f5)
aL:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = jg
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	if 1 < uint64(cS+-1) {
		goto aM
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	eT = float64(0)
	ap = base.F64_gt(eS, eT) | base.F64_lt(eS, eT)
aN:
	eU = base.F64_convert_i32_s(ap)
	if ap == 0 {
		eV = eU
		goto F
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jk
	Fn10157(m, b+4320, b+3504, 128016, 4025688)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = jm
	Fn10157(m, b+4304, b+3488, 222232, 4025760)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = cT
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = jo
	Fn10157(m, b+6448, b+3472, 128040, 4025832)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cV
	Fn10157(m, b+6448, b+3456, 222232, 4025904)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = cX
	eW = eU
aO:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = 1
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c2 == c1 {
		goto G
	}
	if c2 != 7 {
		goto aP
	}
	rn = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(rn) == 0 {
		goto G
	}
aP:
	jr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = js
	Fn10157(m, b+6448, b+3440, 444976, 4025976)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c3
	jt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ju
	Fn10157(m, b+6448, b+3424, 450824, 4026048)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = c5
	ge = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = c + l1
	p = base.F64_convert_i32_u(l1)
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	e = float64(0)
	i = eW
	f = ge
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = e
	c7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = c7
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	if jv != c7 {
		goto aR
	}
	ro = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	if base.F64_lt(e, ro) != 0 {
		goto H
	}
aS:
	fU = *(*float64)(unsafe.Add(a, uint32(l3)))
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eP != 1 {
		goto aT
	}
	cK = base.F64_eq(fU, float64(2))
aU:
	if cK == 0 {
		goto c
	}
	fV = float64(0)
	if base.F64_gt(i, fV)|base.F64_lt(i, fV) != 1 {
		goto c
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	if 1 < uint64(eQ+-1) {
		goto aV
	}
	fW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	fX = float64(0)
	if base.F64_gt(fW, fX)|base.F64_lt(fW, fX) == 1 {
		goto I
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
aW:
	m.G0 = b + 6464
	return
a:
	return
aK:
	jb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = jc
	Fn9872(m, b+6448, b+3536)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = je
	goto aL
F:
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = cZ
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = cZ
	eW = eV
	goto aO
aM:
	if base.B2i32(cS == 0) != 0 {
		eV = float64(0)
		goto F
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ji
	f7 = Fn10003(m, b+3520)
	a = m.M
	ap = f7
	goto aN
aX:
	Fn10017(m, 42, 96824)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96968)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = e
	br = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if br != 72 {
		goto aY
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto J
	}
	l = base.I32_trunc_sat_f64_u(e)
aZ:
	if 2147483646 < uint32(l) {
		goto K
	}
	if base.F64_ne(e, base.F64_convert_i32_u(l)) != 0 {
		goto K
	}
	rp = *(*float64)(unsafe.Add(a, uint32(l4)))
	bt = base.I32_trunc_sat_f64_u(rp)
	aq = c + bt
	gh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(gh) <= uint32(l) {
		goto p
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(gi) <= uint32(l) {
		goto p
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+gj+l<<3)))
	if n == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(n) {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = n
q:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = c9
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = jS
	if base.I32_wrap_i64(c9) != 0 {
		goto a1
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(bt)
	da = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = da
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = jT
	Fn9424(m, b+6448, b+3232, l)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = jV
a1:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = jX
r:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = j1
	bu = 0
	rq = *(*float64)(unsafe.Add(a, uint32(l2)))
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j2 == 7 {
		goto a2
	}
	w = bu
a3:
	if w == 0 {
		x = bu
		goto a4
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = gp
a4:
	if x == 0 {
		goto L
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4026120+x<<2&28)))
	if int32(uint32(ar)>>16) != x {
		goto L
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bv = c + gq
	bw = ar & 65535
	bx = bw << 3
	j3 = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = j3
	rr = *(*float64)(unsafe.Add(a, uint32(bv+bx+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = rr
a5:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = aQ
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aQ
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kb
	Fn9876(m, b+6448, b+3200, b+3184, b+3168, b+3152)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	o = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	gt = base.B2i32(o != 1)
	if o != 1 {
		goto a6
	}
	if base.F64_eq(q, float64(2)) != 0 {
		goto M
	}
N:
	eZ = float64(0)
	if base.F64_gt(i, eZ)|base.F64_lt(i, eZ) != 1 {
		goto k
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ke
	Fn10157(m, b+6448, b+3136, 128032, 4026192)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = aS
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = kf
	if 1 < uint64(aS+-1) {
		goto a7
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) != 1 {
		goto k
	}
a8:
	if o != 1 {
		goto a9
	}
	if base.F64_eq(q, float64(1)) != 0 {
		goto O
	}
ba:
	if base.F64_ne(q, float64(1)) != 0 {
		goto h
	}
bb:
	bp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	if ah != 1 {
		goto bc
	}
	if base.F64_eq(bp, float64(1)) != 0 {
		goto P
	}
Q:
	fP = *(*float64)(unsafe.Add(a, uint32(l3)))
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ez != 1 {
		goto bd
	}
	if base.F64_eq(fP, float64(1)) != 0 {
		goto R
	}
g:
	q5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = q6
	cG = 0
	sl = *(*float64)(unsafe.Add(a, uint32(l2)))
	q7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if q7 == 7 {
		goto be
	}
	ac = cG
bf:
	if ac == 0 {
		ad = cG
		goto bg
	}
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac)+6)))
	ad = iY
bg:
	if ad == 0 {
		goto S
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+4028928+ad<<2&28)))
	if int32(uint32(aO)>>16) != ad {
		goto S
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c+ac)+12))
	cH = c + iZ
	cI = aO & 65535
	cJ = cI << 3
	q8 = int64(*(*uint8)(unsafe.Add(a, uint32(cH+cI+cJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = q8
	sm = *(*float64)(unsafe.Add(a, uint32(cH+cJ+aO&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = sm
bh:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = bm
	eN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = eN
	eO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bm
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = re
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eN
	Fn9876(m, b+6448, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
h:
	k = float64(0)
	j = f
d:
	e = base.F64_add(e, float64(1))
	i = k
	f = j
	goto aQ
aR:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = jz
	gf = Fn10149(m, b+3408, b+3392)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if gf != -1 {
		goto aS
	}
	goto H
p:
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = c8
	goto q
aY:
	if br&-129 != 67 {
		goto bi
	}
	jG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = jJ
	Fn9060(m, b+6448, b+3296, b+3280)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = jL
	goto r
J:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bj
	}
	bs = 0
bk:
	l = bs
	goto aZ
bj:
	bs = -1
	goto bk
K:
	jA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = jD
	Fn9878(m, b+6448, b+3264, b+3248)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = jF
	goto r
a0:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto q
bi:
	jM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = jP
	Fn9878(m, b+6448, b+3328, b+3312)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = jR
	goto r
a2:
	w = base.I32_trunc_sat_f64_u(rq)
	goto a3
L:
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = j5
	Fn9162(m, b+6448, b+3216, 451664, 4026120)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto a5
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	eX = float64(0)
	if base.F64_eq(e, eX) != 0 {
		goto bl
	}
	eY = float64(1)
bm:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = eY
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = 1
	goto aW
a6:
	if base.I32_wrap_i64(o) != 1 {
		goto N
	}
	if base.I32_trunc_sat_f64_u(q) != 2 {
		goto N
	}
	goto M
bl:
	eY = eX
	goto bm
s:
	fg = float64(0)
	if base.I32_wrap_i64(o) != 1 {
		k = fg
		j = f
		goto d
	}
	if base.I32_trunc_sat_f64_u(q) != 1 {
		k = fg
		j = f
		goto d
	}
	goto bb
k:
	if gt == 0 {
		goto ba
	}
	goto s
a7:
	if aS == 0 {
		goto k
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kh
	gv = Fn10003(m, b+3120)
	a = m.M
	if gv == 0 {
		goto k
	}
	goto a8
O:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = kj
	Fn10157(m, b+6448, b+3104, 128032, 4026264)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = db
	Fn10157(m, b+6448, b+3088, 128016, 4026336)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dd
	Fn10157(m, b+6448, b+3072, 222232, 4026408)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = df
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = kl
	Fn10157(m, b+6448, b+3056, 128032, 4026480)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dh
	Fn10157(m, b+6448, b+3040, 128040, 4026552)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dj
	Fn10157(m, b+6448, b+3024, 222232, 4026624)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = dl
	bo = *(*float64)(unsafe.Add(a, uint32(l3)))
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ag != 1 {
		goto bn
	}
	if base.F64_eq(bo, float64(0)) != 0 {
		goto T
	}
	if base.F64_eq(bo, float64(1)) != 0 {
		goto U
	}
V:
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = na
	if base.F64_eq(e, float64(0)) != 0 {
		goto bo
	}
	P = b + 4272
W:
	a7 = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = a7
	nl = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = nl
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	if base.I32_wrap_i64(dS) == 4 {
		goto bp
	}
	if a7&4294967295 != 4 {
		goto bq
	}
bp:
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = np
	Fn9070(m, b+6448, 1, b+2912, b+2896)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = nr
br:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = dT
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = ny
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = 0
	dU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = dU
	if dT != dU {
		goto bs
	}
	rY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	if base.F64_gt(rY, float64(0)) != 0 {
		goto X
	}
l:
	nR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = nS
	ck = 0
	r1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	nT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nT == 7 {
		goto bt
	}
	S = ck
bu:
	if S == 0 {
		T = ck
		goto bv
	}
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = hK
bv:
	if T == 0 {
		goto Y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+4027416+T<<2&28)))
	if int32(uint32(aC)>>16) != T {
		goto Y
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	cl = c + hL
	cm = aC & 65535
	cn = cm << 3
	nU = int64(*(*uint8)(unsafe.Add(a, uint32(cl+cm+cn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = nU
	r2 = *(*float64)(unsafe.Add(a, uint32(cl+cn+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = r2
bw:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = ba
	dW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = dW
	dX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ba
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = n0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dW
	Fn9876(m, b+6448, b+2736, b+2720, b+2704, b+2688)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	k = i
	j = f
	goto d
a9:
	if base.I32_wrap_i64(o) != 1 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(q) != 1 {
		goto s
	}
	goto O
U:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = aZ
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = lP
	if base.F64_eq(e, float64(0)) != 0 {
		goto bx
	}
	ax = b + 4272
by:
	lQ = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = lQ
	a0 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = a0
	if base.I32_wrap_i64(aZ) == 4 {
		goto bz
	}
	if a0&4294967295 != 4 {
		goto bA
	}
bz:
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = lU
	Fn9070(m, b+6448, 1, b+2640, b+2624)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = lW
bB:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = dH
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = 0
	dI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = dI
	if dH != dI {
		goto bC
	}
	rJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	if base.F64_gt(rJ, float64(0)) != 0 {
		goto Z
	}
m:
	mv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = mw
	b1 = 0
	rM = *(*float64)(unsafe.Add(a, uint32(l2)))
	mx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mx == 7 {
		goto bD
	}
	J = b1
bE:
	if J == 0 {
		K = b1
		goto bF
	}
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = hk
bF:
	if K == 0 {
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+4027200+K<<2&28)))
	if int32(uint32(az)>>16) != K {
		goto aa
	}
	hl = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	b2 = c + hl
	b3 = az & 65535
	b4 = b3 << 3
	my = int64(*(*uint8)(unsafe.Add(a, uint32(b2+b3+b4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = my
	rN = *(*float64)(unsafe.Add(a, uint32(b2+b4+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = rN
bG:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = a3
	dK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = dK
	dL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = a3
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = mE
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dK
	Fn9876(m, b+6448, b+2464, b+2448, b+2432, b+2416)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	if mF != 1 {
		k = i
		j = f
		goto d
	}
	rO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	if base.F64_ne(base.F64_add(e, float64(1)), rO) != 0 {
		k = i
		j = f
		goto d
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	if base.I32_wrap_i64(dM) == 4 {
		goto bH
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	if dN&4294967295 != 4 {
		goto bI
	}
bH:
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = mJ
	Fn9070(m, b+6448, 1, b+2368, b+2352)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = mL
bJ:
	L = Fn10049(m, bq, 72)
	a = m.M
	s = c + L
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = L + 16
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = mR
	Fn10109(m, L, b7, b+2336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(L)
	dO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dO
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = mS
	Fn8762(m, b+4128, b+2320)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	rR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	if base.F64_gt(rR, float64(0)) == 0 {
		goto t
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if 1 < uint64(dP+-1) {
		goto bK
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	fd = float64(0)
	if base.F64_gt(fc, fd)|base.F64_lt(fc, fd) != 1 {
		goto u
	}
t:
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = m8
	k = i
	j = f
	goto d
ab:
	if base.I32_wrap_i64(ag) != 1 {
		goto V
	}
	if by != 1 {
		goto V
	}
	goto U
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 0
	if base.F64_ne(e, float64(0)) != 0 {
		goto bL
	}
	bz = 0
	rs = *(*float64)(unsafe.Add(a, uint32(l2)))
	km = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if km == 7 {
		goto bM
	}
	y = bz
bN:
	if y == 0 {
		z = bz
		goto bO
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = gD
bO:
	if z == 0 {
		goto ac
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4026696+z<<2&28)))
	if int32(uint32(as)>>16) != z {
		goto ac
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bA = c + gE
	bB = as & 65535
	bC = bB << 3
	kn = int64(*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = kn
	rt = *(*float64)(unsafe.Add(a, uint32(bA+bC+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = rt
bP:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dn
	Fn10157(m, b+6448, b+2128, 442064, 4026768)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kr
	Fn9881(m, b+3904, b+2112, b+2096)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if 1 < uint64(dr+-1) {
		goto bQ
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	e3 = float64(0)
	if base.F64_gt(e2, e3)|base.F64_lt(e2, e3) == 1 {
		goto ad
	}
	g = f
e:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = 0
	dy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = dy
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	if kS != dy {
		goto bR
	}
	rw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	if base.F64_gt(rw, float64(0)) != 0 {
		goto ae
	}
n:
	lb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = lc
	bK = 0
	rz = *(*float64)(unsafe.Add(a, uint32(l2)))
	ld = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ld == 7 {
		goto bS
	}
	C = bK
bT:
	if C == 0 {
		D = bK
		goto bU
	}
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = gX
bU:
	if D == 0 {
		goto af
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+4026984+D<<2&28)))
	if int32(uint32(av)>>16) != D {
		goto af
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bL = c + gY
	bM = av & 65535
	bN = bM << 3
	le = int64(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = le
	rA = *(*float64)(unsafe.Add(a, uint32(bL+bN+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = rA
bV:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = aV
	dA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = dA
	dB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aV
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dA
	Fn9876(m, b+6448, b+1824, b+1808, b+1792, b+1776)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	if ll != 1 {
		k = i
		j = g
		goto d
	}
	rB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	if base.F64_ne(base.F64_add(e, float64(1)), rB) != 0 {
		k = i
		j = g
		goto d
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	if base.I32_wrap_i64(dC) == 4 {
		goto bW
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	if dD&4294967295 != 4 {
		goto bX
	}
bW:
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lp
	Fn9070(m, b+6448, 1, b+1728, b+1712)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = lr
bY:
	E = Fn10049(m, bq, 72)
	a = m.M
	r = c + E
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E + 16
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lx
	Fn10109(m, E, bQ, b+1696)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	if g != 0 {
		goto bZ
	}
	dE = -2243003720663040
b0:
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dE
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(E)
	dF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dF
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ly
	Fn8761(m, b+4160, b+1680)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	rE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	if base.F64_gt(rE, float64(0)) == 0 {
		goto v
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if 1 < uint64(dG+-1) {
		goto b1
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	e9 = float64(0)
	if base.F64_gt(e8, e9)|base.F64_lt(e8, e9) != 1 {
		goto w
	}
v:
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = lO
	k = i
	j = g
	goto d
bn:
	by = base.I32_trunc_sat_f64_u(bo)
	gC = base.B2i32(base.I32_wrap_i64(ag) != 1)
	if base.I32_wrap_i64(ag) != 1 {
		goto ab
	}
	if by != 0 {
		goto ab
	}
	goto T
bL:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	if base.I32_wrap_i64(dw) == 4 {
		goto b2
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	if dx&4294967295 != 4 {
		goto b3
	}
b2:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = kH
	Fn9070(m, b+6448, 1, b+2176, b+2160)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = kJ
b4:
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = kP
	g = f
	goto e
bM:
	y = base.I32_trunc_sat_f64_u(rs)
	goto bN
ac:
	ko = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = kp
	Fn9162(m, b+6448, b+2144, 441472, 4026696)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto bP
ad:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = kv
	Fn10157(m, b+6448, b+2064, 97528, 4026840)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ds
	gK = Fn10129(m, b+2048, 134216, 11)
	a = m.M
	if gK != 0 {
		goto f
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	if dv != 1 {
		goto b5
	}
	if du != 1 {
		goto f
	}
	if base.F64_ne(e4, e5) != 0 {
		goto f
	}
	g = f
	goto e
bQ:
	if dr == 0 {
		g = f
		goto e
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kt
	gI = Fn10003(m, b+2080)
	a = m.M
	if gI == 0 {
		g = f
		goto e
	}
	goto ad
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 4607182418800017408
	g = 1
	goto e
b5:
	bD = base.I32_wrap_i64(du)
	at = base.I32_wrap_i64(dv)
	if at&-129 != 67 {
		goto b6
	}
	if bD&-129 == 67 {
		goto b7
	}
b6:
	if at != bD {
		goto f
	}
	if at != 4 {
		goto b8
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = kz
	gL = Fn10146(m, b+2032, b+2016)
	a = m.M
	if gL != 0 {
		goto f
	}
	g = f
	goto e
b7:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kD
	gM = Fn10130(m, b+2000, b+1984)
	a = m.M
	if gM != 0 {
		g = f
		goto e
	}
	goto f
b8:
	if base.I32_trunc_sat_f64_u(e4) != base.I32_trunc_sat_f64_u(e5) {
		goto f
	}
	g = f
	goto e
b3:
	if dw == 1 {
		bE = b + 4208
		goto b9
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kL
	Fn9067(m, b+6448, b+2208)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	bE = b + 6448
b9:
	ru = *(*float64)(unsafe.Add(a, uint32(bE)))
	if dx == 1 {
		bF = b + 4272
		goto ca
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kN
	Fn9067(m, b+3888, b+2192)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	bF = b + 3888
ca:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = 1
	rv = *(*float64)(unsafe.Add(a, uint32(bF)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = base.F64_sub(ru, rv)
	goto b4
ae:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if 1 < uint64(dz+-1) {
		goto cb
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	e7 = float64(0)
	if base.F64_gt(e6, e7)|base.F64_lt(e6, e7) != 1 {
		goto x
	}
	goto n
bR:
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = kW
	gQ = Fn10149(m, b+1968, b+1952)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if gQ != 1 {
		goto n
	}
	goto ae
x:
	kZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = k0
	bG = 0
	rx = *(*float64)(unsafe.Add(a, uint32(l2)))
	k1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k1 == 7 {
		goto cc
	}
	A = bG
cd:
	if A == 0 {
		B = bG
		goto ce
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = gT
ce:
	if B == 0 {
		goto ag
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4026912+B<<2&28)))
	if int32(uint32(au)>>16) != B {
		goto ag
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bH = c + gU
	bI = au & 65535
	bJ = bI << 3
	k2 = int64(*(*uint8)(unsafe.Add(a, uint32(bH+bI+bJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = k2
	ry = *(*float64)(unsafe.Add(a, uint32(bH+bJ+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = ry
cf:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aT
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = la
	Fn9876(m, b+6448, b+1904, b+1888, b+1872, b+1856)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto n
cb:
	if dz == 0 {
		goto x
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = kY
	gS = Fn10003(m, b+1936)
	a = m.M
	if gS != 0 {
		goto n
	}
	goto x
cc:
	A = base.I32_trunc_sat_f64_u(rx)
	goto cd
ag:
	k3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = k4
	Fn9162(m, b+6448, b+1920, 444216, 4026912)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto cf
bS:
	C = base.I32_trunc_sat_f64_u(rz)
	goto bT
af:
	lf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lg
	Fn9162(m, b+6448, b+1840, 451576, 4026984)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto bV
bX:
	if dC == 1 {
		bO = b + 4336
		goto cg
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = lt
	Fn9067(m, b+6448, b+1760)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	bO = b + 6448
cg:
	rC = *(*float64)(unsafe.Add(a, uint32(bO)))
	if dD == 1 {
		bP = b + 4272
		goto ch
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lv
	Fn9067(m, b+3888, b+1744)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	bP = b + 3888
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = 1
	rD = *(*float64)(unsafe.Add(a, uint32(bP)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = base.F64_sub(rC, rD)
	goto bY
bZ:
	dE = base.I64_reinterpret_f64(base.F64_convert_i32_u(g))
	goto b0
w:
	lB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = lC
	bR = 0
	rF = *(*float64)(unsafe.Add(a, uint32(l2)))
	lD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lD == 7 {
		goto ci
	}
	F = bR
cj:
	if F == 0 {
		G = bR
		goto ck
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = g6
ck:
	if G == 0 {
		goto ah
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+4027056+G<<2&28)))
	if int32(uint32(aw)>>16) != G {
		goto ah
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bS = c + g7
	bT = aw & 65535
	bU = bT << 3
	lE = int64(*(*uint8)(unsafe.Add(a, uint32(bS+bT+bU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = lE
	rG = *(*float64)(unsafe.Add(a, uint32(bS+bU+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = rG
cl:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aX
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lM
	Fn9876(m, b+6448, b+1632, b+1616, b+1600, b+1584)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	goto v
b1:
	if dG == 0 {
		goto w
	}
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lA
	g5 = Fn10003(m, b+1664)
	a = m.M
	if g5 != 0 {
		goto v
	}
	goto w
ci:
	F = base.I32_trunc_sat_f64_u(rF)
	goto cj
ah:
	lF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = lG
	Fn9162(m, b+6448, b+1648, 444216, 4027056)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto cl
bx:
	ax = b + 4336
	goto by
bA:
	if aZ == 1 {
		bV = b + 4368
		goto cm
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = lY
	Fn9067(m, b+6448, b+2672)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	bV = b + 6448
cm:
	rH = *(*float64)(unsafe.Add(a, uint32(bV)))
	if a0 == 1 {
		bW = b + 4320
		goto cn
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = lZ
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = l9
	Fn9067(m, b+3888, b+2656)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	bW = b + 3888
cn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = 1
	rI = *(*float64)(unsafe.Add(a, uint32(bW)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = base.F64_sub(rH, rI)
	goto bB
Z:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if 1 < uint64(dJ+-1) {
		goto co
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	fb = float64(0)
	if base.F64_gt(fa, fb)|base.F64_lt(fa, fb) != 1 {
		goto y
	}
	goto m
bC:
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = mg
	hd = Fn10149(m, b+2608, b+2592)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if hd != 1 {
		goto m
	}
	goto Z
y:
	mj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = mk
	bX = 0
	rK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ml = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ml == 7 {
		goto cp
	}
	H = bX
cq:
	if H == 0 {
		I = bX
		goto cr
	}
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = hg
cr:
	if I == 0 {
		goto ai
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+4027128+I<<2&28)))
	if int32(uint32(ay)>>16) != I {
		goto ai
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bY = c + hh
	bZ = ay & 65535
	b0 = bZ << 3
	mm = int64(*(*uint8)(unsafe.Add(a, uint32(bY+bZ+b0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = mm
	rL = *(*float64)(unsafe.Add(a, uint32(bY+b0+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = rL
cs:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = a1
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = mu
	Fn9876(m, b+6448, b+2544, b+2528, b+2512, b+2496)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto m
co:
	if dJ == 0 {
		goto y
	}
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = mi
	hf = Fn10003(m, b+2576)
	a = m.M
	if hf != 0 {
		goto m
	}
	goto y
cp:
	H = base.I32_trunc_sat_f64_u(rK)
	goto cq
ai:
	mn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = mo
	Fn9162(m, b+6448, b+2560, 444216, 4027128)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	goto cs
bD:
	J = base.I32_trunc_sat_f64_u(rM)
	goto bE
aa:
	mz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = mA
	Fn9162(m, b+6448, b+2480, 451576, 4027200)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto bG
bI:
	if dM == 1 {
		b5 = b + 4288
		goto ct
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = mN
	Fn9067(m, b+6448, b+2400)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	b5 = b + 6448
ct:
	rP = *(*float64)(unsafe.Add(a, uint32(b5)))
	if dN == 1 {
		b6 = b + 4272
		goto cu
	}
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = mP
	Fn9067(m, b+3888, b+2384)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	b6 = b + 3888
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = 1
	rQ = *(*float64)(unsafe.Add(a, uint32(b6)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = base.F64_sub(rP, rQ)
	goto bJ
u:
	mV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = mW
	b8 = 0
	rS = *(*float64)(unsafe.Add(a, uint32(l2)))
	mX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mX == 7 {
		goto cv
	}
	N = b8
cw:
	if N == 0 {
		O = b8
		goto cx
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = ht
cx:
	if O == 0 {
		goto aj
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+4027272+O<<2&28)))
	if int32(uint32(aA)>>16) != O {
		goto aj
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	b9 = c + hu
	ca = aA & 65535
	cb = ca << 3
	mY = int64(*(*uint8)(unsafe.Add(a, uint32(b9+ca+cb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = mY
	rT = *(*float64)(unsafe.Add(a, uint32(b9+cb+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = rT
cy:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a5
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = m6
	Fn9876(m, b+6448, b+2272, b+2256, b+2240, b+2224)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto t
bK:
	if dP == 0 {
		goto u
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = mU
	hs = Fn10003(m, b+2304)
	a = m.M
	if hs != 0 {
		goto t
	}
	goto u
cv:
	N = base.I32_trunc_sat_f64_u(rS)
	goto cw
aj:
	mZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = m0
	Fn9162(m, b+6448, b+2288, 444216, 4027272)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto cy
bo:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	if base.I32_wrap_i64(dQ) == 4 {
		goto cz
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if dR&4294967295 != 4 {
		goto cA
	}
cz:
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ne
	Fn9070(m, b+6448, 1, b+2976, b+2960)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = ng
	P = b + 4304
	goto W
cA:
	if dQ == 1 {
		cc = b + 4288
		goto cB
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ni
	Fn9067(m, b+6448, b+3008)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	cc = b + 6448
cB:
	rU = *(*float64)(unsafe.Add(a, uint32(cc)))
	if dR == 1 {
		cd = l7
		goto cC
	}
	nj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = nk
	Fn9067(m, b+3888, b+2992)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	cd = b + 3888
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = 1
	rV = *(*float64)(unsafe.Add(a, uint32(cd)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = base.F64_sub(rU, rV)
	P = b + 4304
	goto W
bq:
	if dS == 1 {
		ce = b + 4368
		goto cD
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = nt
	Fn9067(m, b+6448, b+2944)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	ce = b + 6448
cD:
	rW = *(*float64)(unsafe.Add(a, uint32(ce)))
	if a7 == 1 {
		cf = b + 4320
		goto cE
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = nv
	Fn9067(m, b+3888, b+2928)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	cf = b + 3888
cE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = 1
	rX = *(*float64)(unsafe.Add(a, uint32(cf)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = base.F64_sub(rW, rX)
	goto br
X:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if 1 < uint64(dV+-1) {
		goto cF
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	ff = float64(0)
	if base.F64_gt(fe, ff)|base.F64_lt(fe, ff) != 1 {
		goto z
	}
	goto l
bs:
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = nC
	hD = Fn10149(m, b+2880, b+2864)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if hD != 1 {
		goto l
	}
	goto X
z:
	nF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = nG
	cg = 0
	rZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	nH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nH == 7 {
		goto cG
	}
	Q = cg
cH:
	if Q == 0 {
		R = cg
		goto cI
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = hG
cI:
	if R == 0 {
		goto ak
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+4027344+R<<2&28)))
	if int32(uint32(aB)>>16) != R {
		goto ak
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	ch = c + hH
	ci = aB & 65535
	cj = ci << 3
	nI = int64(*(*uint8)(unsafe.Add(a, uint32(ch+ci+cj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = nI
	r0 = *(*float64)(unsafe.Add(a, uint32(ch+cj+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = r0
cJ:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = a8
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = nQ
	Fn9876(m, b+6448, b+2816, b+2800, b+2784, b+2768)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	goto l
cF:
	if dV == 0 {
		goto z
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = nE
	hF = Fn10003(m, b+2848)
	a = m.M
	if hF != 0 {
		goto l
	}
	goto z
cG:
	Q = base.I32_trunc_sat_f64_u(rZ)
	goto cH
ak:
	nJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = nK
	Fn9162(m, b+6448, b+2832, 444216, 4027344)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto cJ
bt:
	S = base.I32_trunc_sat_f64_u(r1)
	goto bu
Y:
	nV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = nW
	Fn9162(m, b+6448, b+2752, 451576, 4027416)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto bw
P:
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = n2
	Fn10157(m, b+6448, b+1200, 128032, 4027488)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = bc
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = n3
	if 1 < uint64(bc+-1) {
		goto cK
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	fi = float64(0)
	if base.F64_gt(fh, fi)|base.F64_lt(fh, fi) == 1 {
		goto al
	}
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = p
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = d2
	r3 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = r3
	if d2 != 9 {
		goto cL
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = or
	Fn8778(m, b+3792, b+928)
	a = m.M
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	if 1 < uint64(d3+-1) {
		goto cM
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	fm = float64(0)
	if base.F64_gt(fl, fm)|base.F64_lt(fl, fm) == 1 {
		goto an
	}
ao:
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = oP
	Fn10157(m, b+6448, b+816, 3152, 4028136)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = d9
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = oR
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d8
	Fn8800(m, b+6448, b+800, b+784)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = oT
cN:
	oU = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = oV
cO:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	if 1 < uint64(ea+-1) {
		goto cP
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	fo = float64(0)
	aE = base.F64_gt(fn, fo) | base.F64_lt(fn, fo) ^ 1
ap:
	an = base.F64_convert_i32_u(aE)
cQ:
	bd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = an
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = eb
	fp = float64(0)
	if base.F64_gt(an, fp)|base.F64_lt(an, fp) != 1 {
		goto cR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = p
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(h)+208)))
	r4 = *(*float64)(unsafe.Add(a, uint32(h)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = r4
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ai
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o0
	Fn9870(m, b+3776, b+752, b+736, b+720)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if 1 < uint64(ed+-1) {
		goto cS
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	fr = float64(0)
	aF = base.F64_gt(fq, fr) | base.F64_lt(fq, fr) ^ 1
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = base.F64_convert_i32_u(aF)
cR:
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = be
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = o3
	if 1 < uint64(be+-1) {
		goto cT
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	ft = float64(0)
	if base.F64_gt(fs, ft)|base.F64_lt(fs, ft) == 1 {
		goto ar
	}
A:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = bf
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = pb
	if 1 < uint64(bf+-1) {
		goto cU
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	fx = float64(0)
	if base.F64_gt(fw, fx)|base.F64_lt(fw, fx) == 1 {
		goto as
	}
B:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bg
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = pj
	if 1 < uint64(bg+-1) {
		goto cV
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	fB = float64(0)
	if base.F64_gt(fA, fB)|base.F64_lt(fA, fB) == 1 {
		goto at
	}
C:
	pr = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = ps
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ik = base.B2i32(v != 1)
	if v != 1 {
		goto cW
	}
	if base.F64_eq(ao, float64(0)) != 0 {
		goto au
	}
av:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	if 1 < uint64(eu+-1) {
		goto cX
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	fO = float64(0)
	if base.F64_gt(fN, fO)|base.F64_lt(fN, fO) == 1 {
		goto aw
	}
i:
	qg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = qh
	cy = 0
	sd = *(*float64)(unsafe.Add(a, uint32(l2)))
	qi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qi == 7 {
		goto cY
	}
	Y = cy
cZ:
	if Y == 0 {
		Z = cy
		goto c0
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = iD
c0:
	if Z == 0 {
		goto ax
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+4028496+Z<<2&28)))
	if int32(uint32(aM)>>16) != Z {
		goto ax
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	cz = c + iE
	cA = aM & 65535
	cB = cA << 3
	qj = int64(*(*uint8)(unsafe.Add(a, uint32(cz+cA+cB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = qj
	se = *(*float64)(unsafe.Add(a, uint32(cz+cB+aM&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = se
c1:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = bk
	ex = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ex
	ey = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = qp
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ex
	Fn9876(m, b+6448, b+336, b+320, b+304, b+288)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	goto h
bc:
	if base.I32_wrap_i64(ah) != 1 {
		goto Q
	}
	if base.I32_trunc_sat_f64_u(bp) != 1 {
		goto Q
	}
	goto P
al:
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = n7
	Fn10157(m, b+6448, b+1168, 128032, 4027560)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dY
	Fn10157(m, b+4080, b+1152, 128016, 4027632)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = n9
	Fn10157(m, b+4064, b+1136, 222232, 4027704)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	oa = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = od
	Fn10157(m, b+4032, b+1120, 128032, 4027776)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = of
	Fn10157(m, b+4016, b+1104, 128040, 4027848)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	og = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = oh
	Fn10157(m, b+4000, b+1088, 222232, 4027920)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	fk = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	if d1 != 1 {
		goto c2
	}
	t = base.B2i32(d0 == 1) & base.F64_eq(fj, fk)
o:
	an = base.F64_convert_i32_s(t)
	goto cQ
cK:
	if bc == 0 {
		goto am
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = n5
	hP = Fn10003(m, b+1184)
	a = m.M
	if hP == 0 {
		goto am
	}
	goto al
c2:
	co = base.I32_wrap_i64(d0)
	aD = base.I32_wrap_i64(d1)
	if aD&-129 != 67 {
		goto c3
	}
	if co&-129 == 67 {
		oi = *(*int64)(unsafe.Add(a, uint32(b)+4072))
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = oi
		oj = *(*int64)(unsafe.Add(a, uint32(b)+4064))
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = oj
		ok = *(*int64)(unsafe.Add(a, uint32(b)+4000))
		*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ok
		ol = *(*int64)(unsafe.Add(a, uint32(b)+4008))
		*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ol
		hW = Fn10130(m, b+1040, b+1024)
		a = m.M
		t = hW
		goto o
	}
c3:
	if aD != co {
		t = 0
		goto o
	}
	if aD == 4 {
		om = *(*int64)(unsafe.Add(a, uint32(b)+4072))
		*(*int64)(unsafe.Add(a, uint32(b)+1080)) = om
		on = *(*int64)(unsafe.Add(a, uint32(b)+4064))
		*(*int64)(unsafe.Add(a, uint32(b)+1072)) = on
		oo = *(*int64)(unsafe.Add(a, uint32(b)+4000))
		*(*int64)(unsafe.Add(a, uint32(b)+1056)) = oo
		op = *(*int64)(unsafe.Add(a, uint32(b)+4008))
		*(*int64)(unsafe.Add(a, uint32(b)+1064)) = op
		hX = Fn10146(m, b+1072, b+1056)
		a = m.M
		t = base.B2i32(hX == 0)
		goto o
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(fj) == base.I32_trunc_sat_f64_u(fk))
	goto o
cL:
	oC = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = oD
	Fn10157(m, b+3952, b+1008, 97168, 6227304)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = oF
	Fn10157(m, b+3936, b+992, 3152, 6227376)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = oL
	Fn9870(m, b+6448, b+976, b+960, b+944)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = oN
	goto cO
an:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d4
	Fn10157(m, b+6448, b+896, 97168, 4027992)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d6
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ov
	Fn10157(m, b+3984, b+880, 3152, 4028064)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	ow = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = oB
	Fn9870(m, b+4048, b+864, b+848, b+832)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto cN
cM:
	if d3 == 0 {
		goto ao
	}
	os = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ot
	hY = Fn10003(m, b+912)
	a = m.M
	if hY == 0 {
		goto ao
	}
	goto an
cP:
	if base.B2i32(ea == 0) != 0 {
		aE = 1
		goto ap
	}
	oW = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = oX
	h7 = Fn10003(m, b+768)
	a = m.M
	aE = base.B2i32(h7 == 0)
	goto ap
cS:
	if base.B2i32(ed == 0) != 0 {
		aF = 1
		goto aq
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = o2
	h9 = Fn10003(m, b+704)
	a = m.M
	aF = base.B2i32(h9 == 0)
	goto aq
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = p
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(h)+224)))
	r5 = *(*float64)(unsafe.Add(a, uint32(h)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = r5
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aj
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o8
	Fn9870(m, b+3744, b+672, b+656, b+640)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	if 1 < uint64(ef+-1) {
		goto c4
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	fv = float64(0)
	aG = base.F64_gt(fu, fv) | base.F64_lt(fu, fv) ^ 1
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = base.F64_convert_i32_u(aG)
	goto A
cT:
	if be == 0 {
		goto A
	}
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o5
	ia = Fn10003(m, b+688)
	a = m.M
	if ia == 0 {
		goto A
	}
	goto ar
c4:
	if base.B2i32(ef == 0) != 0 {
		aG = 1
		goto ay
	}
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pa
	ic = Fn10003(m, b+624)
	a = m.M
	aG = base.B2i32(ic == 0)
	goto ay
as:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = p
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(h)+240)))
	r6 = *(*float64)(unsafe.Add(a, uint32(h)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = r6
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	pe = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = pg
	Fn9870(m, b+3712, b+592, b+576, b+560)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	if 1 < uint64(eh+-1) {
		goto c5
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	fz = float64(0)
	aH = base.F64_gt(fy, fz) | base.F64_lt(fy, fz) ^ 1
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = base.F64_convert_i32_u(aH)
	goto B
cU:
	if bf == 0 {
		goto B
	}
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = pd
	id = Fn10003(m, b+608)
	a = m.M
	if id == 0 {
		goto B
	}
	goto as
c5:
	if base.B2i32(eh == 0) != 0 {
		aH = 1
		goto az
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = pi
	ig = Fn10003(m, b+544)
	a = m.M
	aH = base.B2i32(ig == 0)
	goto az
at:
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = p
	ei = int64(*(*uint8)(unsafe.Add(a, uint32(h)+256)))
	r7 = *(*float64)(unsafe.Add(a, uint32(h)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = r7
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	pm = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = po
	Fn9870(m, b+3680, b+512, b+496, b+480)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if 1 < uint64(ej+-1) {
		goto c6
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	fD = float64(0)
	aI = base.F64_gt(fC, fD) | base.F64_lt(fC, fD) ^ 1
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(aI)
	goto C
cV:
	if bg == 0 {
		goto C
	}
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pl
	ih = Fn10003(m, b+528)
	a = m.M
	if ih == 0 {
		goto C
	}
	goto at
c6:
	if base.B2i32(ej == 0) != 0 {
		aI = 1
		goto aA
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = pq
	ij = Fn10003(m, b+464)
	a = m.M
	aI = base.B2i32(ij == 0)
	goto aA
au:
	pt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = pu
	cp = 0
	r8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	pv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pv == 7 {
		goto c7
	}
	U = cp
c8:
	if U == 0 {
		V = cp
		goto c9
	}
	il = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = il
c9:
	if V == 0 {
		goto aB
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4028208+V<<2&28)))
	if int32(uint32(aJ)>>16) != V {
		goto aB
	}
	im = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	cq = c + im
	cr = aJ & 65535
	cs = cr << 3
	pw = int64(*(*uint8)(unsafe.Add(a, uint32(cq+cr+cs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = pw
	r9 = *(*float64)(unsafe.Add(a, uint32(cq+cs+aJ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = r9
da:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = ek
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = pA
	em = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if 1 < uint64(em+-1) {
		goto db
	}
	fE = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	fF = float64(0)
	if base.F64_gt(fE, fF)|base.F64_lt(fE, fF) == 1 {
		goto aC
	}
D:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	if 1 < uint64(ep+-1) {
		goto dc
	}
	fG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	fH = float64(0)
	if base.F64_gt(fG, fH)|base.F64_lt(fG, fH) == 1 {
		goto aD
	}
b:
	fM = float64(0)
dd:
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = fM
	et = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = et
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = et
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b))) = p3
	Fn9876(m, b+6448, b+48, b+32, b+16, b)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	goto h
cW:
	if base.I32_wrap_i64(v) != 1 {
		goto av
	}
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto av
	}
	goto au
c7:
	U = base.I32_trunc_sat_f64_u(r8)
	goto c8
aB:
	px = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = px
	py = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = py
	Fn9162(m, b+6448, b+272, 451576, 4028208)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	goto da
j:
	fM = float64(1)
	goto dd
aC:
	pD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = pE
	Fn10157(m, b+6448, b+240, 97528, 4028280)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = en
	iq = Fn10129(m, b+224, 101912, 16)
	a = m.M
	if iq == 0 {
		goto j
	}
	goto D
db:
	if em == 0 {
		goto D
	}
	pB = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = pC
	io = Fn10003(m, b+256)
	a = m.M
	if io == 0 {
		goto D
	}
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = p
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(h)+272)))
	sa = *(*float64)(unsafe.Add(a, uint32(h)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = sa
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	pH = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = pJ
	Fn9870(m, b+3648, b+192, b+176, b+160)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if 1 < uint64(er+-1) {
		goto de
	}
	fI = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	fJ = float64(0)
	if base.F64_gt(fI, fJ)|base.F64_lt(fI, fJ) == 1 {
		goto aE
	}
	goto b
dc:
	if ep == 0 {
		goto b
	}
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = pG
	ir = Fn10003(m, b+208)
	a = m.M
	if ir == 0 {
		goto b
	}
	goto aD
aE:
	pM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pN
	Fn10157(m, b+6448, b+128, 127048, 4028352)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bh
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = pO
	es = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fK = *(*float64)(unsafe.Add(a, uint32(l5)))
	fL = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	if bh != 1 {
		goto df
	}
	if es != 1 {
		goto b
	}
	if base.F64_eq(fL, fK) != 0 {
		goto j
	}
	goto b
de:
	if er == 0 {
		goto b
	}
	pK = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = pL
	it = Fn10003(m, b+144)
	a = m.M
	if it == 0 {
		goto b
	}
	goto aE
df:
	ct = base.I32_wrap_i64(es)
	aK = base.I32_wrap_i64(bh)
	if aK&-129 != 67 {
		goto dg
	}
	if ct&-129 == 67 {
		goto dh
	}
dg:
	if aK != ct {
		goto b
	}
	if aK != 4 {
		goto di
	}
	pP = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pS
	iv = Fn10146(m, b+112, b+96)
	a = m.M
	if iv == 0 {
		goto j
	}
	goto b
dh:
	pT = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = pW
	iw = Fn10130(m, b+80, b+64)
	a = m.M
	if iw != 0 {
		goto j
	}
	goto b
di:
	if base.I32_trunc_sat_f64_u(fL) == base.I32_trunc_sat_f64_u(fK) {
		goto j
	}
	goto b
aw:
	if v != 1 {
		goto dj
	}
	if base.F64_ne(ao, float64(2)) != 0 {
		goto i
	}
dk:
	p6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = p7
	cu = 0
	sb = *(*float64)(unsafe.Add(a, uint32(l2)))
	p8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p8 == 7 {
		goto dl
	}
	W = cu
dm:
	if W == 0 {
		X = cu
		goto dn
	}
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = iz
dn:
	if X == 0 {
		goto aF
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+4028424+X<<2&28)))
	if int32(uint32(aL)>>16) != X {
		goto aF
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	cv = c + iA
	cw = aL & 65535
	cx = cw << 3
	p9 = int64(*(*uint8)(unsafe.Add(a, uint32(cv+cw+cx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = p9
	sc = *(*float64)(unsafe.Add(a, uint32(cv+cx+aL&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = sc
do:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = bi
	ev = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ev
	ew = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ev
	Fn9876(m, b+6448, b+416, b+400, b+384, b+368)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto h
cX:
	if eu == 0 {
		goto i
	}
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p5
	iy = Fn10003(m, b+448)
	a = m.M
	if iy == 0 {
		goto i
	}
	goto aw
dj:
	if base.I32_wrap_i64(v) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(ao) != 2 {
		goto i
	}
	goto dk
dl:
	W = base.I32_trunc_sat_f64_u(sb)
	goto dm
aF:
	qa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = qb
	Fn9162(m, b+6448, b+432, 451576, 4028424)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	goto do
cY:
	Y = base.I32_trunc_sat_f64_u(sd)
	goto cZ
ax:
	qk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ql
	Fn9162(m, b+6448, b+352, 451576, 4028496)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto c1
R:
	qq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = qr
	Fn10157(m, b+6448, b+1568, 97528, 4028568)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eA
	iI = Fn10129(m, b+1552, 101912, 16)
	a = m.M
	if iI == 0 {
		goto aG
	}
	qs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = qt
	Fn10157(m, b+6448, b+1536, 130624, 4028640)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = eC
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = qu
	if base.I32_wrap_i64(eC) != 72 {
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = 1
	sf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	iK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(sf))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = base.F64_convert_i32_u(iK)
dq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = 4607182418800017408
	eD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = eD
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	if qz != eD {
		goto dr
	}
	sg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	if base.F64_gt(sg, float64(1)) != 0 {
		goto g
	}
aG:
	qE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = qF
	Fn10157(m, b+6448, b+1472, 97528, 4028712)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eE
	iP = Fn10129(m, b+1456, 99064, 9)
	a = m.M
	if iP != 0 {
		goto g
	}
	qG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = qH
	Fn10157(m, b+6448, b+1440, 97528, 4028784)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eG
	iR = Fn10129(m, b+1424, 109096, 15)
	a = m.M
	if iR != 0 {
		goto g
	}
	qI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = qJ
	cC = 0
	sh = *(*float64)(unsafe.Add(a, uint32(l2)))
	qK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qK == 7 {
		goto ds
	}
	aa = cC
dt:
	if aa == 0 {
		ab = cC
		goto du
	}
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = iS
du:
	if ab == 0 {
		goto aH
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+4028856+ab<<2&28)))
	if int32(uint32(aN)>>16) != ab {
		goto aH
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	cD = c + iT
	cE = aN & 65535
	cF = cE << 3
	qL = int64(*(*uint8)(unsafe.Add(a, uint32(cD+cE+cF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = qL
	si = *(*float64)(unsafe.Add(a, uint32(cD+cF+aN&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = si
dv:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = eI
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = qP
	if base.F64_ne(e, float64(0)) != 0 {
		goto dw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = 4611686018427387904
dx:
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = q4
	Fn9876(m, b+6448, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	goto h
bd:
	if base.I32_wrap_i64(ez) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(fP) != 1 {
		goto g
	}
	goto R
dp:
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = qw
	Fn9872(m, b+6448, b+1520)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = qy
	goto dq
dr:
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = qD
	iM = Fn10149(m, b+1504, b+1488)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	if iM == 1 {
		goto g
	}
	goto aG
ds:
	aa = base.I32_trunc_sat_f64_u(sh)
	goto dt
aH:
	qM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = qN
	Fn9162(m, b+6448, b+1328, 451576, 4028856)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto dv
dw:
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = e
	if base.I32_wrap_i64(ah) != 4 {
		goto dy
	}
	eK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = eK
	eL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = eL
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eL
	Fn9070(m, b+6448, 1, b+1296, b+1280)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = qT
	sj = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	fS = sj
dz:
	if base.F64_eq(e, fS) != 0 {
		goto dA
	}
	fT = float64(0)
dB:
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = fT
	eM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = eM
	qW = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = qW
	goto dx
dy:
	if ah == 1 {
		fQ = bp
		goto dC
	}
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = qV
	Fn9067(m, b+6448, b+1312)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	sk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	fQ = sk
dC:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	fR = base.F64_add(fQ, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = fR
	fS = fR
	goto dz
dA:
	fT = float64(3)
	goto dB
be:
	ac = base.I32_trunc_sat_f64_u(sl)
	goto bf
S:
	q9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ra
	Fn9162(m, b+6448, b+1408, 451576, 4028928)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto bh
aT:
	if base.I32_wrap_i64(eP) != 1 {
		goto c
	}
	cK = base.B2i32(base.I32_trunc_sat_f64_u(fU) == 2)
	goto aU
I:
	i4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i4 == 0 {
		goto aX
	}
	cL = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	sn = *(*float64)(unsafe.Add(a, uint32(l2)))
	rh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if rh == 7 {
		goto dD
	}
	u = cL
dE:
	if u == 0 {
		af = cL
		goto dF
	}
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(ae+u)+6)))
	af = i5
dF:
	if af == 0 {
		goto aI
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ae+af<<2&28)+uint32(_consts[288])))
	if int32(uint32(aP)>>16) != af {
		goto aI
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	i6 = *(*int32)(unsafe.Add(a, uint32(ae+u)+12))
	cM = ae + i6
	cN = aP & 65535
	cO = 3
	cP = cN << (uint(cO) % 32)
	so = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*float64)(unsafe.Add(a, uint32(cM+cP+aP&65528)+8)) = so
	*(*uint8)(unsafe.Add(a, uint32(cM+cN+cP&524224))) = uint8(eR)
	if uint32(base.I32_wrap_i64(eR)) < uint32(cO) {
		goto c
	}
	Fn10056(m, u)
	a = m.M
	goto c
aV:
	if eQ == 0 {
		goto c
	}
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = rg
	i3 = Fn10003(m, b+3376)
	a = m.M
	if i3 == 0 {
		goto c
	}
	goto I
dD:
	u = base.I32_trunc_sat_f64_u(sn)
	goto dE
aI:
	ri = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = rl
	Fn9166(m, b+6448, b+3360, 450800, b+3344, 4029000, 1)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9649(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var dX, a, dY, dZ, d0, e, d1, d2, d3, d4, d5, d6, d7, d8, O, d9 int32
	var ea, eb, aK, aL, g, aM, P, ec, ed, ee, ef, eg, eh, ei, ej, aN int32
	var aO, h, aP, Q, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, aQ, aR, R, S, aS, T, z, r, ex, ey, ez, eA, eB, eC, eD int32
	var U, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var aT, fp, fq, fr, fs, ft, aU, aV, V, W, aW, X, s, A, fu, fv int32
	var fw, aX, fx, fy, fz, fA, fB, fC, fD, aY, aZ, i, a0, Y, fE, fF int32
	var fG, fH, fI, fJ, fK, a1, a2, j, a3, Z, fL, fM, fN, fO, fP, fQ int32
	var fR, aa, a4, ab, fS, fT, fU, fV, fW, fX, fY, fZ, f0, ac, f1, a5 int32
	var B, f2, f3, f4, a6, C, a7, a8, ad, f5, f6, t, a9, ba, f7, f8 int32
	var f9, bb, bc, bd, be, bf, ga, bg, bh, gb, gc, gd, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, bi, ae, af, ag, ah, D, u, gn, gp, gq, gr int32
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, ai, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, aj, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var c, hs, ht, bj, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int64
	var hG, hH, bk, hI, hJ, bl, hK, hL, bm, hM, hN, bn, hO, hP, k, hQ int64
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, bo int64
	var bp, h6, bq, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, l int64
	var ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz int64
	var iA, br, bs, iB, bt, iC, iD, iE, bu, iF, iG, iH, iI, iJ, iK, iL int64
	var iM, iN, bv, iO, bw, bx, ak, al, E, by, iP, iQ, iR, iS, iT, am int64
	var bz, iU, iV, an, F, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, bA int64
	var bB, ao, ap, G, bC, i6, i7, i8, i9, ja, jb, jc, bD, jd, je, jf int64
	var jg, jh, ji, jj, jk, bE, jl, bF, bG, jm, jn, jo, jp, jq, jr, bH int64
	var bI, js, jt, ju, jv, jw, jx, bJ, bK, bL, jy, jz, jA, jB, jC, jD int64
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, bM, bN, jQ, jR int64
	var jS, jT, jU, jV, jW, jX, jY, jZ, bO, bP, j0, j1, bQ, j2, j3, j4 int64
	var j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, bR, bS, kf, kg, bT, kh int64
	var bU, ki, kj, bV, kk, kl, bW, bX, km, kn, ko, kp, kq, kr, ks, kt int64
	var ku, kv, kw, kx, aq, ky, kz, kA, bY, kB, kC, bZ, b0, kD, kE, kF int64
	var kG, b1, b2, kH, kI, b3, b4, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int64
	var kS, ar, kT, kU, kV, b5, kW, kX, b6, b7, kY, kZ, k0, k1, b8, b9 int64
	var k2, k3, ca, cb, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf int64
	var lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv int64
	var v, cc, lw, lx, cd, ce, cf, cg, ly, lz, ch, ci, as, at, lA, lB int64
	var lC, lD, lE, lF, lG, lH, cj, lI, lJ, lK, lL, H, lM, lN, lO, lP int64
	var lQ, lR, lS, lT, lU, lV, lW, lX, ck, cl, au, av, lY, lZ, l2, l3 int64
	var l4, l5, l6, l7, l8, l9, cm, ma, mb, mc, md, me, mf, mg, mh, mi int64
	var mj, mk, ml, mm, mn, mo, mp, mq, cn, mr, n, ms, mt, mu, mv, mw int64
	var mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, co, cp, mK int64
	var cq, mL, mM, mN, mO, mP, mQ, o, mR, mS, mT, mU, mV, mW, mX, mY int64
	var mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, cr, cs, na, ct, nb int64
	var nc, nd, ne, cu, cv, p, cw, cx, nf, ng, nh, ni, cy, cz, nj, nk int64
	var nl, nm, cA, cB, nn, cC, no, np, nq, nr, ns, cD, nt, nu, cE, nv int64
	var nw, nx, ny, cF, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK int64
	var nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0 int64
	var n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og int64
	var oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, cG, ov int64
	var cH, cI, aw, ax, I, cJ, ow, ox, oy, oz, oA, ay, cK, oB, oC, az int64
	var J, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, cL, cM, aA, aB, K int64
	var cN, oN, oO, oP, oQ, oR, oS, oT, aC, oU, oV, oW, oX, oY, oZ, o0 int64
	var o1, o2, cO, cP, o3, o4, cQ, o5, o6, o7, o8, o9, pa, pb, pc, pd int64
	var pe, cR, cS, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, aD int64
	var pr, ps, pt, pu, pv, cT, cU, pw, px, cV, cW, py, pz, cX, pA, pB int64
	var pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, cY, cZ, pP int64
	var pQ, pR, pS, aE, pT, pU, pV, pW, pX, c0, c1, c2, L, c3, pY, pZ int64
	var c4, c5, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, N, c6, qa, qb int64
	var qc, qd, c7, qe, c8, c9, qf, qg, qh, qi, qj, qk, da, db, ql, qm int64
	var dc, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, aF int64
	var qB, qC, qD, qE, qF, dd, de, qG, qH, qI, qJ, aG, qK, qL, qM, aH int64
	var qN, qO, qP, df, dg, qQ, qR, qS, qT, qU, qV, dh, di, qW, qX, dj int64
	var dk, qY, qZ, q0, q1, q2, q3, aI, q4, q5, q6, dl, dm, q7, q8, dn int64
	var do, dp, dq, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, dr int64
	var ds, rl, rm int64
	var f, rn, ro, rp, rq, rr, rs, rt, w, ru, rv, rw, dt, du, rx, ry float64
	var rz, rA, rB, rC, dv, dw, dx, dy, dz, dA, dB, dC, rD, rE, rF, d float64
	var rG, rH, rI, rJ, x, rK, rL, rM, rN, rO, q, rP, rQ, dD, aJ, dE float64
	var rR, y, dF, dG, dH, dI, dJ, dK, rS, rT, dL, dM, rU, rV, dN, dO float64
	var rW, rX, rY, dP, dQ, dR, dS, dT, dU, rZ, dV, dW float64
	dX = m.G0
	a = dX - 9312
	m.G0 = a
	if 33030144 <= uint32(a+5136) {
		goto L
	}
	dY = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(dY-(a+5136)) < 131073 {
		goto L
	}
	Fn8678(m, a+5136)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
L:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = c
	hs = *(*int64)(unsafe.Add(b, _consts[289]))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = hs
	ht = *(*int64)(unsafe.Add(b, _consts[290]))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = ht
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = c
	Fn9881(m, a+5120, a+4112, a+4096)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = bj
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	f = float64(0)
ax:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = f
	hu = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = hv
	Fn10157(m, a+5072, a+4080, 1110520, 6333216)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	if d2 != 72 {
		goto ay
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = 1
	rn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	d3 = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(rn))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = base.F64_convert_i32_u(d3)
az:
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	if hy != 1 {
		goto M
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	if hz != 1 {
		goto M
	}
	ro = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	rp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	if base.F64_lt(ro, rp) != 0 {
		goto N
	}
i:
	jb = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = jc
	Fn10157(m, a+5088, a+3344, 1110304, 6333720)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	if 1 < uint64(bD+-1) {
		goto aA
	}
	dt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	du = float64(0)
	if base.F64_gt(dt, du)|base.F64_lt(dt, du) == 1 {
		goto O
	}
g:
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = jV
	Fn10157(m, a+7184, a+3056, 1110280, 6334152)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = jZ
	Fn10157(m, a+7184, a+3040, 1110280, 6334224)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = bP
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = j1
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bO
	Fn9878(m, a+7184, a+3024, a+3008)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = bQ
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = j2
	if base.I32_wrap_i64(bQ) != 0 {
		goto aB
	}
	rB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	if base.I32_trunc_sat_f64_u(rB) == 0 {
		goto aC
	}
aB:
	eR = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if eR == 0 {
		goto aD
	}
	j3 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = j6
	Fn9166(m, a+7184, a+2992, 1110280, a+2976, 6334296, 1)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = j8
b:
	lc = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = ld
	Fn10157(m, a+7184, a+2480, 1110520, 6334872)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = lf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = 4697522211148267520
	if 33030144 <= uint32(a+7184) {
		goto P
	}
	fh = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(fh-(a+7184)) < 131073 {
		goto P
	}
	Fn8678(m, a+7184)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
P:
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = lj
	Fn9674(m, a+9296, a+2464, a+2448)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	if lk != 1 {
		goto aE
	}
	rD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	if base.F64_eq(rD, float64(-1)) != 0 {
		goto j
	}
aE:
	ll = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = lm
	Fn10157(m, a+7184, a+2432, 1110520, 6334944)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = lo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = 4697522279867744256
	if 33030144 <= uint32(a+7184) {
		goto Q
	}
	fl = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(fl-(a+7184)) < 131073 {
		goto Q
	}
	Fn8678(m, a+7184)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
Q:
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ls
	Fn9674(m, a+9296, a+2416, a+2400)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	if lt != 1 {
		goto aF
	}
	rE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	if base.F64_eq(rE, float64(-1)) != 0 {
		goto j
	}
aF:
	lu = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = lv
	Fn10157(m, a+7184, a+2384, 1110520, 6335016)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = v
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = v
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = cc
	if v == 0 {
		goto R
	}
	rF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	aT = base.I32_trunc_sat_f64_u(rF)
	if v != 7 {
		goto aG
	}
	if aT == 0 {
		goto R
	}
aG:
	lw = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = lx
	Fn10157(m, a+7184, a+2368, 1110520, 6335088)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = ce
	cf = 4697522279867744256
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = cf
	cg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = cd
	Fn9674(m, a+7184, a+2352, a+2336)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = ly
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = lz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = 4607182418800017408
	if base.I32_wrap_i64(v) != 72 {
		goto aH
	}
	fr = *(*int32)(unsafe.Add(b, uint32(e+aT)+12))
	if fr == 0 {
		goto aI
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ch
	Fn10157(m, a+7184, a+2240, 1110912, 6335160)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = as
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = lA
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = lB
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = lF
	Fn9876(m, a+7184, a+2224, a+2208, a+2192, a+2176)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = lH
aJ:
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = lX
j:
	aX = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
	d = float64(0)
aK:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = d
	l8 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = l9
	Fn10157(m, a+7184, a+2048, 1110520, 6335232)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = cm
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = ma
	if base.I32_wrap_i64(cm) != 72 {
		goto aL
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = 1
	rG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	fy = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(rG))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = base.F64_convert_i32_u(fy)
aM:
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	if mf != 1 {
		goto S
	}
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	if mg != 1 {
		goto S
	}
	rH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	rI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	if base.F64_lt(rH, rI) != 0 {
		goto T
	}
aN:
	oS = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = oS
	oT = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = oT
	Fn10157(m, a+7184, a+1984, 1110384, 6335808)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = aC
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = oU
	if 1 < uint64(aC+-1) {
		goto aO
	}
	dF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	dG = float64(0)
	if base.F64_gt(dF, dG)|base.F64_lt(dF, dG) == 1 {
		goto U
	}
c:
	pp = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = pp
	pq = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = pq
	Fn10157(m, a+7184, a+1776, 1110304, 6336240)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = aD
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = pr
	if 1 < uint64(aD+-1) {
		goto aP
	}
	dJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) == 1 {
		goto V
	}
d:
	rj = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = rj
	rk = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = rk
	Fn10157(m, a+7184, a+944, 1110520, 6336960)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dr
	Fn9766(m, a+7184, a+928)
	b = m.M
	hq = m.ExcPending
	if hq == 0 {
		rl = *(*int64)(unsafe.Add(b, uint32(l1)+8))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = rl
		rm = *(*int64)(unsafe.Add(b, uint32(l1)))
		*(*int64)(unsafe.Add(b, uint32(l0))) = rm
		m.G0 = a + 9312
		return
	}
a:
	return
aQ:
	Fn10017(m, 42, 1103040)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = bA
	Fn10157(m, a+7184, a+3600, 1110912, 6350936)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = ap
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = f
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = G
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = ao
	bC = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = G
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = ao
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = i7
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = G
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = i8
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = bC
	Fn9876(m, a+7184, a+3584, a+3568, a+3552, a+3536)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = ja
	goto i
ay:
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = hx
	Fn9872(m, a+5056, a+4064)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto az
N:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = hF
	Fn10157(m, a+5040, a+4016, 1110336, 6333288)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = hH
	Fn10157(m, a+5024, a+4000, 1110280, 6333360)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	if O < 6 {
		goto k
	}
	rq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	if base.B2i32(O == 7)&base.B2i32(base.I32_trunc_sat_f64_u(rq) == 0) != 0 {
		goto k
	}
	if O|128 == 195 {
		goto k
	}
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = bk
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = hJ
	bl = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = bk
	Fn9293(m, a+5008, a+3984, a+3968)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
aS:
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = bm
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = hN
	bn = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = bm
	Fn9233(m, a+4992, a+3952, a+3936)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = hP
	Fn10157(m, a+4976, a+3920, 1110520, 6333432)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = f
	aK = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	if aK != 72 {
		goto aT
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto W
	}
	g = base.I32_trunc_sat_f64_u(f)
aU:
	if 2147483646 < uint32(g) {
		goto X
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto X
	}
	rr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	aM = base.I32_trunc_sat_f64_u(rr)
	P = e + aM
	ec = *(*int32)(unsafe.Add(b, uint32(P)))
	if uint32(ec) <= uint32(g) {
		goto l
	}
	ed = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(ed) <= uint32(g) {
		goto l
	}
	ee = *(*int32)(unsafe.Add(b, uint32(P)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+ee+g<<3)))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto aV
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = k
m:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = bp
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = h6
	if base.I32_wrap_i64(bp) != 0 {
		goto aW
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = base.F64_convert_i32_u(aM)
	bq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bq
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = h7
	Fn9424(m, a+4928, a+3808, g)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
aW:
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = h9
n:
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	if ia != 1 {
		goto Y
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	if ib != 1 {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = 1
	rs = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	rt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[210])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = base.F64_add(rs, rt)
aX:
	aN = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	if aN != 72 {
		goto aY
	}
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	if ij != 1 {
		goto o
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	h = base.I32_trunc_sat_f64_u(w)
aZ:
	if 2147483646 < uint32(h) {
		goto aa
	}
	if base.F64_ne(w, base.F64_convert_i32_u(h)) != 0 {
		goto aa
	}
	ru = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	aP = base.I32_trunc_sat_f64_u(ru)
	Q = e + aP
	ek = *(*int32)(unsafe.Add(b, uint32(Q)))
	if uint32(ek) <= uint32(h) {
		goto p
	}
	el = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(el) <= uint32(h) {
		goto p
	}
	em = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	l = *(*int64)(unsafe.Add(b, uint32(e+em+h<<3)))
	if l == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(l) {
		goto a0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = l
q:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = bs
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = iB
	if base.I32_wrap_i64(bs) != 0 {
		goto a1
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = base.F64_convert_i32_u(aP)
	bt = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bt
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = iC
	Fn9424(m, a+4896, a+3664, h)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
a1:
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = iE
r:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = bu
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = iF
	if base.I32_wrap_i64(bu) != 0 {
		goto a2
	}
	rv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	if base.I32_trunc_sat_f64_u(rv) == 0 {
		goto a3
	}
a2:
	er = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if er == 0 {
		goto aQ
	}
	iG = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = iJ
	Fn9166(m, a+7184, a+3648, 1110280, a+3632, 6333504, 1)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = iN
	Fn10157(m, a+7184, a+3616, 1110520, 6333576)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = bv
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = iO
	if base.I32_wrap_i64(bv) != 72 {
		goto aR
	}
	rw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	eu = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(rw))+12))
	if eu == 0 {
		goto a4
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = bw
	Fn10157(m, a+7184, a+3520, 1110912, 6333648)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = al
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = f
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = al
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = ak
	by = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = by
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = ak
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = iQ
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = E
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = iR
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = by
	Fn9876(m, a+7184, a+3504, a+3488, a+3472, a+3456)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = iT
a5:
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = i5
	goto i
M:
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = hD
	d5 = Fn10149(m, a+4048, a+4032)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 != -1 {
		goto i
	}
	goto N
k:
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = hL
	goto aS
l:
	bo = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = bo
	goto m
aT:
	if aK&-129 != 67 {
		goto a6
	}
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = hX
	Fn9060(m, a+7184, a+3872, a+3856)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = hZ
	goto n
W:
	if base.F64_gt(f, float64(0)) != 0 {
		goto a7
	}
	aL = 0
a8:
	g = aL
	goto aU
a7:
	aL = -1
	goto a8
X:
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = hT
	Fn9878(m, a+4944, a+3840, a+3824)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto n
aV:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
a6:
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = h3
	Fn9878(m, a+7184, a+3904, a+3888)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = h5
	goto n
Y:
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = ig
	Fn9558(m, a+7184, a+3792, a+3776)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = ii
	goto aX
p:
	br = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = br
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = br
	goto q
o:
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = iy
	Fn9878(m, a+7184, a+3728, a+3712)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = iA
	goto r
aY:
	if aN&-129 != 67 {
		goto o
	}
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	if io != 1 {
		goto o
	}
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = is
	Fn9060(m, a+7184, a+3760, a+3744)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = iu
	goto r
Z:
	if base.F64_gt(w, float64(0)) != 0 {
		goto a9
	}
	aO = 0
ba:
	h = aO
	goto aZ
a9:
	aO = -1
	goto ba
aa:
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = in
	Fn9878(m, a+4912, a+3696, a+3680)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto r
a0:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto q
a3:
	f = base.F64_add(f, float64(1))
	goto ax
a4:
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = am
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = f
	aQ = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
	aR = 72
	R = Fn10049(m, aQ, aR)
	b = m.M
	S = e + R
	bz = 2
	*(*int64)(unsafe.Add(b, uint32(S)+8)) = bz
	aS = 16
	*(*int32)(unsafe.Add(b, uint32(S)+4)) = R + aS
	T = 0
	*(*int32)(unsafe.Add(b, uint32(S))) = T
	z = Fn10049(m, aQ, aR)
	b = m.M
	r = e + z
	*(*int64)(unsafe.Add(b, uint32(r)+8)) = bz
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = z + aS
	*(*int32)(unsafe.Add(b, uint32(r))) = T
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = iV
	Fn10109(m, z, T, a+3440)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(r))) = 2
	an = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(r)+24)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = an
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = base.F64_convert_i32_u(R)
	F = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = am
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = F
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = base.F64_convert_i32_u(z)
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = F
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = iZ
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = an
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = i0
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = F
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = i1
	Fn8740(m, a+7184, a+3424, a+3408, a+3392, a+3376, a+3360)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = i3
	goto a5
bb:
	Fn10017(m, 42, 1103040)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = jg
	Fn10157(m, a+7184, a+3312, 1110352, 6333792)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = jk
	Fn10157(m, a+7184, a+3296, 1110280, 6333864)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = bE
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = jl
	U = base.I32_wrap_i64(bE)
	if U < 6 {
		goto s
	}
	rx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	if base.B2i32(U == 7)&base.B2i32(base.I32_trunc_sat_f64_u(rx) == 0) != 0 {
		goto s
	}
	if U|128 == 195 {
		goto s
	}
	bF = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = bF
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = bG
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = jn
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = bG
	Fn9293(m, a+7184, a+3280, a+3264)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = jp
bc:
	bH = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = bH
	bI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = bI
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = jt
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = bI
	Fn9233(m, a+7184, a+3248, a+3232)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = jx
	Fn10157(m, a+7184, a+3216, 1110304, 6333936)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bJ
	Fn9769(m, a+7184, a+3200)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = bL
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	if jz != 1 {
		goto ab
	}
	if bL != 1 {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = 1
	ry = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	rz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = base.F64_add(ry, rz)
bd:
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = jJ
	Fn9878(m, a+5104, a+3152, a+3136)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[203])))
	if eK != 0 {
		goto be
	}
	rA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	if base.I32_trunc_sat_f64_u(rA) == 0 {
		goto g
	}
be:
	eL = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if eL == 0 {
		goto bb
	}
	jK = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = jN
	Fn9166(m, a+7184, a+3120, 1110280, a+3104, 6334008, 1)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = jP
	bM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = bM
	bN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = bN
	jQ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	jR = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = jR
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = jQ
	Fn9166(m, a+7184, a+3088, 1110304, a+3072, 6334080, 1)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = jT
	goto g
aA:
	if bD == 0 {
		goto g
	}
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = je
	eB = Fn10003(m, a+3328)
	b = m.M
	if eB == 0 {
		goto g
	}
	goto O
s:
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = jr
	goto bc
ab:
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = jD
	Fn9558(m, a+7184, a+3184, a+3168)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = jF
	goto bd
aD:
	Fn10017(m, 42, 1103040)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn10017(m, 42, 1103040)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn10017(m, 42, 1103040)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn10017(m, 42, 1103040)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = ka
	Fn10157(m, a+7184, a+2960, 1110288, 6334368)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ke
	Fn10157(m, a+7184, a+2944, 1110280, 6334440)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = bS
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = kg
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bR
	Fn9878(m, a+7184, a+2928, a+2912)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = bT
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = kh
	if base.I32_wrap_i64(bT) != 0 {
		goto bi
	}
	rC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	if base.I32_trunc_sat_f64_u(rC) == 0 {
		goto b
	}
bi:
	bU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = bU
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = kj
	bV = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bU
	Fn9644(m, a+4880, a+2896, a+2880)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = kl
	bW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = bW
	bX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = bX
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = kn
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bX
	Fn9878(m, a+7184, a+2864, a+2848)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = kp
	eY = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	if eY == 0 {
		goto bf
	}
	kq = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = kt
	Fn9166(m, a+7184, a+2832, 1110280, a+2816, 6334512, 1)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = ku
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = kx
	Fn10157(m, a+7184, a+2800, 1110384, 6334584)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = aq
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = ky
	if 1 < uint64(aq+-1) {
		goto bj
	}
	dv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) != 1 {
		goto t
	}
e:
	kR = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = kR
	kS = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = kS
	Fn10157(m, a+7184, a+2640, 1110304, 6334728)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = ar
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = kT
	if 1 < uint64(ar+-1) {
		goto bk
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) != 1 {
		goto u
	}
	goto b
t:
	bY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = bY
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = kC
	bZ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bY
	Fn9878(m, a+4544, a+2768, a+2752)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	if 1 < uint64(b0+-1) {
		goto bl
	}
	dx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) == 1 {
		goto ac
	}
	goto e
bj:
	if aq == 0 {
		goto t
	}
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = kA
	e1 = Fn10003(m, a+2784)
	b = m.M
	if e1 != 0 {
		goto e
	}
	goto t
ac:
	kF = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = kG
	b1 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = b1
	b2 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = b2
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = kI
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = b2
	Fn9878(m, a+7184, a+2720, a+2704)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = b3
	Fn9768(m, a+7184, a+2688)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = kK
	e6 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	if e6 == 0 {
		goto bg
	}
	kL = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = kO
	Fn9166(m, a+7184, a+2672, 1110384, a+2656, 6334656, 1)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = kQ
	goto e
bl:
	if b0 == 0 {
		goto e
	}
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = kE
	e3 = Fn10003(m, a+2736)
	b = m.M
	if e3 == 0 {
		goto e
	}
	goto ac
u:
	b5 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = b5
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = kX
	b6 = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = b5
	Fn9878(m, a+4496, a+2608, a+2592)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	if 1 < uint64(b7+-1) {
		goto bm
	}
	dB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto ad
	}
	goto b
bk:
	if ar == 0 {
		goto u
	}
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = kV
	e9 = Fn10003(m, a+2624)
	b = m.M
	if e9 != 0 {
		goto b
	}
	goto u
ad:
	k0 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = k1
	b8 = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = b8
	b9 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = b9
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = k3
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = b9
	Fn9878(m, a+7184, a+2560, a+2544)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = ca
	Fn9768(m, a+7184, a+2528)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = k5
	fe = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	if fe == 0 {
		goto bh
	}
	k6 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = k9
	Fn9166(m, a+7184, a+2512, 1110304, a+2496, 6334800, 1)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = lb
	goto b
bm:
	if b7 == 0 {
		goto b
	}
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = kZ
	fb = Fn10003(m, a+2576)
	b = m.M
	if fb == 0 {
		goto b
	}
	goto ad
R:
	Fn10017(m, 42, 1110960)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ck
	Fn10157(m, a+7184, a+2320, 1110912, 6351008)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = av
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = av
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = au
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = lY
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = lZ
	l2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = l2
	l3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = l3
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = l4
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = l5
	Fn9876(m, a+7184, a+2304, a+2288, a+2272, a+2256)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = l7
	goto j
aI:
	aU = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
	aV = 72
	V = Fn10049(m, aU, aV)
	b = m.M
	W = e + V
	cj = 2
	*(*int64)(unsafe.Add(b, uint32(W)+8)) = cj
	aW = 16
	*(*int32)(unsafe.Add(b, uint32(W)+4)) = V + aW
	X = 0
	*(*int32)(unsafe.Add(b, uint32(W))) = X
	s = Fn10049(m, aU, aV)
	b = m.M
	A = e + s
	*(*int64)(unsafe.Add(b, uint32(A)+8)) = cj
	*(*int32)(unsafe.Add(b, uint32(A)+4)) = s + aW
	*(*int32)(unsafe.Add(b, uint32(A))) = X
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = lJ
	Fn10109(m, s, X, a+2160)
	b = m.M
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = lL
	Fn10109(m, s, 1, a+2144)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(A))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = base.F64_convert_i32_u(V)
	H = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = H
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = H
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = lS
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = H
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = lT
	Fn8740(m, a+7184, a+2128, a+2112, a+2096, a+2080, a+2064)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = lU
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = lV
	goto aJ
bn:
	Fn10017(m, 42, 1103040)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn10017(m, 42, 1103040)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = mc
	Fn9872(m, a+7184, a+2032)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = md
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = me
	goto aM
T:
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = mm
	Fn10157(m, a+7184, a+912, 1110368, 6335304)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = mo
	mp = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = mq
	Fn10157(m, a+7184, a+896, 1110520, 6335376)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = cn
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = mr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = d
	aY = base.I32_wrap_i64(cn)
	if aY != 72 {
		goto bp
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	i = base.I32_trunc_sat_f64_u(d)
bq:
	if 2147483646 < uint32(i) {
		goto af
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto af
	}
	rJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	a0 = base.I32_trunc_sat_f64_u(rJ)
	Y = e + a0
	fE = *(*int32)(unsafe.Add(b, uint32(Y)))
	if uint32(fE) <= uint32(i) {
		goto v
	}
	fF = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	if uint32(fF) <= uint32(i) {
		goto v
	}
	fG = *(*int32)(unsafe.Add(b, uint32(Y)+4))
	n = *(*int64)(unsafe.Add(b, uint32(e+fG+i<<3)))
	if n == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(n) {
		goto br
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = n
w:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = cp
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = mK
	if base.I32_wrap_i64(cp) != 0 {
		goto bs
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = base.F64_convert_i32_u(a0)
	cq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cq
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = mL
	Fn9424(m, a+7184, a+784, i)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = mM
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = mN
bs:
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = mP
x:
	a1 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	if a1 != 72 {
		goto bt
	}
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	if mQ != 1 {
		goto y
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto ag
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto ag
	}
	j = base.I32_trunc_sat_f64_u(x)
bu:
	if 2147483646 < uint32(j) {
		goto ah
	}
	if base.F64_ne(x, base.F64_convert_i32_u(j)) != 0 {
		goto ah
	}
	rK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	a3 = base.I32_trunc_sat_f64_u(rK)
	Z = e + a3
	fL = *(*int32)(unsafe.Add(b, uint32(Z)))
	if uint32(fL) <= uint32(j) {
		goto z
	}
	fM = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	if uint32(fM) <= uint32(j) {
		goto z
	}
	fN = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	o = *(*int64)(unsafe.Add(b, uint32(e+fN+j<<3)))
	if o == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(o) {
		goto bv
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = o
A:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = cs
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = na
	if base.I32_wrap_i64(cs) != 0 {
		goto bw
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = base.F64_convert_i32_u(a3)
	ct = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ct
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = nb
	Fn9424(m, a+4960, a+672, j)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
bw:
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = nc
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = nd
B:
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = ne
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = cu
	rL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	aa = base.I32_trunc_sat_f64_u(rL)
	cv = cu & 4294967295
	if cv != 0 {
		goto bx
	}
	if aa == 0 {
		y = d
		goto f
	}
bx:
	a4 = base.I32_wrap_i64(cv)
	if a4 != 72 {
		goto by
	}
	ab = e + aa
	fS = *(*int32)(unsafe.Add(b, uint32(ab)))
	if fS == 0 {
		goto C
	}
	fT = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	if fT == 0 {
		goto C
	}
	fU = *(*int32)(unsafe.Add(b, uint32(ab)+4))
	p = *(*int64)(unsafe.Add(b, uint32(e+fU)))
	if p == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(p) {
		goto bz
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = p
D:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = cB
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = nn
	if base.I32_wrap_i64(cB) != 0 {
		goto bA
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = base.F64_convert_i32_u(aa)
	cC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cC
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = no
	Fn9424(m, a+7184, a+592, 0)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = np
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = nq
bA:
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = nr
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = ns
ai:
	cD = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = cD
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = nu
	cE = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cD
	Fn9877(m, a+4864, a+576, a+560)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = nv
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = nw
	fZ = Fn10129(m, a+544, 1111008, 1)
	b = m.M
	if fZ == 0 {
		goto bB
	}
	nx = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = nx
	ny = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ny
	Fn10157(m, a+7184, a+528, 1110520, 6335448)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = cF
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = nz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = d
	ac = base.I32_wrap_i64(cF)
	if ac == 72 {
		goto bC
	}
	if ac == 81 {
		goto bD
	}
	if ac != 0 {
		goto bE
	}
	Fn10017(m, 42, 1103040)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = mh
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = mi
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = mk
	fA = Fn10149(m, a+2016, a+2000)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA != -1 {
		goto aN
	}
	goto T
v:
	co = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = co
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = co
	goto w
bp:
	if aY&-129 != 67 {
		goto bF
	}
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = my
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = mz
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = mA
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = mB
	Fn9060(m, a+7184, a+848, a+832)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = mC
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = mD
	goto x
ae:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bG
	}
	aZ = 0
bH:
	i = aZ
	goto bq
bG:
	aZ = -1
	goto bH
af:
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ms
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = mu
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = mv
	Fn9878(m, a+7184, a+816, a+800)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = mw
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = mx
	goto x
br:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto w
bF:
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = mE
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = mF
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = mG
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = mH
	Fn9878(m, a+7184, a+880, a+864)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = mI
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = mJ
	goto x
z:
	cr = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = cr
	goto A
y:
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = m4
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = m5
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = m6
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = m7
	Fn9878(m, a+7184, a+736, a+720)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = m8
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = m9
	goto B
bt:
	if a1&-129 != 67 {
		goto y
	}
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	if mX != 1 {
		goto y
	}
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = mZ
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = m0
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = m1
	Fn9060(m, a+7184, a+768, a+752)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = m3
	goto B
ag:
	if base.F64_gt(x, float64(0)) != 0 {
		goto bI
	}
	a2 = 0
bJ:
	j = a2
	goto bu
bI:
	a2 = -1
	goto bJ
ah:
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = mR
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = mU
	Fn9878(m, a+7184, a+704, a+688)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = mW
	goto B
bv:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto A
f:
	d = base.F64_add(y, float64(1))
	goto aK
C:
	cA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = cA
	goto D
by:
	if a4&-129 != 67 {
		goto bK
	}
	cw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = cw
	cx = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = cx
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ng
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cx
	Fn9060(m, a+7184, a+624, a+608)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = ni
	goto ai
bz:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto D
bK:
	cy = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = cy
	cz = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = cz
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = nk
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cz
	Fn9878(m, a+7184, a+656, a+640)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = nm
	goto ai
bB:
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = n7
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = n8
	gc = Fn10129(m, a+368, 1111016, 1)
	b = m.M
	if gc == 0 {
		goto bL
	}
	gd = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if gd == 0 {
		goto bo
	}
	n9 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = n9
	oa = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = oa
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ob
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = oc
	Fn9166(m, a+7184, a+352, 1110280, a+336, 6335520, 1)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = od
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = oe
aj:
	ot = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ot
	ou = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ou
	Fn10157(m, a+7184, a+256, 1110520, 6335664)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = cG
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = ov
	if base.I32_wrap_i64(cG) != 72 {
		goto bM
	}
	rR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	gk = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(rR))+12))
	if gk == 0 {
		goto bN
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cH
	Fn10157(m, a+7184, a+160, 1110912, 6335736)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = ax
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = d
	I = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = I
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = aw
	cJ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[285]))) = I
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aw
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ow
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ox
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = I
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = oy
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cJ
	Fn9876(m, a+7184, a+144, a+128, a+112, a+96)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = oz
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = oA
bO:
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = oL
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = oM
bP:
	y = base.F64_add(d, float64(-1))
	goto f
bE:
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = n0
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = n2
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = n3
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = n4
	Fn9292(m, a+7184, a+416, a+400, a+384)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = n5
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = n6
	y = d
	goto f
bD:
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	if nO != 1 {
		goto bQ
	}
	rN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	q = rN
bR:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto ak
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto ak
	}
	C = base.I32_trunc_sat_f64_u(d)
bS:
	if base.F64_ne(d, base.F64_convert_i32_u(C)) != 0 {
		goto al
	}
	rP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	a7 = e + base.I32_trunc_sat_f64_u(rP)
	a8 = *(*int32)(unsafe.Add(b, uint32(a7)))
	if a8 != -1 {
		bf = a8
		goto bT
	}
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = nT
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = nU
	ad = a + 496
	f5 = 0
	f6 = m.G0
	t = f6 - 16
	m.G0 = t
	a9 = *(*int32)(unsafe.Add(b, _consts[1]))
	rQ = *(*float64)(unsafe.Add(b, uint32(ad)))
	ba = a9 + base.I32_trunc_sat_f64_u(rQ)
	f7 = *(*int32)(unsafe.Add(b, uint32(ba)+4))
	f8 = *(*int32)(unsafe.Add(b, uint32(ba)+8))
	f9 = *(*int32)(unsafe.Add(b, uint32(f7-f8+a9)))
	if f9&2147483647 == 2147483646 {
		be = f5
		goto bU
	}
	nV = *(*int64)(unsafe.Add(b, uint32(ad)+8))
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = nV
	nW = *(*int64)(unsafe.Add(b, uint32(ad)))
	*(*int64)(unsafe.Add(b, uint32(t))) = nW
	bb = Fn9061(m, t)
	b = m.M
	bc = 0
	if bc < bb {
		goto bV
	}
	bd = bc
bW:
	be = bd
bU:
	m.G0 = t + 16
	bf = be
bT:
	if uint32(bf) <= uint32(C) {
		goto al
	}
	ga = *(*int32)(unsafe.Add(b, uint32(a7)+4))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto bX
	}
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
bY:
	*(*uint8)(unsafe.Add(b, uint32(e+ga+C)+4)) = uint8(bh)
al:
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = nX
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = nY
	y = d
	goto f
bC:
	rM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto am
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto am
	}
	B = base.I32_trunc_sat_f64_u(d)
bZ:
	if 2147483646 < uint32(B) {
		goto an
	}
	if base.F64_ne(d, base.F64_convert_i32_u(B)) != 0 {
		goto an
	}
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = nA
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = nB
	Fn10112(m, base.I32_trunc_sat_f64_u(rM), B, a+432)
	b = m.M
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = nC
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = nD
b0:
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = nM
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = nN
	y = d
	goto f
am:
	if base.F64_gt(d, float64(0)) != 0 {
		goto b1
	}
	a5 = 0
b2:
	B = a5
	goto bZ
b1:
	a5 = -1
	goto b2
an:
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = nE
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = nF
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = nH
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = nJ
	Fn9292(m, a+7184, a+480, a+464, a+448)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = nK
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = nL
	goto b0
bQ:
	f3 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	if f3 != 1 {
		goto b3
	}
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = nP
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = nQ
b4:
	rO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	q = rO
	goto bR
b3:
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = nR
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = nS
	Fn9062(m, a+7184, a+512)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto b4
ak:
	if base.F64_gt(d, float64(0)) != 0 {
		goto b5
	}
	a6 = 0
b6:
	C = a6
	goto bS
b5:
	a6 = -1
	goto b6
bV:
	bd = bb
	goto bW
bX:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bg = 0
		goto b7
	}
	dD = float64(4.294967296e+09)
	aJ = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), dD)), q)
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto b8
	}
	dE = aJ
b9:
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dE))
b7:
	bh = bg
	goto bY
b8:
	dE = base.F64_add(aJ, dD)
	goto b9
bL:
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = of
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = og
	gf = Fn10129(m, a+320, 1111024, 1)
	b = m.M
	if gf == 0 {
		goto aj
	}
	oh = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = oh
	oi = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = oi
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = oj
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ok
	Fn9768(m, a+7184, a+304)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = ol
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = om
	gh = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	if gh == 0 {
		goto bn
	}
	on = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = on
	oo = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = oo
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = op
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = oq
	Fn9166(m, a+7184, a+288, 1110304, a+272, 6335592, 1)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = or
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = os
	goto aj
bM:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cL
	Fn10157(m, a+7184, a+240, 1110912, 6351080)
	b = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = aB
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = d
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = K
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = aA
	cN = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = K
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aA
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = oN
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = oO
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = oP
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cN
	Fn9876(m, a+7184, a+224, a+208, a+192, a+176)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = oQ
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = oR
	goto bP
bN:
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = ay
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = d
	bi = 72
	ae = Fn10049(m, aX, bi)
	b = m.M
	af = e + ae
	cK = 2
	*(*int64)(unsafe.Add(b, uint32(af)+8)) = cK
	ag = 16
	*(*int32)(unsafe.Add(b, uint32(af)+4)) = ae + ag
	ah = 0
	*(*int32)(unsafe.Add(b, uint32(af))) = ah
	D = Fn10049(m, aX, bi)
	b = m.M
	u = e + D
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = cK
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = D + ag
	*(*int32)(unsafe.Add(b, uint32(u))) = ah
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = oB
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = oC
	Fn10109(m, D, ah, a+80)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(u))) = 2
	az = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(u)+24)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = az
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = base.F64_convert_i32_u(ae)
	J = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = J
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = J
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = oE
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = oF
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = oG
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = az
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = oH
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = J
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a))) = oI
	Fn8740(m, a+7184, a+64, a+48, a+32, a+ag, a)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = oJ
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = oK
	goto bO
ca:
	Fn10017(m, 42, 1103040)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = N
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = N
	if 1 < uint64(N+-1) {
		goto cb
	}
	dN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	dO = float64(0)
	if base.F64_gt(dN, dO)|base.F64_lt(dN, dO) == 1 {
		goto ap
	}
E:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = aF
	qB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = qB
	if 1 < uint64(aF+-1) {
		goto cc
	}
	dP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	dQ = float64(0)
	if base.F64_gt(dP, dQ)|base.F64_lt(dP, dQ) != 1 {
		goto F
	}
aq:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = aG
	qK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = qK
	if 1 < uint64(aG+-1) {
		goto cd
	}
	dR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	dS = float64(0)
	if base.F64_gt(dR, dS)|base.F64_lt(dR, dS) != 1 {
		goto G
	}
ar:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = aI
	q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = q4
	if 1 < uint64(aI+-1) {
		goto ce
	}
	dV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	dW = float64(0)
	if base.F64_gt(dV, dW)|base.F64_lt(dV, dW) != 1 {
		goto h
	}
as:
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = dq
	q9 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = q9
	ra = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = ra
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dq
	Fn9768(m, a+7184, a+992)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = rb
	rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = rc
	hn = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	if hn == 0 {
		goto ca
	}
	rd = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = rd
	re = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = re
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = rf
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = rg
	Fn9166(m, a+7184, a+976, 1110304, a+960, 6336888, 1)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = rh
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = ri
	goto d
H:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = 0
	goto ao
cf:
	Fn10017(m, 42, 1103040)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	Fn10017(m, 42, 1103040)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = oX
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = oY
	Fn10157(m, a+7184, a+1952, 1110384, 6335880)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = o0
	o1 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = o1
	o2 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = o2
	Fn10157(m, a+7184, a+1936, 1110384, 6335952)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = cP
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = o3
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = o4
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = cO
	Fn9878(m, a+4224, a+1920, a+1904)
	b = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	if 1 < uint64(cQ+-1) {
		goto ch
	}
	dH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	dI = float64(0)
	if base.F64_gt(dH, dI)|base.F64_lt(dH, dI) == 1 {
		goto at
	}
	goto c
aO:
	if aC == 0 {
		goto c
	}
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = oV
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = oW
	gB = Fn10003(m, a+1968)
	b = m.M
	if gB == 0 {
		goto c
	}
	goto U
at:
	o7 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = o7
	o8 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = o8
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = o9
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = pa
	Fn10157(m, a+7184, a+1872, 1110384, 6336024)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = pb
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = pc
	pd = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = pd
	pe = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = pe
	Fn10157(m, a+7184, a+1856, 1110384, 6336096)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = cS
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = pf
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = pg
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cR
	Fn9878(m, a+7184, a+1840, a+1824)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = ph
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = pi
	gJ = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	if gJ == 0 {
		goto cg
	}
	pj = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = pj
	pk = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = pk
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = pl
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = pm
	Fn9166(m, a+7184, a+1808, 1110384, a+1792, 6336168, 1)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = pn
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = po
	goto c
ch:
	if cQ == 0 {
		goto c
	}
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = o5
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = o6
	gF = Fn10003(m, a+1888)
	b = m.M
	if gF == 0 {
		goto c
	}
	goto at
V:
	pu = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = pu
	pv = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = pv
	Fn10157(m, a+7184, a+1744, 1110304, 6336312)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = cT
	Fn9769(m, a+4848, a+1728)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = pw
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = px
	Fn10157(m, a+7184, a+1712, 1110304, 6336384)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cV
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = py
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = pz
	Fn9878(m, a+7184, a+1696, a+1680)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = cX
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = pA
	if base.I32_wrap_i64(cX) != 0 {
		goto ci
	}
	rS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	if base.I32_trunc_sat_f64_u(rS) == 0 {
		goto cj
	}
ci:
	pB = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = pB
	pC = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = pC
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = pD
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = pE
	Fn9768(m, a+7184, a+1664)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = pF
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = pG
	gS = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	if gS == 0 {
		goto cf
	}
	pH = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = pH
	pI = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = pI
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = pJ
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = pK
	Fn9166(m, a+7184, a+1648, 1110304, a+1632, 6336456, 1)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = pL
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = pM
	goto d
aP:
	if aD == 0 {
		goto d
	}
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ps
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = pt
	gM = Fn10003(m, a+1760)
	b = m.M
	if gM == 0 {
		goto d
	}
	goto V
cj:
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = pN
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = pO
	Fn10157(m, a+7184, a+1616, 1110320, 6336528)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cY
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = pQ
	Fn9878(m, a+4832, a+1600, a+1584)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	gW = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	if gW != 0 {
		goto ck
	}
	rT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	if base.I32_trunc_sat_f64_u(rT) == 0 {
		goto d
	}
ck:
	pR = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = pR
	pS = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = pS
	Fn10157(m, a+7184, a+1568, 1110384, 6336600)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = aE
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = pT
	if 1 < uint64(aE+-1) {
		goto cl
	}
	dL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	dM = float64(0)
	if base.F64_gt(dL, dM)|base.F64_lt(dL, dM) != 1 {
		goto H
	}
cm:
	pW = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = pW
	pX = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = pX
	Fn10157(m, a+7184, a+1536, 1110384, 6336672)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c0
	c2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = c2
	L = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = L
	c3 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c3
	Fn9874(m, a+7184, a+1520, a+1504, a+1488)
	b = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = pY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = pZ
	Fn9769(m, a+9296, a+1472)
	b = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	c4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = c4
	c5 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c4
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = p0
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = p1
	Fn9877(m, a+9280, a+1456, a+1440)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	if p2 != 1 {
		goto au
	}
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293])))
	if p3 != 1 {
		goto au
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = 1
	rU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	rV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = base.F64_add(rU, rV)
cn:
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = p8
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = p9
	goto ao
cl:
	if aE == 0 {
		goto H
	}
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = pU
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = pV
	gY = Fn10003(m, a+1552)
	b = m.M
	if gY == 0 {
		goto H
	}
	goto cm
au:
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = p4
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = p5
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = p6
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = p7
	Fn9558(m, a+4208, a+1424, a+1408)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto cn
ap:
	qc = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = qc
	qd = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = qd
	Fn10157(m, a+7184, a+1376, 1110280, 6336744)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = c7
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = qe
	ai = base.I32_wrap_i64(c7)
	if ai < 6 {
		goto I
	}
	rW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	if base.B2i32(ai == 7)&base.B2i32(base.I32_trunc_sat_f64_u(rW) == 0) != 0 {
		goto I
	}
	if ai|128 == 195 {
		goto I
	}
	c8 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = c8
	c9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = c9
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = qf
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = qg
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c9
	Fn9293(m, a+7184, a+1360, a+1344)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = qh
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = qi
co:
	da = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = da
	db = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = db
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ql
	qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = qm
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = db
	Fn9233(m, a+7184, a+1328, a+1312)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = dc
	qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = qn
	if dc != 1 {
		goto av
	}
	qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	if qo != 1 {
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = 1
	rX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	rY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = base.F64_add(rX, rY)
cp:
	qv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = qv
	qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = qw
	qx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = qx
	qy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = qy
	Fn9878(m, a+7184, a+1264, a+1248)
	b = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	qz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = qz
	qA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = qA
	goto E
cb:
	if N == 0 {
		goto E
	}
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = qa
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = qb
	g6 = Fn10003(m, a+1392)
	b = m.M
	if g6 == 0 {
		goto E
	}
	goto ap
I:
	qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = qj
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = qk
	goto co
av:
	qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = qp
	qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = qq
	qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = qr
	qs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = qs
	Fn9558(m, a+7184, a+1296, a+1280)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = qt
	qu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = qu
	goto cp
F:
	qE = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = qE
	qF = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = qF
	Fn10157(m, a+7184, a+1216, 1110280, 6336816)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = de
	qG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = qG
	qH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = qH
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dd
	Fn9878(m, a+7184, a+1200, a+1184)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	qI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = qI
	qJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = qJ
	goto aq
cc:
	if aF == 0 {
		goto F
	}
	qC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = qC
	qD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = qD
	hc = Fn10003(m, a+1232)
	b = m.M
	if hc != 0 {
		goto aq
	}
	goto F
G:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = aH
	qN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = qN
	if 1 < uint64(aH+-1) {
		goto cq
	}
	dT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	dU = float64(0)
	if base.F64_gt(dT, dU)|base.F64_lt(dT, dU) == 1 {
		goto aw
	}
J:
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = q2
	q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = q3
	goto ar
cd:
	if aG == 0 {
		goto G
	}
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = qL
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = qM
	hf = Fn10003(m, a+1168)
	b = m.M
	if hf != 0 {
		goto ar
	}
	goto G
aw:
	aj = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	if aj < 6 {
		goto K
	}
	rZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	if base.B2i32(aj == 7)&base.B2i32(base.I32_trunc_sat_f64_u(rZ) == 0) != 0 {
		goto K
	}
	if aj|128 == 195 {
		goto K
	}
	df = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = df
	dg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = dg
	qQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = qQ
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = qR
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = dg
	Fn9293(m, a+7184, a+1136, a+1120)
	b = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = qS
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = qT
cr:
	dh = 4697522657824866304
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = dh
	di = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = di
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = di
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = qW
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = qX
	Fn9233(m, a+7184, a+1104, a+1088)
	b = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = dk
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = qY
	qZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = qZ
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dj
	Fn9878(m, a+7184, a+1072, a+1056)
	b = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = q0
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = q1
	goto J
cq:
	if aH == 0 {
		goto J
	}
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = qO
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = qP
	hg = Fn10003(m, a+1152)
	b = m.M
	if hg == 0 {
		goto J
	}
	goto aw
K:
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = qU
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = qV
	goto cr
h:
	dl = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = dl
	dm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = dm
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = q7
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = q8
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dm
	Fn9290(m, a+7184, a+1024, a+1008)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = do
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = do
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = dn
	goto as
ce:
	if aI == 0 {
		goto h
	}
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = q5
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = q6
	hk = Fn10003(m, a+1040)
	b = m.M
	if hk != 0 {
		goto as
	}
	goto h
	goto h
}
