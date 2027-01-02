package p188

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p187"
	"unsafe"
)

func Fn173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a9, b, ba, bb, c, v, w, bc, bd, I, f, be, g, x, bf, J int32
	var K, L, bg, bh, bi, N, h, bj, i, y, bk, O, P, Q, bl, bm int32
	var bn, R, j, bo, k, z, bp, S, T, U, bq, V, l, br, n, A int32
	var bs, W, X, Y, bt, bu, bv, Z, o, bw, p, B, bx, aa, ab, ac int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ad, e, bK, q int32
	var C, bL, ae, af, ag, ah, bM, bN, bO, bP, ai, r, bQ, s, D, bR int32
	var aj, ak, al, bS, bT, bU, am, t, bV, u, E, bW, an, ao, ap, bX int32
	var bY, aq, ar, bZ, b0, b1, b2, b3, b4 int32
	var d, as, at, au, b5, b6, av, b7, b8, b9, ca, cb, cc, cd, ce, aw int64
	var ax, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, ay, az, cr int64
	var cs, aA, ct, cu, aB, cv, cw, cx, cy, cz, cA, aC, aD, cB, cC, cD int64
	var cE, aE, aF, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aG int64
	var aH, aI, cR, cS, cT, cU, cV, cW, cX, aJ, cY, cZ, aK, c0, c1, F int64
	var c2, c3, c4, c5, c6, aL, c7, c8, c9, da, db, dc, dd, de, df, aM int64
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, G, H, dC, dD, dE, dF, aN, dG, dH, dI int64
	var dJ, dK, dL, aO, aP, dM, dN, dO, dP, aQ, dQ, aR, aS, aT, aU, dR int64
	var dS, dT, dU, aV, aW, dV, dW, dX, dY int64
	var dZ, aX, aY, d0, d1, d2, d3, aZ, a0, d4, d5, d6, d7, d8, d9, a1 float64
	var a2, a3, a4, a5, a6, ea, eb, ec, ed, a7, a8, ee, ef, eg float64
	a9 = m.G0
	b = a9 - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ba-(b+1040)) < 131073 {
		goto e
	}
	Fn8678(m, b+1040)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn10114(m, l1, 1)
	a = m.M
	w = c + v
	dZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = dZ
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(as)
	if uint32(base.I32_wrap_i64(as)) < 3 {
		goto x
	}
	Fn10056(m, v)
	a = m.M
