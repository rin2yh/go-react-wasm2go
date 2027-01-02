package p171

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p170"
	"unsafe"
)

func Fn474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bA, b, bB, bC, bD, t, c, ad, d, bE, u, L, bF, ae, af, ag int32
	var bG, bH, ah, e, bI, v, N, bJ, ai, aj, ak, bK, bL, al, w, bM int32
	var x, O, bN, am, an, ao, bO, bP, ap, f, bQ, y, P, bR, aq, ar int32
	var as, bS, bT, at, g, bU, z, Q, bV, au, av, aw, bW, bX, ax, h int32
	var bY, A, R, bZ, ay, az, aA, b0, b1, aB, i, b2, B, S, b3, aC int32
	var aD, aE, b4, b5, aF, j, b6, C, T, b7, aG, aH, aI, b8, b9, aJ int32
	var k, ca, D, U, cb, aK, aL, aM, cc, cd, aN, l, ce, E, V, cf int32
	var aO, aP, aQ, cg, ch, aR, n, ci, F, W, cj, aS, aT, aU, ck, cl int32
	var aV, o, cm, G, X, cn, aW, aX, aY, aZ, co, a0, p, cp, H, Y int32
	var cq, a1, a2, a3, a4, cr, a5, q, cs, I, Z, ct, a6, a7, a8, cu int32
	var cv, a9, r, cw, J, aa, cx, ba, bb, bc, cy, cz, bd, s, cA, K int32
	var ab, cB, be, bf, bg, cC, cD, cE, cF int32
	var bh, cG, cH, ac, cI, cJ, cK, cL, bi, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, bj, cW, cX, cY, cZ, c0, bk, c1, c2, c3, c4, c5, bl int64
	var c6, c7, c8, c9, da, bm, db, dc, dd, de, df, bn, dg, dh, di, dj int64
	var dk, bo, dl, dm, dn, do, dp, bp, dq, dr, ds, dt, du, bq, dv, dw int64
	var dx, dy, dz, dA, br, dB, dC, dD, dE, dF, bs, dG, dH, dI, dJ, bt int64
	var dK, dL, dM, dN, dO, bu, dP, dQ, dR, dS, dT, bv, dU, dV, dW, dX int64
	var dY, dZ, d0 int64
	var bw, bx, by, bz, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec float64
	var ed, ee, ef, eg, eh float64
	bA = m.G0
	b = bA - 2624
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bB-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
b:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bh+-1) {
		goto x
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto c
	}
d:
	Fn10017(m, 42, 463448)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	by = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = Fn10106(m, t, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ad))) = t
	if base.I32_wrap_i64(ac) == t {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 72
	bz = base.F64_convert_i32_u(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = by
	if ac == 7 {
		goto z
	}
	d = 0
A:
	if d == 0 {
		u = t
		goto B
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	u = bE
B:
	if u == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[2])))
	if int32(uint32(L)>>16) != u {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ae = c + bF
	af = L & 65535
	ag = af << 3
	*(*float64)(unsafe.Add(a, uint32(ae+ag+L&65528)+8)) = bz
	bG = 72
	*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))) = uint8(bG)
	Fn10056(m, d)
	a = m.M
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	bi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bi
	ah = 0
	d1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cM == bi {
		goto D
	}
	e = ah
E:
	if e == 0 {
		v = ah
		goto F
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	v = bI
F:
	if v == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[3])))
	if int32(uint32(N)>>16) != v {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ai = c + bJ
	aj = N & 65535
	ak = aj << 3
	*(*int64)(unsafe.Add(a, uint32(ai+ak+N&65528)+8)) = 0
	bK = 7
	*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))) = uint8(bK)
	Fn10056(m, e)
	a = m.M
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	al = 0
	d2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cR == 7 {
		goto H
	}
	w = al
I:
	if w == 0 {
		x = al
		goto J
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bM
J:
	if x == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[4])))
	if int32(uint32(O)>>16) != x {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	am = c + bN
	an = O & 65535
	ao = an << 3
	*(*int64)(unsafe.Add(a, uint32(am+ao+O&65528)+8)) = 0
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))) = uint8(bO)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bj
	ap = 0
	d3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cW == bj {
		goto L
	}
	f = ap
M:
	if f == 0 {
		y = ap
		goto N
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	y = bQ
N:
	if y == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[5])))
	if int32(uint32(P)>>16) != y {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	aq = c + bR
	ar = P & 65535
	as = ar << 3
	*(*int64)(unsafe.Add(a, uint32(aq+as+P&65528)+8)) = 0
	bS = 7
	*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))) = uint8(bS)
	Fn10056(m, f)
	a = m.M
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	bk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bk
	at = 0
	d4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c1 == bk {
		goto P
	}
	g = at
Q:
	if g == 0 {
		z = at
		goto R
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	z = bU
R:
	if z == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[6])))
	if int32(uint32(Q)>>16) != z {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	au = c + bV
	av = Q & 65535
	aw = av << 3
	*(*int64)(unsafe.Add(a, uint32(au+aw+Q&65528)+8)) = 0
	bW = 7
	*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))) = uint8(bW)
	Fn10056(m, g)
	a = m.M
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	bl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bl
	ax = 0
	d5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c6 == bl {
		goto T
	}
	h = ax
U:
	if h == 0 {
		A = ax
		goto V
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	A = bY
V:
	if A == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[7])))
	if int32(uint32(R)>>16) != A {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ay = c + bZ
	az = R & 65535
	aA = az << 3
	*(*int64)(unsafe.Add(a, uint32(ay+aA+R&65528)+8)) = 0
	b0 = 7
	*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))) = uint8(b0)
	Fn10056(m, h)
	a = m.M
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	bm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bm
	aB = 0
	d6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if db == bm {
		goto X
	}
	i = aB
Y:
	if i == 0 {
		B = aB
		goto Z
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	B = b2
Z:
	if B == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[8])))
	if int32(uint32(S)>>16) != B {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aC = c + b3
	aD = S & 65535
	aE = aD << 3
	*(*int64)(unsafe.Add(a, uint32(aC+aE+S&65528)+8)) = 0
	b4 = 7
	*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))) = uint8(b4)
	Fn10056(m, i)
	a = m.M
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	bn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bn
	aF = 0
	d7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dg == bn {
		goto ab
	}
	j = aF
ac:
	if j == 0 {
		C = aF
		goto ad
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	C = b6
ad:
	if C == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[9])))
	if int32(uint32(T)>>16) != C {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aG = c + b7
	aH = T & 65535
	aI = aH << 3
	*(*int64)(unsafe.Add(a, uint32(aG+aI+T&65528)+8)) = 0
	b8 = 7
	*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))) = uint8(b8)
	Fn10056(m, j)
	a = m.M
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	bo = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bo
	aJ = 0
	d8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dl == bo {
		goto af
	}
	k = aJ
ag:
	if k == 0 {
		D = aJ
		goto ah
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	D = ca
ah:
	if D == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[10])))
	if int32(uint32(U)>>16) != D {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aK = c + cb
	aL = U & 65535
	aM = aL << 3
	*(*int64)(unsafe.Add(a, uint32(aK+aM+U&65528)+8)) = 0
	cc = 7
	*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))) = uint8(cc)
	Fn10056(m, k)
	a = m.M
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	bp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bp
	aN = 0
	d9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dq == bp {
		goto aj
	}
	l = aN
ak:
	if l == 0 {
		E = aN
		goto al
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	E = ce
al:
	if E == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[11])))
	if int32(uint32(V)>>16) != E {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aO = c + cf
	aP = V & 65535
	aQ = aP << 3
	*(*int64)(unsafe.Add(a, uint32(aO+aQ+V&65528)+8)) = 0
	cg = 7
	*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))) = uint8(cg)
	Fn10056(m, l)
	a = m.M
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	bq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bq
	aR = 0
	ea = *(*float64)(unsafe.Add(a, uint32(l2)))
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dv == bq {
		goto an
	}
	n = aR
ao:
	if n == 0 {
		F = aR
		goto ap
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	F = ci
ap:
	if F == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[12])))
	if int32(uint32(W)>>16) != F {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aS = c + cj
	aT = W & 65535
	aU = aT << 3
	*(*int64)(unsafe.Add(a, uint32(aS+aU+W&65528)+8)) = 0
	ck = 7
	*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))) = uint8(ck)
	Fn10056(m, n)
	a = m.M
aq:
	aV = 0
	eb = *(*float64)(unsafe.Add(a, uint32(l2)))
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dA == 7 {
		goto ar
	}
	o = aV
as:
	if o == 0 {
		G = aV
		goto at
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	G = cm
at:
	if G == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[13])))
	if int32(uint32(X)>>16) != G {
		goto p
	}
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aW = c + cn
	aX = X & 65535
	aY = 3
	aZ = aX << (uint(aY) % 32)
	ec = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(aW+aZ+X&65528)+8)) = ec
	*(*uint8)(unsafe.Add(a, uint32(aW+aX+aZ&524224))) = uint8(br)
	if uint32(base.I32_wrap_i64(br)) < uint32(aY) {
		goto q
	}
	Fn10056(m, o)
	a = m.M
q:
	a0 = 0
	ed = *(*float64)(unsafe.Add(a, uint32(l2)))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dF == 7 {
		goto au
	}
	p = a0
av:
	if p == 0 {
		H = a0
		goto aw
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	H = cp
aw:
	if H == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[14])))
	if int32(uint32(Y)>>16) != H {
		goto r
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	a1 = c + cq
	a2 = Y & 65535
	a3 = 3
	a4 = a2 << (uint(a3) % 32)
	ee = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(a1+a4+Y&65528)+8)) = ee
	*(*uint8)(unsafe.Add(a, uint32(a1+a2+a4&524224))) = uint8(bs)
	if uint32(base.I32_wrap_i64(bs)) < uint32(a3) {
		goto s
	}
	Fn10056(m, p)
	a = m.M
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	bt = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bt
	a5 = 0
	ef = *(*float64)(unsafe.Add(a, uint32(l2)))
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dK == bt {
		goto ax
	}
	q = a5
ay:
	if q == 0 {
		I = a5
		goto az
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	I = cs
az:
	if I == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[15])))
	if int32(uint32(Z)>>16) != I {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	a6 = c + ct
	a7 = Z & 65535
	a8 = a7 << 3
	*(*int64)(unsafe.Add(a, uint32(a6+a8+Z&65528)+8)) = 0
	cu = 7
	*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))) = uint8(cu)
	Fn10056(m, q)
	a = m.M
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	bu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bu
	a9 = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dP == bu {
		goto aB
	}
	r = a9
aC:
	if r == 0 {
		J = a9
		goto aD
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	J = cw
aD:
	if J == 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[16])))
	if int32(uint32(aa)>>16) != J {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ba = c + cx
	bb = aa & 65535
	bc = bb << 3
	*(*int64)(unsafe.Add(a, uint32(ba+bc+aa&65528)+8)) = 0
	cy = 7
	*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))) = uint8(cy)
	Fn10056(m, r)
	a = m.M
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	bv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bv
	bd = 0
	eh = *(*float64)(unsafe.Add(a, uint32(l2)))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dU == bv {
		goto aF
	}
	s = bd
aG:
	if s == 0 {
		K = bd
		goto aH
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	K = cA
aH:
	if K == 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[17])))
	if int32(uint32(ab)>>16) != K {
		goto v
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	be = c + cB
	bf = ab & 65535
	bg = bf << 3
	*(*int64)(unsafe.Add(a, uint32(be+bg+ab&65528)+8)) = 0
	cC = 7
	*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))) = uint8(cC)
	Fn10056(m, s)
	a = m.M
w:
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d0
	m.G0 = b + 2624
	return