x:
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = at
	au = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = au
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = at
	Fn9906(m, b+896, b+800, b+784)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(av+-1) {
		goto y
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto f
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aq)
	ar = c + aq
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	eg = *(*float64)(unsafe.Add(a, uint32(ar)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dQ
	Fn10157(m, b+3088, b+112, 376, 3608088)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	Fn8763(m, b+832, b+96)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aT
	aU = 4688570880828112896
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	dR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dU
	Fn9218(m, b+3088, b+80, b+64, b+48)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dY
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
g:
	m.G0 = b + 3104
	return
a:
	return
z:
	Fn10017(m, 42, 96824)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ca
	I = 0
	d0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cb == 7 {
		goto B
	}
	f = I
C:
	if f == 0 {
		g = I
		goto D
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = be
D:
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[2])))
	if int32(uint32(x)>>16) != g {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	J = c + bf
	K = x & 65535
	L = K << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cc
	d1 = *(*float64)(unsafe.Add(a, uint32(J+L+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = d1
E:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aw
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cg
	Fn10157(m, b+960, b+736, 128016, 3606864)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cj
	Fn9870(m, b+1024, b+720, b+704, b+688)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	N = 0
	d2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cn == 7 {
		goto F
	}
	h = N
G:
	if h == 0 {
		i = N
		goto H
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bj
H:
	if i == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[3])))
	if int32(uint32(y)>>16) != i {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	O = c + bk
	P = y & 65535
	Q = P << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = co
	d3 = *(*float64)(unsafe.Add(a, uint32(O+Q+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = d3
I:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ay
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cs
	Fn9886(m, b+864, b+656, b+640)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(aA+-1) {
		goto J
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto j
	}
k:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cw
	R = 0
	d4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cx == 7 {
		goto K
	}
	j = R
L:
	if j == 0 {
		k = R
		goto M
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bo
M:
	if k == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[4])))
	if int32(uint32(z)>>16) != k {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	S = c + bp
	T = z & 65535
	U = T << 3
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cy
	d5 = *(*float64)(unsafe.Add(a, uint32(S+U+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = d5
N:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aC
	V = 0
	d6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cB == 7 {
		goto O
	}
	l = V
P:
	if l == 0 {
		n = V
		goto Q
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = br
Q:
	if n == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[5])))
	if int32(uint32(A)>>16) != n {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	W = c + bs
	X = A & 65535
	Y = X << 3
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cC
	d7 = *(*float64)(unsafe.Add(a, uint32(W+Y+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = d7
R:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	Fn10157(m, b+928, b+576, 128016, 3607152)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cH
	Fn9870(m, b+944, b+560, b+544, b+528)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cM
	Z = 0
	d8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cN == 7 {
		goto S
	}
	o = Z
T:
	if o == 0 {
		p = Z
		goto U
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bw
U:
	if p == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[6])))
	if int32(uint32(B)>>16) != p {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aa = c + bx
	ab = B & 65535
	ac = ab << 3
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cO
	d9 = *(*float64)(unsafe.Add(a, uint32(aa+ac+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = d9
V:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aG
	bz = *(*int32)(unsafe.Add(a, _consts[7]))
	bA = Fn10113(m, bz+2411, v)
	a = m.M
	aI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aI
	cR = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cR
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bA)
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	cV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cT
	Fn9870(m, b+912, b+496, b+480, b+464)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cX
	Fn10157(m, b+1008, b+448, 268408, 3607440)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aJ+-1) {
		goto W
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto o
	}
p:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c1
	Fn10157(m, b+3088, b+416, 268392, 3607512)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = F
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c2
	if 1 < uint64(F+-1) {
		goto X
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto c
	}
	goto b
y:
	if av == 0 {
		goto b
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b8
	bd = Fn10003(m, b+768)
	a = m.M
	if bd == 0 {
		goto b
	}
	goto f
B:
	f = base.I32_trunc_sat_f64_u(d0)
	goto C
h:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ce
	Fn9162(m, b+3088, b+752, 262328, 3606792)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto E
F:
	h = base.I32_trunc_sat_f64_u(d2)
	goto G
i:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cq
	Fn9162(m, b+3088, b+672, 262272, 3606936)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto I
j:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto g
J:
	if aA == 0 {
		goto k
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cu
	bn = Fn10003(m, b+624)
	a = m.M
	if bn == 0 {
		goto k
	}
	goto j
K:
	j = base.I32_trunc_sat_f64_u(d4)
	goto L
l:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cA
	Fn9162(m, b+3088, b+608, 262288, 3607008)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto N
O:
	l = base.I32_trunc_sat_f64_u(d6)
	goto P
m:
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cE
	Fn9162(m, b+3088, b+592, 245536, 3607080)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto R
S:
	o = base.I32_trunc_sat_f64_u(d8)
	goto T
n:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cQ
	Fn9162(m, b+3088, b+512, 268336, 3607224)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto V
o:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto g
W:
	if aJ == 0 {
		goto p
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cZ
	bD = Fn10003(m, b+432)
	a = m.M
	if bD == 0 {
		goto p
	}
	goto o
c:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c6
	Fn10157(m, b+992, b+384, 268376, 3607584)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(aL+-1) {
		goto Y
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto q
	}
d:
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dp
	Fn10157(m, b+976, b+304, 214592, 3607800)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if bO == 0 {
		goto z
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dt
	Fn9166(m, b+3088, b+288, 127960, b+272, 3607872, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dx
	ai = 0
	ec = *(*float64)(unsafe.Add(a, uint32(l2)))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dy == 7 {
		goto Z
	}
	r = ai
aa:
	if r == 0 {
		s = ai
		goto ab
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bQ
ab:
	if s == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[8])))
	if int32(uint32(D)>>16) != s {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aj = c + bR
	ak = D & 65535
	al = ak << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dz
	ed = *(*float64)(unsafe.Add(a, uint32(aj+al+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ed
ac:
	G = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dF
	Fn9870(m, b+848, b+240, b+224, b+208)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(aN+-1) {
		goto ad
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto s
	}
	goto b
X:
	if F == 0 {
		goto c
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c4
	bF = Fn10003(m, b+400)
	a = m.M
	if bF != 0 {
		goto b
	}
	goto c
q:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dc
	Fn10157(m, b+3088, b+352, 268424, 3607656)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = de
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if bJ == 0 {
		goto A
	}
	ad = 0
	ea = *(*float64)(unsafe.Add(a, uint32(l2)))
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if df == 7 {
		goto ae
	}
	e = ad
af:
	if e == 0 {
		q = ad
		goto ag
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	q = bK
ag:
	if q == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[9])))
	if int32(uint32(C)>>16) != q {
		goto t
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	bL = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ae = c + bL
	af = C & 65535
	ag = 3
	ah = af << (uint(ag) % 32)
	eb = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(ae+ah+C&65528)+8)) = eb
	*(*uint8)(unsafe.Add(a, uint32(ae+af+ah&524224))) = uint8(aM)
	if uint32(base.I32_wrap_i64(aM)) < uint32(ag) {
		goto u
	}
	Fn10056(m, e)
	a = m.M
u:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dl
	goto d
Y:
	if aL == 0 {
		goto d
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c8
	bH = Fn10003(m, b+368)
	a = m.M
	if bH == 0 {
		goto d
	}
	goto q
ae:
	e = base.I32_trunc_sat_f64_u(ea)
	goto af
t:
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dj
	Fn9166(m, b+3088, b+336, 245536, b+320, 3607728, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto u
Z:
	r = base.I32_trunc_sat_f64_u(ec)
	goto aa
r:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dB
	Fn9162(m, b+3088, b+256, 308560, 3607944)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto ac
s:
	am = 0
	ee = *(*float64)(unsafe.Add(a, uint32(l2)))
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dI == 7 {
		goto ah
	}
	t = am
ai:
	if t == 0 {
		u = am
		goto aj
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bV
aj:
	if u == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[10])))
	if int32(uint32(E)>>16) != u {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	an = c + bW
	ao = E & 65535
	ap = ao << 3
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dJ
	ef = *(*float64)(unsafe.Add(a, uint32(an+ap+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ef
w:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dP
	Fn9901(m, b+3088, b+160, b+144, b+128)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
ad:
	if aN == 0 {
		goto b
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dH
	bU = Fn10003(m, b+192)
	a = m.M
	if bU == 0 {
		goto b
	}
	goto s
ah:
	t = base.I32_trunc_sat_f64_u(ee)
	goto ai
v:
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dL
	Fn9162(m, b+3088, b+176, 304832, 3608016)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a1, b, a2, a3, a4, a5, L, c, e, a6, f, v, a7, N, O, P int32
	var a8, a9, ba, bb, Q, g, bc, h, w, bd, R, S, T, be, bf, U int32
	var i, bg, j, x, bh, V, W, X, bi, bj, bk, bl, bm, bn, bo, bp int32
	var Y, k, bq, l, y, br, Z, aa, ab, bs, ac, n, bt, o, z, bu int32
	var ad, ae, af, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, ag, p int32
	var bG, q, A, bH, ah, ai, aj, bI, bJ, bK, bL, ak, r, bM, s, B int32
	var bN, al, am, an, bO, bP, bQ, bR, ao, t, bS, u, C, bT, ap, aq int32
	var ar, bU, bV, bW int32
	var d, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, as, at, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, D, E, au, av, cj, ck, cl int64
	var cm, cn, co, cp, cq, F, G, aw, ax, cr, cs, ay, az, ct, cu, aA int64
	var cv, cw, aB, aC, cx, cy, aD, cz, cA, aE, aF, cB, cC, cD, cE, aG int64
	var aH, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aI, aJ, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd, de, aK, aL, df, dg, dh, di, dj, dk, dl int64
	var dm, H, I, aM, aN, dn, do, aO, dp, dq, aP, aQ, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, aR, aS, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, J, K, aT, aU, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, aV, aW, aX, aY, d1, d2, d3, d4, d5, d6 float64
	var aZ, a0, d7, d8, d9, ea float64
	a1 = m.G0
	b = a1 - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1264) {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a2-(b+1264)) < 131073 {
		goto f
	}
	Fn8678(m, b+1264)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 0 {
		goto q
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b0
	Fn9166(m, b+1248, b+880, 124360, b+864, 3147720, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b2
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dV = *(*float64)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b3 == 7 {
		goto r
	}
	e = L
s:
	if e == 0 {
		f = L
		goto t
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a6
t:
	if f == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[11])))
	if int32(uint32(v)>>16) != f {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	N = c + a7
	O = v & 65535
	P = O << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b4
	dW = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dW
u:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = as
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b8
	Fn9881(m, b+1216, b+832, b+816)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if ba == 0 {
		goto v
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cc
	Fn9166(m, b+1200, b+800, 111736, b+784, 3147864, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ce
	Q = 0
	dX = *(*float64)(unsafe.Add(a, uint32(l1)))
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cf == 7 {
		goto w
	}
	g = Q
x:
	if g == 0 {
		h = Q
		goto y
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bc
y:
	if h == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[12])))
	if int32(uint32(w)>>16) != h {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	R = c + bd
	S = w & 65535
	T = S << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cg
	dY = *(*float64)(unsafe.Add(a, uint32(R+T+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dY
z:
	D = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = D
	au = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = au
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = E
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = au
	Fn9870(m, b+1104, b+752, b+736, b+720)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cm
	U = 0
	dZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cn == 7 {
		goto A
	}
	i = U
B:
	if i == 0 {
		j = U
		goto C
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bg
C:
	if j == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[13])))
	if int32(uint32(x)>>16) != j {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	V = c + bh
	W = x & 65535
	X = W << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = co
	d0 = *(*float64)(unsafe.Add(a, uint32(V+X+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = d0
D:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = F
	aw = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aw
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = G
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aw
	Fn9870(m, b+1104, b+688, b+672, b+656)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ay
	az = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = az
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = az
	Fn9906(m, b+1056, b+640, b+624)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(aA+-1) {
		goto E
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) != 1 {
		goto b
	}
c:
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aE
	aF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aF
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aF
	Fn9166(m, b+1104, b+544, 139872, b+528, 3148080, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cE
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aG
	aH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aH
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	Fn9166(m, b+1104, b+512, 128088, b+496, 3148152, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cK
	Y = 0
	d1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cL == 7 {
		goto F
	}
	k = Y
G:
	if k == 0 {
		l = Y
		goto H
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bq
H:
	if l == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[14])))
	if int32(uint32(y)>>16) != l {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Z = c + br
	aa = y & 65535
	ab = aa << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cM
	d2 = *(*float64)(unsafe.Add(a, uint32(Z+ab+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = d2
I:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aI
	ac = 0
	d3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cP == 7 {
		goto J
	}
	n = ac
K:
	if n == 0 {
		o = ac
		goto L
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bt
L:
	if o == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[15])))
	if int32(uint32(z)>>16) != o {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ad = c + bu
	ae = z & 65535
	af = ae << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cQ
	d4 = *(*float64)(unsafe.Add(a, uint32(ad+af+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = d4
M:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cW
	Fn10157(m, b+1168, b+448, 128032, 3148368)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cY
	Fn10157(m, b+1152, b+432, 128016, 3148440)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c1
	Fn9870(m, b+1136, b+416, b+400, b+384)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c7
	Fn9870(m, b+1120, b+368, b+352, b+336)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if bA == 0 {
		goto N
	}
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = de
	Fn9166(m, b+1104, b+320, 3152, b+304, 3148512, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
O:
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dM
	ao = 0
	d9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dN == 7 {
		goto P
	}
	t = ao
Q:
	if t == 0 {
		u = ao
		goto R
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bS
R:
	if u == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[16])))
	if int32(uint32(C)>>16) != u {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ap = c + bT
	aq = C & 65535
	ar = aq << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dO
	ea = *(*float64)(unsafe.Add(a, uint32(ap+ar+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ea
m:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = K
	aT = 4681842556860891136
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		m.G0 = b + 3312
		return
	}
a:
	return
S:
	Fn10017(m, 42, 96824)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aK
	aL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aL
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	Fn9166(m, b+1104, b+288, 139872, b+272, 3148584, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = di
	ag = 0
	d5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dj == 7 {
		goto T
	}
	p = ag
U:
	if p == 0 {
		q = ag
		goto V
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bG
V:
	if q == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[17])))
	if int32(uint32(A)>>16) != q {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ah = c + bH
	ai = A & 65535
	aj = ai << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dk
	d6 = *(*float64)(unsafe.Add(a, uint32(ah+aj+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = d6
W:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = H
	aM = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aM
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dn
	Fn9870(m, b+944, b+240, b+224, b+208)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(aO+-1) {
		goto X
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto o
	}
e:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dw
	ak = 0
	d7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dx == 7 {
		goto Y
	}
	r = ak
Z:
	if r == 0 {
		s = ak
		goto aa
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bM
aa:
	if s == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[18])))
	if int32(uint32(B)>>16) != s {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	al = c + bN
	am = B & 65535
	an = am << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dy
	d8 = *(*float64)(unsafe.Add(a, uint32(al+an+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = d8
ab:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	dB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dC
	Fn9881(m, b+1104, b+128, b+112)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dE
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if bQ == 0 {
		goto S
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
	Fn9166(m, b+1104, b+96, 3152, b+80, 3148872, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dK
	goto O
N:
	Fn10017(m, 42, 96824)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	e = base.I32_trunc_sat_f64_u(dV)
	goto s
g:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b6
	Fn9162(m, b+1104, b+848, 278664, 3147792)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto u
w:
	g = base.I32_trunc_sat_f64_u(dX)
	goto x
h:
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ci
	Fn9162(m, b+1104, b+768, 268080, 3147936)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto z
A:
	i = base.I32_trunc_sat_f64_u(dZ)
	goto B
i:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cq
	Fn9162(m, b+1104, b+704, 268080, 3148008)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto D
b:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aB
	aC = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aC
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aB
	Fn9906(m, b+1024, b+592, b+576)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(aD+-1) {
		goto ac
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto c
	}
	goto d
E:
	if aA == 0 {
		goto b
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cw
	bl = Fn10003(m, b+608)
	a = m.M
	if bl != 0 {
		goto c
	}
	goto b
ac:
	if aD == 0 {
		goto d
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cA
	bn = Fn10003(m, b+560)
	a = m.M
	if bn == 0 {
		goto d
	}
	goto c
F:
	k = base.I32_trunc_sat_f64_u(d1)
	goto G
j:
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cO
	Fn9162(m, b+1104, b+480, 278768, 3148224)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto I
J:
	n = base.I32_trunc_sat_f64_u(d3)
	goto K
k:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cS
	Fn9162(m, b+1104, b+464, 269176, 3148296)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto M
T:
	p = base.I32_trunc_sat_f64_u(d5)
	goto U
n:
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dm
	Fn9162(m, b+1104, b+256, 264544, 3148656)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto W
o:
	aP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aP
	aQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aQ
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dr
	Fn9166(m, b+1104, b+176, 128088, b+160, 3148728, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = du
	goto e
X:
	if aO == 0 {
		goto e
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dq
	bK = Fn10003(m, b+192)
	a = m.M
	if bK == 0 {
		goto e
	}
	goto o
Y:
	r = base.I32_trunc_sat_f64_u(d7)
	goto Z
p:
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dA
	Fn9162(m, b+1104, b+144, 277016, 3148800)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ab
P:
	t = base.I32_trunc_sat_f64_u(d9)
	goto Q
l:
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	Fn9162(m, b+1104, b+64, 245008, 3148944)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bq, b, br, bs, bt, bu, bv, bw, ac, bx, by, ad, bz, d, ae, f int32
	var bA, g, E, bB, af, ag, ah, bC, bD, ai, h, bE, i, F, bF, aj int32
	var ak, al, bG, bH, c, am, j, bI, k, G, bJ, an, ao, ap, bK, bL int32
	var aq, l, bM, n, H, bN, ar, as, at, bO, bP, bQ, au, o, bR, p int32
	var I, bS, av, aw, ax, bT, bU, ay, q, bV, r, J, bW, az, aA, aB int32
	var bX, bY, aC, s, bZ, t, K, b0, aD, aE, aF, b1, b2, aG, u, b3 int32
	var v, L, b4, aH, aI, aJ, b5, b6, aK, w, b7, x, N, b8, aL, aM int32
	var aN, b9, ca, aO, y, cb, z, O, cc, aP, aQ, aR, cd, ce, aS, A int32
	var cf, B, P, cg, aT, aU, aV, ch, ci, aW, C, cj, D, Q, ck, aX int32
	var aY, aZ, cl, cm, cn, co int32
	var e, a0, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int64
	var R, cD, cE, cF, cG, cH, cI, cJ, cK, cL, a1, a2, a3, a4, cM, cN int64
	var cO, cP, cQ, cR, a5, a6, cS, cT, cU, cV, cW, cX, cY, cZ, S, T int64
	var a7, a8, c0, c1, c2, c3, c4, c5, a9, ba, c6, c7, c8, c9, da, db int64
	var dc, dd, de, df, U, V, bb, bc, dg, dh, di, dj, dk, dl, bd, be int64
	var dm, dn, do, dp, dq, dr, ds, dt, W, X, du, dv, dw, dx, dy, dz int64
	var dA, dB, bf, bg, dC, dD, dE, dF, dG, dH, dI, dJ, Y, Z, bh, bi int64
	var dK, dL, dM, dN, dO, dP, bj, bk, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var aa, ab, dY, dZ, d0, d1, d2, d3, d4, d5, bl, bm, d6, d7, d8, d9 int64
	var bn int64
	var ea, bo, bp, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en float64
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey float64
	bq = m.G0
	b = bq - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(br-(b+944)) < 131073 {
		goto c
	}
	Fn8678(m, b+944)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a0 == e {
		goto d
	}
	if a0 != 7 {
		goto r
	}
	ea = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ea) == 0 {
		goto d
	}
r:
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cq
	Fn10157(m, b+912, b+752, 111736, 3855696)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cu
	Fn10157(m, b+880, b+736, 176264, 3855768)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cy
	Fn10157(m, b+848, b+720, 148536, 3855840)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cC
	Fn10157(m, b+832, b+704, 176320, 3855912)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = R
	cD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cD
	if 1 < uint64(R+-1) {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		d = ac
		goto e
	}
	c = ac
b:
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cV
	am = 0
	ef = *(*float64)(unsafe.Add(a, uint32(l2)))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cW == 7 {
		goto t
	}
	j = am
u:
	if j == 0 {
		k = am
		goto v
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bI
v:
	if k == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[19])))
	if int32(uint32(G)>>16) != k {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	an = c + bJ
	ao = G & 65535
	ap = ao << 3
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cX
	eg = *(*float64)(unsafe.Add(a, uint32(an+ap+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = eg
w:
	S = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	a7 = 4683249381988630528
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = T
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
	Fn9870(m, b+832, b+544, b+528, b+512)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aq = 0
	eh = *(*float64)(unsafe.Add(a, uint32(l2)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c2 == 7 {
		goto x
	}
	l = aq
y:
	if l == 0 {
		n = aq
		goto z
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bM
z:
	if n == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[20])))
	if int32(uint32(H)>>16) != n {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ar = c + bN
	as = H & 65535
	at = as << 3
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c3
	ei = *(*float64)(unsafe.Add(a, uint32(ar+at+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ei
A:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c7
	Fn9881(m, b+832, b+480, b+464)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c9
	bQ = Fn10129(m, b+448, 97528, 4)
	a = m.M
	if bQ == 0 {
		goto B
	}
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = db
	au = 0
	ej = *(*float64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dc == 7 {
		goto C
	}
	o = au
D:
	if o == 0 {
		p = au
		goto E
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bR
E:
	if p == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[21])))
	if int32(uint32(I)>>16) != p {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	av = c + bS
	aw = I & 65535
	ax = aw << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dd
	ek = *(*float64)(unsafe.Add(a, uint32(av+ax+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ek
F:
	U = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = U
	bb = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	Fn9870(m, b+832, b+416, b+400, b+384)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ay = 0
	el = *(*float64)(unsafe.Add(a, uint32(l2)))
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if di == 7 {
		goto G
	}
	q = ay
H:
	if q == 0 {
		r = ay
		goto I
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bV
I:
	if r == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[22])))
	if int32(uint32(J)>>16) != r {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	az = c + bW
	aA = J & 65535
	aB = aA << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dj
	em = *(*float64)(unsafe.Add(a, uint32(az+aB+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = em
J:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dn
	Fn9881(m, b+832, b+352, b+336)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
B:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dp
	aC = 0
	en = *(*float64)(unsafe.Add(a, uint32(l2)))
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dq == 7 {
		goto K
	}
	s = aC
L:
	if s == 0 {
		t = aC
		goto M
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bZ
M:
	if t == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[23])))
	if int32(uint32(K)>>16) != t {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aD = c + b0
	aE = K & 65535
	aF = aE << 3
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dr
	eo = *(*float64)(unsafe.Add(a, uint32(aD+aF+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = eo
N:
	W = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dx
	Fn9870(m, b+832, b+304, b+288, b+272)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aG = 0
	ep = *(*float64)(unsafe.Add(a, uint32(l2)))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dy == 7 {
		goto O
	}
	u = aG
P:
	if u == 0 {
		v = aG
		goto Q
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = b3
Q:
	if v == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[24])))
	if int32(uint32(L)>>16) != v {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aH = c + b4
	aI = L & 65535
	aJ = aI << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dz
	eq = *(*float64)(unsafe.Add(a, uint32(aH+aJ+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = eq
R:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dD
	Fn9881(m, b+832, b+240, b+224)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dF
	aK = 0
	er = *(*float64)(unsafe.Add(a, uint32(l2)))
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dG == 7 {
		goto S
	}
	w = aK
T:
	if w == 0 {
		x = aK
		goto U
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = b7
U:
	if x == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[25])))
	if int32(uint32(N)>>16) != x {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aL = c + b8
	aM = N & 65535
	aN = aM << 3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dH
	es = *(*float64)(unsafe.Add(a, uint32(aL+aN+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = es
V:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	bh = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bh
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	Fn9870(m, b+832, b+192, b+176, b+160)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aO = 0
	et = *(*float64)(unsafe.Add(a, uint32(l2)))
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dM == 7 {
		goto W
	}
	y = aO
X:
	if y == 0 {
		z = aO
		goto Y
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cb
Y:
	if z == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[26])))
	if int32(uint32(O)>>16) != z {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aP = c + cc
	aQ = O & 65535
	aR = aQ << 3
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dN
	eu = *(*float64)(unsafe.Add(a, uint32(aP+aR+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = eu
Z:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dR
	Fn9881(m, b+832, b+128, b+112)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dT
	aS = 0
	ev = *(*float64)(unsafe.Add(a, uint32(l2)))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dU == 7 {
		goto aa
	}
	A = aS
ab:
	if A == 0 {
		B = aS
		goto ac
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cf
ac:
	if B == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[27])))
	if int32(uint32(P)>>16) != B {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aT = c + cg
	aU = P & 65535
	aV = aU << 3
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dV
	ew = *(*float64)(unsafe.Add(a, uint32(aT+aV+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ew
ad:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d1
	Fn9870(m, b+832, b+80, b+64, b+48)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aW = 0
	ex = *(*float64)(unsafe.Add(a, uint32(l2)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d2 == 7 {
		goto ae
	}
	C = aW
af:
	if C == 0 {
		D = aW
		goto ag
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cj
ag:
	if D == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[28])))
	if int32(uint32(Q)>>16) != D {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	aX = c + ck
	aY = Q & 65535
	aZ = aY << 3
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d3
	ey = *(*float64)(unsafe.Add(a, uint32(aX+aZ+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ey
ah:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d7
	Fn9881(m, b+832, b+16, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cn == 0 {
		goto ai
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d9
aj:
	m.G0 = b + 2992
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cH
	ae = 0
	eb = *(*float64)(unsafe.Add(a, uint32(l2)))
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cI == 7 {
		goto ak
	}
	f = ae
al:
	if f == 0 {
		g = ae
		goto am
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = bA
am:
	if g == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[29])))
	if int32(uint32(E)>>16) != g {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	af = d + bB
	ag = E & 65535
	ah = ag << 3
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cJ
	ec = *(*float64)(unsafe.Add(a, uint32(af+ah+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ec
an:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a2
	a3 = 4683248282477002752
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a1
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cM
	Fn9870(m, b+832, b+656, b+640, b+624)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ai = 0
	ed = *(*float64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cO == 7 {
		goto ao
	}
	h = ai
ap:
	if h == 0 {
		i = ai
		goto aq
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = bE
aq:
	if i == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[30])))
	if int32(uint32(F)>>16) != i {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	aj = d + bF
	ak = F & 65535
	al = ak << 3
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cP
	ee = *(*float64)(unsafe.Add(a, uint32(aj+al+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ee
ar:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a5
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cT
	Fn9881(m, b+832, b+592, b+576)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c = d
	goto b
s:
	if R == 0 {
		bx = *(*int32)(unsafe.Add(a, _consts[0]))
		c = bx
		goto b
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cF
	by = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = Fn10003(m, b+688)
	a = m.M
	if bz == by {
		c = ad
		goto b
	}
	d = ad
	goto e
ak:
	f = base.I32_trunc_sat_f64_u(eb)
	goto al
p:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cL
	Fn9162(m, b+832, b+672, 444072, 3855984)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto an
ao:
	h = base.I32_trunc_sat_f64_u(ed)
	goto ap
q:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cR
	Fn9162(m, b+832, b+608, 444040, 3856056)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ar
t:
	j = base.I32_trunc_sat_f64_u(ef)
	goto u
f:
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cZ
	Fn9162(m, b+832, b+560, 444072, 3856128)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto w
x:
	l = base.I32_trunc_sat_f64_u(eh)
	goto y
g:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c5
	Fn9162(m, b+832, b+496, 444040, 3856200)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto A
C:
	o = base.I32_trunc_sat_f64_u(ej)
	goto D
h:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = df
	Fn9162(m, b+832, b+432, 444072, 3856272)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto F
G:
	q = base.I32_trunc_sat_f64_u(el)
	goto H
i:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dl
	Fn9162(m, b+832, b+368, 444040, 3856344)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto J
K:
	s = base.I32_trunc_sat_f64_u(en)
	goto L
j:
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dt
	Fn9162(m, b+832, b+320, 443768, 3856416)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto N
O:
	u = base.I32_trunc_sat_f64_u(ep)
	goto P
k:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dB
	Fn9162(m, b+832, b+256, 444040, 3856488)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto R
S:
	w = base.I32_trunc_sat_f64_u(er)
	goto T
l:
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dJ
	Fn9162(m, b+832, b+208, 444056, 3856560)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto V
W:
	y = base.I32_trunc_sat_f64_u(et)
	goto X
m:
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dP
	Fn9162(m, b+832, b+144, 444040, 3856632)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto Z
aa:
	A = base.I32_trunc_sat_f64_u(ev)
	goto ab
n:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	Fn9162(m, b+832, b+96, 443768, 3856704)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto ad
ae:
	C = base.I32_trunc_sat_f64_u(ex)
	goto af
o:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d5
	Fn9162(m, b+832, b+32, 268064, 3856776)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto ah
ai:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto aj
}
func Fn1935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aG, b, aH, aI, aJ, E, aK, aL, F, aM, f, G, k, aN, l, t int32
	var aO, H, I, J, aP, aQ, K, n, aR, o, u, aS, L, N, O, aT int32
	var aU, aV, aW, aX, d, v, aY, aZ, a0, a1, a2, P, p, a3, q, w int32
	var a4, Q, R, S, a5, a6, T, U, g, V, x, a7, a8, a9, W, ba int32
	var bb, bc, bd, be, bf, X, Y, r, bg, s, y, bh, Z, aa, ab, bi int32
	var bj, ac, bk, bl, ad, ae, h, af, z, bm, bn, bo, ag, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by int32
	var c, ah, bz, bA, bB, bC, bD, bE, ai, aj, A, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var ak, b0, b1, b2, b3, al, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, am, cn, i, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, an, ao, cE, ap int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, aq, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, ar, cY, cZ, c0, j, c1, B, as, c2, c3, C, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, dp, dq, dr, at, ds, au, av, aw, ax, dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, ay int64
	var az, aA, dJ, dK, dL, dM, dN, aB, aC, e, dO, dP, dQ, dR, dS, dT float64
	var aD, aE, dU, dV, dW, dX, dY, aF, dZ, D, d0 float64
	aG = m.G0
	b = aG - 3248
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aH-(b+1200)) < 131073 {
		goto i
	}
	Fn8678(m, b+1200)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aJ != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 4607182418800017408
x:
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ah+-1) {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*float64)(unsafe.Add(a, uint32(l5)))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		f = E
		goto j
	}
	d = E
b:
	v = d + l1
	e = float64(0)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = e
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b3
	Fn10157(m, b+944, b+656, 135176, 3222528)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = al
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b4
	if base.I32_wrap_i64(al) != 72 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aZ = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dO))))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aZ)
B:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if b7 != 1 {
		goto k
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if b8 != 1 {
		goto k
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_lt(dP, dQ) != 0 {
		goto l
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(l1)
	at = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	d0 = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = at
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ds
	Fn10157(m, b+944, b+592, 376, 3222960)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = au
	Fn8763(m, b+864, b+576)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aw
	ax = 4688553426081021952
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	dt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dw
	Fn9218(m, b+1136, b+560, b+544, b+528)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dI
	Fn9924(m, b+944, b+512, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
m:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	m.G0 = b + 3248
	return
a:
	return
n:
	Fn10017(m, 42, 97192)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = 0
	dJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bB == 7 {
		goto D
	}
	k = G
E:
	if k == 0 {
		l = G
		goto F
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(f+k)+6)))
	l = aN
F:
	if l == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+l<<2&28)+uint32(_consts[31])))
	if int32(uint32(t)>>16) != l {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+k)+12))
	H = f + aO
	I = t & 65535
	J = I << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bC
	dK = *(*float64)(unsafe.Add(a, uint32(H+J+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dK
G:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ai
	Fn10157(m, b+1168, b+800, 263016, 3222312)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = A
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bF
	if A == 0 {
		goto n
	}
	if A != 7 {
		goto H
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(dL) == 0 {
		goto n
	}
H:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bH
	K = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto I
	}
	n = K
J:
	if n == 0 {
		o = K
		goto K
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(f+n)+6)))
	o = aR
K:
	if o == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(f+o<<2&28)+uint32(_consts[32])))
	if int32(uint32(u)>>16) != o {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+n)+12))
	L = f + aS
	N = u & 65535
	O = N << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bJ
	dN = *(*float64)(unsafe.Add(a, uint32(L+O+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dN
L:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bP
	Fn10157(m, b+1104, b+768, 128016, 3222456)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bS
	Fn9870(m, b+1088, b+752, b+736, b+720)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bZ
	Fn9889(m, b+928, b+704, b+688)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(ak+-1) {
		goto M
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		d = f
		goto b
	}
	goto m
y:
	if ah == 0 {
		aK = *(*int32)(unsafe.Add(a, _consts[0]))
		d = aK
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bA
	aL = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = Fn10003(m, b+832)
	a = m.M
	if aM == aL {
		d = F
		goto b
	}
	f = F
	goto j
D:
	k = base.I32_trunc_sat_f64_u(dJ)
	goto E
o:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bE
	Fn9162(m, b+944, b+816, 245536, 3222240)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto G
I:
	n = base.I32_trunc_sat_f64_u(dM)
	goto J
p:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bL
	Fn9162(m, b+944, b+784, 262328, 3222384)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto L
M:
	if ak == 0 {
		d = f
		goto b
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b1
	aX = Fn10003(m, b+672)
	a = m.M
	if aX != 0 {
		goto m
	}
	d = f
	goto b
A:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b6
	Fn9872(m, b+1152, b+640)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto B
l:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ce
	P = 0
	dR = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto N
	}
	p = P
O:
	if p == 0 {
		q = P
		goto P
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = a3
P:
	if q == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+3222600+q<<2&28)))
	if int32(uint32(w)>>16) != q {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	Q = d + a4
	R = w & 65535
	S = R << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cg
	dS = *(*float64)(unsafe.Add(a, uint32(Q+S+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dS
Q:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cm
	Fn10157(m, b+944, b+400, 135176, 3222672)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = am
	cn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = e
	T = base.I32_wrap_i64(am)
	if T != 72 {
		goto R
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto r
	}
	g = base.I32_trunc_sat_f64_u(e)
S:
	if 2147483646 < uint32(g) {
		goto s
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto s
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	V = base.I32_trunc_sat_f64_u(dT)
	x = d + V
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(a7) <= uint32(g) {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(a8) <= uint32(g) {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+a9+g<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i
e:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ao
	cE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cE
	if base.I32_wrap_i64(ao) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(V)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	cF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cF
	Fn9424(m, b+1056, b+288, g)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
U:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cH
f:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cK
	Fn9870(m, b+896, b+272, b+256, b+240)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(aq+-1) {
		goto V
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aE = float64(0)
	X = base.F64_gt(aD, aE) | base.F64_lt(aD, aE) ^ 1
W:
	if X != 0 {
		goto g
	}
	if base.F64_gt(e, float64(0)) == 0 {
		goto g
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cR
	Y = 0
	dU = *(*float64)(unsafe.Add(a, uint32(l2)))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cS == 7 {
		goto X
	}
	r = Y
Y:
	if r == 0 {
		s = Y
		goto Z
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = bg
Z:
	if s == 0 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+3222744+s<<2&28)))
	if int32(uint32(y)>>16) != s {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	Z = d + bh
	aa = y & 65535
	ab = aa << 3
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cT
	dV = *(*float64)(unsafe.Add(a, uint32(Z+ab+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dV
aa:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cX
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = d + bj
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+944)))
	dW = *(*float64)(unsafe.Add(a, uint32(ac)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cY
	Fn10157(m, b+1008, b+192, 275872, 3222816)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c0
	Fn10157(m, b+992, b+176, 135176, 3222888)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if ad != 72 {
		goto ab
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(e)
ac:
	if 2147483646 < uint32(h) {
		goto v
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto v
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+992))
	af = base.I32_trunc_sat_f64_u(dX)
	z = d + af
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bm) <= uint32(h) {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bn) <= uint32(h) {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bo+h<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto ad
	}
	C = 1
	D = base.F64_reinterpret_i64(j)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = D
h:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dr
	Fn9876(m, b+944, b+48, b+32, b+16, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
g:
	e = base.F64_add(e, float64(1))
	goto z
k:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cc
	a1 = Fn10149(m, b+624, b+608)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != -1 {
		goto C
	}
	goto l
N:
	p = base.I32_trunc_sat_f64_u(dR)
	goto O
q:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	Fn9162(m, b+944, b+416, 280464, 3222600)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto Q
d:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = an
	goto e
R:
	if T&-129 != 67 {
		goto ae
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cv
	Fn9060(m, b+944, b+352, b+336)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cx
	goto f
r:
	if base.F64_gt(e, float64(0)) != 0 {
		goto af
	}
	U = 0
ag:
	g = U
	goto S
af:
	U = -1
	goto ag
s:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cr
	Fn9878(m, b+1072, b+320, b+304)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto f
T:
	if i&4398046511104 != 0 {
		W = b + 944
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
ae:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cB
	Fn9878(m, b+944, b+384, b+368)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cD
	goto f
V:
	if aq == 0 {
		goto g
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cP
	bf = Fn10003(m, b+224)
	a = m.M
	X = base.B2i32(bf == 0)
	goto W
X:
	r = base.I32_trunc_sat_f64_u(dU)
	goto Y
t:
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cV
	Fn9162(m, b+944, b+208, 245448, 3222744)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto aa
ab:
	if ad&-129 != 67 {
		goto ah
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = db
	Fn9060(m, b+944, b+128, b+112)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dd
	goto h
u:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ai
	}
	ae = 0
aj:
	h = ae
	goto ac
ai:
	ae = -1
	goto aj
v:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c7
	Fn9878(m, b+960, b+96, b+80)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto h
c:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(af)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	Fn9424(m, b+944, b+64, h)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	C = c3
	D = dZ
	goto w
ad:
	if j&4398046511104 == 0 {
		goto ak
	}
	ag = b + 944
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	dY = *(*float64)(unsafe.Add(a, uint32(b)+944))
	B = c1
	aF = dY
al:
	if base.I32_wrap_i64(B) != 0 {
		C = B
		D = aF
		goto w
	}
	goto c
ak:
	B = int64(uint64(j)>>43) & 255
	aF = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto al
ah:
	de = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	Fn9878(m, b+944, b+160, b+144)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dj
	goto h
}
func Fn3138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var af, a, ag, ah, ai, aj, ak, f, al, am, an, ao, ap, aq, n, ar int32
	var as, o, at, p, au, av, aw, ax, ay, g, az, aA, aB, q, aC, aD int32
	var r, aE, s, aF, aG, h, aH, aI, aJ, aK, aL, aM, aN, aO, i, aP int32
	var aQ, aR, aS int32
	var c, aT, aU, aV, aW, t, u, v, aX, w, x, aY, aZ, a0, a1, a2 int64
	var a3, y, a4, a5, z, A, a6, a7, a8, a9, ba, j, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, B, bQ, bR, bS, bT, C, bU, D, E, bV, bW int64
	var bX, bY, bZ, b0, F, G, b1, b2, H, b3, b4, b5, b6, b7, b8, I int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu, J, cv, cw, K, cx, cy, L, cz, cA, N int64
	var cB, cC, cD, cE, cF, cG, cH, O, cI, cJ, cK, cL, k, cM, cN, cO int64
	var d, P, Q, cP, cQ, cR, cS, cT, cU, cV, cW, R, cX, S, T, cY int64
	var cZ, c0, c1, c2, c3, U, V, c4, c5, c6, c7, c8, c9, W, da, db int64
	var dc, dd, de, df int64
	var dg, dh, di, X, Y, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, Z float64
	var aa, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, ab, ac, l float64
	var ad, ae, e, dF, dG, dH, dI, dJ float64
	af = m.G0
	a = af - 3456
	m.G0 = a
	if 33030144 <= uint32(a+1408) {
		goto i
	}
	ag = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ag-(a+1408)) < 131073 {
		goto i
	}
	Fn8678(m, a+1408)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	aT = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aU
	Fn10157(m, a+1376, a+928, 587320, 4516656)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aW
	Fn10157(m, a+1360, a+912, 150880, 4516728)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = t
	Fn10157(m, a+1088, a+896, 584912, 4516800)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = v
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aX
	f = base.I32_wrap_i64(v)
	if f < 6 {
		goto d
	}
	dg = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dg) == 0) != 0 {
		goto d
	}
	if f|128 == 195 {
		goto d
	}
	w = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = x
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = x
	Fn9293(m, a+1088, a+880, a+864)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = a1
C:
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = y
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a5
	z = 4683494023325810688
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = y
	Fn9233(m, a+1344, a+848, a+832)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if a6 != 1 {
		goto j
	}
	if A != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = 1
	dh = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	di = *(*float64)(unsafe.Add(b, uint32(l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = base.F64_add(dh, di)
D:
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = j
	bb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bb
	if 1 < uint64(j+-1) {
		goto E
	}
	X = *(*float64)(unsafe.Add(b, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto k
	}
b:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	if bI != 1 {
		goto l
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if bJ != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 1
	dr = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	ds = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_add(dr, ds)
F:
	B = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if 1 < uint64(B+-1) {
		goto G
	}
	Z = *(*float64)(unsafe.Add(b, uint32(l3)))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto m
	}
n:
	O = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(O+-1) {
		goto H
	}
	ab = *(*float64)(unsafe.Add(b, uint32(l2)))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto o
	}
c:
	e = float64(46576)
e:
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = e
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d
	P = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = P
	Q = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = P
	Fn9233(m, a+1088, a+160, a+144)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cQ
p:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if cR != 1 {
		goto q
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if cS != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 1
	dF = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	dG = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_add(dF, dG)
f:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c3
I:
	U = 4683493473569996800
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = V
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = V
	Fn9233(m, a+1088, a+64, a+48)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c9
	Fn10157(m, a+1088, a+32, 584920, 4517376)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = W
	da = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if db != 1 {
		goto r
	}
	if W != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	dI = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	dJ = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(dI, dJ)
s:
	m.G0 = a + 3456
	return
a:
	return
d:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = a3
	goto C
j:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ba
	Fn9558(m, a+1328, a+816, a+800)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto D
k:
	be = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bf
	Fn10157(m, a+1296, a+768, 584920, 4516872)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if bg != 1 {
		goto t
	}
	bh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if bh != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 1
	dj = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	dk = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_add(dj, dk)
	n = 1
J:
	bn = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bo
	Fn10157(m, a+1264, a+720, 585360, 4516944)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if n == 0 {
		goto u
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if bp != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = 1
	dl = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	dm = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_add(dl, dm)
	o = 1
K:
	if o == 0 {
		goto v
	}
	bv = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if bv != 1 {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = 1
	dn = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	do = *(*float64)(unsafe.Add(b, uint32(l5)))
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = base.F64_add(dn, do)
	p = 1
L:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bC
	Fn10157(m, a+1216, a+640, 584912, 4517016)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if p == 0 {
		goto w
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	if bD != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 1
	dp = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	dq = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_add(dp, dq)
	goto b
E:
	if j == 0 {
		goto b
	}
	bc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bd
	ao = Fn10003(m, a+784)
	b = m.M
	if ao == 0 {
		goto b
	}
	goto k
t:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bl
	Fn9558(m, a+1280, a+752, a+736)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	n = base.B2i32(bm == 1)
	goto J
u:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bt
	Fn9558(m, a+1248, a+704, a+688)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	o = base.B2i32(bu == 1)
	goto K
v:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bz
	Fn9558(m, a+1232, a+672, a+656)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	p = base.B2i32(bA == 1)
	goto L
w:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bH
	Fn9558(m, a+1312, a+624, a+608)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
l:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bN
	Fn9558(m, a+1088, a+592, a+576)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bP
	goto F
m:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bT
	Fn10157(m, a+1088, a+544, 584920, 4517088)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = C
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bU
	g = base.I32_wrap_i64(C)
	if g < 6 {
		goto g
	}
	dt = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dt) == 0) != 0 {
		goto g
	}
	if g|128 == 195 {
		goto g
	}
	D = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = E
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = E
	Fn9293(m, a+1088, a+528, a+512)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bY
M:
	F = 4683493473569996800
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = F
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = G
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = b2
	Fn9233(m, a+1088, a+496, a+480)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = H
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = b3
	if H != 1 {
		goto x
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if b4 != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = 1
	du = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	dv = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = base.F64_add(du, dv)
	q = 1
N:
	ca = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cb
	Fn10157(m, a+1200, a+432, 585360, 4517160)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if q == 0 {
		goto y
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if cc != 1 {
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = 1
	dw = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	dx = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_add(dw, dx)
	r = 1
O:
	if r == 0 {
		goto z
	}
	ci = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if ci != 1 {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = 1
	dy = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	dz = *(*float64)(unsafe.Add(b, uint32(l5)))
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = base.F64_add(dy, dz)
	s = 1
P:
	co = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cp
	Fn10157(m, a+1152, a+352, 584912, 4517232)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if s == 0 {
		goto A
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if cq != 1 {
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = 1
	dA = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	dB = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_add(dA, dB)
h:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cy
Q:
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = L
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cA
	N = 4689171351615832064
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = L
	Fn9233(m, a+1104, a+272, a+256)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if cB != 1 {
		goto B
	}
	if A != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 1
	dD = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	dE = *(*float64)(unsafe.Add(b, uint32(l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_add(dD, dE)
	goto p
G:
	if B == 0 {
		goto n
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bR
	ax = Fn10003(m, a+560)
	b = m.M
	if ax == 0 {
		goto n
	}
	goto m
g:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = b0
	goto M
x:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = b8
	Fn9558(m, a+1088, a+464, a+448)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = I
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = b9
	q = base.B2i32(I == 1)
	goto N
y:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cg
	Fn9558(m, a+1184, a+416, a+400)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	r = base.B2i32(ch == 1)
	goto O
z:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cm
	Fn9558(m, a+1168, a+384, a+368)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	s = base.B2i32(cn == 1)
	goto P
A:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cu
	Fn9558(m, a+1136, a+336, a+320)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+1144))
	if h < 6 {
		goto h
	}
	dC = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dC) == 0) != 0 {
		goto h
	}
	if h|128 == 195 {
		goto h
	}
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = J
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cw
	K = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = J
	Fn9293(m, a+1120, a+304, a+288)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto Q
B:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cF
	Fn9558(m, a+1088, a+240, a+224)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cH
	goto p
o:
	cK = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cL
	Fn10157(m, a+1088, a+192, 56584, 4517304)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = k
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cM
	if 1 < uint64(k+-1) {
		goto R
	}
	l = float64(0)
	ad = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	if base.F64_gt(ad, l)|base.F64_lt(ad, l) == 1 {
		goto c
	}
	e = l
	goto e
H:
	if O == 0 {
		goto c
	}
	cI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cJ
	aK = Fn10003(m, a+208)
	b = m.M
	if aK == 0 {
		goto c
	}
	goto o
R:
	ae = float64(0)
	if k == 0 {
		e = ae
		goto e
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cO
	aM = Fn10003(m, a+176)
	b = m.M
	if aM == 0 {
		e = ae
		goto e
	}
	goto c
q:
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cW
	Fn9558(m, a+1088, a+128, a+112)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = R
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cX
	i = base.I32_wrap_i64(R)
	if i < 6 {
		goto f
	}
	dH = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dH) == 0) != 0 {
		goto f
	}
	if i|128 == 195 {
		goto f
	}
	S = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = T
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = T
	Fn9293(m, a+1088, a+96, a+80)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c1
	goto I
r:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a))) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = df
	Fn9558(m, l0, a+16, a)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn3704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, j, e, ao, ap, aq, ar, as, at, au, av, aw, q int32
	var d, ax, r, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, k, o, s, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, l, p, t, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var c, u, bn, bo, bp, v, bq, w, br, bs, bt, bu, bv, bw, bx, x int64
	var y, f, z, by, bz, A, g, B, C, D, h, E, F, G, i, H int64
	var I, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, J, bL, bM, bN int64
	var K, L, N, bO, bP, bQ, bR, bS, bT, bU, O, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, P, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, Q, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, R, S, cC, cD, T, U, V, W int64
	var cE, cF, X, Y, cG, cH, cI, cJ, cK, cL, Z, cM, aa, ab, cN, cO int64
	var cP, cQ, cR, cS, ac, ad, ae, af, cT, cU, ag, ah, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, ai int64
	var dh, n, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, aj, ak float64
	al = m.G0
	b = al - 3600
	m.G0 = b
	if 33030144 <= uint32(b+1552) {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(am-(b+1552)) < 131073 {
		goto d
	}
	Fn8678(m, b+1552)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	c = 0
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	e = j + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	dh = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = u
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bp
	Fn9900(m, b+1536, b+1024, b+1008)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = v
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bq
	n = base.F64_convert_i32_u(l1)
	if base.I32_wrap_i64(v) != 0 {
		goto e
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.I32_trunc_sat_f64_u(di) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = n
	w = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	dj = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	br = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	Fn10157(m, b+1472, b+400, 316048, 4977312)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	Fn10157(m, b+1456, b+384, 663560, 4977384)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	Fn10157(m, b+1424, b+368, 621704, 4977456)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = x
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = y
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	by = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bz
	Fn8869(m, b+1392, b+352, b+336, b+320)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = A
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g
	C = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	Fn9121(m, b+1376, b+304, b+288, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = D
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h
	F = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	Fn8869(m, b+1360, b+256, b+240, b+224)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = G
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = i
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i
	I = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	Fn8869(m, b+1344, b+208, b+192, b+176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	Fn10157(m, b+1328, b+160, 128032, 4977528)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bD
	q = 8
	Fn9120(m, b+1296, q)
	a = m.M
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	d = j + base.I32_trunc_sat_f64_u(dk)
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = dl
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bE)
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = dm
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bF)
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = dn
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bG)
	do = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = do
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bH)
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = dp
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bI)
	ax = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(ax)
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = dq
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(bJ)
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = dr
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(bK)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	if r != 0 {
		goto h
	}
	ay = Fn10115(m, 663592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(ay)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	Fn9394(m, b+1072, b+144, 2420304, b+128)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	K = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = n
	N = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ds = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn9901(m, b+1072, b+112, b+96, b+80)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
j:
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bd == 0 {
		goto k
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c6
	Fn9166(m, b+1520, b+64, 268120, b+48, 4981128, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = da
	Fn10157(m, b+1072, b+32, 244576, 4981200)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dc
	bg = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if bg == 0 {
		goto l
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dg
	Fn9166(m, b+1072, b+16, 621704, b, 4981272, 1)
	a = m.M
	bh = m.ExcPending
	if bh == 0 {
		ai = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
		*(*int64)(unsafe.Add(a, uint32(l0))) = ai
		m.G0 = b + 3600
		return
	}
a:
	return
l:
	Fn10017(m, 42, 96824)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bS
	Fn10157(m, b+1504, b+992, 244576, 4977600)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bU
	Fn10157(m, b+1488, b+976, 128016, 4977672)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	O = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if O != 1 {
		goto p
	}
	if base.F64_eq(aj, float64(0)) != 0 {
		goto f
	}
g:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b8
	Fn10157(m, b+1472, b+960, 621704, 4978032)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ca
	Fn10157(m, b+1456, b+944, 128016, 4978104)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	P = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if P != 1 {
		goto q
	}
	if base.F64_ne(ak, float64(0)) != 0 {
		goto b
	}
c:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cB
	Fn10157(m, b+1072, b+672, 244576, 4978608)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = R
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cD
	Fn10157(m, b+1072, b+656, 244576, 4978680)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	Fn10157(m, b+1072, b+640, 128040, 4978752)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = V
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cF
	Fn10157(m, b+1072, b+624, 621704, 4978824)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = X
	Fn10157(m, b+1072, b+608, 128040, 4978896)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cH
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	l = Fn10049(m, a1, 72)
	a = m.M
	p = j + l
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l + 16
	t = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cJ
	Fn10109(m, l, t, b+592)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cL
	Fn10109(m, l, 1, b+576)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(l)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cM
	Fn8761(m, b+1072, b+560)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ab
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ab
	Fn3492(m, b+1360, a3, b+544)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if a5 == 0 {
		goto n
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cQ
	Fn9166(m, b+1072, b+528, 128040, b+512, 4978968, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	Fn10157(m, b+1072, b+496, 128032, 4980912)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ae
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cU
	Fn10157(m, b+1072, b+480, 128032, 4980984)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ah
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	Fn3705(m, b+1424, a9, b+464, b+448)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if bb == 0 {
		goto m
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c0
	Fn9166(m, b+1072, b+432, 128032, b+416, 4981056, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c2
	goto j
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(r)
	goto i
f:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bW
	Fn10157(m, b+1472, b+752, 244576, 4977744)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b0
	Fn10157(m, b+1440, b+736, 621704, 4977816)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b2
	Fn10157(m, b+1424, b+720, 128016, 4977888)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if aG == 0 {
		goto r
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b6
	Fn9166(m, b+1408, b+704, 128016, b+688, 4977960, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
p:
	if base.I32_wrap_i64(O) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		goto g
	}
	goto f
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cc
	Fn10157(m, b+1440, b+928, 244576, 4978176)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = n
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cg
	Fn10157(m, b+1392, b+912, 244576, 4978248)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ci
	Fn10157(m, b+1376, b+896, 128016, 4978320)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cm
	Fn10157(m, b+1344, b+880, 621704, 4978392)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = co
	Fn10157(m, b+1328, b+864, 128016, 4978464)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	k = Fn10049(m, aQ, 72)
	a = m.M
	o = j + k
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = k + 16
	s = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cq
	Fn10109(m, k, s, b+848)
	a = m.M
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cs
	Fn10109(m, k, 1, b+832)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(k)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ct
	Fn8762(m, b+1312, b+816)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cv
	Fn3492(m, b+1296, aS, b+800)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if aU == 0 {
		goto o
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cz
	Fn9166(m, b+1072, b+784, 128016, b+768, 4978536, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
q:
	if base.I32_wrap_i64(P) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ak) == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, aG, b, L, x, y, z, A, B, N, aH, aI, aJ, j, n, o int32
	var p, q, aK, aL, aM, aN, aO, O, P, aP, aQ, Q, C, D, r, R int32
	var aR, aS, S, aT, T, aU, U, V, e, d, f, c, g, W, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, X, Y, E, Z, aa, bl, F, bm int32
	var bn, bo, bp, bq, br, G int32
	var H, k, bs, I, ab, bt, h, bu, bv, bw, ac, ad, bx, by, J, ae float64
	var bz, af, ag, bA, s float64
	var i, ah, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ai, bK, bL, K, bM int64
	var t, bN, bO, aj, ak, al, am, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, u, b4, b5, an, ao, ap, aq, b6, b7, b8 int64
	var b9, ar, ca, cb, cc, cd, ce, cf, cg, as, at, au, ch, v, ci, cj int64
	var av, aw, ck, cl, ax, cm, cn, co, cp, ay, az, aA, cq, cr, cs, ct int64
	var cu, cv, cw, cx, aB, cy, cz, w, aC, cA, cB, cC, aD, aE, cD, cE int64
	var cF, cG, cH, cI, aF, cJ, cK, cL int64
	_, _, _, _, _, _ = aO, aQ, aR, aY, a0, a2
	l = 0
	aG = m.G0
	b = aG - 3360
	m.G0 = b
	L = -1
	x = l
	y = l
	z = l
	A = l
	B = l
	H = float64(0)
	N = l
m:
	if L == 1 {
		e = x
		d = y
		f = z
		c = A
		g = B
		h = H
		W = N
		goto g
	}
	if 33030144 <= uint32(b+1264) {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aH-(b+1264)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = H
	Fn8678(m, b+1264)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
h:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i
	k = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aJ + l1
	bs = *(*float64)(unsafe.Add(a, uint32(j)+8))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i
	n = b + 1240
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = n
	o = j + 16
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = o
	p = j + 8
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = j
	q = b + 1256
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ah
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	Fn9881(m, b+1216, b+648, b+632)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = k
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bD
	Fn10157(m, b+1200, b+616, 427520, 4326216)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = k
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bJ
	Fn9870(m, b+1056, b+600, b+584, b+568)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(ai+-1) {
		goto n
	}
	I = float64(0)
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_gt(ab, I)|base.F64_lt(ab, I) == 1 {
		s = I
		goto b
	}
i:
	aO = 0
	O = *(*int32)(unsafe.Add(a, _consts[35]))
	P = O + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = P
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = K
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1048))
	*(*float64)(unsafe.Add(a, uint32(b)+1192)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = K
	aP = *(*int32)(unsafe.Add(a, _consts[36]))
	if O < aP {
		T = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = k
	aQ = 0
	Q = *(*int32)(unsafe.Add(a, _consts[35]))
	C = *(*int32)(unsafe.Add(a, _consts[36]))
	if Q <= C {
		R = C
		goto o
	}
	D = C
p:
	if D != 0 {
		goto q
	}
	r = 8
r:
	if r < Q {
		D = r
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = r
	R = r
o:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[37]))
	S = Fn8674(m, aS, R*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[37])) = S
	if S != 0 {
		goto s
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 3360
	return
c:
	s = float64(0)
	goto b
d:
	s = base.F64_convert_i32_u(G)
	goto b
t:
	G = base.B2i32(bj == 0)
	goto d
a:
	bk = int32(m.ExcTag)
	cL = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bk == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
g:
	if W != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = h
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(d))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	bu = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = t
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	Fn9881(m, b+1024, b+488, b+472)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ak
	Fn10157(m, b+992, b+456, 318752, 4326288)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	Fn9870(m, b+976, b+440, b+424, b+408)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = aZ + -1
	bv = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+1192)) = bv
	bT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bU&4294967167 == 67 {
		goto x
	}
	s = float64(1)
	goto b
n:
	if ai == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = k
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bL
	aN = Fn10003(m, b+552)
	a = m.M
	if aN != 0 {
		goto c
	}
	goto i
j:
	aU = *(*int32)(unsafe.Add(a, _consts[37]))
	U = aU + T*164 + -164
	V = b + 668
	if V == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	e = o
	d = n
	f = p
	c = j
	g = q
	h = k
	W = 0
	goto g
s:
	aT = *(*int32)(unsafe.Add(a, _consts[35]))
	T = aT
	goto j
q:
	r = D << 1
	goto r
y:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(d))) = b3
	bw = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	Fn9881(m, b+960, b+392, b+376)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	Fn10157(m, b+928, b+360, 468040, 4326432)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b9
	Fn9870(m, b+912, b+344, b+328, b+312)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(ar+-1) {
		goto z
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ch
	bx = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	Fn9881(m, b+832, b+264, b+248)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	Fn10157(m, b+800, b+232, 468616, 4326504)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cl
	by = *(*float64)(unsafe.Add(a, uint32(b)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = by
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ax
	if ax&4294967167 != 67 {
		goto A
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cn
B:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4683494023325810688
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	Fn10143(m, b+1136, 3, b+736)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	Fn9876(m, b+720, b+200, b+184, b+168, b+152)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(aB+-1) {
		goto C
	}
	J = float64(0)
	ae = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(ae, J)|base.F64_lt(ae, J) != 1 {
		goto f
	}
	s = J
	goto b
w:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	bV = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bV
	a2 = 8
	bW = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bY
	Fn10157(m, b+1248, b+536, 125304, 4326360)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b0
	a4 = Fn10129(m, b+520, 427320, 20)
	a = m.M
	if a4 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b2
	Fn10015(m, b+504)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cc&4294967167 != 67 {
		goto D
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ce
E:
	as = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 4683509416488599552
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	Fn10143(m, l4, 3, b+848)
	a = m.M
	goto e
z:
	if ar == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	ca = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cb
	a9 = Fn10003(m, b+296)
	a = m.M
	if a9 == 0 {
		goto e
	}
	goto k
D:
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	cf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	Fn9072(m, b+896, b+280)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto E
A:
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	co = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cp
	Fn9072(m, b+784, b+216)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto B
f:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aC
	bz = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	Fn9881(m, b+1104, b+120, b+104)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	Fn10157(m, b+1088, b+88, 468616, 4326576)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aD
	aE = 4691997783693983744
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cI
	Fn9876(m, b+688, b+72, b+56, b+40, b+24)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aF+-1) {
		goto F
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ag = float64(0)
	G = base.F64_gt(af, ag) | base.F64_lt(af, ag) ^ 1
	goto d
C:
	if aB == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	cy = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cz
	bf = Fn10003(m, b+136)
	a = m.M
	if bf != 0 {
		goto c
	}
	goto f
F:
	if base.B2i32(aF == 0) != 0 {
		G = 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = h
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cK
	bj = Fn10003(m, b+8)
	a = m.M
	goto t
u:
	X = int32(cL)
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(X+4)))
	E = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = b + 668
	aa = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aa == 0 {
		goto l
	}
	if Z == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if bl == Z {
		goto G
	}
	F = 0
H:
	if F != 0 {
		bA = *(*float64)(unsafe.Add(a, uint32(b)+3352))
		bm = *(*int32)(unsafe.Add(a, uint32(b)+3348))
		bn = *(*int32)(unsafe.Add(a, uint32(b)+3344))
		bo = *(*int32)(unsafe.Add(a, uint32(b)+3340))
		bp = *(*int32)(unsafe.Add(a, uint32(b)+3336))
		bq = *(*int32)(unsafe.Add(a, uint32(b)+3332))
		L = F
		x = bp
		y = bq
		z = bo
		A = bn
		B = bm
		H = bA
		N = Y
		goto m
	}
	Fn66(m, E, Y)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	F = aa
	goto H
}
func Fn5481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aP, b, aQ, aR, aS, e, g, aT, p, aU, q, x, aV, F, G, H int32
	var aW, l, r, aX, f, I, aY, aZ, a0, a1, a2, a3, a4, J, s, a5 int32
	var t, y, a6, K, L, N, a7, O, P, h, Q, z, a8, a9, ba, R int32
	var bb, bc, bd, be, bf, S, T, i, U, A, bg, bh, bi, V, bj, bk int32
	var bl, bm, bn, bo, bp, bq, W, B, br, bs, bt, bu, bv, bw int32
	var c, bx, by, X, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, Y, bR, bS, bT, bU, bV, bW, bX, bY, Z int64
	var aa, ab, ac, bZ, C, ad, ae, af, ag, b0, D, ah, ai, b1, b2, b3 int64
	var b4, b5, b6, aj, b7, j, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, ak, al, co, am, cp, cq, cr, cs, ct, cu int64
	var cv, k, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, an, ao, cO, ap, cP, cQ, cR, cS, cT, aq, ar, u int64
	var as, at, au, av, cU, cV, cW, cX, aw, cY, ax, cZ, ay, az, c0, c1 int64
	var aA, c2, aB, aC, c3, c4, aD, c5, aE, aF, c6, c7, aG, aH, c8, c9 int64
	var da, db, dc, dd, de, df, dg, dh, aI, v, aJ, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, dr, ds int64
	var w, dt, du, dv, dw, dx, dy, aK, aL, n, o, d, dz, dA, dB, dC float64
	var dD, dE, dF, dG, dH, aM, aN, E, aO, dI float64
	aP = m.G0
	b = aP - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aQ-(b+1136)) < 131073 {
		goto n
	}
	Fn8678(m, b+1136)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	w = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = w
	aS = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	g = e + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	dt = *(*float64)(unsafe.Add(a, uint32(g)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = X
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	Fn9164(m, b+960, b+768, b+752)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_ne(du, float64(0)) != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = w
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bD
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bE
	dv = *(*float64)(unsafe.Add(a, uint32(g)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dv
	dw = *(*float64)(unsafe.Add(a, uint32(l3)))
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bF == 7 {
		goto C
	}
	p = 0
D:
	if p == 0 {
		q = aS
		goto E
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(e+p)+6)))
	q = aU
E:
	if q == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+q<<2&28)+uint32(_consts[40])))
	if int32(uint32(x)>>16) != q {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+p)+12))
	F = e + aV
	G = x & 65535
	H = G << 3
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bG
	dx = *(*float64)(unsafe.Add(a, uint32(F+H+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dx
F:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bM
	l = b + 928
	r = b + 720
	aX = m.G0
	f = aX - 48
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I == 6 {
		goto G
	}
	if I != 33 {
		goto H
	}
	bN = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bO
	Fn8721(m, f+32, f+16)
	a = m.M
	bP = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = bQ
	Fn8779(m, l, f)
	a = m.M
q:
	m.G0 = f + 48
	Y = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(Y+-1) {
		goto I
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto r
	}
s:
	Fn10017(m, 42, 243456)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
o:
	d = float64(0)
J:
	J = 0
	dz = *(*float64)(unsafe.Add(a, uint32(l3)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b3 == 7 {
		goto K
	}
	s = J
L:
	if s == 0 {
		t = J
		goto M
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e+s)+6)))
	t = a5
M:
	if t == 0 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+4210656+t<<2&28)))
	if int32(uint32(y)>>16) != t {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+s)+12))
	K = e + a6
	L = y & 65535
	N = L << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b4
	dA = *(*float64)(unsafe.Add(a, uint32(K+N+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dA
N:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aj
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = d
	O = base.I32_wrap_i64(aj)
	if O != 72 {
		goto O
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(d)
P:
	if 2147483646 < uint32(h) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto v
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	Q = base.I32_trunc_sat_f64_u(dB)
	z = e + Q
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(a8) <= uint32(h) {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(a9) <= uint32(h) {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+ba+h<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j
f:
	al = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = al
	co = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = co
	if base.I32_wrap_i64(al) != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(Q)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	cp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cp
	Fn9424(m, b+1072, b+480, h)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
R:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cr
g:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cv
	Fn10157(m, b+1120, b+464, 427440, 4210728)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = d
	S = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if S != 72 {
		goto S
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto w
	}
	i = base.I32_trunc_sat_f64_u(d)
T:
	if 2147483646 < uint32(i) {
		goto x
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto x
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	U = base.I32_trunc_sat_f64_u(dC)
	A = e + U
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bg) <= uint32(i) {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bh) <= uint32(i) {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bi+i<<3)))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = k
i:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ao
	cO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cO
	if base.I32_wrap_i64(ao) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(U)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	cP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cP
	Fn9424(m, b+960, b+352, i)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cR
V:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cT
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	dD = *(*float64)(unsafe.Add(a, uint32(g)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dD
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ar
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = u
	as = 4691786540022497280
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = at
	au = int64(*(*uint8)(unsafe.Add(a, uint32(g)+128)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = d
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	Fn9924(m, b+960, b+336, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aw
	cY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cY
	if base.I32_wrap_i64(aw) != 0 {
		goto d
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(dE) != 0 {
		goto d
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ax
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cZ
	if base.I32_wrap_i64(ax) != 0 {
		goto d
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(dF) != 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bo == 0 {
		goto W
	}
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ay
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 3184
	return
C:
	p = base.I32_trunc_sat_f64_u(dw)
	goto D
p:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bI
	Fn9162(m, b+960, b+736, 149184, 4210512)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = *(*float64)(unsafe.Add(a, uint32(r)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+base.I32_trunc_sat_f64_u(dy))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[41]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(a0)>>4) & 1)
	goto q
H:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto q
r:
	Fn9120(m, b+1024, 8)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bU
	Fn10157(m, b+1008, b+688, 376, 4210584)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bY
	Fn9306(m, b+960, b+672, b+656)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	aa = Z + -1
	if 3 < uint64(aa) {
		goto k
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto X
	}
	ab = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ab) {
		goto Y
	}
	ac = ab
Z:
	C = ac
y:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = C
	o = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	ae = ad + -1
	if 3 < uint64(ae) {
		goto l
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aa
	}
	af = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(af) {
		goto ab
	}
	ag = af
ac:
	D = ag
z:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = D
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ai
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ai
	Fn9895(m, l4, b+640, b+624, b+608, 2, b+912)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto o
I:
	if Y == 0 {
		goto s
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bS
	a1 = Fn10003(m, b+704)
	a = m.M
	if a1 == 0 {
		goto s
	}
	goto r
k:
	C = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto y
X:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto k
	}
ad:
	bZ = Fn9997(m, n)
	a = m.M
	C = bZ
	goto y
Y:
	ac = 9221120237041090560
	goto Z
l:
	D = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto z
aa:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto l
	}
ae:
	b0 = Fn9997(m, o)
	a = m.M
	D = b0
	goto z
ab:
	ag = 9221120237041090560
	goto ac
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	dI = *(*float64)(unsafe.Add(a, uint32(g)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dI
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = v
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	di = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dm
	Fn9876(m, b+1040, b+176, b+160, b+144, b+128)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bv == 0 {
		goto af
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
ag:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bt == 0 {
		goto ah
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dh
	goto b
K:
	s = base.I32_trunc_sat_f64_u(dz)
	goto L
t:
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b6
	Fn9162(m, b+960, b+592, 427440, 4210656)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto N
e:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ak
	goto f
O:
	if O&-129 != 67 {
		goto ai
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cf
	Fn9060(m, b+960, b+544, b+528)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ch
	goto g
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aj
	}
	P = 0
ak:
	h = P
	goto P
aj:
	P = -1
	goto ak
v:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cb
	Fn9878(m, b+1088, b+512, b+496)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto g
Q:
	if j&4398046511104 != 0 {
		R = b + 960
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
ai:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cl
	Fn9878(m, b+960, b+576, b+560)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cn
	goto g
h:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = an
	goto i
S:
	if S&-129 != 67 {
		goto al
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cF
	Fn9060(m, b+960, b+416, b+400)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cH
	goto j
w:
	if base.F64_gt(d, float64(0)) != 0 {
		goto am
	}
	T = 0
an:
	i = T
	goto T
am:
	T = -1
	goto an
x:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cz
	Fn9878(m, b+960, b+384, b+368)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cB
	goto j
U:
	if k&4398046511104 != 0 {
		V = b + 960
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto i
al:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cL
	Fn9878(m, b+960, b+448, b+432)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cN
	goto j
d:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aA
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c2
	if base.I32_wrap_i64(aA) != 0 {
		goto A
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(dG) != 0 {
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bp == 0 {
		goto ao
	}
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aB
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c4
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
A:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aD
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c5
	if base.I32_wrap_i64(aD) != 0 {
		goto B
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(dH) != 0 {
		goto B
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bq == 0 {
		goto ap
	}
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aE
	aF = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
B:
	aM = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+984))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if aH != 1 {
		goto aq
	}
	if aG != 1 {
		goto c
	}
	if base.F64_ne(aM, aN) != 0 {
		goto c
	}
m:
	E = base.F64_add(d, float64(1))
	aO = float64(0)
	if base.F64_gt(E, aO)|base.F64_lt(E, aO) != 0 {
		d = E
		goto J
	}
	goto ag
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto b
aq:
	W = base.I32_wrap_i64(aG)
	B = base.I32_wrap_i64(aH)
	if B&-129 != 67 {
		goto ar
	}
	if W&-129 == 67 {
		goto as
	}
ar:
	if B != W {
		goto c
	}
	if B != 4 {
		goto at
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = db
	br = Fn10146(m, b+240, b+224)
	a = m.M
	if br != 0 {
		goto c
	}
	goto m
at:
	if base.I32_trunc_sat_f64_u(aM) != base.I32_trunc_sat_f64_u(aN) {
		goto c
	}
	goto m
as:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = df
	bs = Fn10130(m, b+208, b+192)
	a = m.M
	if bs != 0 {
		goto m
	}
	goto c
ah:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto b
af:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto b
}
func Fn6192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var at, a, au, av, aw, ax, ay, az, aA, aB, aC, aD, e, C, aE, D int32
	var o, d, E, F, aF, aG, G, aH, p, aI, aJ, aK, H, aL, aM, aN int32
	var g, aO, aP, aQ, aR, aS, aT, n, aU, aV, aW, aX, aY, I, h, J int32
	var q, aZ, a0, a1, K, a2, a3, a4, a5, a6, a7, a8, a9, ba, r, l int32
	var L, bb, bc, bd, be, bf, N, s, bg, bh, bi, bj, bk, bl int32
	var c, bm, bn, O, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, P, Q, bB, R, S, bC, bD, bE, bF, i, bG, bH, bI, bJ, j int64
	var T, U, bK, bL, bM, bN, bO, V, W, bP, X, bQ, t, u, v, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, Y, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, ce, w, cf, cg, ch, ci, cj, k, ck int64
	var x, Z, cl, cm, y, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, z, cH, cI, cJ, cK, cL, cM int64
	var cN, aa, cO, cP, cQ, cR, ab, ac, cS, cT, cU, cV, cW, ad, cX, cY int64
	var cZ, ae, c0, c1, c2, c3, c4, c5, c6, c7, c8, af, ag, c9, da, db int64
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, dv, dw, ah int64
	var ai, dx, dy, aj, ak, dz, dA, dB, dC, f, dD, dE, A, dF, dG, dH float64
	var al, dI, B, am, an, ao, ap, aq, dJ, dK, dL, ar, as float64
	_ = aU
	at = m.G0
	a = at - 3248
	m.G0 = a
	if 33030144 <= uint32(a+1184) {
		goto n
	}
	au = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(au-(a+1184)) < 131073 {
		goto n
	}
	Fn8678(m, a+1184)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	bm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bn
	aw = 0
	ax = *(*int32)(unsafe.Add(b, _consts[7]))
	ay = Fn10113(m, ax+8184, aw)
	b = m.M
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = O
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_convert_i32_u(ay)
	bo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = O
	Fn6175(m, a+1168, a+864, a+848)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(a)+1176))
	switch aA + -11 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = by
	Fn10157(m, a+3232, a+800, 293344, 5200512)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bA
o:
	ai = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	P = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if P != 1 {
		goto A
	}
	if base.F64_ne(ai, float64(0)) != 0 {
		goto f
	}
p:
	ah = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ah
	*(*int64)(unsafe.Add(b, uint32(l0))) = ah
	m.G0 = a + 3248
	return
a:
	return
y:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bu
	Fn8796(m, a+3232, a+832)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bw
	goto o
z:
	br = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bs
	Fn8760(m, a+1152, a+816)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto o
f:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	C = e + l1
B:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = Q
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bB
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = R
	S = Q & 4294967295
	if S == 72 {
		goto C
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bD
	Fn9115(m, a+1136, a+784)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bF
	Fn10116(m, a+768)
	b = m.M
C:
	dx = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	D = base.I32_trunc_sat_f64_u(dx)
	o = e + D
	d = 0
	E = 1
d:
	if S != 72 {
		goto D
	}
	F = *(*int32)(unsafe.Add(b, uint32(o)))
	if F <= d {
		goto g
	}
	if uint32(F) <= uint32(d) {
		goto h
	}
	aF = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(aF) <= uint32(d) {
		goto h
	}
	aG = *(*int32)(unsafe.Add(b, uint32(o)+4))
	i = *(*int64)(unsafe.Add(b, uint32(e+aG+d<<3)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = i
i:
	W = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = W
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bP
	if base.I32_wrap_i64(W) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = base.F64_convert_i32_u(D)
	X = 72
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = X
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bQ
	Fn9424(m, a+1104, a+704, d)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
F:
	g = d + 1
j:
	t = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = t
	Fn10157(m, a+3232, a+688, 682528, 5200584)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = v
	bR = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bR
	if v == 0 {
		goto q
	}
	if v != 7 {
		goto G
	}
	dA = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if base.I32_trunc_sat_f64_u(dA) == 0 {
		goto q
	}
G:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bT
	Fn10157(m, a+3232, a+672, 183536, 5200656)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bU
	dB = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = dB
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bW
	Fn10157(m, a+1040, a+656, 430584, 5200728)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = b0
	Fn10157(m, a+1024, a+640, 593160, 5200800)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = b4
	Fn10157(m, a+3232, a+624, 682312, 5200872)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	dC = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = dC
	Y = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = Y
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	b7 = *(*int64)(unsafe.Add(b, uint32(l3)))
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = b6
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cb
	Fn9876(m, a+1008, a+608, a+592, a+576, a+560)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+1064))
	aU = base.B2i32(n != 72)
	f = float64(0)
H:
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = f
	if n != 72 {
		goto I
	}
	dD = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	aV = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(dD))))
	w = 1
	A = base.F64_convert_i32_u(aV)
J:
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = A
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if cf != 1 {
		goto r
	}
	if w != 1 {
		goto r
	}
	dF = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if base.F64_lt(dF, A) != 0 {
		goto s
	}
K:
	ar = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	af = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	as = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if ag != 1 {
		goto L
	}
	if af != 1 {
		goto b
	}
	if base.F64_eq(ar, as) != 0 {
		d = g
		goto d
	}
b:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dk
	Fn9905(m, a+3232, a+432, a+416)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = do
	Fn9887(m, a+3232, a+400, a+384)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ds
	Fn9905(m, a+3232, a+368, a+352)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dw
	Fn9887(m, a+3232, a+336, a+320)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = g
	E = 0
	goto d
A:
	if base.I32_wrap_i64(P) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(ai) == 0 {
		goto p
	}
	goto f
h:
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = V
	goto i
g:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	if bM != 0 {
		goto M
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	if base.I32_trunc_sat_f64_u(dz) == 0 {
		goto N
	}
M:
	Fn10117(m)
	b = m.M
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bO
	Fn9116(m, a+3232, a+720)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
N:
	if E&1 != 0 {
		goto p
	}
	goto B
D:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bH
	Fn9207(m, a+3232, a+752)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bJ
	dy = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	p = e + base.I32_trunc_sat_f64_u(dy)
	aI = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(aI) < 3 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(aJ) <= 2 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(b, uint32(p)+4))
	j = *(*int64)(unsafe.Add(b, uint32(e+aK)+16))
	if j == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(j) {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = j
l:
	U = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if 1 < uint64(U+-1) {
		goto P
	}
	aj = *(*float64)(unsafe.Add(b, uint32(a)+928))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		g = d
		goto j
	}
	goto g
E:
	if i&4398046511104 != 0 {
		G = a + 3232
		*(*int64)(unsafe.Add(b, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
k:
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = T
	goto l
O:
	if j&4398046511104 != 0 {
		H = a + 928
		*(*int64)(unsafe.Add(b, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto l
P:
	if U == 0 {
		g = d
		goto j
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bL
	aL = Fn10003(m, a+736)
	b = m.M
	if aL == 0 {
		g = d
		goto j
	}
	goto g
q:
	Fn10017(m, 42, 96968)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cd
	Fn9872(m, a+3232, a+544)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	dE = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	w = ce
	A = dE
	goto J
s:
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = f
	if n != 72 {
		goto Q
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto t
	}
	h = base.I32_trunc_sat_f64_u(f)
R:
	if 2147483646 < uint32(h) {
		goto u
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto u
	}
	dG = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	J = base.I32_trunc_sat_f64_u(dG)
	q = e + J
	aZ = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(aZ) <= uint32(h) {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(a0) <= uint32(h) {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(q)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+a1+h<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto S
	}
	y = 1
	B = base.F64_reinterpret_i64(k)
v:
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = B
m:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cG
	Fn10157(m, a+3232, a+192, 128088, 5200944)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = z
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cH
	if 1 < uint64(z+-1) {
		goto T
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto w
	}
c:
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_convert_i32_u(l1)
	ad = int64(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[42]))))
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	dK = *(*float64)(unsafe.Add(b, uint32(C)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = dK
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ad
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cZ
	Fn10157(m, a+3232, a+64, 683096, 5201088)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = dL
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ae
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a))) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c6
	Fn9876(m, a+3232, a+48, a+32, a+16, a)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c8
	f = base.F64_add(f, float64(1))
	goto H
r:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cj
	aX = Fn10149(m, a+528, a+512)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != -1 {
		goto K
	}
	goto s
Q:
	if n&-129 != 67 {
		goto U
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cw
	Fn9060(m, a+3232, a+272, a+256)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cy
	goto m
t:
	if base.F64_gt(f, float64(0)) != 0 {
		goto V
	}
	I = 0
W:
	h = I
	goto R
V:
	I = -1
	goto W
u:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cq
	Fn9878(m, a+3232, a+240, a+224)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cs
	goto m
e:
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_convert_i32_u(J)
	Z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Z
	cl = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cl
	Fn9424(m, a+3232, a+208, h)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	dI = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	y = cm
	B = dI
	goto v
S:
	if k&4398046511104 == 0 {
		goto X
	}
	K = a + 3232
	*(*int64)(unsafe.Add(b, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	ck = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	dH = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	x = ck
	al = dH
Y:
	if base.I32_wrap_i64(x) != 0 {
		y = x
		B = al
		goto v
	}
	goto e
X:
	x = int64(uint64(k)>>43) & 255
	al = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto Y
U:
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cC
	Fn9878(m, a+3232, a+304, a+288)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cE
	goto m
w:
	cK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cN
	Fn9886(m, a+896, a+160, a+144)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+904))
	if 1 < uint64(aa+-1) {
		goto Z
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+896))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto x
	}
	goto c
T:
	if z == 0 {
		goto c
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cJ
	a7 = Fn10003(m, a+176)
	b = m.M
	if a7 == 0 {
		goto c
	}
	goto w
x:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cR
	Fn10157(m, a+3232, a+112, 111688, 5201016)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ab
	aq = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = aq
	r = 2
	Fn9120(m, a+960, r)
	b = m.M
	dJ = *(*float64)(unsafe.Add(b, uint32(a)+960))
	l = e + base.I32_trunc_sat_f64_u(dJ)
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(b, uint32(l)+17)) = uint8(r)
	*(*int64)(unsafe.Add(b, uint32(l)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(l)+24)) = aq
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(r)
	L = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[44])))
	if L != 0 {
		goto aa
	}
	bb = Fn10115(m, 683064)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(bb)
	ac = 72
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ac
	cS = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cU
	Fn9394(m, a+3232, a+96, 2440464, a+80)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
ab:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cW
	goto c
Z:
	if aa == 0 {
		goto c
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cP
	a9 = Fn10003(m, a+128)
	b = m.M
	if a9 == 0 {
		goto c
	}
	goto x
aa:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(L)
	goto ab
L:
	N = base.I32_wrap_i64(af)
	s = base.I32_wrap_i64(ag)
	if s&-129 != 67 {
		goto ac
	}
	if N&-129 == 67 {
		goto ad
	}
ac:
	if s != N {
		goto b
	}
	if s != 4 {
		goto ae
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dc
	bg = Fn10146(m, a+496, a+480)
	b = m.M
	if bg == 0 {
		d = g
		goto d
	}
	goto b
ad:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dg
	bh = Fn10130(m, a+464, a+448)
	b = m.M
	if bh != 0 {
		d = g
		goto d
	}
	goto b
ae:
	if base.I32_trunc_sat_f64_u(ar) == base.I32_trunc_sat_f64_u(as) {
		d = g
		goto d
	}
	goto b
	goto b
}
func Fn6940(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a6, b, a7, a8, G, c, e, a9, f, v, ba, H, I, J, bb, bc int32
	var bd, K, g, be, h, w, bf, L, N, O, bg, bh, bi, P, i, bj int32
	var j, x, bk, Q, R, S, bl, bm, bn, T, k, bo, l, y, bp, U int32
	var V, W, bq, br, X, n, bs, o, z, bt, Y, Z, aa, bu, bv, bw int32
	var ab, p, bx, q, A, by, ac, ad, ae, bz, bA, B, bB, bC, bD, bE int32
	var bF, af, r, bG, s, C, bH, ag, ah, ai, bI, bJ, bK, bL, bM, bN int32
	var aj, bO, bP, bQ, bR, bS, ak, bT, bU, bV, al, t, bW, u, D, bX int32
	var am, an, ao, bY, bZ, b0, b1 int32
	var d, b2, b3, b4, b5, E, F, ap, aq, b6, b7, ar, b8, b9, ca, cb int64
	var cc, cd, as, at, ce, cf, au, cg, ch, ci, cj, ck, cl, av, aw, ax int64
	var cm, cn, co, cp, cq, cr, ay, az, cs, ct, cu, cv, cw, cx, aA, aB int64
	var cy, cz, aC, cA, cB, cC, cD, cE, cF, aD, cG, aE, cH, cI, aF, aG int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aH, cS, cT, aI, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, aJ, c6, aK, aL, c7, c8, aM int64
	var c9, da, aN, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, aO, dq, dr, ds, aP, aQ, dt, du, dv, dw, dx, dy, dz, dA int64
	var aR, aS, aT, dB, dC, aU, dD, dE, dF, dG, dH int64
	var dI, dJ, aV, aW, dK, dL, aX, aY, dM, dN, aZ, a0, dO, dP, dQ, dR float64
	var a1, a2, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, a3, a4, a5 float64
	a6 = m.G0
	b = a6 - 3296
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a7-(b+1248)) < 131073 {
		goto f
	}
	Fn8678(m, b+1248)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	G = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b2 == 7 {
		goto s
	}
	e = G
t:
	if e == 0 {
		f = G
		goto u
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a9
u:
	if f == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[45])))
	if int32(uint32(v)>>16) != f {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	H = c + ba
	I = v & 65535
	J = I << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b3
	dJ = *(*float64)(unsafe.Add(a, uint32(H+J+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dJ
v:
	E = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = E
	ap = 4688576928142065664
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = E
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b6
	Fn9870(m, b+992, b+832, b+816, b+800)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(ar+-1) {
		goto w
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto h
	}
b:
	ak = c + l1
	dZ = *(*float64)(unsafe.Add(a, uint32(ak)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dZ
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dq
	Fn10157(m, b+1216, b+160, 376, 3231816)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ds
	Fn8763(m, b+880, b+144)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aP
	aQ = 4688296827554889728
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	dt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	Fn9218(m, b+1200, b+128, b+112, b+96)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	al = 0
	d0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dx == 7 {
		goto x
	}
	t = al
y:
	if t == 0 {
		u = al
		goto z
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bW
z:
	if u == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[46])))
	if int32(uint32(D)>>16) != u {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	am = c + bX
	an = D & 65535
	ao = an << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dy
	d1 = *(*float64)(unsafe.Add(a, uint32(am+ao+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d1
A:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	Fn10157(m, b+1168, b+64, 263440, 3231960)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(aT+-1) {
		goto B
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto c
	}
C:
	a5 = float64(281408)
D:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = a5
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dF
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
E:
	m.G0 = b + 3296
	return
a:
	return
s:
	e = base.I32_trunc_sat_f64_u(dI)
	goto t
g:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b5
	Fn9162(m, b+1008, b+848, 245184, 3230736)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto v
h:
	K = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ca == 7 {
		goto F
	}
	g = K
G:
	if g == 0 {
		h = K
		goto H
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = be
H:
	if h == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[47])))
	if int32(uint32(w)>>16) != h {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	L = c + bf
	N = w & 65535
	O = N << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cb
	dL = *(*float64)(unsafe.Add(a, uint32(L+O+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dL
I:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = as
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cf
	Fn9881(m, b+960, b+752, b+736)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(au+-1) {
		goto J
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) != 1 {
		goto b
	}
K:
	P = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ci == 7 {
		goto L
	}
	i = P
M:
	if i == 0 {
		j = P
		goto N
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bj
N:
	if j == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[48])))
	if int32(uint32(x)>>16) != j {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Q = c + bk
	R = x & 65535
	S = R << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cj
	dN = *(*float64)(unsafe.Add(a, uint32(Q+S+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dN
O:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = av
	Fn10157(m, b+1184, b+688, 263440, 3230952)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(ax+-1) {
		goto P
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) != 1 {
		goto d
	}
Q:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = da
	Fn10155(m, b+1152, b+656, 245448, 3231024, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	aj = c + bN
	dY = *(*float64)(unsafe.Add(a, uint32(aj)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dY
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aN
	db = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = db
	Fn10157(m, b+1120, b+640, 275672, 3231096)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dd
	Fn10155(m, b+1104, b+624, 245536, 3231168, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = df
	Fn10157(m, b+1088, b+608, 262944, 3231240)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = di
	Fn9876(m, b+944, b+592, b+576, b+560, b+544)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dp
	Fn10015(m, b+528)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if ar == 0 {
		goto b
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b9
	bd = Fn10003(m, b+784)
	a = m.M
	if bd == 0 {
		goto b
	}
	goto h
F:
	g = base.I32_trunc_sat_f64_u(dK)
	goto G
j:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cd
	Fn9162(m, b+1008, b+768, 281352, 3230808)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto I
J:
	if au == 0 {
		goto b
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ch
	bi = Fn10003(m, b+720)
	a = m.M
	if bi == 0 {
		goto b
	}
	goto K
L:
	i = base.I32_trunc_sat_f64_u(dM)
	goto M
k:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cl
	Fn9162(m, b+1008, b+704, 245536, 3230880)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto O
d:
	T = 0
	dO = *(*float64)(unsafe.Add(a, uint32(l2)))
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if co == 7 {
		goto R
	}
	k = T
S:
	if k == 0 {
		l = T
		goto T
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bo
T:
	if l == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[49])))
	if int32(uint32(y)>>16) != l {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	U = c + bp
	V = y & 65535
	W = V << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cp
	dP = *(*float64)(unsafe.Add(a, uint32(U+W+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dP
U:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ct
	Fn9881(m, b+1008, b+496, b+480)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	X = 0
	dQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cu == 7 {
		goto V
	}
	n = X
W:
	if n == 0 {
		o = X
		goto X
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bs
X:
	if o == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[50])))
	if int32(uint32(z)>>16) != o {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Y = c + bt
	Z = z & 65535
	aa = Z << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cv
	dR = *(*float64)(unsafe.Add(a, uint32(Y+aa+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dR
Y:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cz
	Fn9881(m, b+1072, b+448, b+432)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(aC+-1) {
		goto Z
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto n
	}
e:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto E
P:
	if ax == 0 {
		goto d
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cn
	bn = Fn10003(m, b+672)
	a = m.M
	if bn != 0 {
		goto Q
	}
	goto d
R:
	k = base.I32_trunc_sat_f64_u(dO)
	goto S
l:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cr
	Fn9162(m, b+1008, b+512, 281376, 3231312)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto U
V:
	n = base.I32_trunc_sat_f64_u(dQ)
	goto W
m:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cx
	Fn9162(m, b+1008, b+464, 281352, 3231384)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto Y
aa:
	Fn10017(m, 42, 96824)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ab = 0
	dS = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto ac
	}
	p = ab
ad:
	if p == 0 {
		q = ab
		goto ae
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bx
ae:
	if q == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[51])))
	if int32(uint32(A)>>16) != q {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ac = c + by
	ad = A & 65535
	ae = ad << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cD
	dT = *(*float64)(unsafe.Add(a, uint32(ac+ae+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dT
af:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aD
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cG
	if base.I32_wrap_i64(aD) == 0 {
		goto ab
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aE
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cI
	aF = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	Fn8916(m, b+1056, b+384, b+368, 1558171334, 3231528)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	B = base.I32_wrap_i64(aG)
	if B == 58 {
		goto p
	}
	if B == 195 {
		goto p
	}
	if B != 67 {
		goto ag
	}
p:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cM
	Fn9281(m, b+1040, b+352, b+336)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
q:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if bD != 58 {
		goto ah
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aH
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cT
	aI = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cV
	Fn9241(m, b+1024, b+256, b+240, 1558171334, b+224, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
ai:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c1
	af = 0
	dW = *(*float64)(unsafe.Add(a, uint32(l2)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c2 == 7 {
		goto aj
	}
	r = af
ak:
	if r == 0 {
		s = af
		goto al
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bG
al:
	if s == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[52])))
	if int32(uint32(C)>>16) != s {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ag = c + bH
	ah = C & 65535
	ai = ah << 3
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c3
	dX = *(*float64)(unsafe.Add(a, uint32(ag+ai+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dX
am:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aJ
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c6
	if base.I32_wrap_i64(aJ) == 0 {
		goto aa
	}
	aK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aK
	aL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aL
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	Fn9166(m, b+1008, b+192, 263440, b+176, 3231744, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto e
Z:
	if aC == 0 {
		goto e
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cB
	bw = Fn10003(m, b+416)
	a = m.M
	if bw == 0 {
		goto e
	}
	goto n
ac:
	p = base.I32_trunc_sat_f64_u(dS)
	goto ad
o:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cF
	Fn9162(m, b+1008, b+400, 245536, 3231456)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto af
ag:
	if aG != 1 {
		goto an
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if cN == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
		dU = *(*float64)(unsafe.Add(a, uint32(b)+1056))
		dV = *(*float64)(unsafe.Add(a, uint32(b)+1072))
		*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_add(dU, dV)
		goto q
	}
an:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cR
	Fn9558(m, b+1040, b+320, b+304)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto q
ah:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cZ
	Fn9166(m, b+1024, b+288, 125312, b+272, 3231600, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto ai
aj:
	r = base.I32_trunc_sat_f64_u(dW)
	goto ak
r:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	Fn9162(m, b+1008, b+208, 245536, 3231672)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto am
x:
	t = base.I32_trunc_sat_f64_u(d0)
	goto y
i:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dA
	Fn9162(m, b+1008, b+80, 245536, 3231888)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto A
c:
	a5 = float64(265192)
	goto D
B:
	if aT == 0 {
		goto c
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dC
	b0 = Fn10003(m, b+48)
	a = m.M
	if b0 != 0 {
		goto C
	}
	goto c
	goto c
}
func Fn7123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, W, X, h, Y, d, Z, aa, ab, j, ac, ad, ae, af int32
	var k, ag, ah, ai, aj, l, ak, al, am, an, n, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0 int32
	var c, a1, a2, o, a3, a4, p, q, r, a5, a6, s, a7, a8, a9, ba int64
	var t, bb, bc, u, bd, be, bf, bg, v, bh, bi, w, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, x, y, z, by, bz int64
	var bA, bB, bC, A, B, C, bD, bE, D, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, E, F int64
	var i, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, e int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, G, H, I, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, f, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, J, K, L, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, N, dd, de, df, dg, dh, di, dj, dk, dl, O, P int64
	var Q, g, R, S, T, dm, dn, do, dp int64
	var dq, dr, ds, dt float64
	_, _ = aG, aP
	U = m.G0
	b = U - 3776
	m.G0 = b
	if 33030144 <= uint32(b+1664) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+1664)) < 131073 {
		goto d
	}
	Fn8678(m, b+1664)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	c = 0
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
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a2
	Fn10157(m, b+1648, b+1040, 139696, 5442432)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if h|128 != 195 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	d = Y + base.I32_trunc_sat_f64_u(dq)
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	switch Z + -5 {
	case 0:
		goto i
	default:
	case 3:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	}
b:
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dg
	Fn10157(m, b+1584, b+96, 139696, 5453448)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if dh&4294967167 != 67 {
		goto m
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = dj
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 4693594068419084288
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 4681425292198150144
	Fn10143(m, b+1552, 3, b+1056)
	a = m.M
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = g
	R = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	Fn9118(m, b+3760, b+64, b+48, b+32, b+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	Fn10015(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 3776
	return
f:
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c8
	Fn10157(m, b+1584, b+864, 622144, 5453376)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dc
	Fn7125(m, b+3760, l1, b+848, b+832)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
g:
	J = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = 4693603757865304064
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 4691705451039948800
	Fn10143(m, b+1488, 3, b+1104)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c1
	Fn9870(m, b+3760, b+912, b+896, b+880)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto f
n:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cY
	Fn9072(m, b+3760, b+928)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto g
h:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bx
	Fn10157(m, b+1616, b+656, 664648, 5442504)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	Fn10157(m, b+3760, b+640, 111736, 5442576)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = z
	by = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = by
	if z&4294967167 != 67 {
		goto o
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bA
p:
	A = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = 4672774884466622464
	Fn10143(m, b+1600, 3, b+1344)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bE
	Fn10157(m, b+3760, b+608, 594632, 5442648)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = D
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bF
	if base.I32_wrap_i64(D) != 7 {
		goto q
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(dt) == 0 {
		goto r
	}
q:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bJ
	Fn10157(m, b+1568, b+592, 435984, 5442720)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if bK&4294967167 != 67 {
		goto s
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bM
t:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bS
	Fn10157(m, b+1520, b+560, 594632, 5442792)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bU
	Fn1976(m, b+1504, l1, b+544)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if bV&4294967167 != 67 {
		goto u
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bX
v:
	E = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = F
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 0
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = 4691968096880033792
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = i
	Fn10143(m, b+1472, 5, b+1264)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b4
	Fn9870(m, b+3760, b+512, b+496, b+480)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cb
	Fn10157(m, b+3760, b+464, 3152, 5445384)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cd
	aF = *(*int32)(unsafe.Add(a, _consts[7]))
	aG = Fn10113(m, aF+7278, l1)
	a = m.M
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cj
	Fn7124(m, b+3760, b+448, l1, b+432, b+416, b+400, b+384)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cl
	Fn10157(m, b+1584, b+368, 444216, 5445456)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cp
	Fn9881(m, b+3760, b+352, b+336)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
j:
	if h != 195 {
		goto w
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = am
x:
	if n != 116 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = v
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bi
	w = 4693591388359491584
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = v
	ao = Fn10130(m, b+1024, b+1008)
	a = m.M
	if ao == 0 {
		goto b
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bk
	Fn10157(m, b+1616, b+992, 132312, 5446320)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if aq != 7 {
		goto y
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(ds) == 0 {
		goto f
	}
y:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bo
	Fn10157(m, b+1568, b+976, 435984, 5446392)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bq
	Fn10157(m, b+1536, b+960, 132312, 5446464)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bs
	Fn10157(m, b+1520, b+944, 111736, 5446536)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if bt&4294967167 != 67 {
		goto n
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bv
	goto g
l:
	if h != 195 {
		goto z
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	l = ai
A:
	if l != 112 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = t
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bc
	u = 4693593930980130816
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = t
	ak = Fn10130(m, b+816, b+800)
	a = m.M
	if ak == 0 {
		goto b
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bg
	Fn7121(m, b+3760, l1, b+784, b+768)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
i:
	if h != 195 {
		goto B
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	k = ae
C:
	if k != 115 {
		goto b
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = r
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a6
	s = 4688349878990929920
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	ag = Fn10130(m, b+752, b+736)
	a = m.M
	if ag == 0 {
		goto b
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ba
	Fn7120(m, b+3760, l1, b+720, b+704)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
k:
	if h != 195 {
		goto D
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = aa
E:
	if j != 105 {
		goto b
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = o
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a4
	p = 4693956494939389952
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	ac = Fn10130(m, b+688, b+672)
	a = m.M
	if ac == 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto F
	}
	if q != 7 {
		goto h
	}
	dr = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dr) != 0 {
		goto h
	}
F:
	Fn10017(m, 42, 96968)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	j = ab
	goto E
B:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	k = af
	goto C
z:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	l = aj
	goto A
w:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = an
	goto x
o:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bC
	Fn9072(m, b+3760, b+624)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto p
r:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ct
	Fn10157(m, b+1568, b+320, 435984, 5445528)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if cu&4294967167 != 67 {
		goto G
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = cw
H:
	G = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = 4676634170280116224
	Fn10143(m, b+1520, 3, b+1184)
	a = m.M
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cB
	Fn9870(m, b+3760, b+288, b+272, b+256)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cI
	Fn10157(m, b+3760, b+240, 3152, 5445600)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cK
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	aP = Fn10113(m, aO+7278, l1)
	a = m.M
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cQ
	Fn7124(m, b+3760, b+224, l1, b+208, b+192, b+176, b+160)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cS
	Fn10157(m, b+1584, b+144, 444216, 5445672)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cW
	Fn9881(m, b+3760, b+128, b+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
s:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bO
	Fn9072(m, b+3760, b+576)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto t
u:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	Fn9072(m, b+3760, b+528)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto v
G:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cy
	Fn9072(m, b+3760, b+304)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto H
m:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dl
	Fn9072(m, b+3760, b+80)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bb, b, bc, bd, be, c, J, K, bf, bg, bh, bi, bj, L, bk, bl int32
	var bm, bn, N, j, bo, k, E, bp, O, P, Q, bq, br, l, bs, R int32
	var bt, bu, S, n, bv, o, F, bw, T, U, V, bx, p, by, W, bz int32
	var bA, X, q, bB, r, G, bC, Y, Z, aa, bD, s, bE, ab, bF, bG int32
	var ac, t, bH, u, H, bI, ad, ae, af, bJ, v, bK, ag, bL, bM, ah int32
	var w, bN, x, I, bO, ai, aj, ak, bP, bQ, bR, bS, y, bT, al, bU int32
	var bV, am, z, bW, an, bX, A, bY, ao, bZ int32
	var f, ap, B, aq, b0, b1, b2, C, ar, as, at, au, b3, b4, b5, b6 int64
	var D, av, aw, ax, ay, b7, b8, b9, ca, az, cb, cc, cd, ce, cf, aA int64
	var aB, aC, aD, cg, ch, ci, cj, ck, cl, cm, aE, cn, co, cp, cq, cr int64
	var cs, ct, aF, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var aG, aH, d, h, cH, cI, cJ, cK, cL, aI, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, aJ, aK, cU, cV, cW, cX, cY, aL, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, aM, aN, c7, c8, c9, da, db, aO, dc, dd, de, df, dg, dh int64
	var di, dj, aP, aQ, dk, dl, dm, dn, do, aR, dp, dq, dr, ds, dt, du int64
	var aS, aT, dv, dw, dx, dy, aU, aV, dz, dA, dB, dC, dD, dE, dF, aW int64
	var aX, dG, dH, dI, aY, aZ, dJ, dK, dL int64
	var dM, e, a0, dN, a1, dO, a2, dP, dQ, dR, g, i, a3, a4, dS, dT float64
	var a5, a6, dU, dV, a7, a8, dW, dX, a9, ba, dY, dZ float64
	_, _ = br, bS
	bb = m.G0
	b = bb - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bc-(b+1296)) < 131073 {
		goto d
	}
	Fn8678(m, b+1296)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4691196789473148928
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(l1)
	ap = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ap
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	K = c + J
	dM = *(*float64)(unsafe.Add(a, uint32(K)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ap
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(J)
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(K)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aq
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	Fn9870(m, b+1232, b+848, b+832, b+816)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = C
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = C
	as = 4691196926912102400
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = C
	Fn9329(m, b+1216, b+800, b+784)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = at
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b6
	Fn9898(m, b+1200, b+768, b+752, b+736)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = D
	av = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = D
	aw = 4691197064351055872
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	Fn9329(m, b+1184, b+720, b+704)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ax
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ca
	Fn9898(m, l3, b+688, b+672, b+656)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = az
	L = b + 976
	e = float64(0)
b:
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cb&4294967167 != 67 {
		goto p
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cd
q:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aB
	*(*int64)(unsafe.Add(a, uint32(L))) = aB
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = aA
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 0
	Fn10143(m, b+1168, 3, b+960)
	a = m.M
	if base.F64_ge(e, float64(11)) == 0 {
		goto r
	}
	a0 = base.F64_add(e, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = a0
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aD
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if cg != aD {
		goto s
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_add(a0, dN)
c:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cC
	N = 0
	dQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cD == 7 {
		goto t
	}
	j = N
u:
	if j == 0 {
		k = N
		goto v
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bo
v:
	if k == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+3713424+k<<2&28)))
	if int32(uint32(E)>>16) != k {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	O = c + bp
	P = E & 65535
	Q = P << 3
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cE
	dR = *(*float64)(unsafe.Add(a, uint32(O+Q+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dR
w:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aG
	g = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	d = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	h = d & -129
	br = base.B2i32(h != 67)
	if h != 67 {
		goto x
	}
	l = -32
y:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	if bs != base.I32_trunc_sat_f64_u(g) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54]))) = 0
z:
	R = l + 4
	if R != 0 {
		l = R
		goto y
	}
x:
	i = base.F64_add(e, float64(1))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = g
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cJ
	Fn9870(m, b+944, b+512, b+496, b+480)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(aI+-1) {
		goto A
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		e = i
		goto b
	}
f:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cP
	S = 0
	dS = *(*float64)(unsafe.Add(a, uint32(l2)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cQ == 7 {
		goto B
	}
	n = S
C:
	if n == 0 {
		o = S
		goto D
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bv
D:
	if o == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+3713496+o<<2&28)))
	if int32(uint32(F)>>16) != o {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	T = c + bw
	U = F & 65535
	V = U << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cR
	dT = *(*float64)(unsafe.Add(a, uint32(T+V+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dT
E:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aJ
	if h != 67 {
		goto F
	}
	p = -32
G:
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	if by != base.I32_trunc_sat_f64_u(g) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54]))) = 0
H:
	W = p + 4
	if W != 0 {
		p = W
		goto G
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = g
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cW
	Fn9870(m, b+928, b+432, b+416, b+400)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(aL+-1) {
		goto I
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		e = i
		goto b
	}
h:
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c2
	X = 0
	dU = *(*float64)(unsafe.Add(a, uint32(l2)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c3 == 7 {
		goto J
	}
	q = X
K:
	if q == 0 {
		r = X
		goto L
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bB
L:
	if r == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+3713568+r<<2&28)))
	if int32(uint32(G)>>16) != r {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	Y = c + bC
	Z = G & 65535
	aa = Z << 3
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c4
	dV = *(*float64)(unsafe.Add(a, uint32(Y+aa+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dV
M:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aM
	if h != 67 {
		goto N
	}
	s = -32
O:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	if bE != base.I32_trunc_sat_f64_u(g) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54]))) = 0
P:
	ab = s + 4
	if ab != 0 {
		s = ab
		goto O
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = g
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c9
	Fn9870(m, b+912, b+352, b+336, b+320)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(aO+-1) {
		goto Q
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		e = i
		goto b
	}
j:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = df
	ac = 0
	dW = *(*float64)(unsafe.Add(a, uint32(l2)))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dg == 7 {
		goto R
	}
	t = ac
S:
	if t == 0 {
		u = ac
		goto T
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bH
T:
	if u == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+3713640+u<<2&28)))
	if int32(uint32(H)>>16) != u {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ad = c + bI
	ae = H & 65535
	af = ae << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dh
	dX = *(*float64)(unsafe.Add(a, uint32(ad+af+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dX
U:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aP
	if h != 67 {
		goto V
	}
	v = -32
W:
	bK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	if bK != base.I32_trunc_sat_f64_u(g) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54]))) = 0
X:
	ag = v + 4
	if ag != 0 {
		v = ag
		goto W
	}
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = g
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	do = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dm
	Fn9870(m, b+896, b+272, b+256, b+240)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(aR+-1) {
		goto Y
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		e = i
		goto b
	}
l:
	ah = 0
	dY = *(*float64)(unsafe.Add(a, uint32(l2)))
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dr == 7 {
		goto Z
	}
	w = ah
aa:
	if w == 0 {
		x = ah
		goto ab
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bN
ab:
	if x == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[55])))
	if int32(uint32(I)>>16) != x {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	ai = c + bO
	aj = I & 65535
	ak = aj << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ds
	dZ = *(*float64)(unsafe.Add(a, uint32(ai+ak+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dZ
ac:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dw
	Fn9881(m, b+1136, b+192, b+176)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dy
	Fn10157(m, b+1280, b+160, 431216, 3713784)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = base.B2i32(h != 67)
	if h != 67 {
		goto ad
	}
	y = -32
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
	if bT != base.I32_trunc_sat_f64_u(g) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54]))) = 0
af:
	al = y + 4
	if al != 0 {
		y = al
		goto ae
	}
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aU
	aV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aV
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dB
	Fn9873(m, b+1008, b+144, b+128, b+112)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dD
	Fn10157(m, b+1008, b+96, 433496, 3713856)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dF
	if h != 67 {
		goto ag
	}
	am = base.I32_trunc_sat_f64_u(g)
	z = -32
ah:
	bW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	if bW != am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[54]))) = 0
ai:
	an = z + 4
	if an != 0 {
		z = an
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	aW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aW
	aX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dI
	Fn9873(m, b+1008, b+32, b+16, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	A = -32
aj:
	bY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	if bY != am {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[54]))) = 0
ak:
	ao = A + 4
	if ao != 0 {
		A = ao
		goto aj
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 3344
	return
a:
	return
p:
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cf
	Fn9072(m, b+1008, b+640)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto q
r:
	if base.F64_ge(e, float64(9)) == 0 {
		goto al
	}
	a1 = base.F64_add(e, float64(-9))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = a1
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aE
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if cn != aE {
		goto am
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_add(a1, dO)
	goto c
s:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ck
	Fn9559(m, b+1008, b+624, b+608)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cm
	goto c
al:
	if base.F64_ge(e, float64(1)) == 0 {
		goto c
	}
	a2 = base.F64_add(e, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = a2
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aF
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if cu != aF {
		goto an
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_add(a2, dP)
	goto c
am:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cr
	Fn9559(m, b+1008, b+592, b+576)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ct
	goto c
an:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cy
	Fn9559(m, b+1008, b+560, b+544)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cA
	goto c
t:
	j = base.I32_trunc_sat_f64_u(dQ)
	goto u
e:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cG
	Fn9162(m, b+1008, b+528, 433856, 3713424)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto w
A:
	if aI == 0 {
		goto f
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cN
	bu = Fn10003(m, b+464)
	a = m.M
	if bu != 0 {
		e = i
		goto b
	}
	goto f
B:
	n = base.I32_trunc_sat_f64_u(dS)
	goto C
g:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cT
	Fn9162(m, b+1008, b+448, 433872, 3713496)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto E
I:
	if aL == 0 {
		goto h
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c0
	bA = Fn10003(m, b+384)
	a = m.M
	if bA != 0 {
		e = i
		goto b
	}
	goto h
J:
	q = base.I32_trunc_sat_f64_u(dU)
	goto K
i:
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c6
	Fn9162(m, b+1008, b+368, 433888, 3713568)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto M
Q:
	if aO == 0 {
		goto j
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dd
	bG = Fn10003(m, b+304)
	a = m.M
	if bG != 0 {
		e = i
		goto b
	}
	goto j
R:
	t = base.I32_trunc_sat_f64_u(dW)
	goto S
k:
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dj
	Fn9162(m, b+1008, b+288, 433904, 3713640)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto U
Y:
	if aR == 0 {
		goto l
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dq
	bM = Fn10003(m, b+224)
	a = m.M
	if bM != 0 {
		e = i
		goto b
	}
	goto l
Z:
	w = base.I32_trunc_sat_f64_u(dY)
	goto aa
m:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = du
	Fn9162(m, b+1008, b+208, 433024, 3713712)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto ac
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	aY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aY
	aZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	Fn9873(m, b+1008, b+80, b+64, b+48)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn7872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bo, b, bp, bq, S, c, d, br, e, E, bs, T, U, V, bt, bu int32
	var bv, W, f, bw, g, F, bx, X, Y, Z, by, bz, aa, h, bA, i int32
	var G, bB, ab, ac, ad, bC, bD, ae, j, bE, k, H, bF, af, ag, ah int32
	var bG, bH, ai, l, bI, n, I, bJ, aj, ak, al, bK, bL, bM, am, o int32
	var bN, p, J, bO, an, ao, ap, bP, bQ, aq, q, bR, r, K, bS, ar int32
	var as, at, bT, bU, au, s, bV, t, L, bW, av, aw, ax, bX, bY, ay int32
	var u, bZ, v, N, b0, az, aA, aB, b1, b2, b3, aC, w, b4, x, O int32
	var b5, aD, aE, aF, b6, b7, aG, y, b8, z, P, b9, aH, aI, aJ, ca int32
	var cb, aK, A, cc, B, Q, cd, aL, aM, aN, ce, cf, aO, C, cg, D int32
	var R, ch, aP, aQ, aR, ci, cj, ck, cl int32
	var aS, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, aT, aU, cG, cH, cI, cJ, cK, cL, cM, cN, aV int64
	var aW, aX, aY, cO, cP, cQ, cR, cS, cT, aZ, a0, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, a1, a2, c6, c7, c8, c9, da, db, dc int64
	var dd, a3, a4, de, df, dg, dh, di, dj, dk, dl, a5, a6, a7, a8, dm int64
	var dn, do, dp, dq, dr, a9, ba, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, bb, bc, dE, dF, dG, dH, dI, dJ, dK, dL, bd, be, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, bf, bg, bh, bi, dU, dV, dW, dX, dY int64
	var dZ, bj, bk, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, bl, bm, ea int64
	var eb, ec, ed, ee, ef, bn int64
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev float64
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF float64
	bo = m.G0
	b = bo - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bp-(b+912)) < 131073 {
		goto b
	}
	Fn8678(m, b+912)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aS
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cn
	S = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eg = *(*float64)(unsafe.Add(a, uint32(l2)))
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if co == 7 {
		goto p
	}
	d = S
q:
	if d == 0 {
		e = S
		goto r
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = br
r:
	if e == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[56])))
	if int32(uint32(E)>>16) != e {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	T = c + bs
	U = E & 65535
	V = U << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cp
	eh = *(*float64)(unsafe.Add(a, uint32(T+V+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = eh
s:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cv
	Fn10157(m, b+864, b+768, 172760, 3849072)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cy
	Fn9870(m, b+848, b+752, b+736, b+720)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	W = 0
	ei = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto t
	}
	f = W
u:
	if f == 0 {
		g = W
		goto v
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = bw
v:
	if g == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[57])))
	if int32(uint32(F)>>16) != g {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	X = c + bx
	Y = F & 65535
	Z = Y << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cD
	ej = *(*float64)(unsafe.Add(a, uint32(X+Z+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ej
w:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aT
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cH
	Fn9881(m, b+848, b+688, b+672)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cJ
	aa = 0
	ek = *(*float64)(unsafe.Add(a, uint32(l2)))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cK == 7 {
		goto x
	}
	h = aa
y:
	if h == 0 {
		i = aa
		goto z
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bA
z:
	if i == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[58])))
	if int32(uint32(G)>>16) != i {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ab = c + bB
	ac = G & 65535
	ad = ac << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cL
	el = *(*float64)(unsafe.Add(a, uint32(ab+ad+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = el
A:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aW
	aX = 4683247182965374976
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aV
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cO
	Fn9870(m, b+848, b+640, b+624, b+608)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ae = 0
	em = *(*float64)(unsafe.Add(a, uint32(l2)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cQ == 7 {
		goto B
	}
	j = ae
C:
	if j == 0 {
		k = ae
		goto D
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bE
D:
	if k == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[59])))
	if int32(uint32(H)>>16) != k {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	af = c + bF
	ag = H & 65535
	ah = ag << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cR
	en = *(*float64)(unsafe.Add(a, uint32(af+ah+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = en
E:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cV
	Fn9881(m, b+848, b+576, b+560)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cX
	ai = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cY == 7 {
		goto F
	}
	l = ai
G:
	if l == 0 {
		n = ai
		goto H
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bI
H:
	if n == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[60])))
	if int32(uint32(I)>>16) != n {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aj = c + bJ
	ak = I & 65535
	al = ak << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cZ
	ep = *(*float64)(unsafe.Add(a, uint32(aj+al+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ep
I:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c5
	Fn10157(m, b+848, b+528, 172776, 3849432)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a2
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c8
	Fn9870(m, b+848, b+512, b+496, b+480)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	am = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l2)))
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if da == 7 {
		goto J
	}
	o = am
K:
	if o == 0 {
		p = am
		goto L
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bN
L:
	if p == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[61])))
	if int32(uint32(J)>>16) != p {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	an = c + bO
	ao = J & 65535
	ap = ao << 3
	db = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = db
	er = *(*float64)(unsafe.Add(a, uint32(an+ap+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = er
M:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = df
	Fn9881(m, b+848, b+448, b+432)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dh
	aq = 0
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if di == 7 {
		goto N
	}
	q = aq
O:
	if q == 0 {
		r = aq
		goto P
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bR
P:
	if r == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[62])))
	if int32(uint32(K)>>16) != r {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ar = c + bS
	as = K & 65535
	at = as << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dj
	et = *(*float64)(unsafe.Add(a, uint32(ar+at+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = et
Q:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a6
	a7 = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dm
	Fn9870(m, b+848, b+400, b+384, b+368)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	au = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l2)))
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if do == 7 {
		goto R
	}
	s = au
S:
	if s == 0 {
		t = au
		goto T
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bV
T:
	if t == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[63])))
	if int32(uint32(L)>>16) != t {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	av = c + bW
	aw = L & 65535
	ax = aw << 3
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dp
	ev = *(*float64)(unsafe.Add(a, uint32(av+ax+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ev
U:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dt
	Fn9881(m, b+848, b+336, b+320)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dv
	ay = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l2)))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dw == 7 {
		goto V
	}
	u = ay
W:
	if u == 0 {
		v = ay
		goto X
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bZ
X:
	if v == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[64])))
	if int32(uint32(N)>>16) != v {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	az = c + b0
	aA = N & 65535
	aB = aA << 3
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dx
	ex = *(*float64)(unsafe.Add(a, uint32(az+aB+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ex
Y:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dD
	Fn10157(m, b+848, b+288, 172792, 3849792)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bc
	dE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dG
	Fn9870(m, b+848, b+272, b+256, b+240)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aC = 0
	ey = *(*float64)(unsafe.Add(a, uint32(l2)))
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dI == 7 {
		goto Z
	}
	w = aC
aa:
	if w == 0 {
		x = aC
		goto ab
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = b4
ab:
	if x == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[65])))
	if int32(uint32(O)>>16) != x {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aD = c + b5
	aE = O & 65535
	aF = aE << 3
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dJ
	ez = *(*float64)(unsafe.Add(a, uint32(aD+aF+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ez
ac:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dN
	Fn9881(m, b+848, b+208, b+192)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dP
	aG = 0
	eA = *(*float64)(unsafe.Add(a, uint32(l2)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dQ == 7 {
		goto ad
	}
	y = aG
ae:
	if y == 0 {
		z = aG
		goto af
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = b8
af:
	if z == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[66])))
	if int32(uint32(P)>>16) != z {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aH = c + b9
	aI = P & 65535
	aJ = aI << 3
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dR
	eB = *(*float64)(unsafe.Add(a, uint32(aH+aJ+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = eB
ag:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bg
	bh = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bh
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dU
	Fn9870(m, b+848, b+160, b+144, b+128)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aK = 0
	eC = *(*float64)(unsafe.Add(a, uint32(l2)))
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dW == 7 {
		goto ah
	}
	A = aK
ai:
	if A == 0 {
		B = aK
		goto aj
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cc
aj:
	if B == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[67])))
	if int32(uint32(Q)>>16) != B {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aL = c + cd
	aM = Q & 65535
	aN = aM << 3
	dX = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dX
	eD = *(*float64)(unsafe.Add(a, uint32(aL+aN+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = eD
ak:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d1
	Fn9881(m, b+848, b+96, b+80)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aO = 0
	eE = *(*float64)(unsafe.Add(a, uint32(l2)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d2 == 7 {
		goto al
	}
	C = aO
am:
	if C == 0 {
		D = aO
		goto an
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cg
an:
	if D == 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[68])))
	if int32(uint32(R)>>16) != D {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	aP = c + ch
	aQ = R & 65535
	aR = aQ << 3
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d3
	eF = *(*float64)(unsafe.Add(a, uint32(aP+aR+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = eF
ao:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d9
	Fn10157(m, b+848, b+48, 172808, 3850152)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bm
	ea = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ec
	Fn9870(m, b+848, b+32, b+16, b)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cl == 0 {
		goto ap
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ef
aq:
	m.G0 = b + 2960
	return
a:
	return
p:
	d = base.I32_trunc_sat_f64_u(eg)
	goto q
c:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cr
	Fn9162(m, b+848, b+784, 443768, 3849000)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto s
t:
	f = base.I32_trunc_sat_f64_u(ei)
	goto u
d:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cF
	Fn9162(m, b+848, b+704, 444040, 3849144)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto w
x:
	h = base.I32_trunc_sat_f64_u(ek)
	goto y
e:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cN
	Fn9162(m, b+848, b+656, 444072, 3849216)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto A
B:
	j = base.I32_trunc_sat_f64_u(em)
	goto C
f:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cT
	Fn9162(m, b+848, b+592, 444040, 3849288)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto E
F:
	l = base.I32_trunc_sat_f64_u(eo)
	goto G
g:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c1
	Fn9162(m, b+848, b+544, 443768, 3849360)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto I
J:
	o = base.I32_trunc_sat_f64_u(eq)
	goto K
h:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dd
	Fn9162(m, b+848, b+464, 444040, 3849504)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto M
N:
	q = base.I32_trunc_sat_f64_u(es)
	goto O
i:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dl
	Fn9162(m, b+848, b+416, 444056, 3849576)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto Q
R:
	s = base.I32_trunc_sat_f64_u(eu)
	goto S
j:
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dr
	Fn9162(m, b+848, b+352, 444040, 3849648)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto U
V:
	u = base.I32_trunc_sat_f64_u(ew)
	goto W
k:
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dz
	Fn9162(m, b+848, b+304, 443768, 3849720)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto Y
Z:
	w = base.I32_trunc_sat_f64_u(ey)
	goto aa
l:
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dL
	Fn9162(m, b+848, b+224, 444040, 3849864)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ac
ad:
	y = base.I32_trunc_sat_f64_u(eA)
	goto ae
m:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dT
	Fn9162(m, b+848, b+176, 444056, 3849936)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto ag
ah:
	A = base.I32_trunc_sat_f64_u(eC)
	goto ai
n:
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dZ
	Fn9162(m, b+848, b+112, 444040, 3850008)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto ak
al:
	C = base.I32_trunc_sat_f64_u(eE)
	goto am
o:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	Fn9162(m, b+848, b+64, 443768, 3850080)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto ao
ap:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto aq
}
func Fn8084(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ba, b, bb, bc, g, T, c, h, bd, i, C, be, U, V, W, bf int32
	var bg, bh, X, j, bi, k, D, bj, Y, Z, aa, bk, bl, bm, ab, l int32
	var bn, n, E, bo, ac, ad, ae, bp, bq, af, o, br, p, F, bs, ag int32
	var ah, ai, bt, bu, bv, aj, q, bw, r, G, bx, ak, al, am, by, bz int32
	var bA, an, s, bB, t, H, bC, ao, ap, aq, bD, bE, ar, u, bF, v int32
	var I, bG, as, at, au, bH, bI, bJ, bK, bL, bM, av, w, bN, x, J int32
	var bO, aw, ax, ay, bP, bQ, bR, az, y, bS, z, K, bT, aA, aB, aC int32
	var bU, bV, A, B, aD, aE, bW, bX int32
	var d, bY, bZ, b0, b1, aF, aG, aH, aI, b2, b3, b4, b5, b6, b7, aJ int64
	var aK, aL, aM, b8, b9, aN, ca, cb, cc, cd, ce, cf, L, N, aO, aP int64
	var cg, ch, ci, cj, ck, cl, cm, cn, O, P, aQ, aR, co, cp, aS, cq int64
	var cr, cs, ct, cu, cv, cw, cx, Q, R, aT, aU, cy, cz, aV, aW, cA int64
	var cB, cC, cD, cE, cF, aX, aY, cG, cH, cI, cJ, cK, cL, cM, cN, aZ int64
	var a0, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, c7, a1, a2, c8, c9, da, db, dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, a3, a4, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, a5, dG, dH, dI, dJ int64
	var dK int64
	var dL, dM, e, dN, dO, a6, a7, S, dP, dQ, dR, dS, a8, a9, f, dT float64
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 float64
	ba = m.G0
	b = ba - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bb-(b+1184)) < 131073 {
		goto e
	}
	Fn8678(m, b+1184)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	g = 0
	T = Fn10106(m, g, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(T)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T+c))) = g
	dL = *(*float64)(unsafe.Add(a, uint32(l1)))
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bY == 7 {
		goto q
	}
	h = g
r:
	if h == 0 {
		i = g
		goto s
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bd
s:
	if i == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[69])))
	if int32(uint32(C)>>16) != i {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	U = c + be
	V = C & 65535
	W = V << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bZ
	dM = *(*float64)(unsafe.Add(a, uint32(U+W+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dM
t:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aG
	aH = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aF
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b2
	Fn9870(m, b+992, b+816, b+800, b+784)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	e = float64(1)
g:
	X = 0
	dN = *(*float64)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b4 == 7 {
		goto u
	}
	j = X
v:
	if j == 0 {
		k = X
		goto w
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bi
w:
	if k == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+3464448+k<<2&28)))
	if int32(uint32(D)>>16) != k {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	Y = c + bj
	Z = D & 65535
	aa = Z << 3
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b5
	dO = *(*float64)(unsafe.Add(a, uint32(Y+aa+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dO
x:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aL
	aM = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aJ
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b8
	Fn9870(m, b+960, b+752, b+736, b+720)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aN+-1) {
		goto y
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) != 1 {
		goto b
	}
c:
	m.G0 = b + 3232
	return
a:
	return
q:
	h = base.I32_trunc_sat_f64_u(dL)
	goto r
f:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b1
	Fn9162(m, b+992, b+832, 268080, 3464376)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto t
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j = base.I32_trunc_sat_f64_u(dN)
	goto v
h:
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b7
	Fn9162(m, b+992, b+768, 264544, 3464448)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto x
b:
	S = float64(0)
	if base.F64_gt(e, S)|base.F64_lt(e, S) != 0 {
		f = S
		goto d
	}
	ab = 0
	dP = *(*float64)(unsafe.Add(a, uint32(l1)))
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cc == 7 {
		goto A
	}
	l = ab
B:
	if l == 0 {
		n = ab
		goto C
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bn
C:
	if n == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+3464520+n<<2&28)))
	if int32(uint32(E)>>16) != n {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ac = c + bo
	ad = E & 65535
	ae = ad << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cd
	dQ = *(*float64)(unsafe.Add(a, uint32(ac+ae+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dQ
D:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = L
	aO = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = N
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aO
	Fn9870(m, b+992, b+672, b+656, b+640)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cj
	af = 0
	dR = *(*float64)(unsafe.Add(a, uint32(l1)))
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ck == 7 {
		goto E
	}
	o = af
F:
	if o == 0 {
		p = af
		goto G
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = br
G:
	if p == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+3464592+p<<2&28)))
	if int32(uint32(F)>>16) != p {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ag = c + bs
	ah = F & 65535
	ai = ah << 3
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cl
	dS = *(*float64)(unsafe.Add(a, uint32(ag+ai+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dS
H:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	aQ = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = co
	Fn9870(m, b+912, b+608, b+592, b+576)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(aS+-1) {
		goto I
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto c
	}
	f = e
d:
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ct
	aj = 0
	dT = *(*float64)(unsafe.Add(a, uint32(l1)))
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cu == 7 {
		goto J
	}
	q = aj
K:
	if q == 0 {
		r = aj
		goto L
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bw
L:
	if r == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+3464664+r<<2&28)))
	if int32(uint32(G)>>16) != r {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ak = c + bx
	al = G & 65535
	am = al << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cv
	dU = *(*float64)(unsafe.Add(a, uint32(ak+am+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dU
M:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Q
	aT = 4638813169307877376
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cy
	Fn9870(m, b+1104, b+528, b+512, b+496)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aV
	aW = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aW
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aV
	Fn9906(m, b+1088, b+480, b+464)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	an = 0
	dV = *(*float64)(unsafe.Add(a, uint32(l1)))
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cC == 7 {
		goto N
	}
	s = an
O:
	if s == 0 {
		t = an
		goto P
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bB
P:
	if t == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+3464736+t<<2&28)))
	if int32(uint32(H)>>16) != t {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ao = c + bC
	ap = H & 65535
	aq = ap << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cD
	dW = *(*float64)(unsafe.Add(a, uint32(ao+aq+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dW
Q:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aX
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cH
	Fn9881(m, b+1072, b+432, b+416)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cJ
	ar = 0
	dX = *(*float64)(unsafe.Add(a, uint32(l1)))
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cK == 7 {
		goto R
	}
	u = ar
S:
	if u == 0 {
		v = ar
		goto T
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bF
T:
	if v == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+3464808+v<<2&28)))
	if int32(uint32(I)>>16) != v {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	as = c + bG
	at = I & 65535
	au = at << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cL
	dY = *(*float64)(unsafe.Add(a, uint32(as+au+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dY
U:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aZ
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cP
	Fn9881(m, b+1120, b+384, b+368)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if bJ == 0 {
		goto z
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cT
	Fn9166(m, b+1056, b+352, 147544, b+336, 3464880, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cV
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bL = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dZ))+12))
	if bL == 0 {
		goto V
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cZ
	Fn10157(m, b+992, b+320, 111680, 3464952)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c3
	av = 0
	d0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c4 == 7 {
		goto W
	}
	w = av
X:
	if w == 0 {
		x = av
		goto Y
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bN
Y:
	if x == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+3465024+x<<2&28)))
	if int32(uint32(J)>>16) != x {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aw = c + bO
	ax = J & 65535
	ay = ax << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c5
	d1 = *(*float64)(unsafe.Add(a, uint32(aw+ay+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d1
Z:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c8
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dh
	Fn9924(m, b+1008, b+288, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	dl = *(*int64)(unsafe.Add(a, uint32(l0)))
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dk
	Fn9870(m, b+1136, b+192, b+176, b+160)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	e = f
	goto g
y:
	if aN == 0 {
		goto b
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cb
	bm = Fn10003(m, b+704)
	a = m.M
	if bm != 0 {
		goto c
	}
	goto b
A:
	l = base.I32_trunc_sat_f64_u(dP)
	goto B
i:
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cf
	Fn9162(m, b+992, b+688, 268080, 3464520)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto D
E:
	o = base.I32_trunc_sat_f64_u(dR)
	goto F
j:
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cn
	Fn9162(m, b+992, b+624, 264544, 3464592)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto H
I:
	if base.B2i32(aS == 0) != 0 {
		f = e
		goto d
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cr
	bv = Fn10003(m, b+560)
	a = m.M
	if bv != 0 {
		goto c
	}
	f = e
	goto d
J:
	q = base.I32_trunc_sat_f64_u(dT)
	goto K
k:
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cx
	Fn9162(m, b+992, b+544, 267832, 3464664)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto M
N:
	s = base.I32_trunc_sat_f64_u(dV)
	goto O
l:
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cF
	Fn9162(m, b+992, b+448, 244960, 3464736)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto Q
R:
	u = base.I32_trunc_sat_f64_u(dX)
	goto S
m:
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cN
	Fn9162(m, b+992, b+400, 295712, 3464808)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto U
V:
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dp
	az = 0
	d2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dq == 7 {
		goto aa
	}
	y = az
ab:
	if y == 0 {
		z = az
		goto ac
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = bS
ac:
	if z == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+3465096+z<<2&28)))
	if int32(uint32(K)>>16) != z {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aA = c + bT
	aB = K & 65535
	aC = aB << 3
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dr
	d3 = *(*float64)(unsafe.Add(a, uint32(aA+aC+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d3
p:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = du
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	Fn9924(m, b+1040, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	A = Fn10049(m, bh, 72)
	a = m.M
	B = c + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	aD = 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + aD
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dF
	Fn10109(m, A, aE, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(A)
	dG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	dH = *(*int64)(unsafe.Add(a, uint32(l0)))
	dI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dG
	Fn9301(m, b+992, b+aD, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dK
	e = f
	goto g
W:
	w = base.I32_trunc_sat_f64_u(d0)
	goto X
n:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c7
	Fn9162(m, b+992, b+304, 296040, 3465024)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto Z
aa:
	y = base.I32_trunc_sat_f64_u(d2)
	goto ab
o:
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dt
	Fn9162(m, b+992, b+144, 296040, 3465096)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn8923(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, i, j, n, k, l, e, K, L, N, r, O, P, Q, s int32
	var t, R, S, u, v, w, x, y, T, z, A int32
	var U, V, B, C, o, p, D, q, f float64
	var W, c, E, X, Y, d, F, g, G, Z, h, H, I int64
	_, _ = R, S
	J = m.G0
	b = J - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = i + base.I32_trunc_sat_f64_u(U)
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = i + base.I32_trunc_sat_f64_u(V)
	W = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	if base.I64_extend_i32_s(n) != W {
		goto f
	}
	if n < 1 {
		goto k
	}
	l = i
	e = 0
l:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(K) <= uint32(e) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(L) <= uint32(e) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = *(*int64)(unsafe.Add(a, uint32(l+N)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(O) <= uint32(e) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(P) <= uint32(e) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+Q)))
	if d == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(d) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
e:
	g = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	h = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	B = *(*float64)(unsafe.Add(a, uint32(b)+64))
	C = *(*float64)(unsafe.Add(a, uint32(b)+48))
	t = Fn10151(m, b+16, b)
	a = m.M
	if t != 2 {
		z = t
		goto g
	}
	R = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto o
	}
	o = C
p:
	S = base.B2i32(base.I32_wrap_i64(h) == 2)
	if base.I32_wrap_i64(h) == 2 {
		goto q
	}
	p = B
r:
	if base.I32_wrap_i64(g) == 2 {
		goto s
	}
	H = g
t:
	u = base.I32_wrap_i64(H)
	if base.I32_wrap_i64(h) == 2 {
		goto u
	}
	I = h
v:
	v = base.I32_wrap_i64(I)
	if v&-129 != 67 {
		goto h
	}
	if u != 1 {
		goto h
	}
	D = float64(0)
	if base.F64_ne(o, D) != 0 {
		f = D
		goto a
	}
	w = base.I32_trunc_sat_f64_u(p)
	if w != 0 {
		y = w
		goto i
	}
j:
	A = e + 1
	if n != A {
		l = l + 8
		e = A
		goto l
	}
k:
	f = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 80
	return
f:
	f = float64(0)
	goto a
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	goto c
m:
	if c&4398046511104 != 0 {
		r = b + 32
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
d:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	goto e
n:
	if d&4398046511104 != 0 {
		s = b + 32
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto e
g:
	if z == 0 {
		goto f
	}
	goto j
o:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto p
q:
	p = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(B))
	goto r
s:
	H = 1
	goto t
i:
	T = *(*int32)(unsafe.Add(a, uint32(i+y)))
	z = base.B2i32(T == 0)
	goto g
h:
	q = float64(0)
	if v != 1 {
		f = q
		goto a
	}
	if u&-129 != 67 {
		f = q
		goto a
	}
	if base.F64_ne(p, float64(0)) != 0 {
		f = q
		goto a
	}
	x = base.I32_trunc_sat_f64_u(o)
	if x == 0 {
		goto j
	}
	y = x
	goto i
u:
	I = 1
	goto v
}