x:
	if bh == 0 {
		goto d
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	bD = Fn10003(m, b+512)
	a = m.M
	if bD == 0 {
		goto d
	}
	goto c
y:
	Fn10017(m, 42, 96824)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	d = base.I32_trunc_sat_f64_u(by)
	goto A
e:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cL
	Fn9166(m, b+2608, b+496, 463288, b+480, 4167816, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto C
D:
	e = base.I32_trunc_sat_f64_u(d1)
	goto E
f:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cQ
	Fn9166(m, b+2608, b+464, 245536, b+448, 4167888, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto G
H:
	w = base.I32_trunc_sat_f64_u(d2)
	goto I
g:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cV
	Fn9166(m, b+2608, b+432, 454912, b+416, 4167960, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto K
L:
	f = base.I32_trunc_sat_f64_u(d3)
	goto M
h:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c0
	Fn9166(m, b+2608, b+400, 429368, b+384, 4168032, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto O
P:
	g = base.I32_trunc_sat_f64_u(d4)
	goto Q
i:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c5
	Fn9166(m, b+2608, b+368, 428544, b+352, 4168104, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto S
T:
	h = base.I32_trunc_sat_f64_u(d5)
	goto U
j:
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = da
	Fn9166(m, b+2608, b+336, 430904, b+320, 4168176, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto W
X:
	i = base.I32_trunc_sat_f64_u(d6)
	goto Y
k:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = df
	Fn9166(m, b+2608, b+304, 430920, b+288, 4168248, 1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto aa
ab:
	j = base.I32_trunc_sat_f64_u(d7)
	goto ac
l:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dk
	Fn9166(m, b+2608, b+272, 130592, b+256, 4168320, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto ae
af:
	k = base.I32_trunc_sat_f64_u(d8)
	goto ag
m:
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dp
	Fn9166(m, b+2608, b+240, 214592, b+224, 4168392, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto ai
aj:
	l = base.I32_trunc_sat_f64_u(d9)
	goto ak
n:
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = du
	Fn9166(m, b+2608, b+208, 97528, b+192, 4168464, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto am
an:
	n = base.I32_trunc_sat_f64_u(ea)
	goto ao
o:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dz
	Fn9166(m, b+2608, b+176, 463304, b+160, 4168536, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto aq
ar:
	o = base.I32_trunc_sat_f64_u(eb)
	goto as
p:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dE
	Fn9166(m, b+2608, b+144, 317016, b+128, 4168608, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto q
au:
	p = base.I32_trunc_sat_f64_u(ed)
	goto av
r:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dJ
	Fn9166(m, b+2608, b+112, 430896, b+96, 4168680, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto s
ax:
	q = base.I32_trunc_sat_f64_u(ef)
	goto ay
t:
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	Fn9166(m, b+2608, b+80, 433376, b+64, 4168752, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto aA
aB:
	r = base.I32_trunc_sat_f64_u(eg)
	goto aC
u:
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dT
	Fn9166(m, b+2608, b+48, 263232, b+32, 4168824, 1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto aE
aF:
	s = base.I32_trunc_sat_f64_u(eh)
	goto aG
v:
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dY
	Fn9166(m, b+2608, b+16, 268120, b, 4168896, 1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn1522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aN, b, aO, aP, aQ, f, d, aR, e, c, aS, z, k, aT, A, aU int32
	var aV, aW, aX, B, h, aY, C, aZ, a0, a1, a2, D, i, a3, E, a4 int32
	var a5, a6, a7, F, j, a8, G, a9, ba, bb, bc, bd, be, H, I, bf int32
	var J, K, bg, bh, bi, L, N, bj, O, P, bk, Q, R, bl, S, T int32
	var bm, U, V, bn, W, X, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV int32
	var g, bW, bX, Y, bY, bZ, b0, Z, aa, b1, b2, b3, b4, b5, b6, ab int64
	var b7, b8, b9, ac, ad, ca, cb, cc, cd, ce, cf, cg, ch, ae, ci, cj int64
	var ck, af, ag, cl, cm, cn, co, cp, cq, cr, cs, ah, ct, cu, cv, ai int64
	var aj, cw, cx, cy, cz, ak, v, l, cA, cB, cC, cD, cE, cF, cG, cH int64
	var al, n, cI, am, o, cJ, an, cK, cL, cM, cN, ao, p, cO, ap, q int64
	var cP, aq, r, cQ, ar, as, s, cR, at, au, t, cS, av, aw, u, cT int64
	var ax, ay, cU, cV, w, cW, cX, cY, x, cZ, c0, c1, y, c2, az, c3 int64
	var c4, c5, c6, c7, aA, c8, c9, da, db, dc, dd, aB, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, aC, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, aD, dy, dz, dA, dB, dC, dD, aE, dE, dF, dG, dH, dI, dJ, aF int64
	var dK, dL, dM, dN, dO, dP, aG, dQ, dR, dS, dT, dU, dV, aH, dW, dX int64
	var dY, dZ, d0, d1, aI, d2, d3, d4, d5, aJ int64
	var d6, aK, d7, aL, d8, aM, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei float64
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey float64
	var ez, eA float64
	_ = aQ
	aN = m.G0
	b = aN - 3504
	m.G0 = b
	if 33030144 <= uint32(b+1456) {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aO-(b+1456)) < 131073 {
		goto b
	}
	Fn8678(m, b+1456)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = g
	aQ = 0
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	d = Fn10114(m, l1, 9)
	a = m.M
	aR = Fn10113(m, f+3740, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + e
	aS = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(aS)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = base.F64_convert_i32_u(aR)
	Fn10056(m, d)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bX
	z = 2
	Fn9120(m, b+1424, z)
	a = m.M
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	k = e + base.I32_trunc_sat_f64_u(d6)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4607182418800017408
	aT = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aT)
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if A != 0 {
		goto d
	}
	aU = Fn10115(m, 465776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(aU)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Y
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b0
	Fn9394(m, b+1328, b+1056, 2279112, b+1040)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
e:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Z
	aa = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aa
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Z
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b4
	Fn9304(m, b+1328, b+1024, b+1008, b+992)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b6
	aX = Fn10113(m, f+3737, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 6
	aK = base.F64_convert_i32_u(aX)
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = aK
	B = 2
	Fn9120(m, b+1408, B)
	a = m.M
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	h = e + base.I32_trunc_sat_f64_u(d7)
	aY = 1538
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aY)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if C != 0 {
		goto f
	}
	aZ = Fn10115(m, 465808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(aZ)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ab
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b9
	Fn9394(m, b+1328, b+976, 2279184, b+960)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
g:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ac
	ad = 4691745995531223040
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ad
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ac
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cd
	Fn9304(m, b+1328, b+944, b+928, b+912)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cf
	a2 = Fn10113(m, f+3738, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 6
	aL = base.F64_convert_i32_u(a2)
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = aL
	D = 2
	Fn9120(m, b+1328, D)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ch
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	i = e + base.I32_trunc_sat_f64_u(d8)
	a3 = 1538
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(a3)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	if E != 0 {
		goto h
	}
	a4 = Fn10115(m, 465840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(a4)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ck
	Fn9394(m, b+1328, b+896, 2279256, b+880)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
i:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = af
	ag = 4691146074499317760
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ag
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = co
	Fn9304(m, b+1328, b+864, b+848, b+832)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cq
	a7 = Fn10113(m, f+3739, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 6
	aM = base.F64_convert_i32_u(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = aM
	F = 2
	Fn9120(m, b+1328, F)
	a = m.M
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cs
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	j = e + base.I32_trunc_sat_f64_u(d9)
	a8 = 1538
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(a8)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if G != 0 {
		goto j
	}
	a9 = Fn10115(m, 465872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(a9)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ah
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cv
	Fn9394(m, b+1328, b+816, 2279328, b+800)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
k:
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ai
	aj = 4691091098917928960
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aj
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ai
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cz
	Fn9304(m, b+1328, b+784, b+768, b+752)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ak
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ak
	if base.I32_wrap_i64(v) == 0 {
		goto l
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = l
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	Fn9166(m, b+1328, b+736, 6328, b+720, 4200072, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cD
	bd = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bd == 0 {
		goto m
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cH
	Fn9166(m, b+1328, b+704, 434672, b+688, 4200144, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(H)
	I = e + H
	al = int64(*(*uint8)(unsafe.Add(a, uint32(I)+1776)))
	ea = *(*float64)(unsafe.Add(a, uint32(I)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = ea
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cI
	Fn9881(m, b+1328, b+672, b+656)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(J)
	K = e + J
	am = int64(*(*uint8)(unsafe.Add(a, uint32(K)+1808)))
	eb = *(*float64)(unsafe.Add(a, uint32(K)+1800))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = eb
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cJ
	Fn9881(m, b+1392, b+640, b+624)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ec
	an = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(an)
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh == 0 {
		goto o
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cN
	Fn9166(m, b+1440, b+608, 434672, b+592, 4200216, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(L)
	N = e + L
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(N)+576)))
	ed = *(*float64)(unsafe.Add(a, uint32(N)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = ed
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cO
	Fn9881(m, b+1376, b+576, b+560)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(O)
	P = e + O
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(P)+1888)))
	ee = *(*float64)(unsafe.Add(a, uint32(P)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = ee
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cP
	Fn9881(m, b+1360, b+544, b+528)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(Q)
	R = e + Q
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(R)+1792)))
	ef = *(*float64)(unsafe.Add(a, uint32(R)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aq
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cQ
	Fn9881(m, b+1328, b+512, b+496)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = eg
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(S)
	T = e + S
	as = int64(*(*uint8)(unsafe.Add(a, uint32(T)+2432)))
	eh = *(*float64)(unsafe.Add(a, uint32(T)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = as
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cR
	Fn9881(m, b+1328, b+480, b+464)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	at = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ei
	if uint32(base.I32_wrap_i64(at)) < 3 {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(U)
	V = e + U
	au = int64(*(*uint8)(unsafe.Add(a, uint32(V)+2512)))
	ej = *(*float64)(unsafe.Add(a, uint32(V)+2504))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = au
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cS
	Fn9881(m, b+1328, b+448, b+432)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	av = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ek
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto r
	}
	Fn10056(m, d)
	a = m.M
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(W)
	X = e + W
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(X)+2656)))
	el = *(*float64)(unsafe.Add(a, uint32(X)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aw
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cT
	Fn9881(m, b+1328, b+416, b+400)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = em
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if ay == 0 {
		goto c
	}
	if ay != 7 {
		goto t
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.I32_trunc_sat_f64_u(en) == 0 {
		goto c
	}
t:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cV
	Fn10157(m, b+1328, b+384, 128408, 4200288)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = w
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cW
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = eo
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cY
	Fn10157(m, b+1328, b+368, 217344, 4200360)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = x
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cZ
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = ep
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto v
	}
	Fn10056(m, d)
	a = m.M
v:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c1
	Fn10157(m, b+1328, b+352, 217552, 4200432)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = y
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c2
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = eq
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto w
	}
	Fn10056(m, d)
	a = m.M
w:
	az = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = az
	er = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = er
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	Fn9166(m, b+1328, b+336, 6328, b+320, 4201008, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c7
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aA
	es = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = es
	if aA == 0 {
		goto x
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = db
	Fn9166(m, b+1328, b+304, 434672, b+288, 4201080, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dd
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aB
	et = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = et
	de = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = df
	Fn10157(m, b+1328, b+272, 429952, 4201152)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dh
	if aB == 0 {
		goto y
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dl
	Fn9166(m, b+1328, b+256, 429952, b+240, 4201224, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dn
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aC
	eu = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eu
	do = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dp
	Fn10157(m, b+1328, b+224, 429912, 4201296)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dr
	if aC == 0 {
		goto z
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dv
	Fn9166(m, b+1328, b+208, 429912, b+192, 4201368, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dx
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aD
	ev = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ev
	by = Fn10113(m, f+3741, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(by)
	if aD == 0 {
		goto A
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dB
	Fn9166(m, b+1328, b+176, 466136, b+160, 4201440, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dD
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aE
	ew = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ew
	bA = Fn10113(m, f+3742, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(bA)
	if aE == 0 {
		goto B
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dH
	Fn9166(m, b+1328, b+144, 214592, b+128, 4201584, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dJ
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aF
	ex = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ex
	bC = Fn10113(m, f+3743, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(bC)
	if aF == 0 {
		goto C
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dN
	Fn9166(m, b+1328, b+112, 466152, b+96, 4201656, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dP
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aG
	ey = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ey
	bE = Fn10113(m, f+3744, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(bE)
	if aG == 0 {
		goto D
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dT
	Fn9166(m, b+1328, b+80, 217344, b+64, 4201800, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dV
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aH
	ez = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ez
	bG = Fn10113(m, f+3745, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(bG)
	if aH == 0 {
		goto E
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dZ
	Fn9166(m, b+1328, b+48, 456856, b+32, 4202304, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d1
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aI
	eA = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eA
	if aI == 0 {
		goto F
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d5
	Fn9166(m, b+1328, b+16, 355632, b, 4202376, 1)
	a = m.M
	bI = m.ExcPending
	if bI == 0 {
		aJ = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
		*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
		m.G0 = b + 3504
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(A)
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(C)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(E)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(G)
	goto k
F:
	Fn10017(m, 42, 96824)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn10017(m, 42, 96824)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1743(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, i, j, e, H, k, I, J, K, L, N, O, l int32
	var P, Q, n, R, S, o, T, U, p, V, W, q, X, Y, r, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz int32
	var c, s, bA, bB, bC, t, u, bD, bE, bF, bG, g, h, d, f, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, v, w, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, x, y, dR, dS, dT, dU, z, A, dV int64
	var dW, dX, dY, B, C, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, D int64
	var eL float64
	E = m.G0
	b = E - 3728
	m.G0 = b
	if 33030144 <= uint32(b+1680) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+1680)) < 131073 {
		goto b
	}
	Fn8678(m, b+1680)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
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
	i = 2
	Fn9120(m, b+1648, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	e = j + base.I32_trunc_sat_f64_u(eL)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(H)
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if k != 0 {
		goto c
	}
	I = Fn10115(m, 427640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(I)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = s
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bC
	Fn9394(m, b+1664, b+1216, 2251968, b+1200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = t
	u = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = u
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = t
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bG
	Fn9304(m, b+1664, b+1184, b+1168, b+1152)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = h
	d = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if d == 0 {
		goto e
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = f
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	Fn9166(m, b+1616, b+1136, 427888, b+1120, 3675768, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto f
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bM
	Fn9166(m, b+1600, b+1104, 427872, b+1088, 3675840, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = base.B2i32(d != 0)
	if l == 0 {
		goto g
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bQ
	Fn9166(m, b+1584, b+1072, 427848, b+1056, 3675912, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l == 0 {
		goto h
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bU
	Fn9166(m, b+1568, b+1040, 102648, b+1024, 3675984, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = base.B2i32(d != 0)
	if n == 0 {
		goto i
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bY
	Fn9166(m, b+1552, b+1008, 155960, b+992, 3676056, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b2
	Fn9166(m, b+1536, b+976, 427824, b+960, 3676128, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = base.B2i32(d != 0)
	if o == 0 {
		goto k
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b6
	Fn9166(m, b+1520, b+944, 427808, b+928, 3676200, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if o == 0 {
		goto l
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ca
	Fn9166(m, b+1504, b+912, 427776, b+896, 3676272, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = base.B2i32(d != 0)
	if p == 0 {
		goto m
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ce
	Fn9166(m, b+1488, b+880, 427768, b+864, 3676344, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if p == 0 {
		goto n
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ci
	Fn9166(m, b+1472, b+848, 427752, b+832, 3676416, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = base.B2i32(d != 0)
	if q == 0 {
		goto o
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	Fn9166(m, b+1456, b+816, 427728, b+800, 3676488, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if q == 0 {
		goto p
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cq
	Fn9166(m, b+1440, b+784, 427696, b+768, 3676560, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = base.B2i32(d != 0)
	if r == 0 {
		goto q
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cu
	Fn9166(m, b+1424, b+752, 107024, b+736, 3676632, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if r == 0 {
		goto r
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cy
	Fn9166(m, b+1408, b+720, 427680, b+704, 3676704, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		goto s
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cC
	Fn9166(m, b+1392, b+688, 107176, b+672, 3676776, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if ac == 0 {
		goto t
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cG
	Fn9166(m, b+1376, b+656, 107400, b+640, 3676848, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if ae == 0 {
		goto u
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cK
	Fn9166(m, b+1360, b+624, 427672, b+608, 3676920, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if ag == 0 {
		goto v
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cO
	Fn9166(m, b+1296, b+592, 427664, b+576, 3676992, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cQ
	ai = Fn10115(m, 427912)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if aj == 0 {
		goto w
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cU
	Fn9166(m, b+1632, b+560, 427728, b+544, 3677064, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cW
	al = Fn10115(m, 427944)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(al)
	am = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if am == 0 {
		goto x
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c0
	Fn9166(m, b+1296, b+528, 427696, b+512, 3677136, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c4
	ao = Fn10115(m, 427968)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if ap == 0 {
		goto y
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c8
	Fn9166(m, b+1296, b+496, 427888, b+480, 3677208, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dc
	ar = Fn10115(m, 427992)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(ar)
	as = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if as == 0 {
		goto z
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dg
	Fn9166(m, b+1296, b+464, 107400, b+448, 3677280, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dk
	au = Fn10115(m, 428016)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if av == 0 {
		goto A
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = do
	Fn9166(m, b+1296, b+432, 102648, b+416, 3677352, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ds
	ax = Fn10115(m, 428040)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if ay == 0 {
		goto B
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dw
	Fn9166(m, b+1296, b+400, 427680, b+384, 3677424, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dy
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto C
	}
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = w
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	Fn9166(m, b+1664, b+368, 427752, b+352, 3677496, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dC
	aC = Fn10115(m, 428072)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if aD == 0 {
		goto D
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dG
	Fn9166(m, b+1296, b+336, 427872, b+320, 3677568, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dK
	aF = Fn10115(m, 428112)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if aG == 0 {
		goto E
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dO
	Fn9166(m, b+1296, b+304, 427664, b+288, 3677640, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dQ
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = x
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = y
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	Fn9166(m, b+1296, b+272, 427672, b+256, 3677712, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dU
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = z
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = A
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	Fn9166(m, b+1296, b+240, 427808, b+224, 3677784, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dY
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = B
	C = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = C
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn9166(m, b+1296, b+208, 427768, b+192, 3677856, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d2
	aL = Fn10115(m, 428136)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if aM == 0 {
		goto F
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d6
	Fn9166(m, b+1296, b+176, 155960, b+160, 3677928, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ea
	aO = Fn10115(m, 428184)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if aP == 0 {
		goto G
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ee
	Fn9166(m, b+1296, b+144, 107024, b+128, 3678000, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ei
	aR = Fn10115(m, 428208)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if aS == 0 {
		goto H
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = em
	Fn9166(m, b+1296, b+112, 107176, b+96, 3678072, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eq
	aU = Fn10115(m, 428232)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if aV == 0 {
		goto I
	}
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eu
	Fn9166(m, b+1296, b+80, 427848, b+64, 3678144, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ey
	aX = Fn10115(m, 428256)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if aY == 0 {
		goto J
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eC
	Fn9166(m, b+1296, b+48, 427776, b+32, 3678216, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eG
	a0 = Fn10115(m, 428280)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if a1 == 0 {
		goto K
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b))) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eK
	Fn9166(m, b+1296, b+16, 427824, b, 3678288, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		m.G0 = b + 3728
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(k)
	goto d
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10017(m, 42, 96824)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2018(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bA, b, bB, bC, bD, bE, ad, bF, bG, h, d, bH, bI, bJ, bK, bL int32
	var bM, ae, n, af, O, bN, bO, bP, ag, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, ah, D, bY, bZ, b0, ai, E, aj, ak, P, b1, b2, y, al, am int32
	var b3, b4, b5, an, ao, ap, aq, ar, b6, as, at, b7, b8, au, F, b9 int32
	var ca, cb, av, G, aw, ax, Q, cc, cd, z, ay, az, ce, cf, cg, aA int32
	var aB, aC, aD, aE, ch, aF, aG, ci, aH, R, aI, o, cj, ck, cl, aJ int32
	var cm, cn, co, cp, S, cq, cr, cs, H, ct, aK, aL, cu, aM, I, cv int32
	var aN, cw, cx, cy, J, cz, aO, cA, cB, cC int32
	var e, aP, cD, cE, cF, cG, cH, cI, cJ, aQ, aR, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, p, cU, T, aS, cV, cW, U, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, w, dd, de, df int64
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, aT, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, aU, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, aV, V, q, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, aW, aX, ep, aY int64
	var eq, er, es, aZ, a0, et, eu, ev, ew, ex, ey, a1, a2, ez, eA, W int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, f, X, Y, eL, eM, i int64
	var a3, a4, eN, a5, eO, eP, A, a6, a7, eQ, eR, eS, eT, a8, a9, eU int64
	var eV, eW, eX, eY, ba, B, eZ, e0, e1, e2, bb int64
	var e3, bc, bd, Z, c, g, j, e4, e5, e6, e7, e8, be, e9, aa, K float64
	var bf, bg, bh, L, bi, bj, fa, fb, bk, fc, r, fd, fe, bl, ab, bm float64
	var ff, fg, bn, fh, s, fi, fj, bo, ac, bp, bq, br, bs, t, u, v float64
	var fk, l, bt, fl, fm, fn, k, bu, N, bv, bw, x, bx, by, bz, fo float64
	var C float64
	_, _ = bH, bI
	bA = m.G0
	b = bA - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bB-(b+1216)) < 131073 {
		goto n
	}
	Fn8678(m, b+1216)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
n:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = 4616189618054758400
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aP
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cD != aP {
		goto E
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = base.F64_le(e3, float64(4))
F:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cJ
	Fn10157(m, b+1184, b+928, 430584, 3752448)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aQ
	aR = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aQ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cL
	Fn9888(m, b+1200, b+912, b+896)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	d = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	bH = base.B2i32(d != 72)
	bI = base.B2i32(d == 81)
	bc = float64(0)
	bd = float64(1)
	Z = bc
	c = bd
	g = bc
	j = bd
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = j
	if d != 72 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bJ = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(e4))))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(bJ)
I:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if cO != 1 {
		goto o
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if cP != 1 {
		goto o
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.F64_lt(e5, e6) != 0 {
		goto p
	}
J:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 0
	if base.F64_gt(c, float64(1)) == 0 {
		N = float64(0)
		X = aV
		goto K
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aH = base.I32_trunc_sat_f64_u(fk)
	R = h + aH
	l = float64(1)
	bt = float64(0)
	V = 195
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = l
	if d != 72 {
		goto M
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_u(l)
N:
	if 2147483646 < uint32(o) {
		goto r
	}
	if base.F64_ne(l, base.F64_convert_i32_u(o)) != 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(cj) <= uint32(o) {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(ck) <= uint32(o) {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	q = *(*int64)(unsafe.Add(a, uint32(h+cl+o<<3)))
	if q == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(q) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = q
h:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aX
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ep
	if base.I32_wrap_i64(aX) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(aH)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aY
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eq
	Fn9424(m, b+1152, b+736, o)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
P:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = es
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if S < 6 {
		goto j
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.B2i32(S == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fl) == 0) != 0 {
		goto j
	}
	if S|128 == 195 {
		goto j
	}
	aZ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a0
	et = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a0
	Fn9293(m, b+3264, b+720, b+704)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ew
Q:
	a1 = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a2
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eA
	Fn9233(m, b+3264, b+688, b+672)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = W
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eB
	if V&4294967167 != 67 {
		goto R
	}
	if W&4294967167 != 67 {
		goto k
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eF
	Fn10122(m, b+3264, b+624, b+608)
	a = m.M
S:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	fn = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	k = fn
	f = eK
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = k
	bu = base.F64_add(l, float64(1))
	if base.F64_lt(bu, c) != 0 {
		l = bu
		bt = k
		V = f
		goto L
	}
	if f&-129 != 67 {
		goto U
	}
	N = k
	X = f
K:
	H = -32
V:
	ct = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[24])))
	if ct != base.I32_trunc_sat_f64_u(N) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[25]))) = 0
W:
	aK = H + 4
	if aK != 0 {
		H = aK
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = N
	aL = 1
	bw = N
	Y = X
X:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eM
	cu = Fn10003(m, b+592)
	a = m.M
	if cu == 0 {
		A = Y
		goto c
	}
	aM = aL
	x = bw
	i = Y
Y:
	bx = float64(0)
	if base.F64_gt(Z, bx)|base.F64_lt(Z, bx) != 1 {
		C = x
		B = i
		goto l
	}
	if aM == 0 {
		goto Z
	}
	I = -32
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[24])))
	if cv != base.I32_trunc_sat_f64_u(x) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[25]))) = 0
ab:
	aN = I + 4
	if aN != 0 {
		I = aN
		goto aa
	}
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = i
	a3 = 4691255750784188416
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a4
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eN
	Fn9913(m, b+1024, b+576, b+560)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(a5+-1) {
		goto ac
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		A = i
		goto c
	}
	C = x
	B = i
l:
	if B&-129 != 67 {
		goto ad
	}
	J = -32
ae:
	cz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[24])))
	if cz != base.I32_trunc_sat_f64_u(C) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[25]))) = 0
af:
	aO = J + 4
	if aO != 0 {
		J = aO
		goto ae
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = C
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cA != 0 {
		goto ag
	}
	Fn10017(m, 42, 96824)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
E:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cH
	bD = Fn10149(m, b+960, b+944)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ad = base.B2i32(bD < 1)
	goto F
H:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cN
	Fn9872(m, b+1168, b+880)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto I
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = j
	if d != 72 {
		goto ah
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto s
	}
	n = base.I32_trunc_sat_f64_u(j)
ai:
	if 2147483646 < uint32(n) {
		goto t
	}
	if base.F64_ne(j, base.F64_convert_i32_u(n)) != 0 {
		goto t
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	af = base.I32_trunc_sat_f64_u(e7)
	O = h + af
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(bN) <= uint32(n) {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(bO) <= uint32(n) {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	p = *(*int64)(unsafe.Add(a, uint32(h+bP+n<<3)))
	if p == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(p) {
		goto aj
	}
	aa = base.F64_reinterpret_i64(p)
	U = 1
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aa
m:
	K = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	w = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(w+-1) {
		goto ak
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto v
	}
	br = c
	bs = g
al:
	t = float64(1)
	u = br
	v = bs
b:
	Z = t
	c = u
	g = v
	j = base.F64_add(j, float64(1))
	goto G
o:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cT
	bL = Fn10149(m, b+864, b+848)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != -1 {
		goto J
	}
	goto p
ah:
	if d&-129 != 67 {
		goto am
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c4
	Fn9060(m, b+3264, b+400, b+384)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c6
	goto m
s:
	if base.F64_gt(j, float64(0)) != 0 {
		goto an
	}
	ae = 0
ao:
	n = ae
	goto ai
an:
	ae = -1
	goto ao
t:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c0
	Fn9878(m, b+1136, b+368, b+352)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto m
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(af)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cV
	Fn9424(m, b+3264, b+336, n)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	aa = e9
	U = cW
	goto u
aj:
	if p&4398046511104 == 0 {
		goto ap
	}
	ag = b + 3264
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	be = e8
	T = cU
aq:
	if base.I32_wrap_i64(T) != 0 {
		aa = be
		U = T
		goto u
	}
	goto f
ap:
	be = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	T = int64(uint64(p)>>43) & 255
	goto aq
am:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = da
	Fn9878(m, b+3264, b+432, b+416)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dc
	goto m
v:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dg
	L = float64(0)
	bV = Fn10129(m, b+304, 111648, 1)
	a = m.M
	if bV != 0 {
		t = L
		u = c
		v = g
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = di
	bW = Fn10129(m, b+288, 437256, 2)
	a = m.M
	if bW == 0 {
		goto ar
	}
	bi = float64(0)
	if base.F64_gt(g, bi)|base.F64_lt(g, bi) != 1 {
		goto as
	}
	bj = float64(-1)
	br = base.F64_add(c, bj)
	bs = base.F64_add(g, bj)
	goto al
ak:
	bh = float64(1)
	if w == 0 {
		t = bh
		u = c
		v = g
		goto b
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = de
	bU = Fn10003(m, b+320)
	a = m.M
	if bU == 0 {
		t = bh
		u = c
		v = g
		goto b
	}
	goto v
d:
	t = L
	u = base.F64_add(c, float64(1))
	v = g
	goto b
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = c
	if d == 72 {
		goto at
	}
	if d == 81 {
		goto au
	}
	if d != 0 {
		goto av
	}
	Fn10017(m, 42, 96824)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if ad == 0 {
		t = L
		u = c
		v = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = c
	if d == 72 {
		goto aw
	}
	if d == 81 {
		goto ax
	}
	if d != 0 {
		goto ay
	}
	Fn10017(m, 42, 96824)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dF
	Fn9292(m, b+3264, b+176, b+160, b+144)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dH
	goto d
ax:
	if w == 1 {
		r = K
		goto az
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if bZ != 1 {
		goto aA
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = dt
aB:
	fc = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	r = fc
az:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto w
	}
	E = base.I32_trunc_sat_f64_u(c)
aC:
	if base.F64_ne(c, base.F64_convert_i32_u(E)) != 0 {
		goto d
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aj = h + base.I32_trunc_sat_f64_u(fd)
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != -1 {
		ar = ak
		goto aD
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dx
	P = b + 256
	b1 = 0
	b2 = m.G0
	y = b2 - 16
	m.G0 = y
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	fe = *(*float64)(unsafe.Add(a, uint32(P)))
	am = al + base.I32_trunc_sat_f64_u(fe)
	b3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(b3-b4+al)))
	if b5&2147483647 == 2147483646 {
		aq = b1
		goto aE
	}
	dy = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(y))) = dz
	an = Fn9061(m, y)
	a = m.M
	ao = 0
	if ao < an {
		goto aF
	}
	ap = ao
aG:
	aq = ap
aE:
	m.G0 = y + 16
	ar = aq
aD:
	if uint32(ar) <= uint32(E) {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aI:
	*(*uint8)(unsafe.Add(a, uint32(h+b6+E)+4)) = uint8(at)
	goto d
aw:
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto x
	}
	D = base.I32_trunc_sat_f64_u(c)
aJ:
	if 2147483646 < uint32(D) {
		goto y
	}
	if base.F64_ne(c, base.F64_convert_i32_u(D)) != 0 {
		goto y
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dk
	Fn10112(m, base.I32_trunc_sat_f64_u(fa), D, b+192)
	a = m.M
	bk = K
	aT = w
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bk
	goto d
x:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aL
	}
	ah = 0
aM:
	D = ah
	goto aJ
aL:
	ah = -1
	goto aM
y:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dq
	Fn9292(m, b+3264, b+240, b+224, b+208)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	fb = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	bk = fb
	aT = dr
	goto aK
aA:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dv
	Fn9062(m, b+3264, b+272)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto aB
w:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aN
	}
	ai = 0
aO:
	E = ai
	goto aC
aN:
	ai = -1
	goto aO
aF:
	ap = an
	goto aG
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		as = 0
		goto aP
	}
	bl = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), bl)), r)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto aQ
	}
	bm = ab
aR:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bm))
aP:
	at = as
	goto aI
aQ:
	bm = base.F64_add(ab, bl)
	goto aR
e:
	bq = float64(1)
	t = L
	u = base.F64_add(c, bq)
	v = base.F64_add(g, bq)
	goto b
av:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d4
	Fn9292(m, b+3264, b+32, b+16, b)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d6
	goto e
au:
	if w == 1 {
		s = K
		goto aS
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if ca != 1 {
		goto aT
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = dS
aU:
	fh = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	s = fh
aS:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto z
	}
	G = base.I32_trunc_sat_f64_u(c)
aV:
	if base.F64_ne(c, base.F64_convert_i32_u(G)) != 0 {
		goto e
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aw = h + base.I32_trunc_sat_f64_u(fi)
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != -1 {
		aE = ax
		goto aW
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dW
	Q = b + 112
	cc = 0
	cd = m.G0
	z = cd - 16
	m.G0 = z
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	fj = *(*float64)(unsafe.Add(a, uint32(Q)))
	az = ay + base.I32_trunc_sat_f64_u(fj)
	ce = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(ce-cf+ay)))
	if cg&2147483647 == 2147483646 {
		aD = cc
		goto aX
	}
	dX = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(z))) = dY
	aA = Fn9061(m, z)
	a = m.M
	aB = 0
	if aB < aA {
		goto aY
	}
	aC = aB
aZ:
	aD = aC
aX:
	m.G0 = z + 16
	aE = aD
aW:
	if uint32(aE) <= uint32(G) {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto a0
	}
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
a1:
	*(*uint8)(unsafe.Add(a, uint32(h+ch+G)+4)) = uint8(aG)
	goto e
at:
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto A
	}
	F = base.I32_trunc_sat_f64_u(c)
a2:
	if 2147483646 < uint32(F) {
		goto B
	}
	if base.F64_ne(c, base.F64_convert_i32_u(F)) != 0 {
		goto B
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dJ
	Fn10112(m, base.I32_trunc_sat_f64_u(ff), F, b+48)
	a = m.M
	bn = K
	aU = w
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bn
	goto e
A:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a4
	}
	au = 0
a5:
	F = au
	goto a2
a4:
	au = -1
	goto a5
B:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dP
	Fn9292(m, b+3264, b+96, b+80, b+64)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	fg = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	bn = fg
	aU = dQ
	goto a3
aT:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dU
	Fn9062(m, b+3264, b+128)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto aU
z:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a6
	}
	av = 0
a7:
	G = av
	goto aV
a6:
	av = -1
	goto a7
aY:
	aC = aA
	goto aZ
a0:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aF = 0
		goto a8
	}
	bo = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), bo)), s)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto a9
	}
	bp = ac
ba:
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bp))
a8:
	aG = aF
	goto a1
a9:
	bp = base.F64_add(ac, bo)
	goto ba
C:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eY
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ba
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	C = fo
	B = ba
	goto l
D:
	a8 = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a9
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a9
	Fn9559(m, b+3264, b+528, b+512)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eX
	goto C
c:
	if A&4294967167 != 67 {
		goto D
	}
	a6 = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a7
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	Fn10122(m, b+3264, b+496, b+480)
	a = m.M
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eT
	goto C
U:
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = f
	if 1 < uint64(f+-1) {
		goto bb
	}
	bv = float64(0)
	if base.F64_gt(k, bv)|base.F64_lt(k, bv) == 1 {
		aM = 0
		x = k
		i = f
		goto Y
	}
	A = f
	goto c
g:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aW
	goto h
M:
	if d&-129 != 67 {
		goto bc
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eg
	Fn9060(m, b+3264, b+800, b+784)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ei
	goto i
q:
	if base.F64_gt(l, float64(0)) != 0 {
		goto bd
	}
	aI = 0
be:
	o = aI
	goto N
bd:
	aI = -1
	goto be
r:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ea
	Fn9878(m, b+3264, b+768, b+752)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ec
	goto i
O:
	if q&4398046511104 != 0 {
		aJ = b + 3264
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto h
bc:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = em
	Fn9878(m, b+3264, b+832, b+816)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eo
	goto i
j:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ey
	goto Q
k:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eJ
	Fn9559(m, b+3264, b+656, b+640)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto S
R:
	if V != 1 {
		goto k
	}
	if W != 1 {
		goto k
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	k = base.F64_add(bt, fm)
	f = 1
	goto T
bb:
	if f == 0 {
		goto D
	}
	aL = 0
	bw = k
	Y = f
	goto X
ac:
	if a5 == 0 {
		A = i
		goto c
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eP
	cx = Fn10003(m, b+544)
	a = m.M
	if cx != 0 {
		C = x
		B = i
		goto l
	}
	A = i
	goto c
ag:
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e2
	Fn9166(m, b+3264, b+464, 430584, b+448, 3752520, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	m.G0 = b + 3280
	return
}
func Fn3380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bA, b, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ac, bK, bL, bM, bN int32
	var d, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5 int32
	var c, ad, b6, b7, b8, b9, ca, ae, af, ag, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, ah, cr, cs, ct, z, cu int64
	var cv, cw, cx, cy, cz, ai, cA, cB, cC, cD, cE, cF, cG, aj, ak, al int64
	var cH, cI, am, cJ, cK, an, A, cL, cM, cN, cO, cP, ao, cQ, E, cR int64
	var cS, cT, cU, cV, cW, cX, F, B, ap, aq, ar, as, cY, G, at, au int64
	var av, cZ, H, aw, ax, ay, c0, I, az, aA, aB, c1, J, aC, aD, aE int64
	var aF, c2, K, aG, aH, aI, aJ, c3, L, aK, aL, aM, aN, c4, N, c5 int64
	var c6, c7, c8, c9, da, db, i, dc, dd, aO, aP, de, df, aQ, dg, dh int64
	var di, dj, dk, aR, aS, dl, dm, dn, aT, do, dp, dq, dr, ds, dt, O int64
	var C, aU, aV, aW, du, P, aX, aY, aZ, dv, Q, a0, a1, a2, dw, R int64
	var a3, a4, a5, a6, dx, S, a7, a8, a9, ba, dy, T, bb, bc, bd, be int64
	var dz, U, dA, dB, dC, dD, dE, dF, dG, j, D, bf, bg, bh, dH, V int64
	var bi, bj, bk, dI, W, bl, bm, bn, dJ, X, bo, bp, bq, br, dK, Y int64
	var bs, bt, bu, bv, dL, Z, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, k, aa, bw, bx, dX, dY, dZ, l, d0, n, d1 float64
	var d2, g, o, p, q, r, d3, e, ab, by, bz, d4, s, d5, t, d6 float64
	var d7, h, u, v, w, d8, f, x, y float64
	bA = m.G0
	b = bA - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bB-(b+1184)) < 131073 {
		goto v
	}
	Fn8678(m, b+1184)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
v:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if ad == 1 {
		ae = ad
		goto U
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b7
	Fn9067(m, b+960, b+640)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l5))) = b9
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	ae = ca
U:
	if base.I32_wrap_i64(ae) != 4 {
		goto V
	}
	af = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ag
	Fn9085(m, b+944, b+624)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ce
	Fn9070(m, b+960, 0, b+608, b+592)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cg
W:
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ck
	Fn10157(m, b+1152, b+576, 585704, 4529832)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if cl != 1 {
		goto w
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if cm != 1 {
		goto w
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_gt(dT, dU) != 0 {
		goto x
	}
X:
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	d = bN + l1
	dW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dW
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cA
	Fn10157(m, b+1120, b+528, 587208, 4530048)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cE
	Fn10157(m, b+1088, b+512, 97528, 4530120)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cG
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	k = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	Fn10157(m, b+1072, b+496, 589752, 4530192)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(ak+-1) {
		goto Y
	}
	aa = float64(0)
	bw = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_gt(bw, aa)|base.F64_lt(bw, aa) == 1 {
		goto y
	}
	i = 195
	e = aa
b:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dd
	Fn10157(m, b+1056, b+288, 164720, 4530480)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(aO+-1) {
		goto Z
	}
	ab = float64(0)
	by = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_gt(by, ab)|base.F64_lt(by, ab) == 1 {
		goto z
	}
	j = 195
	f = ab
c:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = D
	bf = aj + -1
	if 3 < uint64(bf) {
		goto d
	}
	switch base.I32_wrap_i64(bf) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aa
	}
	bg = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bg) {
		goto ab
	}
	bh = bg
ac:
	V = bh
A:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = V
	bi = i + -1
	if 3 < uint64(bi) {
		goto e
	}
	switch base.I32_wrap_i64(bi) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ad
	}
	bj = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bj) {
		goto ae
	}
	bk = bj
af:
	W = bk
B:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	bl = j + -1
	if 3 < uint64(bl) {
		goto f
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ag
	}
	bm = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bm) {
		goto ah
	}
	bn = bm
ai:
	X = bn
C:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = X
	x = *(*float64)(unsafe.Add(a, uint32(l3)))
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bp = bo + -1
	if 3 < uint64(bp) {
		goto g
	}
	switch base.I32_wrap_i64(bp) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aj
	}
	bq = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(bq) {
		goto ak
	}
	br = bq
al:
	Y = br
D:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	y = *(*float64)(unsafe.Add(a, uint32(l4)))
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bt = bs + -1
	if 3 < uint64(bt) {
		goto h
	}
	switch base.I32_wrap_i64(bt) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto am
	}
	bu = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(bu) {
		goto an
	}
	bv = bu
ao:
	Z = bv
E:
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Z
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dR
	Fn9895(m, l0, b+128, b+112, b+96, 5, b+656)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
ap:
	m.G0 = b + 3232
	return
a:
	return
V:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	dS = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(dS, float64(1))
	goto W
x:
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = bJ + l1
	dV = *(*float64)(unsafe.Add(a, uint32(ac)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dV
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	Fn10157(m, b+1120, b+80, 587184, 4529904)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	Fn10157(m, b+1088, b+64, 97528, 4529976)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cz
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto ap
w:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cq
	bH = Fn10149(m, b+560, b+544)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 1 {
		goto X
	}
	goto x
y:
	am = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dX = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cJ
	Fn10157(m, b+960, b+464, 587280, 4530264)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+960))
	cK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	an = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	dZ = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(l1)
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = an
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cN
	Fn9870(m, b+992, b+448, b+432, b+416)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cP
	Fn10157(m, b+960, b+400, 589752, 4530336)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+968))
	l = *(*float64)(unsafe.Add(a, uint32(b)+960))
	d0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = *(*float64)(unsafe.Add(a, uint32(l3)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cR
	Fn10157(m, b+976, b+384, 444304, 4530408)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if cQ != 1 {
		goto F
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if cS != 1 {
		goto F
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	g = base.F64_add(d0, d1)
	F = 1
aq:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = B
	o = *(*float64)(unsafe.Add(a, uint32(b)+992))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto i
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ar
	}
	ar = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ar) {
		goto as
	}
	as = ar
at:
	G = as
G:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	at = ao + -1
	if 3 < uint64(at) {
		goto j
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto au
	}
	au = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(au) {
		goto av
	}
	av = au
aw:
	H = av
H:
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = H
	aw = E + -1
	if 3 < uint64(aw) {
		goto k
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ax
	}
	ax = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ax) {
		goto ay
	}
	ay = ax
az:
	I = ay
I:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	az = F + -1
	if 3 < uint64(az) {
		goto l
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aA
	}
	aA = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aA) {
		goto aB
	}
	aB = aA
aC:
	J = aB
J:
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = J
	p = *(*float64)(unsafe.Add(a, uint32(l5)))
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aD = aC + -1
	if 3 < uint64(aD) {
		goto m
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aD
	}
	aE = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aE) {
		goto aE
	}
	aF = aE
aF:
	K = aF
K:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	q = *(*float64)(unsafe.Add(a, uint32(l6)))
	aG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aH = aG + -1
	if 3 < uint64(aH) {
		goto n
	}
	switch base.I32_wrap_i64(aH) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aG
	}
	aI = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(aI) {
		goto aH
	}
	aJ = aI
aI:
	L = aJ
L:
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = L
	r = *(*float64)(unsafe.Add(a, uint32(l7)))
	aK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	aL = aK + -1
	if 3 < uint64(aL) {
		goto o
	}
	switch base.I32_wrap_i64(aL) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto aJ
	}
	aM = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(aM) {
		goto aK
	}
	aN = aM
aL:
	N = aN
M:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = da
	Fn9895(m, b+960, b+336, b+320, b+304, 7, b+808)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+968))
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	i = db
	e = d3
	goto b
Y:
	bx = float64(0)
	al = 195
	if ak == 0 {
		i = al
		e = bx
		goto b
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cI
	bR = Fn10003(m, b+480)
	a = m.M
	if bR == 0 {
		i = al
		e = bx
		goto b
	}
	goto y
F:
	cT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cW
	Fn9558(m, b+960, b+368, b+352)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+968))
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	g = d2
	F = cX
	goto aq
i:
	G = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto G
ar:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto i
	}
aM:
	cY = Fn9997(m, o)
	a = m.M
	G = cY
	goto G
as:
	as = 9221120237041090560
	goto at
j:
	H = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto H
au:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aN
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto j
	}
aN:
	cZ = Fn9997(m, l)
	a = m.M
	H = cZ
	goto H
av:
	av = 9221120237041090560
	goto aw
k:
	I = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto I
ax:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aO
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto k
	}
aO:
	c0 = Fn9997(m, n)
	a = m.M
	I = c0
	goto I
ay:
	ay = 9221120237041090560
	goto az
l:
	J = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto J
aA:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto l
	}
aP:
	c1 = Fn9997(m, g)
	a = m.M
	J = c1
	goto J
aB:
	aB = 9221120237041090560
	goto aC
m:
	K = aC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto K
aD:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aQ
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto m
	}
aQ:
	c2 = Fn9997(m, p)
	a = m.M
	K = c2
	goto K
aE:
	aF = 9221120237041090560
	goto aF
n:
	L = aG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto L
aG:
	if base.F64_ge(q, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto n
	}
aR:
	c3 = Fn9997(m, q)
	a = m.M
	L = c3
	goto L
aH:
	aJ = 9221120237041090560
	goto aI
o:
	N = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto M
aJ:
	if base.F64_ge(r, float64(0)) == 0 {
		goto aS
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto o
	}
aS:
	c4 = Fn9997(m, r)
	a = m.M
	N = c4
	goto M
aK:
	aN = 9221120237041090560
	goto aL
z:
	d4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = d4
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dg
	Fn10157(m, b+1008, b+256, 587256, 4530552)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dk
	Fn10157(m, b+960, b+240, 164720, 4530624)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	s = *(*float64)(unsafe.Add(a, uint32(b)+960))
	d5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dn
	Fn10157(m, b+960, b+224, 444304, 4530696)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aT
	do = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = do
	if dl != 1 {
		goto N
	}
	if aT != 1 {
		goto N
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	h = base.F64_add(d5, d6)
	O = 1
aT:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = C
	aU = aR + -1
	if 3 < uint64(aU) {
		goto p
	}
	switch base.I32_wrap_i64(aU) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto aU
	}
	aV = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(aV) {
		goto aV
	}
	aW = aV
aW:
	P = aW
O:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	aX = aS + -1
	if 3 < uint64(aX) {
		goto q
	}
	switch base.I32_wrap_i64(aX) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto aX
	}
	aY = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(aY) {
		goto aY
	}
	aZ = aY
aZ:
	Q = aZ
P:
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Q
	a0 = O + -1
	if 3 < uint64(a0) {
		goto r
	}
	switch base.I32_wrap_i64(a0) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto a0
	}
	a1 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(a1) {
		goto a1
	}
	a2 = a1
a2:
	R = a2
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = R
	u = *(*float64)(unsafe.Add(a, uint32(l5)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	a4 = a3 + -1
	if 3 < uint64(a4) {
		goto s
	}
	switch base.I32_wrap_i64(a4) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto a3
	}
	a5 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(a5) {
		goto a4
	}
	a6 = a5
a5:
	S = a6
R:
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = S
	v = *(*float64)(unsafe.Add(a, uint32(l6)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	a8 = a7 + -1
	if 3 < uint64(a8) {
		goto t
	}
	switch base.I32_wrap_i64(a8) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto a6
	}
	a9 = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(a9) {
		goto a7
	}
	ba = a9
a8:
	T = ba
S:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	w = *(*float64)(unsafe.Add(a, uint32(l7)))
	bb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	bc = bb + -1
	if 3 < uint64(bc) {
		goto u
	}
	switch base.I32_wrap_i64(bc) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto a9
	}
	bd = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(bd) {
		goto ba
	}
	be = bd
bb:
	U = be
T:
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = U
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dF
	Fn9895(m, b+960, b+176, b+160, b+144, 6, b+728)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	j = dG
	f = d8
	goto c
Z:
	bz = float64(0)
	aP = 195
	if aO == 0 {
		j = aP
		f = bz
		goto c
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = df
	bZ = Fn10003(m, b+272)
	a = m.M
	if bZ == 0 {
		j = aP
		f = bz
		goto c
	}
	goto z
N:
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ds
	Fn9558(m, b+960, b+208, b+192)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+968))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	h = d7
	O = dt
	goto aT
p:
	P = aR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto O
aU:
	if base.F64_ge(s, float64(0)) == 0 {
		goto bc
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto p
	}
bc:
	du = Fn9997(m, s)
	a = m.M
	P = du
	goto O
aV:
	aW = 9221120237041090560
	goto aW
q:
	Q = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto P
aX:
	if base.F64_ge(t, float64(0)) == 0 {
		goto bd
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto q
	}
bd:
	dv = Fn9997(m, t)
	a = m.M
	Q = dv
	goto P
aY:
	aZ = 9221120237041090560
	goto aZ
r:
	R = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto Q
a0:
	if base.F64_ge(h, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto r
	}
be:
	dw = Fn9997(m, h)
	a = m.M
	R = dw
	goto Q
a1:
	a2 = 9221120237041090560
	goto a2
s:
	S = a3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto R
a3:
	if base.F64_ge(u, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto s
	}
bf:
	dx = Fn9997(m, u)
	a = m.M
	S = dx
	goto R
a4:
	a6 = 9221120237041090560
	goto a5
t:
	T = a7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto S
a6:
	if base.F64_ge(v, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto t
	}
bg:
	dy = Fn9997(m, v)
	a = m.M
	T = dy
	goto S
a7:
	ba = 9221120237041090560
	goto a8
u:
	U = bb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto T
a9:
	if base.F64_ge(w, float64(0)) == 0 {
		goto bh
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto u
	}
bh:
	dz = Fn9997(m, w)
	a = m.M
	U = dz
	goto T
ba:
	be = 9221120237041090560
	goto bb
d:
	V = aj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto A
aa:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bi
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto d
	}
bi:
	dH = Fn9997(m, k)
	a = m.M
	V = dH
	goto A
ab:
	bh = 9221120237041090560
	goto ac
e:
	W = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto B
ad:
	if base.F64_ge(e, float64(0)) == 0 {
		goto bj
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
bj:
	dI = Fn9997(m, e)
	a = m.M
	W = dI
	goto B
ae:
	bk = 9221120237041090560
	goto af
f:
	X = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto C
ag:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
bk:
	dJ = Fn9997(m, f)
	a = m.M
	X = dJ
	goto C
ah:
	bn = 9221120237041090560
	goto ai
g:
	Y = bo<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto D
aj:
	if base.F64_ge(x, float64(0)) == 0 {
		goto bl
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto g
	}
bl:
	dK = Fn9997(m, x)
	a = m.M
	Y = dK
	goto D
ak:
	br = 9221120237041090560
	goto al
h:
	Z = bs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto E
am:
	if base.F64_ge(y, float64(0)) == 0 {
		goto bm
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto h
	}
bm:
	dL = Fn9997(m, y)
	a = m.M
	Z = dL
	goto E
an:
	bv = 9221120237041090560
	goto ao
}
func Fn4233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bo, b, bp, bq, B, d, g, br, h, u, bs, C, D, E, bt, bu int32
	var F, i, bv, j, v, bw, G, H, I, bx, by, bz, bA, bB, bC, bD int32
	var bE, J, k, bF, l, w, bG, K, L, N, bH, O, n, bI, o, x int32
	var bJ, P, Q, R, bK, bL, bM, S, bN, T, p, bO, q, y, bP, U int32
	var V, W, bQ, X, r, bR, s, z, bS, Y, Z, aa, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var c, cn, co, cp, cq, ab, cr, cs, ct, ac, cu, cv, cw, cx, t, ad int64
	var cy, cz, cA, cB, ae, cC, cD, af, ag, cE, cF, cG, cH, ah, cI, cJ int64
	var ai, cK, cL, cM, cN, aj, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, A, c0, ak, c1, c2, al, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, am, dn, an, ao int64
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, ap, aq, e, dA int64
	var dB, ar, as, f, at, dC, dD, au, dE, dF, av, aw, dG, dH, ax, ay int64
	var dI, dJ, dK, dL, az, aA, dM, dN, dO, dP, dQ, dR, aB, dS, dT, aC int64
	var dU, dV, aD, aE, aF, aG, aH, aI, dW, dX, dY, dZ, aJ, d0, d1, aK int64
	var d2, d3, aL, aM, d4, d5, d6, d7, aN, aO, aP, aQ, d8, d9, aR, aS int64
	var ea, eb, ec, ed, ee, ef, aT, eg, eh, aU, ei, ej, aV, aW, aX, aY int64
	var aZ, a0, ek, el, em, en, eo, ep, a1 int64
	var eq, er, es, et, a2, a3, a4, a5, a6, a7, eu, ev, ew, ex, ey, ez float64
	var eA, eB, eC, eD, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj float64
	var bk, bl, bm, bn float64
	bo = m.G0
	b = bo - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1440) {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bp-(b+1440)) < 131073 {
		goto l
	}
	Fn8678(m, b+1440)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
l:
	c = 0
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
	B = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	eq = *(*float64)(unsafe.Add(a, uint32(l3)))
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cn == 7 {
		goto z
	}
	g = B
A:
	if g == 0 {
		h = B
		goto B
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = br
B:
	if h == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[26])))
	if int32(uint32(u)>>16) != h {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	C = d + bs
	D = u & 65535
	E = D << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = co
	er = *(*float64)(unsafe.Add(a, uint32(C+E+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = er
C:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ab
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cr
	if ab&4294967167 != 67 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bu == 0 {
		goto E
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
d:
	m.G0 = b + 3488
	return
a:
	return
z:
	g = base.I32_trunc_sat_f64_u(eq)
	goto A
m:
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cq
	Fn9162(m, b+1216, b+1040, 130592, 4165584)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto C
D:
	F = 0
	es = *(*float64)(unsafe.Add(a, uint32(l3)))
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cu == 7 {
		goto F
	}
	i = F
G:
	if i == 0 {
		j = F
		goto H
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = bv
H:
	if j == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[27])))
	if int32(uint32(v)>>16) != j {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	G = d + bw
	H = v & 65535
	I = H << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cv
	et = *(*float64)(unsafe.Add(a, uint32(G+I+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = et
I:
	t = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = t
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = t
	if 1 < uint64(t+-1) {
		goto J
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) != 1 {
		goto e
	}
K:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cD
	Fn10157(m, b+1216, b+992, 127232, 4165728)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = af
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cF
	Fn10157(m, b+1424, b+976, 127208, 4165800)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cH
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(ah+-1) {
		goto L
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) != 1 {
		goto f
	}
g:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cP
	J = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l3)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cQ == 7 {
		goto M
	}
	k = J
N:
	if k == 0 {
		l = J
		goto O
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = bF
O:
	if l == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[28])))
	if int32(uint32(w)>>16) != l {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	K = d + bG
	L = w & 65535
	N = L << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cR
	ev = *(*float64)(unsafe.Add(a, uint32(K+N+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ev
P:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cV
	O = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l3)))
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cW == 7 {
		goto Q
	}
	n = O
R:
	if n == 0 {
		o = O
		goto S
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = bI
S:
	if o == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[29])))
	if int32(uint32(x)>>16) != o {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	P = d + bJ
	Q = x & 65535
	R = Q << 3
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cX
	ex = *(*float64)(unsafe.Add(a, uint32(P+R+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ex
T:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = A
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c0
	if base.I32_wrap_i64(A) != 4 {
		goto U
	}
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ak
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c2
	al = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ak
	Fn9070(m, b+1312, 1, b+880, b+864)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
V:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c7
	Fn9870(m, b+1360, b+848, b+832, b+816)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dc
	T = 0
	ez = *(*float64)(unsafe.Add(a, uint32(l3)))
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dd == 7 {
		goto W
	}
	p = T
X:
	if p == 0 {
		q = T
		goto Y
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = bO
Y:
	if q == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[30])))
	if int32(uint32(y)>>16) != q {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	U = d + bP
	V = y & 65535
	W = V << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = de
	eA = *(*float64)(unsafe.Add(a, uint32(U+W+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = eA
Z:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = di
	X = 0
	eB = *(*float64)(unsafe.Add(a, uint32(l3)))
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dj == 7 {
		goto aa
	}
	r = X
ab:
	if r == 0 {
		s = X
		goto ac
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = bR
ac:
	if s == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+s<<2&28)+uint32(_consts[31])))
	if int32(uint32(z)>>16) != s {
		goto r
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	Y = d + bS
	Z = z & 65535
	aa = Z << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dk
	eC = *(*float64)(unsafe.Add(a, uint32(Y+aa+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = eC
ad:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = am
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dn
	if am != 1 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_add(eD, float64(1))
af:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = du
	Fn9870(m, b+1296, b+736, b+720, b+704)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dz
	Fn10157(m, b+1216, b+688, 214592, 4166160)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aq
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ap
	Fn8967(m, b+1280, b+672, b+656, b+640)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dB
	Fn10157(m, b+1216, b+624, 214592, 4166232)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = as
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ar
	Fn8967(m, b+1264, b+608, b+592, b+576)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(at+-1) {
		goto ag
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto s
	}
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(aJ+-1) {
		goto ah
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto t
	}
c:
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cm == 0 {
		goto ai
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ep
	goto d
E:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto d
F:
	i = base.I32_trunc_sat_f64_u(es)
	goto G
n:
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cx
	Fn9162(m, b+1216, b+1024, 214592, 4165656)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto I
e:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz == 0 {
		goto aj
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cB
	goto d
J:
	if t == 0 {
		goto e
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cz
	by = Fn10003(m, b+1008)
	a = m.M
	if by != 0 {
		goto K
	}
	goto e
aj:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto d
f:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(ai+-1) {
		goto ak
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto g
	}
u:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bE == 0 {
		goto al
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cN
	goto d
L:
	if ah == 0 {
		goto f
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cJ
	bC = Fn10003(m, b+960)
	a = m.M
	if bC != 0 {
		goto g
	}
	goto f
ak:
	if ai == 0 {
		goto u
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cL
	bD = Fn10003(m, b+944)
	a = m.M
	if bD != 0 {
		goto g
	}
	goto u
al:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto d
M:
	k = base.I32_trunc_sat_f64_u(eu)
	goto N
o:
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cT
	Fn9162(m, b+1216, b+928, 455704, 4165872)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto P
Q:
	n = base.I32_trunc_sat_f64_u(ew)
	goto R
p:
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cZ
	Fn9162(m, b+1216, b+912, 130592, 4165944)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto T
U:
	if A == 1 {
		S = b + 1328
		goto am
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c4
	Fn9067(m, b+1216, b+896)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	S = b + 1216
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	ey = *(*float64)(unsafe.Add(a, uint32(S)))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_add(ey, float64(-1))
	goto V
W:
	p = base.I32_trunc_sat_f64_u(ez)
	goto X
q:
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dg
	Fn9162(m, b+1216, b+800, 455704, 4166016)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto Z
aa:
	r = base.I32_trunc_sat_f64_u(eB)
	goto ab
r:
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dm
	Fn9162(m, b+1216, b+784, 130592, 4166088)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto ad
ae:
	an = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ao
	do = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ao
	Fn9558(m, b+1216, b+768, b+752)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dr
	goto af
s:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(au+-1) {
		goto an
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto v
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(aB+-1) {
		goto ao
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto w
	}
	goto b
ag:
	if at == 0 {
		goto b
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dD
	b0 = Fn10003(m, b+560)
	a = m.M
	if b0 == 0 {
		goto b
	}
	goto s
v:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	Fn10157(m, b+1344, b+528, 216960, 4166304)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dH
	Fn10157(m, b+1216, b+512, 214592, 4166520)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ax
	Fn10157(m, b+1248, b+496, 127232, 4166592)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dL
	Fn4234(m, b+1232, b+480, b+464)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = az
	aA = 4691699678603902976
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dR
	Fn9876(m, b+1216, b+448, b+432, b+416, b+400)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto h
an:
	if au == 0 {
		goto h
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dF
	b1 = Fn10003(m, b+544)
	a = m.M
	if b1 == 0 {
		goto h
	}
	goto v
w:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(aC+-1) {
		goto ap
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) != 1 {
		goto i
	}
	goto b
ao:
	if aB == 0 {
		goto b
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dT
	b7 = Fn10003(m, b+384)
	a = m.M
	if b7 == 0 {
		goto b
	}
	goto w
i:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	Fn10157(m, b+1216, b+352, 216960, 4166664)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aG
	aH = 4691699678603902976
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dZ
	Fn9876(m, b+1216, b+336, b+320, b+304, b+288)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
ap:
	if aC == 0 {
		goto i
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dV
	b8 = Fn10003(m, b+368)
	a = m.M
	if b8 != 0 {
		goto b
	}
	goto i
t:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(aK+-1) {
		goto aq
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		goto x
	}
j:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(aT+-1) {
		goto ar
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto y
	}
	goto c
ah:
	if aJ == 0 {
		goto c
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d1
	cb = Fn10003(m, b+272)
	a = m.M
	if cb == 0 {
		goto c
	}
	goto t
x:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	Fn10157(m, b+1216, b+240, 216960, 4166736)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d7
	Fn10157(m, b+1216, b+224, 214592, 4166808)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	Fn10157(m, b+1216, b+208, 127208, 4166880)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aQ
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	Fn4234(m, b+1232, b+192, b+176)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aR
	aS = 4686389037441744896
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	Fn9876(m, b+1216, b+160, b+144, b+128, b+112)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto j
aq:
	if aK == 0 {
		goto j
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d3
	cc = Fn10003(m, b+256)
	a = m.M
	if cc == 0 {
		goto j
	}
	goto x
y:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(aU+-1) {
		goto as
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		goto k
	}
	goto c
ar:
	if aT == 0 {
		goto c
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eh
	ci = Fn10003(m, b+96)
	a = m.M
	if ci == 0 {
		goto c
	}
	goto y
k:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	Fn10157(m, b+1216, b+64, 216960, 4166952)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aY
	aZ = 4686389037441744896
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b))) = en
	Fn9876(m, b+1216, b+48, b+32, b+16, b)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto c
as:
	if aU == 0 {
		goto k
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ej
	cj = Fn10003(m, b+80)
	a = m.M
	if cj != 0 {
		goto c
	}
	goto k
ai:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto d
}
func Fn5121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bq, b, br, bs, bt, bu, f, g, bv, bw, bx, by, bz, bA, bB, bC int32
	var q, V, bD, bE, bF, r, W, bG, bH, bI, X, B, s, Y, C, Z int32
	var d, aa, bJ, bK, ab, bL, D, bM, bN, bO, ac, bP, bQ, h, ad, i int32
	var bR, bS, bT, ae, bU, bV, bW, bX, bY, bZ, af, b0, E, F, ag, G int32
	var e, ah, b1, b2, ai, b3, b4, b5, b6, b7, aj, b8, p, b9, ak, ca int32
	var al, cb, cc, am, cd, an, ce, cf int32
	var c, ao, cg, ch, ap, aq, ci, cj, ar, ck, cl, cm, cn, co, cp, cq int64
	var as, cr, cs, at, au, ct, cu, v, cv, cw, cx, H, w, cy, cz, cA int64
	var cB, cC, cD, av, cE, cF, cG, cH, cI, cJ, cK, cL, aw, ax, cM, cN int64
	var ay, cO, cP, cQ, cR, cS, cT, cU, cV, az, aA, cW, cX, aB, aC, aD int64
	var j, cY, cZ, c0, c1, k, aE, aF, c2, c3, aG, aH, c4, aI, c5, aJ int64
	var x, l, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, dl, dm, dn, aK, aL, do, aM, dp, dq, dr, I, ds, dt, du, dv int64
	var dw, aN, aO, dx, dy, aP, aQ, n, dz, J, aR, dA, dB, K, dC, dD int64
	var L, o, aS, aT, dE, dF, t, y, aU, dG, dH, dI, dJ, dK, dL, aV int64
	var dM, dN, aW, z, dO, dP, dQ, dR, dS, dT, dU, aX, dV, dW, N, dX int64
	var dY, dZ, aY, d0, d1, d2, aZ, d3, d4, d5, d6, d7, d8, a0, a1, d9 int64
	var ea, a2, a3, eb, ec int64
	var a4, a5, ed, a6, a7, a8, a9, ba, ee, O, P, ef, Q, bb, R, bc float64
	var eg, bd, eh, ei, be, bf, u, bg, bh, ej, ek, el, em, bi, en, S float64
	var T, bj, bk, A, eo, bl, bm, ep, bn, bo, U, bp, eq float64
	bq = m.G0
	b = bq - 3504
	m.G0 = b
	if 33030144 <= uint32(b+1440) {
		goto B
	}
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(br-(b+1440)) < 131073 {
		goto B
	}
	Fn8678(m, b+1440)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
B:
	c = 0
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
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ao+-1) {
		goto G
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) != 1 {
		goto h
	}
H:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + l2
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	ed = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ar
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ck
	Fn10157(m, b+1392, b+992, 128408, 2923008)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cm
	Fn10157(m, b+1376, b+976, 97528, 2923080)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cq
	Fn9878(m, b+1424, b+960, b+944)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(as+-1) {
		goto I
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) != 1 {
		goto i
	}
J:
	a8 = *(*float64)(unsafe.Add(a, uint32(l7)))
	v = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(v+-1) {
		goto K
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(l7)))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) != 1 {
		goto j
	}
	H = v
	O = a8
C:
	P = base.F64_convert_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l7))) = O
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = w
	cy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = w
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cD
	Fn9876(m, b+1360, b+896, b+880, b+864, b+848)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if bC != 0 {
		goto L
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(ef) == 0 {
		goto c
	}
L:
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	Q = *(*float64)(unsafe.Add(a, uint32(g)+24))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = Q
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	av = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if av != 1 {
		goto M
	}
	if q != 1 {
		goto d
	}
	if base.F64_ne(bb, Q) != 0 {
		goto d
	}
k:
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF == 0 {
		goto N
	}
	aw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aw
	cM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cN
	Fn10004(m, l0, b+768, b+752)
	a = m.M
b:
	m.G0 = b + 3504
	return
a:
	return
h:
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu == 0 {
		goto O
	}
	ap = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cj
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
G:
	if ao == 0 {
		goto h
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ch
	bt = Fn10003(m, b+1008)
	a = m.M
	if bt != 0 {
		goto H
	}
	goto h
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz == 0 {
		goto P
	}
	at = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	ct = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cu
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
I:
	if as == 0 {
		goto i
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cs
	by = Fn10003(m, b+928)
	a = m.M
	if by != 0 {
		goto J
	}
	goto i
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	Fn9120(m, b+1408, 2)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	H = cx
	O = ee
	goto C
K:
	if v == 0 {
		goto j
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cw
	bA = Fn10003(m, b+912)
	a = m.M
	if bA != 0 {
		H = v
		O = a8
		goto C
	}
	goto j
e:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cf == 0 {
		goto Q
	}
	a2 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a2
	a3 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ec
	Fn10004(m, l0, b+672, b+656)
	a = m.M
	goto b
c:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = az
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1432)))
	if aA == 72 {
		goto R
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cX
	Fn9115(m, b+3488, b+640)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	Fn10116(m, b+624)
	a = m.M
R:
	X = base.I32_trunc_sat_f64_u(eg)
	B = f + X
	s = 0
	aD = 0
	bd = float64(0)
f:
	eh = *(*float64)(unsafe.Add(a, uint32(l5)))
	Y = base.I32_trunc_sat_f64_u(eh)
	C = f + Y
	Z = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	d = s
l:
	if aA != 72 {
		goto S
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa <= d {
		goto m
	}
	if uint32(aa) <= uint32(d) {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bJ) <= uint32(d) {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+bK+d<<3)))
	if j == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(j) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = j
o:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aH
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c4
	if base.I32_wrap_i64(aH) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(X)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c5
	Fn9424(m, b+1328, b+576, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
U:
	h = d + 1
p:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aJ
	x = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = x
	if Z != 72 {
		goto V
	}
	if x != 1 {
		goto q
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.F64_gt(u, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto D
	}
	i = base.I32_trunc_sat_f64_u(u)
W:
	if 2147483646 < uint32(i) {
		goto E
	}
	if base.F64_ne(u, base.F64_convert_i32_u(i)) != 0 {
		goto E
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bR) <= uint32(i) {
		goto r
	}
	bS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bS) <= uint32(i) {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+bT+i<<3)))
	if l == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(l) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = l
s:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aL
	do = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = do
	if base.I32_wrap_i64(aL) != 0 {
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(Y)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dp
	Fn9424(m, b+1296, b+464, i)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
Y:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dr
t:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = I
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ds
	if 1 < uint64(I+-1) {
		goto Z
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) != 1 {
		d = h
		goto l
	}
aa:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dw
	Fn8719(m, b+3488, b+432)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	if base.F64_eq(ej, float64(0)) != 0 {
		goto ab
	}
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aN
	af = 0
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1336)))
	if aO == 72 {
		E = af
		goto ac
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dy
	Fn9115(m, b+3488, b+320)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	Fn10116(m, b+304)
	a = m.M
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	E = base.I32_trunc_sat_f64_u(ek)
ac:
	F = f + E
	el = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	ag = base.I32_trunc_sat_f64_u(el)
	G = f + ag
	e = af
u:
	if aO != 72 {
		goto ad
	}
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if ah <= e {
		goto v
	}
	if uint32(ah) <= uint32(e) {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(b1) <= uint32(e) {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = *(*int64)(unsafe.Add(a, uint32(f+b2+e<<3)))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto ae
	}
	K = 1
	S = base.F64_reinterpret_i64(n)
F:
	t = K
	A = S
	p = e + 1
w:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = A
	eo = *(*float64)(unsafe.Add(a, uint32(g)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = t
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = y
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aU
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dL
	Fn9933(m, b+1088, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(aV+-1) {
		goto af
	}
	ak = 1
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != ak {
		e = p
		goto u
	}
	al = ak
ag:
	N = 2
	U = float64(1)
	am = al
ah:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if dX != 0 {
		goto ai
	}
	if E == 0 {
		goto aj
	}
ai:
	Fn10117(m)
	a = m.M
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dZ
	Fn9116(m, b+3488, b+144)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
aj:
	if am == 0 {
		s = h
		aD = N
		bd = U
		goto f
	}
	aY = N
	bp = U
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bp
	an = 1
al:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if d0 != 0 {
		goto am
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.I32_trunc_sat_f64_u(eq) == 0 {
		goto an
	}
am:
	Fn10117(m)
	a = m.M
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d2
	Fn9116(m, b+3488, b+128)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
an:
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if an == 0 {
		goto ao
	}
	if aZ == 0 {
		goto ap
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d6
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	R = *(*float64)(unsafe.Add(a, uint32(g)+40))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = base.I64_extend_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = R
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if ay != 1 {
		goto aq
	}
	if r != 1 {
		goto c
	}
	if base.F64_eq(bc, R) != 0 {
		goto e
	}
	goto c
M:
	V = base.I32_wrap_i64(av)
	if V&-129 != 67 {
		goto ar
	}
	if q&127 == 67 {
		goto as
	}
ar:
	if V != q {
		goto d
	}
	if q != 4 {
		goto at
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cH
	bD = Fn10146(m, b+832, b+816)
	a = m.M
	if bD != 0 {
		goto d
	}
	goto k
at:
	if base.I32_trunc_sat_f64_u(bb) != base.I32_trunc_sat_f64_u(Q) {
		goto d
	}
	goto k
as:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cL
	bE = Fn10130(m, b+800, b+784)
	a = m.M
	if bE != 0 {
		goto k
	}
	goto d
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aq:
	W = base.I32_wrap_i64(ay)
	if W&-129 != 67 {
		goto au
	}
	if r&127 == 67 {
		goto av
	}
au:
	if W != r {
		goto c
	}
	if r != 4 {
		goto aw
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cR
	bG = Fn10146(m, b+736, b+720)
	a = m.M
	if bG == 0 {
		goto e
	}
	goto c
aw:
	if base.I32_trunc_sat_f64_u(bc) == base.I32_trunc_sat_f64_u(R) {
		goto e
	}
	goto c
av:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cV
	bH = Fn10130(m, b+704, b+688)
	a = m.M
	if bH == 0 {
		goto c
	}
	goto e
m:
	an = 0
	goto al
n:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = aG
	goto o
S:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cZ
	Fn9207(m, b+3488, b+608)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c1
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	D = f + base.I32_trunc_sat_f64_u(ei)
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bM) < 3 {
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bN) <= 2 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+bO)+16))
	if k == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(k) {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = k
y:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(aF+-1) {
		goto ay
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto m
	}
	h = d
	goto p
T:
	if j&4398046511104 != 0 {
		ab = b + 3488
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
x:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aE
	goto y
ax:
	if k&4398046511104 != 0 {
		ac = b + 1152
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto y
ay:
	if aF == 0 {
		h = d
		goto p
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c3
	bP = Fn10003(m, b+592)
	a = m.M
	if bP != 0 {
		goto m
	}
	h = d
	goto p
r:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = aK
	goto s
q:
	di = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dl
	Fn9878(m, b+3488, b+528, b+512)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dn
	goto t
V:
	if Z&-129 != 67 {
		goto q
	}
	if x != 1 {
		goto q
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = df
	Fn9060(m, b+3488, b+560, b+544)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dh
	goto t
D:
	if base.F64_gt(u, float64(0)) != 0 {
		goto az
	}
	ad = 0
aA:
	i = ad
	goto W
az:
	ad = -1
	goto aA
E:
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c9
	Fn9878(m, b+3488, b+496, b+480)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = db
	goto t
X:
	if l&4398046511104 != 0 {
		ae = b + 3488
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto s
Z:
	if I == 0 {
		d = h
		goto l
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = du
	bY = Fn10003(m, b+448)
	a = m.M
	if bY == 0 {
		d = h
		goto l
	}
	goto aa
v:
	N = aD
	U = bd
	am = 0
	goto ah
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = P
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	ep = *(*float64)(unsafe.Add(a, uint32(g)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ep
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = z
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dU
	Fn9933(m, b+1056, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(aX+-1) {
		goto aB
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) != 1 {
		s = h
		goto f
	}
aC:
	aY = 2
	bp = float64(1)
	goto ak
aD:
	al = 1
	goto ag
ad:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dD
	Fn9207(m, b+3488, b+288)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	T = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(b5) < 3 {
		goto z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(b6) <= 2 {
		goto z
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	o = *(*int64)(unsafe.Add(a, uint32(f+b7)+16))
	if o == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(o) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = o
A:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aT+-1) {
		goto aF
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto v
	}
	t = L
	A = T
	p = e
	goto w
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(ag)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dA
	Fn9424(m, b+3488, b+256, e)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	en = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	K = dB
	S = en
	goto F
ae:
	if n&4398046511104 == 0 {
		goto aG
	}
	ai = b + 3488
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	em = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	J = dz
	bi = em
aH:
	if base.I32_wrap_i64(J) != 0 {
		K = J
		S = bi
		goto F
	}
	goto g
aG:
	J = int64(uint64(n)>>43) & 255
	bi = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto aH
z:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aS
	goto A
aE:
	if o&4398046511104 != 0 {
		aj = b + 1104
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto A
aF:
	if aT == 0 {
		t = L
		A = T
		p = e
		goto w
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dF
	b8 = Fn10003(m, b+272)
	a = m.M
	if b8 != 0 {
		goto v
	}
	t = L
	A = T
	p = e
	goto w
af:
	if aV == 0 {
		e = p
		goto u
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dN
	ca = Fn10003(m, b+160)
	a = m.M
	if ca == 0 {
		e = p
		goto u
	}
	goto aD
aB:
	if aX == 0 {
		s = h
		goto f
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dW
	cc = Fn10003(m, b+336)
	a = m.M
	if cc == 0 {
		s = h
		goto f
	}
	goto aC
ao:
	if aZ == 0 {
		goto aI
	}
	a0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a0
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ea
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
ap:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d8
	goto b
aI:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
}
func Fn5549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var a7, b, a8, a9, e, d, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, B, C, bl, bm, t, u, bn, D, bo, h, bp, bq, E, br, bs int32
	var F, i, bt, bu, G, bv, bw, bx, H, I, J, by, v, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, K, L, bJ, bK, bL, bM, w, bN, x int32
	var y, N, z, f, O, P, bO, bP, Q, bQ, bR, bS, bT, R, S, bU int32
	var bV, bW, bX, bY, bZ, b0, q, r, T, b1, b2, b3, b4, b5, o, s int32
	var b6, b7 int32
	var c, U, b8, b9, ca, V, cb, cc, cd, W, ce, cf, cg, X, ch, ci int64
	var Y, cj, ck, cl, Z, cm, cn, aa, co, cp, ab, cq, cr, cs, ct, ac int64
	var ad, cu, cv, cw, cx, cy, ae, cz, cA, cB, af, cC, cD, cE, cF, cG int64
	var ag, ah, ai, cH, aj, cI, cJ, cK, cL, cM, ak, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, cY, cZ, n, al, am, an, ao, c0, A, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, ap, aq, ar, as, dp, dq, at, dr, ds int64
	var dt, au, g, av, du, dv, dw, aw, ax, dx, dy, ay, az, k, dz, dA int64
	var l, aA, aB, dB, dC, dD, dE, dF, aC, dG, dH, aD, aE, aF, aG, aH int64
	var dI, dJ, dK, dL, dM, dN, aI, dO, dP, dQ, dR, dS, aJ, dT, dU, dV int64
	var dW, dX, dY, dZ, aK, aL, aM, d0, aN, d1, d2, d3, aO, aP, j, d4 int64
	var d5, d6, d7, d8, d9 int64
	var ea, eb, ec, aQ, aR, ed, aS, aT, aU, aV, aW, aX, ee, ef, eg, aY float64
	var eh, ei, ej, ek, aZ, p, el, a0, a1, em, en, eo, a2, a3, a4, a5 float64
	var a6, ep float64
	_ = b6
	a7 = m.G0
	b = a7 - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a8-(b+1648)) < 131073 {
		goto q
	}
	Fn8678(m, b+1648)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
q:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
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
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l2
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ea = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = U
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ca
	Fn9886(m, b+1632, b+1096, b+1080)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	eb = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = V
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cd
	Fn9886(m, b+1600, b+1064, b+1048)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	ec = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = W
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cg
	Fn9887(m, b+1408, b+1032, b+1016)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(X+-1) {
		goto w
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l6)))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto r
	}
f:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(Z+-1) {
		goto x
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto s
	}
b:
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	ee = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ad
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cu
	Fn10157(m, b+1568, b+904, 622128, 4644528)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cy
	Fn9900(m, b+1584, b+888, b+872)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(B)
	C = e + B
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(C)+1120)))
	ef = *(*float64)(unsafe.Add(a, uint32(C)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ae
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cz
	Fn10157(m, b+1552, b+856, 487464, 4644600)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cB
	af = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if base.B2i32(af == 0) == 0 {
		goto y
	}
	aY = float64(0)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = aY
	cC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if cC&4294967167 != 67 {
		goto A
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cE
B:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4693592762749026304
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 4693592968907456512
	t = 3
	Fn10143(m, b+1408, t, b+1360)
	a = m.M
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	u = Fn10106(m, 0, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(l2)
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	D = e + bn
	ei = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[33]))))
	Fn9120(m, b+1472, t)
	a = m.M
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	h = e + base.I32_trunc_sat_f64_u(ej)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bo)
	bp = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bp)
	bq = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = ei
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(t)
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if E != 0 {
		goto C
	}
	br = Fn10115(m, 622344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(br)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aj
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cK
	Fn9394(m, b+1408, b+824, 2378400, b+808)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
D:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cM
	Fn10112(m, u, 0, b+792)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+u))) = 1
	F = 3
	Fn9120(m, b+1456, F)
	a = m.M
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	i = e + base.I32_trunc_sat_f64_u(ek)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cH)
	bt = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bt)
	bu = 72
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(bu)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693592419151642624
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = eh
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(u)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if G != 0 {
		goto E
	}
	bv = Fn10115(m, 622384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(bv)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ak
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cP
	Fn9394(m, b+1408, b+776, 2378472, b+760)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
F:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cX
	Fn9876(m, b+1408, b+744, b+728, b+712, b+696)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	H = 0
	I = Fn10106(m, H, 2)
	a = m.M
	J = e + I
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cZ
	Fn10157(m, b+1616, b+680, 622144, 4646184)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 72
	aZ = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aZ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = n
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	al = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	am = al + -1
	if 3 < uint64(am) {
		goto g
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	an = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(an) {
		goto H
	}
	ao = an
I:
	A = ao
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = A
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c6
	Fn9927(m, b+1296, 2, v+7372, b+664, bz, b+648, b+632, 1, b+1240)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = da
	Fn9212(m, b+1408, b+616, b+600)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = aZ
	bC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bC == 0 {
		goto J
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dc
	Fn10157(m, b+1536, b+584, 317672, 4646256)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dg
	Fn9881(m, b+1408, b+568, b+552)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = di
K:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = do
	Fn10157(m, b+1408, b+520, 622144, 4646688)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aq
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	Fn5547(m, b+1440, bH, b+504)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	K = 0
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if ar == 0 {
		w = K
		goto u
	}
	if ar != 7 {
		goto L
	}
	L = 0
	el = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(el) == L {
		w = L
		goto u
	}
L:
	as = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(as+-1) {
		goto M
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l6)))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto v
	}
h:
	bL = Fn10113(m, v+7429, l2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(bL)
	au = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = au
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g
	av = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	du = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	Fn5549(m, b+1408, b+440, l2, b+424, b+408, b+392, b+376)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	w = 1
u:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aw
	en = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1560)))
	if ax == 72 {
		x = K
		goto N
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dy
	Fn9115(m, b+1408, b+360)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	Fn10116(m, b+344)
	a = m.M
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	x = base.I32_trunc_sat_f64_u(eo)
N:
	y = e + x
	N = base.I32_trunc_sat_f64_u(en)
	z = e + N
	f = 0
	O = w
O:
	if ax != 72 {
		goto P
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if P <= f {
		goto i
	}
	if uint32(P) <= uint32(f) {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bO) <= uint32(f) {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bP+f<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = k
k:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aM
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d0
	if base.I32_wrap_i64(aM) != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = base.F64_convert_i32_u(N)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d1
	Fn9424(m, b+1408, b+88, f)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d3
R:
	o = b + 1536
	s = f + 1
l:
	aO = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aO
	if O&1 != 0 {
		goto S
	}
	b6 = Fn10113(m, v+7429, l2)
	a = m.M
S:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = j
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	d8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	Fn5549(m, b+1408, b+72, l2, b+56, b+40, b+24, b+8)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		f = s
		O = 1
		goto O
	}
a:
	return
r:
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ed = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Y
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cl
	Fn9887(m, b+1408, b+984, b+968)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto f
w:
	if X == 0 {
		goto f
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ci
	bd = Fn10003(m, b+1000)
	a = m.M
	if bd == 0 {
		goto f
	}
	goto r
c:
	m.G0 = b + 3696
	return
s:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(aa+-1) {
		goto T
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) != 1 {
		goto m
	}
d:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi == 0 {
		goto U
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	goto c
x:
	if Z == 0 {
		goto b
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cn
	bf = Fn10003(m, b+952)
	a = m.M
	if bf == 0 {
		goto b
	}
	goto s
m:
	ab = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(ab+-1) {
		goto V
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l6)))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto b
	}
	goto d
T:
	if aa == 0 {
		goto m
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cp
	bg = Fn10003(m, b+936)
	a = m.M
	if bg != 0 {
		goto d
	}
	goto m
V:
	if ab == 0 {
		goto d
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cr
	bh = Fn10003(m, b+920)
	a = m.M
	if bh != 0 {
		goto b
	}
	goto d
U:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto c
y:
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aY = base.F64_convert_i32_u(base.B2i32(af != 7) | base.B2i32(base.I32_trunc_sat_f64_u(eg) != 0))
	goto z
A:
	cF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cG
	Fn9072(m, b+1408, b+840)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(E)
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(G)
	goto F
g:
	A = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto t
G:
	if base.F64_ge(p, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto g
	}
W:
	c0 = Fn9997(m, p)
	a = m.M
	A = c0
	goto t
H:
	ao = 9221120237041090560
	goto I
J:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dk
	Fn9073(m, b+1408, b+536)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dm
	goto K
v:
	at = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	em = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = at
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dt
	Fn9887(m, b+1408, b+472, b+456)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto h
M:
	if as == 0 {
		goto h
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dq
	bJ = Fn10003(m, b+488)
	a = m.M
	if bJ == 0 {
		goto h
	}
	goto v
j:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aL
	goto k
i:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if dD != 0 {
		goto X
	}
	if x == 0 {
		goto Y
	}
X:
	Fn10117(m)
	a = m.M
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dF
	Fn9116(m, b+1408, b+296)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
Y:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(aC+-1) {
		goto Z
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) != 1 {
		goto n
	}
e:
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b4 == 0 {
		goto aa
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dZ
	goto c
P:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dA
	Fn9207(m, b+1520, b+328)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bR) < 3 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bS) <= 2 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+bT)+16))
	if l == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(l) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = l
p:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	if 1 < uint64(aB+-1) {
		goto ac
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1160))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) != 1 {
		o = b + 1520
		s = f
		goto l
	}
	goto i
Q:
	if k&4398046511104 != 0 {
		Q = b + 1408
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
o:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aA
	goto p
ab:
	if l&4398046511104 != 0 {
		R = b + 1160
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto p
ac:
	S = b + 1520
	if aB == 0 {
		o = S
		s = f
		goto l
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dC
	bU = Fn10003(m, b+312)
	a = m.M
	if bU == 0 {
		o = S
		s = f
		goto l
	}
	goto i
n:
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aD
	a6 = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = a6
	if aD != 72 {
		goto ad
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(a6))+12))
	if bX == 0 {
		goto ae
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	Fn10157(m, b+1408, b+200, 111680, 4646760)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dL
	Fn9870(m, b+1408, b+184, b+168, b+152)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto e
Z:
	if aC == 0 {
		goto n
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dH
	bW = Fn10003(m, b+280)
	a = m.M
	if bW != 0 {
		goto e
	}
	goto n
ad:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dS
	Fn10157(m, b+1408, b+264, 111680, 6266832)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = ep
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dX
	Fn9870(m, b+1408, b+248, b+232, b+216)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto e
ae:
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	q = Fn10049(m, b0, 72)
	a = m.M
	r = e + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	T = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	dM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dN
	Fn10109(m, q, T, b+136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = base.F64_convert_i32_u(q)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dQ
	Fn9301(m, b+1408, b+120, b+104)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto e
aa:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
}
func Fn5896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bh, b, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, d, k, bx, u, by, D, g, bz, bA, E, bB, bC, F, h, bD int32
	var bE, G, bF, bG, bH, H, I, bI, bJ, bK, bL, J, K, L, bM, bN int32
	var N, bO, bP, bQ, bR, bS, bT, n, q, bU, e, O, bV, bW, bX, bY int32
	var bZ, b0, b1, P, b2, v, w, Q, x, f, R, b3, b4, S, b5, b6 int32
	var b7, b8, T, U, b9, ca, cb, cc, cd, o, r, ce, cf, cg, ch, ci int32
	var c, cj, ck, cl, cm, cn, co, V, W, X, Y, l, Z, aa, ab, cp int64
	var cq, cr, cs, ac, ct, cu, cv, cw, cx, cy, ad, ae, cz, cA, af, ag int64
	var cB, cC, cD, cE, cF, cG, cH, cI, ah, ai, aj, ak, cJ, cK, al, cL int64
	var am, an, ao, cM, cN, ap, aq, cO, cP, cQ, cR, cS, ar, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, as, c6, c7, c8, at, c9 int64
	var da, db, au, av, aw, ax, ay, dc, az, aA, dd, de, df, dg, dh, di int64
	var dj, aB, aC, aD, dk, aE, aF, y, z, dl, dm, dn, do, s, dp, dq int64
	var dr, ds, aG, dt, du, dv, dw, dx, dy, aH, dz, dA, dB, dC, aI, aJ int64
	var dD, dE, aK, aL, aM, dF, A, aN, aO, dG, dH, aP, aQ, dI, aR, dJ int64
	var dK, aS, aT, dL, aU, i, dM, dN, j, aV, aW, dO, dP, dQ, dR, dS int64
	var dT, dU, aX, aY, dV, dW, aZ, a0, dX, a1, dY, a2, a3, a4, a5, dZ int64
	var d0, a6, a7, t, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var eb, B, ec, ed, a8, a9, ee, ba, ef, C, eg, bb, p, eh, bc, bd float64
	var ei, ej, ek, be, bf, bg, el, em float64
	bh = m.G0
	b = bh - 3824
	m.G0 = b
	if 33030144 <= uint32(b+1776) {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bi-(b+1776)) < 131073 {
		goto i
	}
	Fn8678(m, b+1776)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
i:
	c = 0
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
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ck
	Fn10157(m, b+1744, b+1192, 3152, 5227440)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cm
	Fn10157(m, b+1728, b+1176, 597000, 5227512)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = co
	Fn10157(m, b+1712, b+1160, 596928, 5227584)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = V
	X = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = X
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Y
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = l
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = l
	Fn8869(m, b+1696, b+1144, b+1128, b+1112)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ab
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aa
	Fn5889(m, b+1696, l1, b+1096, b+1080)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cs
	Fn5886(m, b+1680, l1, b+1064)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if ac == 0 {
		goto j
	}
	if ac != 7 {
		goto o
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(eb) == 0 {
		goto j
	}
o:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cu
	Fn10157(m, b+1408, b+1048, 680504, 5227656)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cy
	Fn10157(m, b+1408, b+1032, 680440, 5227728)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ad
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cA
	Fn10157(m, b+1408, b+1016, 680472, 5227800)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = af
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cB
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cG
	Fn5884(m, b+1632, l1, b+1000, b+984, b+968)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cI
	Fn10157(m, b+1408, b+952, 127048, 5229024)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ah
	Fn10157(m, b+1408, b+936, 622488, 5229096)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ak
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aj
	Fn9900(m, b+1616, b+920, b+904)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 37
	B = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = B
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	k = d + l1
	al = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1120)))
	ec = *(*float64)(unsafe.Add(a, uint32(k)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = al
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cL
	Fn10157(m, b+1408, b+888, 487464, 5229168)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = am
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if base.B2i32(ao == 0) == 0 {
		goto p
	}
	a8 = float64(0)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = a8
	u = Fn10106(m, 0, 2)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cN
	Fn10157(m, b+1408, b+872, 128032, 5229240)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ap
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = a9
	D = 3
	Fn9120(m, b+1552, D)
	a = m.M
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	g = d + base.I32_trunc_sat_f64_u(ee)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ap)
	bz = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bz)
	bA = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bA)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if E != 0 {
		goto r
	}
	bB = Fn10115(m, 684392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(bB)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aq
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cQ
	Fn9394(m, b+1408, b+856, 2441832, b+840)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
s:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cS
	Fn10112(m, u, 0, b+824)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+u))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 72
	ba = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = ba
	F = 3
	Fn9120(m, b+1520, F)
	a = m.M
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	h = d + base.I32_trunc_sat_f64_u(ef)
	bD = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bD)
	bE = 18439
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(bE)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694125407413207040
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = ba
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if G != 0 {
		goto t
	}
	bF = Fn10115(m, 684432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(bF)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ar
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cV
	Fn9394(m, b+1408, b+808, 2441904, b+792)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
u:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c3
	Fn9876(m, b+1408, b+776, b+760, b+744, b+728)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c5
	H = 0
	I = Fn10106(m, H, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+I))) = H
	C = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = C
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = as
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c8
	Fn9212(m, b+1408, b+712, b+696)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = C
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = at
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = db
	Fn9212(m, b+1408, b+680, b+664)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = C
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = au
	av = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = av
	aw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ax
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dc
	Fn9121(m, b+1408, b+648, b+632, b+616)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aA
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = az
	df = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dg
	Fn5647(m, b+1504, l1, b+600, b+584, b+568)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = B
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dh
	eg = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = eg
	J = 0
	K = Fn10106(m, J, 2)
	a = m.M
	L = d + K
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	di = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dj
	Fn10157(m, b+1408, b+552, 682592, 5232552)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bb = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bb
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aC
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aB
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dk
	Fn9212(m, b+1408, b+536, b+520)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bb
	N = 0
	bO = *(*int32)(unsafe.Add(a, _consts[18]))
	bP = Fn10113(m, bO+8258, N)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bQ == N {
		goto v
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aE
	Fn10157(m, b+1408, b+504, 97256, 5232696)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = do
	Fn9870(m, b+1408, b+488, b+472, b+456)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
w:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	p = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = du
	n = b + 1264
	q = b + 392
	bU = m.G0
	e = bU - 48
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if O == 6 {
		goto x
	}
	if O != 33 {
		goto y
	}
	dv = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dw
	Fn8721(m, e+32, e+16)
	a = m.M
	dx = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = dy
	Fn8779(m, n, e)
	a = m.M
k:
	m.G0 = e + 48
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(aH+-1) {
		goto z
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto l
	}
m:
	Fn10017(m, 42, 243456)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	Fn10017(m, 42, 96968)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	a8 = base.F64_convert_i32_u(base.B2i32(ao != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ed) != 0))
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(E)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(G)
	goto u
v:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = s
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	Fn8733(m, b+1408, b+440, b+424, b+408)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	eh = *(*float64)(unsafe.Add(a, uint32(q)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+base.I32_trunc_sat_f64_u(eh))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[41]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(bX)>>4) & 1)
	goto k
y:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto k
l:
	Fn9120(m, b+1568, 4)
	a = m.M
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dC
	Fn10157(m, b+1408, b+360, 376, 5232768)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aJ
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	Fn9306(m, b+1408, b+344, b+328)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aK = aG + -1
	if 3 < uint64(aK) {
		goto c
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto A
	}
	aL = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aL) {
		goto B
	}
	aM = aL
C:
	A = aM
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	Fn9895(m, b+1488, b+312, b+296, b+280, 1, b+1256)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aQ
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dI
	P = 0
	aR = aQ & 4294967295
	if aR == 72 {
		v = P
		goto D
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dK
	Fn9115(m, b+1408, b+264)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	Fn10116(m, b+248)
	a = m.M
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	v = base.I32_trunc_sat_f64_u(ei)
D:
	w = d + v
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	Q = base.I32_trunc_sat_f64_u(ej)
	x = d + Q
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aU = dL
	be = ek
	f = P
E:
	if aR != 72 {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if R <= f {
		goto b
	}
	if uint32(R) <= uint32(f) {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(b3) <= uint32(f) {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+b4+f<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = i
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a0
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dX
	if base.I32_wrap_i64(a0) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1240)) = base.F64_convert_i32_u(Q)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dY
	Fn9424(m, b+1584, b+136, f)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
H:
	o = b + 1584
	r = f + 1
f:
	a2 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a2
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	Fn10157(m, b+1408, b+120, 684016, 5232840)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dZ
	el = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = el
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d0
	em = *(*float64)(unsafe.Add(a, uint32(k)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = em
	Fn9120(m, b+1408, 2)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a7
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d4
	Fn9876(m, b+1472, b+104, b+88, b+72, b+56)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	Fn9870(m, b+1408, b+40, b+24, b+8)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aU = 37
	be = B
	f = r
	goto E
z:
	if aH == 0 {
		goto m
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dA
	bY = Fn10003(m, b+376)
	a = m.M
	if bY == 0 {
		goto m
	}
	goto l
c:
	A = aG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto n
A:
	if base.F64_ge(p, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto c
	}
I:
	dF = Fn9997(m, p)
	a = m.M
	A = dF
	goto n
B:
	aM = 9221120237041090560
	goto C
d:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aZ
	goto e
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aU
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if dQ != 0 {
		goto J
	}
	if v == 0 {
		goto K
	}
J:
	Fn10117(m)
	a = m.M
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dS
	Fn9116(m, b+1408, b+200)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
K:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dU
	Fn10157(m, b+1408, b+184, 684040, 5232912)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dW
	Fn9881(m, l0, b+168, b+152)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.G0 = b + 3824
	return
F:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dN
	Fn9207(m, b+1536, b+232)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(b6) < 3 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(b7) <= 2 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+b8)+16))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = j
h:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	if 1 < uint64(aW+-1) {
		goto M
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1224))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		o = b + 1536
		r = f
		goto f
	}
	goto b
G:
	if i&4398046511104 != 0 {
		S = b + 1408
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
g:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aV
	goto h
L:
	if j&4398046511104 != 0 {
		T = b + 1224
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1224)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
M:
	U = b + 1536
	if aW == 0 {
		o = U
		r = f
		goto f
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dP
	b9 = Fn10003(m, b+216)
	a = m.M
	if b9 == 0 {
		o = U
		r = f
		goto f
	}
	goto b
	goto b
}
func Fn7947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ba, b, bb, bc, bd, L, d, e, l, be, n, z, bf, N, O, P int32
	var bg, bh, bi, bj, bk, bl, Q, bm, bn, bo, R, A, bp, bq, k, B int32
	var br, S, f, bs, bt, T, bu, bv, U, g, bw, bx, V, by, bz, bA int32
	var W, o, bB, p, C, bC, X, Y, Z, bD, aa, q, bE, r, D, bF int32
	var ab, ac, ad, bG, bH, bI, bJ, bK, bL, ae, s, bM, t, E, bN, af int32
	var ag, ah, bO, bP, bQ, bR, bS, bT, bU, bV, u, v, ai, bW, bX, bY int32
	var aj, ak, bZ, b0, al, h, am, b1, b2, b3, an, i, ao, b4, b5, b6 int32
	var w, x, ap, aq, b7, b8, ar, j, as, b9, ca, cb int32
	var c, cc, cd, F, at, ce, cf, cg, G, H, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, au, cr, cs, av, ct, cu, cv, cw, cx, aw, cy, ax int64
	var ay, cz, cA, cB, cC, cD, cE, cF, cG, az, cH, cI, aA, cJ, cK, cL int64
	var cM, cN, aB, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, aC, cZ int64
	var c0, c1, aD, aE, aF, c2, c3, c4, aG, aH, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, aI, aJ, dj, dk, dl, I, J, dm int64
	var dn, do, dp, aK, aL, dq, dr, ds, dt, du, dv, aM, aN, aO, aP, aQ int64
	var dw, dx, dy, dz, dA, dB, aR, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, aS, aT, aU, dP, dQ, dR, dS, aV, dT, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, aW, d4, d5, d6, d7, d8, aX, d9, ea int64
	var eb, ec, ed, ee, ef, aY, eg, eh, ei, ej, ek, el, em, en, eo, aZ int64
	var y, a0, ep, a1, a2, eq, er, a3, a4, es, et, eu, ev, a5, ew, a6 float64
	var ex, K, a7, ey, a8, a9, ez, eA, eB float64
	ba = m.G0
	b = ba - 3680
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bb-(b+1632)) < 131073 {
		goto d
	}
	Fn8678(m, b+1632)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
d:
	c = 0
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
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cd
	Fn10157(m, b+1616, b+1104, 97168, 5947440)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	L = 0
	F = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	y = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = a0
	if at == 7 {
		goto k
	}
	l = L
l:
	if l == 0 {
		n = L
		goto m
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = be
m:
	if n == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[42])))
	if int32(uint32(z)>>16) != n {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	N = d + bf
	O = z & 65535
	P = O << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ce
	ep = *(*float64)(unsafe.Add(a, uint32(N+P+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ep
n:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = G
	Fn10157(m, b+1568, b+1072, 873912, 5947584)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ck
	Fn10157(m, b+1536, b+1056, 142488, 5947656)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cq
	Fn9870(m, b+1248, b+1040, b+1024, b+1008)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(au+-1) {
		goto o
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto f
	}
g:
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aC
	a5 = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = a5
	W = 0
	if aC == 7 {
		goto p
	}
	o = W
q:
	if o == 0 {
		p = W
		goto r
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = bB
r:
	if p == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[43])))
	if int32(uint32(C)>>16) != p {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	X = d + bC
	Y = C & 65535
	Z = Y << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cZ
	ew = *(*float64)(unsafe.Add(a, uint32(X+Z+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ew
s:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(l1)
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aF
	a6 = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = a6
	aa = 0
	if aF == 7 {
		goto t
	}
	q = aa
u:
	if q == 0 {
		r = aa
		goto v
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = bE
v:
	if r == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[44])))
	if int32(uint32(D)>>16) != r {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	ab = d + bF
	ac = D & 65535
	ad = ac << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c2
	ex = *(*float64)(unsafe.Add(a, uint32(ab+ad+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ex
w:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	Fn10157(m, b+1424, b+672, 874088, 5948160)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c6
	Fn10157(m, b+1408, b+656, 622128, 5948232)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c8
	Fn10157(m, b+1392, b+640, 142488, 5948304)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dc
	Fn9900(m, b+1376, b+624, b+608)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = di
	Fn9870(m, b+1264, b+592, b+576, b+560)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	K = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aJ
	a7 = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = a7
	ae = 0
	if aJ == 7 {
		goto x
	}
	s = ae
y:
	if s == 0 {
		t = ae
		goto z
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(d+s)+6)))
	t = bM
z:
	if t == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+t<<2&28)+uint32(_consts[45])))
	if int32(uint32(E)>>16) != t {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	af = d + bN
	ag = E & 65535
	ah = ag << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dj
	ey = *(*float64)(unsafe.Add(a, uint32(af+ah+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ey
A:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = I
	Fn10157(m, b+1472, b+528, 873928, 5948448)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dp
	Fn10157(m, b+1440, b+512, 142488, 5948520)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aK
	aL = 4683232339558400000
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dv
	Fn9876(m, b+1296, b+496, b+480, b+464, b+448)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aM
	a8 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = a8
	if aM != 72 {
		goto B
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(a8))+12))
	if bS == 0 {
		goto C
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	Fn10157(m, b+1456, b+368, 111680, 5948592)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dz
	Fn9870(m, b+1488, b+352, b+336, b+320)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
D:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dG
E:
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aS
	a9 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = a9
	if aS != 72 {
		goto F
	}
	aj = base.I32_wrap_i64(aI)
	ak = base.I32_wrap_i64(F)
	bZ = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(a9))+12))
	if bZ == 0 {
		goto G
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	Fn10157(m, b+1552, b+160, 111680, 5948664)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dQ
	al = 2
	Fn9120(m, b+1264, al)
	a = m.M
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dS
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	h = d + base.I32_trunc_sat_f64_u(ez)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = y
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if am != 0 {
		goto H
	}
	b1 = Fn10115(m, 874592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(b1)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dV
	Fn9394(m, b+1264, b+144, 2586768, b+128)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
I:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d1
	Fn9870(m, b+1584, b+112, b+96, b+80)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
c:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	m.G0 = b + 3680
	return
a:
	return
k:
	l = base.I32_trunc_sat_f64_u(a0)
	goto l
e:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cg
	Fn9162(m, b+1264, b+1088, 873328, 5947512)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto n
f:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = d + bl
	av = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+1120)))
	eq = *(*float64)(unsafe.Add(a, uint32(Q)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = av
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ct
	Fn10157(m, b+1488, b+976, 487464, 5947728)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cx
	Fn10157(m, b+1456, b+960, 142488, 5947800)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	er = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cy
	Fn10157(m, b+1392, b+944, 598376, 5947872)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if ay != 1 {
		goto J
	}
	k = base.B2i32(ax == 1) & base.F64_eq(a3, a4)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_s(k)
	B = Fn10106(m, 0, 2)
	a = m.M
	es = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = es
	az = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = az
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cH
	Fn10157(m, b+1344, b+864, 128032, 5947944)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	S = 3
	Fn9120(m, b+1328, S)
	a = m.M
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	f = d + base.I32_trunc_sat_f64_u(eu)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cI)
	bs = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bs)
	bt = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = et
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if T != 0 {
		goto K
	}
	bu = Fn10115(m, 874512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(bu)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cL
	Fn9394(m, b+1264, b+848, 2586624, b+832)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
L:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cN
	Fn10112(m, B, 0, b+816)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+B))) = 1
	U = 3
	Fn9120(m, b+1312, U)
	a = m.M
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	g = d + base.I32_trunc_sat_f64_u(ev)
	bw = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bw)
	bx = 18439
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(bx)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4695758388338884608
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(B)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if V != 0 {
		goto M
	}
	by = Fn10115(m, 874552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(by)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aB
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cQ
	Fn9394(m, b+1264, b+800, 2586696, b+784)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
N:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cY
	Fn9876(m, b+1264, b+768, b+752, b+736, b+720)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto c
o:
	if au == 0 {
		goto g
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cs
	bk = Fn10003(m, b+992)
	a = m.M
	if bk == 0 {
		goto g
	}
	goto f
J:
	R = base.I32_wrap_i64(ax)
	A = base.I32_wrap_i64(ay)
	if A&-129 != 67 {
		goto O
	}
	if R&-129 == 67 {
		cz = *(*int64)(unsafe.Add(a, uint32(b)+1464))
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = cz
		cA = *(*int64)(unsafe.Add(a, uint32(b)+1456))
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = cA
		cB = *(*int64)(unsafe.Add(a, uint32(b)+1392))
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = cB
		cC = *(*int64)(unsafe.Add(a, uint32(b)+1400))
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = cC
		bp = Fn10130(m, b+896, b+880)
		a = m.M
		k = bp
		goto b
	}
O:
	if A != R {
		k = 0
		goto b
	}
	if A == 4 {
		cD = *(*int64)(unsafe.Add(a, uint32(b)+1464))
		*(*int64)(unsafe.Add(a, uint32(b)+936)) = cD
		cE = *(*int64)(unsafe.Add(a, uint32(b)+1456))
		*(*int64)(unsafe.Add(a, uint32(b)+928)) = cE
		cF = *(*int64)(unsafe.Add(a, uint32(b)+1392))
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = cF
		cG = *(*int64)(unsafe.Add(a, uint32(b)+1400))
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = cG
		bq = Fn10146(m, b+928, b+912)
		a = m.M
		k = base.B2i32(bq == 0)
		goto b
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(a3) == base.I32_trunc_sat_f64_u(a4))
	goto b
K:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(T)
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(V)
	goto N
p:
	o = base.I32_trunc_sat_f64_u(a5)
	goto q
h:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c1
	Fn9162(m, b+1264, b+704, 692520, 5948016)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto s
t:
	q = base.I32_trunc_sat_f64_u(a6)
	goto u
i:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c4
	Fn9162(m, b+1264, b+688, 873328, 5948088)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto w
x:
	s = base.I32_trunc_sat_f64_u(a7)
	goto y
j:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dl
	Fn9162(m, b+1264, b+544, 873328, 5948376)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto A
B:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dI
	Fn10157(m, b+1328, b+432, 111680, 6317664)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dO
	Fn9870(m, b+1504, b+416, b+400, b+384)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto E
C:
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	u = Fn10049(m, bV, 72)
	a = m.M
	v = d + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + 16
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dB
	Fn10109(m, u, ai, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(u)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dE
	Fn9301(m, b+1488, b+288, b+272)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto D
F:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ed
	Fn10157(m, b+1264, b+256, 111680, 6317736)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ef
	ar = 2
	Fn9120(m, b+1280, ar)
	a = m.M
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	j = d + base.I32_trunc_sat_f64_u(eB)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(aI)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = y
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if as != 0 {
		goto P
	}
	b9 = Fn10115(m, 909552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(b9)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ei
	Fn9394(m, b+1264, b+240, 5948736, b+224)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
Q:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eo
	Fn9870(m, b+1600, b+208, b+192, b+176)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = y
	an = 2
	Fn9120(m, b+1264, an)
	a = m.M
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d3
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	i = d + base.I32_trunc_sat_f64_u(eA)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = y
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if ao != 0 {
		goto R
	}
	b4 = Fn10115(m, 874624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(b4)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d6
	Fn9394(m, b+1264, b+64, 2586840, b+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
S:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	w = Fn10049(m, b6, 72)
	a = m.M
	x = d + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	ap = 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + ap
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d8
	Fn10109(m, w, aq, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(w)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b))) = eb
	Fn9301(m, b+1584, b+ap, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
H:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(am)
	goto I
R:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ao)
	goto S
P:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(as)
	goto Q
}
func Fn8400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aI, a, aJ, aK, aL, aM, aN, aO, aP, f, w, aQ, aR, aS, aT, aU int32
	var aV, aW, j, aX, aY, aZ, x, d, a0, a1, y, a2, a3, z, e, A int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, B, bh, bi int32
	var C, bj, bk, bl, D, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, E, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var c, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, F, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, G, H, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, I, cl, cm, cn, co, cp, J, K, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, L, cB, cC, cD, cE, N int64
	var O, P, Q, cF, cG, R, S, T, U, cH, cI, V, W, X, Y, Z int64
	var aa, cJ, cK, cL, k, cM, cN, cO, cP, cQ, cR, cS, cT, g, ab, ac int64
	var ad, l, n, cU, cV, cW, cX, cY, cZ, h, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, ae, da, db, af, ag, o, p, dc, dd, de, df, dg int64
	var dh, di, dj, ah, ai, dk, dl, dm, dn, do, dp, i, dq, dr, ds, dt int64
	var du, dv, dw, dx, aj, ak, q, r, al, am, dy, dz, dA, dB, an, ao int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, ap, dK, dL, aq, ar, s, t, as int64
	var at, dM, dN, dO, dP, dQ, dR, au, av, aw, ax, dS, dT, dU, dV, ay int64
	var az, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, aA, aB, u, v int64
	var d7, d8 int64
	var d9, ea, eb, ec, ed, aC, aD, ee, ef, aE, aF, eg, aG, aH float64
	aI = m.G0
	a = aI - 3808
	m.G0 = a
	if 33030144 <= uint32(a+1744) {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aJ-(a+1744)) < 131073 {
		goto d
	}
	Fn8678(m, a+1744)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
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
	bM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bN
	Fn10157(m, a+1728, a+1184, 481304, 4695288)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bP
	Fn10157(m, a+1712, a+1168, 139696, 4695360)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bR
	aN = Fn10129(m, a+1152, 593960, 6)
	b = m.M
	if aN == 0 {
		goto p
	}
	bS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bT
	Fn10157(m, a+1696, a+1136, 481304, 4695432)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bV
	Fn10157(m, a+1680, a+1120, 222320, 4695504)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	B = a + 1680
	k = bW
q:
	ee = *(*float64)(unsafe.Add(b, uint32(B)))
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = k
	if k&4294967167 != 67 {
		goto r
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cN
s:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cT
	Fn10157(m, a+3792, a+624, 430584, 4696800)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = g
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ab
	if g == 0 {
		goto e
	}
	ef = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	C = base.I32_trunc_sat_f64_u(ef)
	if g != 7 {
		goto t
	}
	if C == 0 {
		goto e
	}
t:
	bj = 0
	bk = *(*int32)(unsafe.Add(b, _consts[18]))
	bl = Fn10113(m, bk+7338, bj)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(bl)
	D = base.I32_wrap_i64(g)
	if D == 81 {
		goto u
	}
	if D != 72 {
		goto v
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(b, _consts[1]))
	bo = *(*int32)(unsafe.Add(b, uint32(bn+C)+12))
	if bo == bm {
		goto w
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ac
	Fn10157(m, a+3792, a+464, 97256, 4697016)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = l
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cX
	Fn9870(m, a+3792, a+448, a+432, a+416)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cZ
x:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c7
f:
	E = *(*int32)(unsafe.Add(b, uint32(a)+1672))
	if E == 81 {
		goto y
	}
	if E != 72 {
		goto z
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(b, _consts[1]))
	eg = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	bB = *(*int32)(unsafe.Add(b, uint32(bA+base.I32_trunc_sat_f64_u(eg))+12))
	if bB == bz {
		goto A
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aj
	Fn10157(m, a+3792, a+160, 97264, 4697160)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = q
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = q
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dz
	Fn9870(m, a+3792, a+144, a+128, a+112)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dB
B:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dH
g:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if d2&4294967167 != 67 {
		goto C
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = d4
h:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aB
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = u
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = v
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = u
	Fn10143(m, l0, 5, a+1200)
	b = m.M
	m.G0 = a + 3808
	return
a:
	return
p:
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(l1)
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	w = f + l1
	F = int64(*(*uint8)(unsafe.Add(b, uint32(w)+1120)))
	d9 = *(*float64)(unsafe.Add(b, uint32(w)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = F
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bX
	Fn10157(m, a+1664, a+1104, 487464, 4695576)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = b1
	Fn10157(m, a+1632, a+1088, 481304, 4695648)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = b3
	Fn10157(m, a+1616, a+1072, 3152, 4695720)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = b5
	Fn10157(m, a+1600, a+1056, 183536, 4695792)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = b7
	Fn10157(m, a+1584, a+1040, 368, 4695864)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if G == 0 {
		goto D
	}
	if G != 7 {
		goto i
	}
	ea = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	if base.I32_trunc_sat_f64_u(ea) != 0 {
		goto i
	}
D:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = H
E:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cd
	aW = Fn10129(m, a+1008, 469880, 5)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_s(aW)
	j = Fn10106(m, 0, 2)
	b = m.M
	ce = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cf
	Fn10157(m, a+1536, a+992, 481304, 4696008)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ch
	Fn10157(m, a+1520, a+976, 3152, 4696080)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cj
	Fn10157(m, a+1504, a+960, 128032, 4696152)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	eb = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	x = 3
	Fn9120(m, a+1488, x)
	b = m.M
	ec = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	d = f + base.I32_trunc_sat_f64_u(ec)
	*(*uint8)(unsafe.Add(b, uint32(d)+17)) = uint8(ck)
	a0 = 195
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(a0)
	a1 = 7
	*(*uint8)(unsafe.Add(b, uint32(d)+18)) = uint8(a1)
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(d)+32)) = eb
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(x)
	y = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[51])))
	if y != 0 {
		goto F
	}
	a2 = Fn10115(m, 626520)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_u(a2)
	I = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = I
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cn
	Fn9394(m, a+3792, a+944, 2379264, a+928)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
G:
	co = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cp
	Fn10112(m, j, 0, a+912)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+j))) = 1
	z = 4
	Fn9120(m, a+1472, z)
	b = m.M
	ed = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	e = f + base.I32_trunc_sat_f64_u(ed)
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 1208420291
	J = 0
	*(*int64)(unsafe.Add(b, uint32(e)+32)) = J
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = 4693628428157452288
	*(*int64)(unsafe.Add(b, uint32(e)+40)) = J
	*(*float64)(unsafe.Add(b, uint32(e)+48)) = base.F64_convert_i32_u(j)
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(z)
	A = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[52])))
	if A != 0 {
		goto H
	}
	a4 = Fn10115(m, 626560)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(a4)
	K = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = K
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cs
	Fn9394(m, a+3792, a+896, 2379336, a+880)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
I:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cA
	Fn9876(m, a+3792, a+864, a+848, a+832, a+816)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if 1 < uint64(L+-1) {
		goto J
	}
	aC = *(*float64)(unsafe.Add(b, uint32(l3)))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto j
	}
k:
	cH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cI
	Fn10157(m, a+3792, a+704, 481304, 4696584)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = V
	Fn10157(m, a+3792, a+688, 3152, 4696656)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = X
	Fn10157(m, a+3792, a+672, 183536, 4696728)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = Z
	Fn5512(m, a+3792, l1, a+656)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cK
K:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	B = a + 1696
	k = cL
	goto q
i:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = b9
	Fn10157(m, a+1552, a+1024, 139696, 4695936)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = cb
	goto E
F:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(y)
	goto G
H:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(A)
	goto I
j:
	cD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cE
	Fn10157(m, a+3792, a+784, 481304, 4696224)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = N
	Fn10157(m, a+3792, a+768, 3152, 4696296)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = P
	Fn10157(m, a+1648, a+752, 183536, 4696368)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cG
	Fn10157(m, a+3792, a+736, 368, 4696440)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = R
	Fn10157(m, a+3792, a+720, 3152, 4696512)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = T
	goto K
J:
	if L == 0 {
		goto k
	}
	cB = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cC
	a7 = Fn10003(m, a+800)
	b = m.M
	if a7 == 0 {
		goto k
	}
	goto j
r:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cP
	Fn9072(m, a+1424, a+640)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto s
l:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dx
	goto f
b:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = i
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = i
	Fn9106(m, a+3792, a+512, a+496, a+480)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dv
	goto l
e:
	Fn10017(m, 42, 97192)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	di = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dj
	Fn10157(m, a+3792, a+352, 97256, 6271080)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ah
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dn
	Fn9870(m, a+3792, a+336, a+320, a+304)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dp
	goto f
u:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c9
	Fn8778(m, a+1392, a+608)
	b = m.M
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if 1 < uint64(ae+-1) {
		goto L
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto m
	}
	goto b
w:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = h
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = h
	Fn8733(m, a+3792, a+400, a+384, a+368)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c5
	goto x
m:
	af = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = af
	Fn10157(m, a+3792, a+576, 97256, 4697088)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = o
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = df
	Fn9870(m, a+3792, a+560, a+544, a+528)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dh
	goto l
L:
	if ae == 0 {
		goto b
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = db
	bs = Fn10003(m, a+592)
	b = m.M
	if bs == 0 {
		goto b
	}
	goto m
n:
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = d1
	goto g
c:
	ay = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ay
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = az
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = az
	Fn9179(m, a+3792, a+192, a+176)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dZ
	goto n
z:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dR
	Fn10157(m, a+3792, a+64, 97264, 6271152)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = av
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aw
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = au
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dT
	Fn9870(m, a+3792, a+48, a+32, a+16)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dV
	goto g
y:
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dJ
	Fn8778(m, a+1328, a+288)
	b = m.M
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	if 1 < uint64(ap+-1) {
		goto M
	}
	aG = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto o
	}
	goto c
A:
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ao
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ao
	Fn9192(m, a+3792, a+96, a+80)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dF
	goto B
o:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aq
	Fn10157(m, a+3792, a+256, 97264, 4697232)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = s
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = s
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dN
	Fn9870(m, a+3792, a+240, a+224, a+208)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dP
	goto n
M:
	if ap == 0 {
		goto c
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dL
	bF = Fn10003(m, a+272)
	b = m.M
	if bF == 0 {
		goto c
	}
	goto o
C:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a))) = d6
	Fn9072(m, a+3792, a)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn9724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var aF, a, aG, aH, aI, aJ, aK, aL, y, aM, k, d, z, aN, aO, aP int32
	var aQ, aR, aS, aT, A, e, aU, B, aV, aW, aX, aY, aZ, l, n, C int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, D, bn, bo, bp, bq int32
	var c, E, F, G, br, bs, bt, bu, o, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, f, H, bL, bM, bN, bO, bP int64
	var bQ, bR, i, I, J, K, L, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, p, N, O, b3, b4, b5, b6, b7, b8, P, Q, b9, ca, cb int64
	var cc, cd, R, q, S, g, ce, cf, cg, ch, h, T, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, cs, U, V, r, W, s, ct, cu, cv, X int64
	var Y, cw, cx, cy, cz, cA, cB, Z, aa, ab, ac, ad, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, ae int64
	var af, t, cV, cW, ag, ah, cX, cY, cZ, c0, c1, c2, c3, c4, ai, c5 int64
	var c6, c7, aj, ak, c8, c9, da, db, dc, dd, de, df, al, am, an, dg int64
	var dh, di, dj, dk, dl, dm, ao, ap, dn, do, dp, dq, aq, ar, u, as int64
	var v, dr, ds, dt, at, au, av, x, du, dv, dw, aw, w, ax, j, ay int64
	var dx, dy, az, aA, dz, dA, aB, aC, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, aD, aE float64
	aF = m.G0
	a = aF - 4080
	m.G0 = a
	if 33030144 <= uint32(a+2032) {
		goto b
	}
	aG = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aG-(a+2032)) < 131073 {
		goto b
	}
	Fn8678(m, a+2032)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c
	E = int64(*(*uint32)(unsafe.Add(b, uint32(l2)+8)))
	if E != c {
		goto c
	}
	dL = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dL) != 0 {
		goto c
	}
	F = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = F
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = G
	br = *(*int64)(unsafe.Add(b, _consts[53]))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = br
	bs = *(*int64)(unsafe.Add(b, _consts[54]))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	bu = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bt
	Fn9303(m, a+1968, a+1360, a+1344, 132808088)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = o
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = by
	Fn9870(m, a+2000, a+1328, a+1312, a+1296)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = bE
	Fn9653(m, a+1952, a+1280)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bG
	Fn9678(m, a+1808, a+1264)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(l5)+8)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(l5))) = bI
	y = 9
	Fn9120(m, a+1808, y)
	b = m.M
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bK
	aM = 0
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	dM = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	d = k + base.I32_trunc_sat_f64_u(dM)
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = -4394735869718445117
	*(*uint8)(unsafe.Add(b, uint32(d)+88)) = uint8(aM)
	f = 0
	*(*int64)(unsafe.Add(b, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+56)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+64)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(d)+96)) = f
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(y)
	z = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[55])))
	if z != 0 {
		goto f
	}
	aN = Fn10115(m, 1196928)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_u(aN)
	H = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = H
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bN
	Fn9394(m, a+1808, a+1248, 6331200, a+1232)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
g:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bR
	aP = Fn10115(m, 1197016)
	b = m.M
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = i
	I = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = I
	J = 4697890822421479424
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = J
	K = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = i
	L = 4697890719342264320
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = L
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(aP)
	bS = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	bT = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = I
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = i
	Fn9646(m, a+1920, a+1216, a+1200, a+1184, a+1168, a+1152)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bY
	Fn9166(m, a+1808, a+1136, 1196752, a+1120, 6331272, 1)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = b0
	Fn9679(m, a+1808, a+1104)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = b2
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = p
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = N
	O = 4697653774586478592
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = O
	b3 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	b4 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = p
	Fn9684(m, a+1984, a+1088, a+1072, a+1056)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	A = 4
	Fn9120(m, a+1808, A)
	b = m.M
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = b6
	dN = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	e = k + base.I32_trunc_sat_f64_u(dN)
	dO = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	*(*float64)(unsafe.Add(b, uint32(e)+24)) = dO
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(b7)
	dP = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	*(*float64)(unsafe.Add(b, uint32(e)+32)) = dP
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	P = 0
	*(*int64)(unsafe.Add(b, uint32(e)+40)) = P
	aU = 0
	*(*uint16)(unsafe.Add(b, uint32(e)+18)) = uint16(aU)
	*(*uint8)(unsafe.Add(b, uint32(e)+17)) = uint8(b8)
	*(*int64)(unsafe.Add(b, uint32(e)+48)) = P
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(A)
	B = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[56])))
	if B != 0 {
		goto h
	}
	aV = Fn10115(m, 1197136)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(aV)
	Q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = Q
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cb
	Fn9394(m, a+1808, a+1040, 6331344, a+1024)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
i:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = cd
	R = 4697655423853920256
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = R
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = q
	S = 4697652503276158976
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = q
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = g
	ce = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	cf = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = g
	Fn9646(m, a+1888, a+1008, a+992, a+976, a+960, a+944)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(b, uint32(a)+1896))
	if aY != 0 {
		goto j
	}
	dQ = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	if base.I32_trunc_sat_f64_u(dQ) == 0 {
		goto k
	}
j:
	aZ = int32(*(*uint8)(unsafe.Add(b, _consts[36])))
	l = Fn10049(m, aZ, 72)
	b = m.M
	n = k + l
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(n)+4)) = l + 16
	C = 0
	*(*int32)(unsafe.Add(b, uint32(n))) = C
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ch
	Fn10109(m, l, C, a+928)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(n))) = 1
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(l)
	T = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = h
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = T
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ck
	Fn9185(m, a+1808, a+912, a+896, a+880, a+864)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = cm
k:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cq
	Fn9166(m, a+1808, a+848, 1141448, a+832, 6331416, 1)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = cs
	a2 = Fn10115(m, 1197184)
	b = m.M
	U = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = U
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(a2)
	V = 4697655114616274944
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = V
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = r
	W = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = r
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = s
	ct = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = U
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = s
	Fn9646(m, a+1808, a+816, a+800, a+784, a+768, a+752)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = Y
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = X
	Fn9166(m, a+1808, a+736, 1141440, a+720, 6331488, 1)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = cB
	a5 = Fn10115(m, 1197312)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(a5)
	Z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aa
	ab = 4698059563096604672
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ab
	ac = 4697527296389545984
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = Z
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ab
	Fn9656(m, a+1872, a+704, a+688, a+672, a+656, a+640)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cK
	Fn10157(m, a+1984, a+624, 1140976, 6348056)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cO
	Fn9166(m, a+1808, a+608, 1140976, a+592, 6331704, 1)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = cQ
	cR = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cR
	cS = *(*int64)(unsafe.Add(b, _consts[58]))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cU
	Fn10157(m, a+1808, a+576, 1196736, 6348128)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = af
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = af
	Fn9870(m, a+1808, a+560, a+544, a+528)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ag
	Fn10157(m, a+1856, a+512, 1110288, 6348200)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c0
	Fn9166(m, a+1808, a+496, 1196736, a+480, 6331776, 1)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c4
	Fn10157(m, a+1808, a+464, 1141416, 6348272)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ai
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c5
	if base.I32_wrap_i64(ai) != 7 {
		goto d
	}
	dR = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	if base.I32_trunc_sat_f64_u(dR) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = 4663679724281659392
l:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = db
	Fn9166(m, a+1808, a+432, 1141560, a+416, 6331848, 1)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = df
	Fn10157(m, a+1808, a+400, 1141448, 6348416)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = al
	bh = Fn10129(m, a+384, 560, 4)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_s(bh)
	an = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = an
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = di
	Fn9166(m, a+1808, a+368, 1141944, a+352, 6331920, 1)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dm
	Fn10157(m, a+1808, a+336, 1141440, 6348488)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = ap
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ao
	Fn9166(m, a+1808, a+320, 1141872, a+304, 6331992, 1)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dq
	bl = Fn10115(m, 1197544)
	b = m.M
	aq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aq
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_convert_i32_u(bl)
	ar = 4697891440896770048
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ar
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = u
	as = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = u
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = v
	dr = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aq
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = v
	Fn9646(m, a+1808, a+288, a+272, a+256, a+240, a+224)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	at = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	D = base.I32_wrap_i64(at) | base.I32_trunc_sat_f64_u(aD)
	if D != 0 {
		goto m
	}
	aE = float64(1.110376e+06)
n:
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = aE
	au = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = av
	if D != 0 {
		goto o
	}
	x = 195
p:
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = x
	du = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = du
	Fn9166(m, a+1808, a+208, 1196896, a+192, 6332064, 1)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dw
	aw = 4697890891140956160
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aw
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = w
	ax = 4697652503276158976
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = w
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = j
	ay = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = j
	dx = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ay
	Fn9646(m, a+1808, a+176, a+160, a+144, a+128, a+112)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aA
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = az
	Fn9166(m, a+1808, a+96, 1196768, a+80, 6332136, 1)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aB = 4697894430194008064
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aB
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aC
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dE
	Fn9676(m, a+1808, a+64, a+48, a+32)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if E == 0 {
		goto q
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dI
	Fn10004(m, l0, a+16, a)
	b = m.M
r:
	m.G0 = a + 4080
	return
a:
	return
c:
	bz = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bA
	goto e
f:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(z)
	goto g
h:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(B)
	goto i
d:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c7
	Fn10157(m, a+1808, a+448, 1141416, 6348344)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aj
	goto l
m:
	aE = aD
	goto n
o:
	x = at
	goto p
q:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dK
	goto r
}
