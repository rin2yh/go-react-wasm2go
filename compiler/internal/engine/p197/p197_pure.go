package p197

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p196"
	"unsafe"
)

func Fn125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a7, b, a8, a9, P, c, e, ba, f, z, bb, Q, R, S, bc, bd int32
	var T, g, be, h, A, bf, U, V, W, bg, bh, X, i, bi, j, B int32
	var bj, Y, Z, aa, bk, bl, bm, ab, k, bn, l, C, bo, ac, ad, ae int32
	var bp, bq, br, bs, af, n, bt, o, D, bu, ag, ah, ai, bv, bw, bx int32
	var by, aj, p, bz, q, E, bA, ak, al, am, bB, bC, bD, bE, bF, an int32
	var r, bG, s, F, bH, ao, ap, aq, bI, bJ, ar, t, bK, u, G, bL int32
	var as, at, au, bM, bN, av, v, bO, w, H, bP, aw, ax, ay, bQ, bR int32
	var az, x, bS, y, I, bT, aA, aB, aC, bU, bV, bW, bX int32
	var d, bY, bZ, b0, b1, b2, b3, J, K, aD, aE, b4, b5, b6, b7, b8 int64
	var b9, aF, aG, ca, cb, cc, cd, ce, cf, cg, ch, aH, aI, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, aJ, aK, cu, cv, cw, cx, aL int64
	var cy, cz, cA, cB, cC, cD, cE, cF, aM, aN, cG, cH, aO, aP, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aQ, aR, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, L, c6, c7, c8, c9, da, db, dc int64
	var aS, aT, dd, de, df, dg, dh, di, dj, dk, N, O, aU, aV, dl, dm int64
	var dn, do, dp, dq, aW, aX, dr, ds, dt, du, dv, dw, aY, aZ, dx, dy int64
	var a0, a1, dz, dA, dB, dC, dD, dE, a2 int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, a3, a4, dN, dO, dP, dQ, a5, a6 float64
	var dR, dS, dT, dU, dV, dW, dX, dY float64
	a7 = m.G0
	b = a7 - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a8-(b+896)) < 131073 {
		goto c
	}
	Fn8678(m, b+896)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bZ
	P = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto q
	}
	e = P
r:
	if e == 0 {
		f = P
		goto s
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ba
s:
	if f == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(z)>>16) != f {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	Q = c + bb
	R = z & 65535
	S = R << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b1
	dG = *(*float64)(unsafe.Add(a, uint32(Q+S+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dG
t:
	J = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	aD = 4683241685407236096
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = K
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aD
	Fn9870(m, b+784, b+704, b+688, b+672)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	T = 0
	dH = *(*float64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b6 == 7 {
		goto u
	}
	g = T
v:
	if g == 0 {
		h = T
		goto w
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = be
w:
	if h == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(A)>>16) != h {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	U = c + bf
	V = A & 65535
	W = V << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b7
	dI = *(*float64)(unsafe.Add(a, uint32(U+W+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dI
x:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aF
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cb
	Fn9881(m, b+784, b+640, b+624)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cd
	X = 0
	dJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ce == 7 {
		goto y
	}
	i = X
z:
	if i == 0 {
		j = X
		goto A
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bi
A:
	if j == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[4])))
	if int32(uint32(B)>>16) != j {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Y = c + bj
	Z = B & 65535
	aa = Z << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cf
	dK = *(*float64)(unsafe.Add(a, uint32(Y+aa+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dK
B:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aH
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cj
	Fn10157(m, b+832, b+592, 142488, 3828624)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cm
	Fn9870(m, b+784, b+576, b+560, b+544)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = 0
	dL = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cq == 7 {
		goto C
	}
	k = ab
D:
	if k == 0 {
		l = ab
		goto E
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bn
E:
	if l == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[5])))
	if int32(uint32(C)>>16) != l {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ac = c + bo
	ad = C & 65535
	ae = ad << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cr
	dM = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dM
F:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cv
	Fn9881(m, b+784, b+512, b+496)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cx
	Fn10157(m, b+880, b+480, 444696, 3828768)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(aL+-1) {
		goto G
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto h
	}
i:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cR
	aj = 0
	dP = *(*float64)(unsafe.Add(a, uint32(l2)))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cS == 7 {
		goto H
	}
	p = aj
I:
	if p == 0 {
		q = aj
		goto J
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bz
J:
	if q == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[6])))
	if int32(uint32(E)>>16) != q {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ak = c + bA
	al = E & 65535
	am = al << 3
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cT
	dQ = *(*float64)(unsafe.Add(a, uint32(ak+am+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dQ
K:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aQ
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cX
	Fn10157(m, b+816, b+320, 142504, 3829056)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c0
	Fn9870(m, b+784, b+304, b+288, b+272)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
L:
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c5
	Fn10157(m, b+784, b+256, 142520, 3829128)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c6
	if 1 < uint64(L+-1) {
		goto M
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto k
	}
b:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bX == 0 {
		goto N
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dE
O:
	m.G0 = b + 2944
	return
a:
	return
q:
	e = base.I32_trunc_sat_f64_u(dF)
	goto r
d:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b3
	Fn9162(m, b+784, b+720, 444072, 3828408)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto t
u:
	g = base.I32_trunc_sat_f64_u(dH)
	goto v
e:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b9
	Fn9162(m, b+784, b+656, 444040, 3828480)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto x
y:
	i = base.I32_trunc_sat_f64_u(dJ)
	goto z
f:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ch
	Fn9162(m, b+784, b+608, 443768, 3828552)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto B
C:
	k = base.I32_trunc_sat_f64_u(dL)
	goto D
g:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ct
	Fn9162(m, b+784, b+528, 444040, 3828696)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto F
h:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cB
	af = 0
	dN = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto P
	}
	n = af
Q:
	if n == 0 {
		o = af
		goto R
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bt
R:
	if o == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[7])))
	if int32(uint32(D)>>16) != o {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ag = c + bu
	ah = D & 65535
	ai = ah << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cD
	dO = *(*float64)(unsafe.Add(a, uint32(ag+ai+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dO
S:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aM
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cH
	Fn10157(m, b+816, b+432, 444696, 3828912)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aO
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	cI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cJ
	Fn9878(m, b+800, b+416, b+400)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cM
	Fn9870(m, b+784, b+384, b+368, b+352)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto L
G:
	if aL == 0 {
		goto i
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cz
	bs = Fn10003(m, b+464)
	a = m.M
	if bs == 0 {
		goto i
	}
	goto h
P:
	n = base.I32_trunc_sat_f64_u(dN)
	goto Q
l:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cF
	Fn9162(m, b+784, b+448, 443768, 3828840)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto S
H:
	p = base.I32_trunc_sat_f64_u(dP)
	goto I
j:
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cV
	Fn9162(m, b+784, b+336, 443768, 3828984)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto K
k:
	an = 0
	dR = *(*float64)(unsafe.Add(a, uint32(l2)))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c9 == 7 {
		goto T
	}
	r = an
U:
	if r == 0 {
		s = an
		goto V
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bG
V:
	if s == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[8])))
	if int32(uint32(F)>>16) != s {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ao = c + bH
	ap = F & 65535
	aq = ap << 3
	da = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = da
	dS = *(*float64)(unsafe.Add(a, uint32(ao+aq+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dS
W:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = de
	Fn9881(m, b+784, b+208, b+192)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dg
	ar = 0
	dT = *(*float64)(unsafe.Add(a, uint32(l2)))
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dh == 7 {
		goto X
	}
	t = ar
Y:
	if t == 0 {
		u = ar
		goto Z
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bK
Z:
	if u == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[9])))
	if int32(uint32(G)>>16) != u {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	as = c + bL
	at = G & 65535
	au = at << 3
	di = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = di
	dU = *(*float64)(unsafe.Add(a, uint32(as+au+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dU
aa:
	N = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	aU = 4683237287360724992
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	Fn9870(m, b+784, b+160, b+144, b+128)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	av = 0
	dV = *(*float64)(unsafe.Add(a, uint32(l2)))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dn == 7 {
		goto ab
	}
	v = av
ac:
	if v == 0 {
		w = av
		goto ad
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bO
ad:
	if w == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[10])))
	if int32(uint32(H)>>16) != w {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aw = c + bP
	ax = H & 65535
	ay = ax << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = do
	dW = *(*float64)(unsafe.Add(a, uint32(aw+ay+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dW
ae:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	Fn9881(m, b+784, b+96, b+80)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	az = 0
	dX = *(*float64)(unsafe.Add(a, uint32(l2)))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dt == 7 {
		goto af
	}
	x = az
ag:
	if x == 0 {
		y = az
		goto ah
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = bS
ah:
	if y == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[11])))
	if int32(uint32(I)>>16) != y {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aA = c + bT
	aB = I & 65535
	aC = aB << 3
	du = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = du
	dY = *(*float64)(unsafe.Add(a, uint32(aA+aC+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dY
ai:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aY
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dy
	Fn10157(m, b+784, b+48, 142520, 3829488)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a1
	dz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dB
	Fn9870(m, b+784, b+32, b+16, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
M:
	if L == 0 {
		goto b
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c8
	bF = Fn10003(m, b+240)
	a = m.M
	if bF == 0 {
		goto b
	}
	goto k
T:
	r = base.I32_trunc_sat_f64_u(dR)
	goto U
m:
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dc
	Fn9162(m, b+784, b+224, 444040, 3829200)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto W
X:
	t = base.I32_trunc_sat_f64_u(dT)
	goto Y
n:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dk
	Fn9162(m, b+784, b+176, 444072, 3829272)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto aa
ab:
	v = base.I32_trunc_sat_f64_u(dV)
	goto ac
o:
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dq
	Fn9162(m, b+784, b+112, 444040, 3829344)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ae
af:
	x = base.I32_trunc_sat_f64_u(dX)
	goto ag
p:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	Fn9162(m, b+784, b+64, 443768, 3829416)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto ai
N:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto O
}
func Fn186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aP, b, aQ, aR, d, aS, c, aT, aU, aV, h, aW, aX, aY, i, j int32
	var aZ, a0, a1, a2, k, l, a3, a4, a5, a6, a7, a8, n, a9, ba, bb int32
	var o, p, bc, bd, be, bf, q, bg, bh, bi, r, bj, bk, bl, bm, s int32
	var bn, bo, bp, t, u, bq, br, bs, bt, bu, v, w, bv, bw, bx, by int32
	var x, bz, bA, bB, y, bC, bD, bE, z, bF, bG, bH, A, B, bI, bJ int32
	var bK, bL, C, bM, bN, bO, D, bP, bQ, bR, bS, bT int32
	var E, F, G, bU, bV, H, I, bW, bX, J, K, bY, bZ, L, N, b0 int64
	var b1, O, P, b2, b3, Q, R, b4, b5, S, T, b6, b7, U, V, b8 int64
	var b9, W, X, ca, cb, Y, Z, cc, cd, aa, ab, ce, cf, ac, ad, cg int64
	var ch, ae, af, ci, cj, ag, ah, ck, cl, ai, aj, cm, cn, ak, al, co int64
	var cp, am, an, cq, cr, ao, ap, cs, ct, aq, ar, cu, cv, as, at, cw int64
	var cx, au, av, cy, cz, aw, ax, cA, cB, ay, az, cC, cD, aA, aB, cE int64
	var cF, aC, aD, cG, cH, aE, aF, cI, cJ, cK, cL, cM, cN, cO, aG, aH int64
	var aI, e, aJ, aK, aL, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aM, aN int64
	var f, aO int64
	var cY, g float64
	aP = m.G0
	b = aP - 3632
	m.G0 = b
	if 33030144 <= uint32(b+1520) {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aQ-(b+1520)) < 131073 {
		goto f
	}
	Fn8678(m, b+1520)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
f:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = E
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d|128 != 195 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = aS + base.I32_trunc_sat_f64_u(cY)
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aT + -3 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	default:
	case 6:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	case 16:
		goto u
	case 21:
		goto v
	case 24:
		goto w
	}
a:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cK&4294967167 != 67 {
		goto x
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = cM
y:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 4694436706642821120
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 4687006138342834176
	Fn10143(m, b+1488, 3, b+1024)
	a = m.M
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = e
	aJ = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn9118(m, b+3616, b+64, b+48, b+32, b+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b))) = cS
	Fn10015(m, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
d:
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cT&4294967167 != 67 {
		goto z
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = cV
g:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aN
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aO
	Fn10143(m, l0, 5, b+944)
	a = m.M
	m.G0 = b + 3632
	return
b:
	g = float64(48168)
	goto d
e:
	g = float64(720528)
	goto d
s:
	if d != 195 {
		goto A
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	D = bN
B:
	if D != 85 {
		goto a
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aE
	aF = 4693364545366786048
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aF
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aE
	bP = Fn10130(m, b+928, b+912)
	a = m.M
	if bP != 0 {
		goto e
	}
	goto a
u:
	if d != 195 {
		goto C
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = bK
D:
	if C != 73 {
		goto a
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aC
	aD = 4693892585826025472
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aD
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aC
	bM = Fn10130(m, b+896, b+880)
	a = m.M
	if bM != 0 {
		goto e
	}
	goto a
t:
	if d != 195 {
		goto E
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	A = bG
F:
	B = A & 65535
	if B == 80 {
		goto G
	}
	if B != 69 {
		goto a
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ay
	az = 4694394993920442368
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = az
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ay
	bI = Fn10130(m, b+832, b+816)
	a = m.M
	if bI == 0 {
		goto a
	}
	goto e
n:
	if d != 195 {
		goto H
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = bD
I:
	if z != 83 {
		goto a
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aw
	ax = 4694321807677718528
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ax
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aw
	bF = Fn10130(m, b+800, b+784)
	a = m.M
	if bF != 0 {
		goto b
	}
	goto a
o:
	if d != 195 {
		goto J
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	y = bA
K:
	if y != 73 {
		goto a
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = au
	av = 4693859600477192192
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = av
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = au
	bC = Fn10130(m, b+768, b+752)
	a = m.M
	if bC != 0 {
		goto b
	}
	goto a
j:
	if d != 195 {
		goto L
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = bx
M:
	if x != 72 {
		goto a
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = as
	at = 4693741402977206272
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = at
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = as
	bz = Fn10130(m, b+736, b+720)
	a = m.M
	if bz != 0 {
		goto b
	}
	goto a
l:
	if d != 195 {
		goto N
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	v = bt
O:
	w = v & 65535
	if w == 85 {
		goto P
	}
	if w != 71 {
		goto a
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ao
	ap = 4693836029696671744
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ap
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ao
	bv = Fn10130(m, b+672, b+656)
	a = m.M
	if bv != 0 {
		goto b
	}
	goto a
i:
	if d != 195 {
		goto Q
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	t = bo
R:
	u = t & 65535
	switch u + -82 {
	case 0:
		goto S
	case 1:
		goto a
	case 2:
		goto T
	default:
	}
	if u != 70 {
		goto a
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ai
	aj = 4693767447658889216
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aj
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	bq = Fn10130(m, b+576, b+560)
	a = m.M
	if bq != 0 {
		goto b
	}
	goto a
h:
	if d != 195 {
		goto U
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = bl
V:
	if s != 70 {
		goto a
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ag
	ah = 4694395406237302784
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ah
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	bn = Fn10130(m, b+544, b+528)
	a = m.M
	if bn != 0 {
		goto b
	}
	goto a
m:
	if d != 195 {
		goto W
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = bh
X:
	switch r&65535 + -70 {
	case 0:
		goto Y
	default:
		goto a
	case 3:
		goto Z
	}
q:
	if d != 195 {
		goto aa
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = be
ab:
	if q != 69 {
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aa
	ab = 4694018479907405824
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ab
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	bg = Fn10130(m, b+448, b+432)
	a = m.M
	if bg != 0 {
		goto b
	}
	goto a
p:
	if d != 195 {
		goto ac
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = ba
ad:
	p = o & 65535
	if p == 82 {
		goto ae
	}
	if p != 69 {
		goto a
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = W
	X = 4694010783326011392
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = X
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	bc = Fn10130(m, b+384, b+368)
	a = m.M
	if bc != 0 {
		goto b
	}
	goto a
v:
	if d != 195 {
		goto af
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = a7
ag:
	if n != 69 {
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = U
	V = 4694006522718453760
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = V
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	a9 = Fn10130(m, b+352, b+336)
	a = m.M
	if a9 != 0 {
		goto b
	}
	goto a
k:
	if d != 195 {
		goto ah
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = a1
ai:
	l = k & 65535
	switch l + -67 {
	case 0:
		goto aj
	case 1, 2, 3:
		goto a
	case 4:
		goto ak
	default:
	}
	switch l + -80 {
	case 0:
		goto al
	default:
		goto a
	case 3:
		goto am
	}
r:
	if d != 195 {
		goto an
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = aX
ao:
	j = i & 65535
	if j == 83 {
		goto ap
	}
	if j != 67 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = H
	I = 4693754803275169792
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = I
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	aZ = Fn10130(m, b+160, b+144)
	a = m.M
	if aZ != 0 {
		goto b
	}
	goto a
w:
	if d != 195 {
		goto aq
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = aU
ar:
	if h != 65 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = F
	G = 4694371904176259072
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = G
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	aW = Fn10130(m, b+128, b+112)
	a = m.M
	if aW == 0 {
		goto a
	}
	goto b
aq:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = aV
	goto ar
an:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = aY
	goto ao
ap:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = J
	K = 4694031536607985664
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = K
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	a0 = Fn10130(m, b+192, b+176)
	a = m.M
	if a0 != 0 {
		goto b
	}
	goto a
ah:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = a2
	goto ai
am:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = S
	T = 4693351213788299264
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = T
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	a6 = Fn10130(m, b+320, b+304)
	a = m.M
	if a6 != 0 {
		goto b
	}
	goto a
al:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = Q
	R = 4693886950828933120
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = R
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	a5 = Fn10130(m, b+288, b+272)
	a = m.M
	if a5 != 0 {
		goto b
	}
	goto a
ak:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = O
	P = 4694303528296906752
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = P
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	a4 = Fn10130(m, b+256, b+240)
	a = m.M
	if a4 != 0 {
		goto b
	}
	goto a
aj:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = L
	N = 4692559359257870336
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = N
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	a3 = Fn10130(m, b+224, b+208)
	a = m.M
	if a3 != 0 {
		goto b
	}
	goto a
af:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = a8
	goto ag
ac:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = bb
	goto ad
ae:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Y
	Z = 4693997383028047872
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = Z
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	bd = Fn10130(m, b+416, b+400)
	a = m.M
	if bd != 0 {
		goto b
	}
	goto a
aa:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = bf
	goto ab
W:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = bi
	goto X
Z:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ae
	af = 4693343929523765248
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = af
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ae
	bk = Fn10130(m, b+512, b+496)
	a = m.M
	if bk == 0 {
		goto a
	}
	g = float64(593336)
	goto d
Y:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ac
	ad = 4694309300732952576
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ad
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	bj = Fn10130(m, b+480, b+464)
	a = m.M
	if bj != 0 {
		goto b
	}
	goto a
U:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = bm
	goto V
Q:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	t = bp
	goto R
T:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = am
	an = 4693368118779576320
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = an
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	bs = Fn10130(m, b+640, b+624)
	a = m.M
	if bs == 0 {
		goto a
	}
	g = float64(596152)
	goto d
S:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ak
	al = 4693980203158863872
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = al
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ak
	br = Fn10130(m, b+608, b+592)
	a = m.M
	if br != 0 {
		goto b
	}
	goto a
N:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	v = bu
	goto O
P:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aq
	ar = 4693662787895820288
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ar
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	bw = Fn10130(m, b+704, b+688)
	a = m.M
	if bw != 0 {
		goto b
	}
	goto a
L:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = by
	goto M
J:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	y = bB
	goto K
H:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	z = bE
	goto I
E:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	A = bH
	goto F
G:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aA
	aB = 4694395200078872576
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aB
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	bJ = Fn10130(m, b+864, b+848)
	a = m.M
	if bJ != 0 {
		goto e
	}
	goto a
C:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	C = bL
	goto D
A:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = bO
	goto B
x:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	Fn9072(m, b+3616, b+80)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	goto y
z:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cX
	Fn9072(m, b+3616, b+96)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	goto g
	goto g
}
func Fn243(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var aL, a, aM, aN, d, aO, aP, aQ, aR, aS, aT, g, aU, aV, aW, aX int32
	var f, h, aY, e, i, aZ, a0, a1, a2, a3, j, k, a4, a5, a6, a7 int32
	var c, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var l, n, bQ, o, bR, bS, bT, bU, bV, p, bW, bX, bY, bZ, b0, b1 int64
	var q, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, r, s, cc, cd, ce int64
	var cf, t, u, v, cg, ch, ci, w, x, y, cj, ck, cl, z, A, B int64
	var cm, cn, co, C, D, E, cp, cq, cr, F, G, H, cs, ct, cu, I int64
	var J, K, cv, cw, cx, L, N, O, cy, cz, cA, P, Q, R, cB, cC int64
	var cD, S, T, U, cE, cF, cG, V, W, X, cH, cI, cJ, Y, Z, aa int64
	var cK, cL, cM, ab, ac, ad, cN, cO, cP, ae, af, ag, cQ, cR, cS, ah int64
	var ai, aj, cT, cU, cV, ak, al, am, cW, cX, cY, an, ao, ap, cZ, c0 int64
	var c1, aq, ar, as, c2, c3, c4, at, au, av, c5, c6, c7, aw, ax, ay int64
	var c8, c9, da, az, aA, aB, db, dc, dd, aC, aD, aE, de, df, dg, dh int64
	var aF, aG, di, aH, aI, aJ, aK, dj float64
	_ = aS
	aL = m.G0
	a = aL - 4064
	m.G0 = a
	if 33030144 <= uint32(a+2016) {
		goto c
	}
	aM = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aM-(a+2016)) < 131073 {
		goto c
	}
	Fn8678(m, a+2016)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = l
	d = Fn10114(m, l1, 1)
	b = m.M
	aO = 0
	aP = *(*int32)(unsafe.Add(b, _consts[12]))
	aQ = Fn10113(m, aP+5278, aO)
	b = m.M
	aF = base.F64_convert_i32_u(aQ)
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = aF
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = n
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bQ
	Fn10157(m, a+1984, a+1200, 376, 5475336)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(b, _consts[0]))
	g = d + aT
	aU = 6
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(aU)
	*(*float64)(unsafe.Add(b, uint32(g)+8)) = aF
	Fn10056(m, d)
	b = m.M
	aV = *(*int32)(unsafe.Add(b, _consts[13]))
	if aV != 0 {
		aG = float64(87784)
		goto h
	}
	aW = Fn9337(m)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aG = base.F64_convert_i32_u(aW)
h:
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = aG
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = o
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bR
	f = a + 1936
	h = a + 1184
	aY = m.G0
	e = aY - 48
	m.G0 = e
	i = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if i == 6 {
		goto i
	}
	if i != 33 {
		goto j
	}
	bS = *(*int64)(unsafe.Add(b, uint32(h)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = bT
	Fn8721(m, e+32, e+16)
	b = m.M
	bU = *(*int64)(unsafe.Add(b, uint32(e)+40))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(e)+32))
	*(*int64)(unsafe.Add(b, uint32(e))) = bV
	Fn8779(m, f, e)
	b = m.M
d:
	m.G0 = e + 48
	p = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if 1 < uint64(p+-1) {
		goto k
	}
	aH = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243928)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 2
	aZ = *(*int32)(unsafe.Add(b, _consts[0]))
	di = *(*float64)(unsafe.Add(b, uint32(h)))
	a0 = *(*int32)(unsafe.Add(b, uint32(aZ+base.I32_trunc_sat_f64_u(di))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(a0)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(b, uint32(f))) = base.F64_convert_i32_u(int32(uint32(a1)>>4) & 1)
	goto d
j:
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(f))) = 0
	goto d
e:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bZ
	Fn10157(m, a+1952, a+1152, 376, 5475408)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = b1
	j = a + 1920
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = 2
	k = *(*int32)(unsafe.Add(b, uint32(a+1136)+8))
	*(*float64)(unsafe.Add(b, uint32(j))) = base.F64_convert_i32_u(base.B2i32(5 < k) & base.B2i32(k&-129 != 67))
	q = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	if 1 < uint64(q+-1) {
		goto l
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto b
	}
g:
	Fn10017(m, 42, 243984)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if p == 0 {
		goto f
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bX
	a2 = Fn10003(m, a+1168)
	b = m.M
	if a2 == 0 {
		goto f
	}
	goto e
b:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = b7
	Fn9306(m, a+1904, a+1104, a+1088)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cb
	Fn9306(m, a+1904, a+1072, a+1056)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	r = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = s
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cf
	Fn9136(m, a+1904, a+1040, a+1024, a+1008, 0)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[12]))
	a8 = Fn10113(m, c+5279, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = base.F64_convert_i32_u(a8)
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = t
	u = 4692118180217225216
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = v
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ci
	Fn9430(m, a+1904, a+992, a+976, a+960)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn10113(m, c+5280, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_u(ba)
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = w
	x = 4693448039531020288
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = y
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cl
	Fn9430(m, a+1904, a+944, a+928, a+912)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn10113(m, c+5281, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_u(bc)
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = z
	A = 4693337469892952064
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = B
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = co
	Fn9430(m, a+1904, a+896, a+880, a+864)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn10113(m, c+5282, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = base.F64_convert_i32_u(be)
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = C
	D = 4694440417494564864
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = E
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cr
	Fn9430(m, a+1904, a+848, a+832, a+816)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn10113(m, c+5283, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = base.F64_convert_i32_u(bg)
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = F
	G = 4693754597116739584
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = H
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cu
	Fn9430(m, a+1904, a+800, a+784, a+768)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn10113(m, c+5284, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(bi)
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = I
	J = 4694353830953877504
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = K
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cx
	Fn9430(m, a+1904, a+752, a+736, a+720)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn10113(m, c+5285, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(bk)
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = L
	N = 4683240585895608320
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = O
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cA
	Fn9430(m, a+1904, a+704, a+688, a+672)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn10113(m, c+5286, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = base.F64_convert_i32_u(bm)
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = P
	Q = 4645603753121021952
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = R
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cD
	Fn9216(m, a+1904, a+656, a+640, a+624)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn10113(m, c+5287, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_convert_i32_u(bo)
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = S
	T = 4645603753121021952
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = U
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cG
	Fn9431(m, a+1904, a+608, a+592, a+576)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn10113(m, c+5288, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(bq)
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = V
	W = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = X
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cJ
	Fn9430(m, a+1904, a+560, a+544, a+528)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn10113(m, c+5290, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(bs)
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = Y
	Z = 4694378157648642048
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aa
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cM
	Fn9430(m, a+1904, a+512, a+496, a+480)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn10113(m, c+5291, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(bu)
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ab
	ac = 4694436294325960704
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ad
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cP
	Fn9430(m, a+1904, a+464, a+448, a+432)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn10113(m, c+5293, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(bw)
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ae
	af = 4686844785011458048
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ag
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cS
	Fn9430(m, a+1904, a+416, a+400, a+384)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn10113(m, c+5294, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(by)
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ah
	ai = 4693343723365335040
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aj
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cV
	Fn9430(m, a+1904, a+368, a+352, a+336)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn10113(m, c+5295, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(bA)
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ak
	al = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = am
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cY
	Fn9430(m, a+1904, a+320, a+304, a+288)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn10113(m, c+5296, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(bC)
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = an
	ao = 4693741196818776064
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ao
	ap = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ap
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c1
	Fn9430(m, a+1904, a+272, a+256, a+240)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn10113(m, c+5297, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_convert_i32_u(bE)
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aq
	ar = 4693478963295551488
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = as
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c4
	Fn9430(m, a+1904, a+224, a+208, a+192)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn10113(m, c+5298, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(bG)
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = at
	au = 4693668903929249792
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = au
	av = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = av
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c7
	Fn9430(m, a+1904, a+176, a+160, a+144)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn10113(m, c+5299, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_convert_i32_u(bI)
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aw
	ax = 4693776862227202048
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ay
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = da
	Fn9430(m, a+1904, a+128, a+112, a+96)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn10113(m, c+5300, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(bK)
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = az
	aA = 4694441723164622848
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aA
	aB = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aB
	db = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dd
	Fn9430(m, a+1904, a+80, a+64, a+48)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn10113(m, c+5301, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = base.F64_convert_i32_u(bM)
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aC
	aD = 4694441860603576320
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aE
	de = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a))) = dg
	Fn9430(m, a+1904, a+32, a+16, a)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dh = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dh
	dj = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(l0))) = dj
	m.G0 = a + 4064
	return
l:
	if q == 0 {
		goto g
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = b3
	a4 = Fn10003(m, a+1120)
	b = m.M
	if a4 == 0 {
		goto g
	}
	goto b
	goto b
}
func Fn352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aM, b, aN, aO, aP, aQ, aR, d, i, c, aS, aT, aU, j, k, aV int32
	var aW, aX, l, h, aY, aZ, a0, a1, a2, a3, a4, n, o, a5, a6, a7 int32
	var a8, p, a9, ba, bb, q, bc, bd, be, bf, r, s, bg, bh, bi, bj int32
	var bk, bl, bm, bn, t, u, bo, bp, bq, br, v, bs, bt, bu, w, bv int32
	var bw, bx, x, y, by, bz, bA, bB, z, bC, bD, bE, A, bF, bG, bH int32
	var bI int32
	var e, B, bJ, bK, C, D, bL, bM, bN, bO, E, bP, bQ, F, G, bR int64
	var bS, H, I, bT, bU, J, K, bV, bW, L, N, bX, bY, O, P, bZ int64
	var b0, Q, R, b1, b2, S, T, b3, b4, U, V, b5, b6, W, X, b7 int64
	var b8, Y, Z, b9, ca, aa, ab, cb, cc, ac, ad, cd, ce, ae, af, cf int64
	var cg, ag, ah, ch, ci, ai, aj, cj, ck, ak, al, cl, cm, am, an, cn int64
	var co, ao, ap, cp, cq, aq, ar, cr, cs, as, at, ct, cu, au, av, cv int64
	var cw, aw, ax, cx, cy, ay, az, cz, cA, aA, aB, cB, cC, aC, aD, cD int64
	var cE, aE, aF, aG, cF, f, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, aH, aI, cU, cV int64
	var aJ, aK, cW, cX, g, aL, cY float64
	aM = m.G0
	b = aM - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1568) {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aN-(b+1568)) < 131073 {
		goto f
	}
	Fn8678(m, b+1568)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(B+-1) {
		goto g
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto e
	}
h:
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bO
	Fn10157(m, b+1552, b+1008, 97528, 2641488)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if d|128 != 195 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	c = i + base.I32_trunc_sat_f64_u(cW)
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aS + -17 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	default:
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	}
a:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bI == 0 {
		goto t
	}
	aH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aH
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cV
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 3616
	return
d:
	return
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 0 {
		goto u
	}
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if B == 0 {
		goto e
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bK
	aP = Fn10003(m, b+1024)
	a = m.M
	if aP != 0 {
		goto h
	}
	goto e
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(aF == 0) == 0 {
		goto v
	}
	g = float64(1)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = g
	aL = float64(0)
	if base.F64_gt(g, aL)|base.F64_lt(g, aL) != 0 {
		goto x
	}
	A = i + l1
	cY = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = cY
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	Fn10157(m, b+1520, b+160, 6328, 2641560)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	Fn9876(m, b+1056, b+144, b+128, b+112, b+96)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto d
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cN
x:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bH == 0 {
		goto y
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
z:
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aD
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cE
	aE = 4681804623709732864
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	bE = Fn10130(m, b+224, b+208)
	a = m.M
	if bE == 0 {
		goto a
	}
	goto b
j:
	if d != 195 {
		goto A
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = bA
B:
	switch z&65535 + -84 {
	case 0:
		goto C
	default:
		goto a
	case 2:
		goto D
	}
r:
	if d != 195 {
		goto E
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = bw
F:
	y = x & 65535
	if y == 83 {
		goto G
	}
	if y != 78 {
		goto a
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = av
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cw
	aw = 4681833760767868928
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = av
	by = Fn10130(m, b+896, b+880)
	a = m.M
	if by == 0 {
		goto a
	}
	goto b
q:
	if d != 195 {
		goto H
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	w = bt
I:
	if w != 73 {
		goto a
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = at
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cu
	au = 4681851352953913344
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = at
	bv = Fn10130(m, b+864, b+848)
	a = m.M
	if bv == 0 {
		goto a
	}
	goto b
o:
	if d != 195 {
		goto J
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	v = bq
K:
	if v != 73 {
		goto a
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ar
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cs
	as = 4681846954907402240
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ar
	bs = Fn10130(m, b+832, b+816)
	a = m.M
	if bs == 0 {
		goto a
	}
	goto b
n:
	if d != 195 {
		goto L
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	t = bm
M:
	u = t & 65535
	if u == 78 {
		goto N
	}
	if u != 70 {
		goto a
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = an
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	ao = 4681838158814380032
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	bo = Fn10130(m, b+768, b+752)
	a = m.M
	if bo == 0 {
		goto a
	}
	goto b
l:
	if d != 195 {
		goto O
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = be
P:
	s = r & 65535
	switch s + -78 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2, 3, 4:
		goto a
	case 5:
		goto S
	case 6:
		goto T
	default:
	}
	if s != 69 {
		goto a
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ab
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cc
	ac = 4681705117907419136
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	bg = Fn10130(m, b+576, b+560)
	a = m.M
	if bg == 0 {
		goto a
	}
	goto b
p:
	if d != 195 {
		goto U
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = ba
V:
	switch q&65535 + -78 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		goto a
	}
s:
	if d != 195 {
		goto Y
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = a7
Z:
	if p != 66 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = V
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b6
	W = 4681521499465580544
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	a9 = Fn10130(m, b+480, b+464)
	a = m.M
	if a9 == 0 {
		goto a
	}
	goto b
m:
	if d != 195 {
		goto aa
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = a3
ab:
	o = n & 65535
	if o == 71 {
		goto ac
	}
	if o != 66 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = R
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	S = 4681525897512091648
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	a5 = Fn10130(m, b+416, b+400)
	a = m.M
	if a5 == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto ad
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = aW
ae:
	h = l & 65535
	switch h + -65 {
	case 0:
		goto af
	case 1, 2, 3:
		goto a
	case 4:
		goto ag
	default:
	}
	switch h + -84 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	if h != 77 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = I
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	J = 4681806272977174528
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	aZ = Fn10130(m, b+288, b+272)
	a = m.M
	if aZ == 0 {
		goto a
	}
	goto b
i:
	if d != 195 {
		goto aj
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = aT
ak:
	k = j & 65535
	if k == 73 {
		goto z
	}
	if k != 65 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = E
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	F = 4681442884384194560
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	aV = Fn10130(m, b+192, b+176)
	a = m.M
	if aV == 0 {
		goto a
	}
	goto b
aj:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = aU
	goto ak
ad:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = aX
	goto ae
ai:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = P
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b0
	Q = 4681809571512057856
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	a2 = Fn10130(m, b+384, b+368)
	a = m.M
	if a2 == 0 {
		goto a
	}
	goto b
ah:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = N
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bY
	O = 4681807922244616192
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	a1 = Fn10130(m, b+352, b+336)
	a = m.M
	if a1 == 0 {
		goto a
	}
	goto b
ag:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = K
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	L = 4681670483291144192
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	a0 = Fn10130(m, b+320, b+304)
	a = m.M
	if a0 == 0 {
		goto a
	}
	goto b
af:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = G
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bS
	H = 4681456628279541760
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	aY = Fn10130(m, b+256, b+240)
	a = m.M
	if aY == 0 {
		goto a
	}
	goto b
aa:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = a4
	goto ab
ac:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = T
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b4
	U = 4681811220779499520
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	a6 = Fn10130(m, b+448, b+432)
	a = m.M
	if a6 == 0 {
		goto a
	}
	goto b
Y:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = a8
	goto Z
U:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = bb
	goto V
X:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Z
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ca
	aa = 4681815618826010624
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	bd = Fn10130(m, b+544, b+528)
	a = m.M
	if bd == 0 {
		goto a
	}
	goto b
W:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = X
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b8
	Y = 4681813419802755072
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	bc = Fn10130(m, b+512, b+496)
	a = m.M
	if bc == 0 {
		goto a
	}
	goto b
O:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = bf
	goto P
T:
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = al
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cm
	am = 4681827713453916160
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = al
	bl = Fn10130(m, b+736, b+720)
	a = m.M
	if bl == 0 {
		goto a
	}
	goto b
S:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ah
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ci
	ai = 4681824414919032832
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	bj = Fn10130(m, b+704, b+688)
	a = m.M
	if bj != 0 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aj
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ck
	ak = 4681826064186474496
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aj
	bk = Fn10130(m, b+672, b+656)
	a = m.M
	if bk == 0 {
		goto a
	}
	goto b
R:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = af
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cg
	ag = 4681822765651591168
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = af
	bi = Fn10130(m, b+640, b+624)
	a = m.M
	if bi == 0 {
		goto a
	}
	goto b
Q:
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ad
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ce
	ae = 4681821116384149504
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ad
	bh = Fn10130(m, b+608, b+592)
	a = m.M
	if bh == 0 {
		goto a
	}
	goto b
L:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	t = bn
	goto M
N:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ap
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cq
	aq = 4681840357837635584
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	bp = Fn10130(m, b+800, b+784)
	a = m.M
	if bp == 0 {
		goto a
	}
	goto b
J:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	v = br
	goto K
H:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	w = bu
	goto I
E:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = bx
	goto F
G:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ax
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cy
	ay = 4681835959791124480
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ax
	bz = Fn10130(m, b+928, b+912)
	a = m.M
	if bz == 0 {
		goto a
	}
	goto b
A:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	z = bB
	goto B
D:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aB
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cC
	aC = 4681859049535307776
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aB
	bD = Fn10130(m, b+992, b+976)
	a = m.M
	if bD != 0 {
		goto b
	}
	goto a
C:
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = az
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cA
	aA = 4681857400267866112
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = az
	bC = Fn10130(m, b+960, b+944)
	a = m.M
	if bC == 0 {
		goto a
	}
	goto b
v:
	cX = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(aF == 7) & base.B2i32(base.I32_trunc_sat_f64_u(cX) == 0))
	goto w
y:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cT
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn1410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aB, b, aC, aD, c, d, aE, aF, aG, aH, aI, aJ, p, aK, w, x int32
	var g, y, q, aL, aM, aN, z, aO, aP, aQ, aR, aS, aT, aU, aV, A int32
	var r, aW, aX, aY, aZ, a0, B, s, a1, a2, a3, t, C, h, a4, a5 int32
	var D, a6, a7, E, i, F, a8, a9, ba, bb, u, G, j, bc, bd, H int32
	var be, bf, I, k, J, bg, bh, bi int32
	var e, K, L, N, bj, bk, bl, bm, bn, bo, O, P, bp, bq, Q, br int64
	var bs, R, S, T, o, bt, bu, bv, bw, U, bx, l, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, V, W int64
	var bQ, X, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, Y, Z, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, aa, ab, cg int64
	var ch, ci, cj, ck, cl, cm, cn, ac, co, cp, cq, cr, cs, ad, ae, ct int64
	var cu, cv, cw, cx, cy, cz, af, ag, cA, cB, cC, ah, ai, cD, cE, cF int64
	var cG, cH, cI, aj, cJ, ak, al, cK, cL, am, an, cM, cN, cO, cP, cQ int64
	var cR, cS, ao, ap, cT, cU, cV, aq, ar, cW, cX, cY, cZ, c0, c1, as int64
	var n, c2, c3, c4, c5, c6, at, v, f, c7, c8, c9, da, au, av, db float64
	var aw, ax, dc, dd, ay, de, az, df, dg, aA, dh float64
	aB = m.G0
	b = aB - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aC-(b+1136)) < 131073 {
		goto h
	}
	Fn8678(m, b+1136)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
	K = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = K
	n = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	c2 = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c2
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = K
	N = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
	c3 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = L
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bk
	Fn9876(m, b+1056, b+816, b+800, b+784, b+768)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if aF != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aG = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(c4))))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aG)
	p = b + 1040
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	c6 = *(*float64)(unsafe.Add(a, uint32(p)))
	at = base.F64_add(c6, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = at
	v = at
m:
	if base.F64_ge(v, float64(0)) == 0 {
		goto n
	}
	f = v
o:
	R = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = n
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = S
	c7 = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c7
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = n
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = T
	c8 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c8
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
	Fn9876(m, b+960, b+688, b+672, b+656, b+640)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = U
	bx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = f
	w = base.I32_wrap_i64(U)
	if w != 72 {
		goto p
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto j
	}
	g = base.I32_trunc_sat_f64_u(f)
q:
	if 2147483646 < uint32(g) {
		goto k
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto k
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	y = base.I32_trunc_sat_f64_u(c9)
	q = c + y
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aL) <= uint32(g) {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aM) <= uint32(g) {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+aN+g<<3)))
	if l == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(l) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = l
f:
	W = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = W
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bQ
	if base.I32_wrap_i64(W) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(y)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	bR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bR
	Fn9424(m, b+1008, b+528, g)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
s:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bT
g:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	Fn10157(m, b+1120, b+512, 139696, 5862696)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bX
	aT = Fn10129(m, b+496, 615224, 4)
	a = m.M
	if aT == 0 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU != 7 {
		goto u
	}
	da = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(da) == 0 {
		goto c
	}
u:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b1
	Fn10157(m, b+1088, b+480, 132312, 5862768)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(l3)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	av = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Z != 1 {
		goto v
	}
	if Y != 1 {
		goto b
	}
	if base.F64_eq(au, av) != 0 {
		goto c
	}
b:
	az = base.F64_add(f, float64(-1))
	if base.F64_ge(az, float64(0)) != 0 {
		f = az
		goto o
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = n
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1120)))
	df = *(*float64)(unsafe.Add(a, uint32(d)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	Fn10157(m, b+960, b+144, 487464, 5863056)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ak
	u = Fn10106(m, 0, 2)
	a = m.M
	G = 3
	Fn9120(m, b+960, G)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cL
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	j = c + base.I32_trunc_sat_f64_u(dg)
	bc = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(bc)
	bd = 1799
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(bd)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4688354277037441024
	am = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = am
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if H != 0 {
		goto w
	}
	be = Fn10115(m, 843368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(be)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	Fn9394(m, b+960, b+128, 2540184, b+112)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
x:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	Fn10112(m, u, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+u))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	aA = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aA
	I = 4
	Fn9120(m, b+960, I)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cS
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	k = c + base.I32_trunc_sat_f64_u(dh)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 122161091
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695491344452288512
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = ao
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if J != 0 {
		goto y
	}
	bg = Fn10115(m, 843408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(bg)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cV
	Fn9394(m, b+960, b+80, 2540256, b+64)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
z:
	aq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aq
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ar
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	Fn9876(m, b+960, b+48, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
A:
	m.G0 = b + 3184
	return
a:
	return
l:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bo
	Fn9872(m, b+1040, b+752)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if base.I32_wrap_i64(O) != 4 {
		goto B
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = P
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bq
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = P
	Fn9070(m, b+1024, 1, b+720, b+704)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	v = c5
	goto m
B:
	if O == 1 {
		p = b + 1040
		goto i
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bs
	Fn9067(m, b+960, b+736)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	p = b + 960
	goto i
e:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = V
	goto f
p:
	if w&-129 != 67 {
		goto C
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bH
	Fn9060(m, b+960, b+592, b+576)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bJ
	goto g
j:
	if base.F64_gt(f, float64(0)) != 0 {
		goto D
	}
	x = 0
E:
	g = x
	goto q
D:
	x = -1
	goto E
k:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	Fn9878(m, b+960, b+560, b+544)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bD
	goto g
r:
	if l&4398046511104 != 0 {
		z = b + 960
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
C:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	Fn9878(m, b+960, b+624, b+608)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bP
	goto g
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ != 7 {
		goto F
	}
	db = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto b
	}
F:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cf
	Fn10157(m, b+1104, b+384, 132312, 5862912)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aw = *(*float64)(unsafe.Add(a, uint32(l3)))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if ab != 1 {
		goto G
	}
	if aa != 1 {
		goto b
	}
	if base.F64_eq(ax, aw) != 0 {
		goto d
	}
	goto b
c:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cb
	Fn10157(m, b+1104, b+400, 842824, 5862840)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cd
	goto A
v:
	A = base.I32_wrap_i64(Y)
	r = base.I32_wrap_i64(Z)
	if r&-129 != 67 {
		goto H
	}
	if A&-129 == 67 {
		goto I
	}
H:
	if r != A {
		goto b
	}
	if r != 4 {
		goto J
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b5
	aW = Fn10146(m, b+464, b+448)
	a = m.M
	if aW == 0 {
		goto c
	}
	goto b
I:
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b9
	aX = Fn10130(m, b+432, b+416)
	a = m.M
	if aX == 0 {
		goto b
	}
	goto c
J:
	if base.I32_trunc_sat_f64_u(au) == base.I32_trunc_sat_f64_u(av) {
		goto c
	}
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = n
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1120)))
	dc = *(*float64)(unsafe.Add(a, uint32(d)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	co = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = co
	Fn10157(m, b+1072, b+304, 487464, 5862984)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cq
	t = Fn10106(m, 0, 2)
	a = m.M
	C = 3
	Fn9120(m, b+960, C)
	a = m.M
	cr = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cs
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	h = c + base.I32_trunc_sat_f64_u(dd)
	a4 = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(a4)
	a5 = 1799
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(a5)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ad
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if D != 0 {
		goto K
	}
	a6 = Fn10115(m, 843240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(a6)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cv
	Fn9394(m, b+960, b+288, 2540040, b+272)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
L:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cx
	Fn10112(m, t, 0, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+t))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 72
	ay = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ay
	E = 4
	Fn9120(m, b+960, E)
	a = m.M
	cy = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cz
	de = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	i = c + base.I32_trunc_sat_f64_u(de)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 122161091
	af = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695490176221184000
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = af
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if F != 0 {
		goto M
	}
	a8 = Fn10115(m, 843280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(a8)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cC
	Fn9394(m, b+960, b+240, 2540112, b+224)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
N:
	ah = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ai
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	Fn9876(m, b+960, b+208, b+192, b+176, b+160)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
G:
	B = base.I32_wrap_i64(aa)
	s = base.I32_wrap_i64(ab)
	if s&-129 != 67 {
		goto O
	}
	if B&-129 == 67 {
		goto P
	}
O:
	if s != B {
		goto b
	}
	if s != 4 {
		goto Q
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cj
	a1 = Fn10146(m, b+368, b+352)
	a = m.M
	if a1 == 0 {
		goto d
	}
	goto b
P:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cn
	a2 = Fn10130(m, b+336, b+320)
	a = m.M
	if a2 == 0 {
		goto b
	}
	goto d
Q:
	if base.I32_trunc_sat_f64_u(ax) == base.I32_trunc_sat_f64_u(aw) {
		goto d
	}
	goto b
K:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(D)
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(F)
	goto N
w:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(H)
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(J)
	goto z
}
func Fn1670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bc, b, bd, be, bf, bg, V, c, d, bh, k, E, bi, W, X, Y int32
	var Z, bj, bk, l, F, bl, aa, ab, ac, bm, bn, bo, n, G, bp, ad int32
	var ae, af, bq, br, bs, o, H, bt, ag, ah, ai, bu, bv, bw, p, I int32
	var bx, aj, ak, al, by, bz, bA, q, J, bB, am, an, ao, bC, bD, bE int32
	var r, K, bF, ap, aq, ar, bG, bH, as, h, bI, s, L, bJ, at, au int32
	var av, aw, bK, ax, i, bL, t, N, bM, ay, az, aA, aB, bN, bO, bP int32
	var u, O, bQ, aC, aD, aE, aF, bR, bS, bT, bU, v, P, bV, aG, aH int32
	var aI, aJ, bW, bX, bY, bZ, w, Q, b0, aK, aL, aM, aN, b1, aO, j int32
	var b2, x, R, b3, aP, aQ, aR, aS, b4, b5, b6 int32
	var y, aT, b7, b8, aU, aV, g, aW, e, aX, b9, ca, cb, cc, cd, ce int64
	var aY, cf, cg, ch, ci, z, cj, ck, cl, cm, A, cn, co, cp, cq, B int64
	var cr, cs, ct, cu, C, cv, cw, cx, cy, D, cz, cA, cB, cC, aZ, cD int64
	var a0, cE, cF, cG, cH, cI, a1, cJ, cK, cL, cM, S, cN, cO, cP, cQ int64
	var cR, a2, cS, cT, cU, cV, cW, cX, cY, cZ, a3, a4, T, c0, c1, c2 int64
	var c3, c4, c5, c6, a5, a6, U, c7, c8, c9, da, db, dc, a7, dd, de int64
	var df, dg, dh, di int64
	var a8, a9, f, dj, dk, dl, dm, dn, ba, bb, do, dp, dq, dr, ds float64
	bc = m.G0
	b = bc - 2736
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bd-(b+640)) < 131073 {
		goto d
	}
	Fn8678(m, b+640)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
d:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aT+-1) {
		goto A
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 520280)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	aU = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aU
	aV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aV
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	Fn9121(m, b+624, b+528, b+512, b+496)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if base.I32_wrap_i64(e) == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = f
	V = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if e == 7 {
		goto C
	}
	d = V
D:
	if d == 0 {
		k = V
		goto E
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = bh
E:
	if k == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[21])))
	if int32(uint32(E)>>16) != k {
		goto g
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+632))
	bi = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	W = c + bi
	X = E & 65535
	Y = 3
	Z = X << (uint(Y) % 32)
	dj = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(W+Z+E&65528)+8)) = dj
	*(*uint8)(unsafe.Add(a, uint32(W+X+Z&524224))) = uint8(aX)
	if uint32(base.I32_wrap_i64(aX)) < uint32(Y) {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = f
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aY
	if d != 0 {
		goto F
	}
	l = 0
G:
	if l == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[22])))
	if int32(uint32(F)>>16) != l {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aa = c + bl
	ab = F & 65535
	ac = ab << 3
	*(*int64)(unsafe.Add(a, uint32(aa+ac+F&65528)+8)) = 0
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))) = uint8(bm)
H:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = z
	if d != 0 {
		goto I
	}
	n = 0
J:
	if n == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[23])))
	if int32(uint32(G)>>16) != n {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ad = c + bp
	ae = G & 65535
	af = ae << 3
	*(*int64)(unsafe.Add(a, uint32(ad+af+G&65528)+8)) = 0
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))) = uint8(bq)
K:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = A
	if d != 0 {
		goto L
	}
	o = 0
M:
	if o == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[24])))
	if int32(uint32(H)>>16) != o {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ag = c + bt
	ah = H & 65535
	ai = ah << 3
	*(*int64)(unsafe.Add(a, uint32(ag+ai+H&65528)+8)) = 0
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))) = uint8(bu)
N:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = B
	if d != 0 {
		goto O
	}
	p = 0
P:
	if p == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[25])))
	if int32(uint32(I)>>16) != p {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aj = c + bx
	ak = I & 65535
	al = ak << 3
	*(*int64)(unsafe.Add(a, uint32(aj+al+I&65528)+8)) = 0
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))) = uint8(by)
Q:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = C
	if d != 0 {
		goto R
	}
	q = 0
S:
	if q == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[26])))
	if int32(uint32(J)>>16) != q {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	am = c + bB
	an = J & 65535
	ao = an << 3
	*(*int64)(unsafe.Add(a, uint32(am+ao+J&65528)+8)) = 0
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))) = uint8(bC)
T:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = D
	if d != 0 {
		goto U
	}
	r = 0
V:
	if r == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[27])))
	if int32(uint32(K)>>16) != r {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ap = c + bF
	aq = K & 65535
	ar = aq << 3
	*(*int64)(unsafe.Add(a, uint32(ap+ar+K&65528)+8)) = 0
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))) = uint8(bG)
W:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aZ
	as = 0
	dk = *(*float64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cD == 7 {
		goto X
	}
	h = as
Y:
	if h == 0 {
		s = as
		goto Z
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	s = bI
Z:
	if s == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[28])))
	if int32(uint32(L)>>16) != s {
		goto o
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	at = c + bJ
	au = L & 65535
	av = 3
	aw = au << (uint(av) % 32)
	dl = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(at+aw+L&65528)+8)) = dl
	*(*uint8)(unsafe.Add(a, uint32(at+au+aw&524224))) = uint8(a0)
	if uint32(base.I32_wrap_i64(a0)) < uint32(av) {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ax = 0
	dm = *(*float64)(unsafe.Add(a, uint32(l2)))
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cI == 7 {
		goto aa
	}
	i = ax
ab:
	if i == 0 {
		t = ax
		goto ac
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	t = bL
ac:
	if t == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[29])))
	if int32(uint32(N)>>16) != t {
		goto q
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ay = c + bM
	az = N & 65535
	aA = 3
	aB = az << (uint(aA) % 32)
	dn = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(ay+aB+N&65528)+8)) = dn
	*(*uint8)(unsafe.Add(a, uint32(ay+az+aB&524224))) = uint8(a1)
	if uint32(base.I32_wrap_i64(a1)) < uint32(aA) {
		goto r
	}
	Fn10056(m, i)
	a = m.M
r:
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	cN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cN
	if 1 < uint64(S+-1) {
		goto ad
	}
	ba = *(*float64)(unsafe.Add(a, uint32(l5)))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) != 1 {
		goto b
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = f
	if d != 0 {
		goto ae
	}
	u = 0
af:
	if u == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[30])))
	if int32(uint32(O)>>16) != u {
		goto t
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	bQ = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aC = c + bQ
	aD = O & 65535
	aE = 3
	aF = aD << (uint(aE) % 32)
	do = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(aC+aF+O&65528)+8)) = do
	*(*uint8)(unsafe.Add(a, uint32(aC+aD+aF&524224))) = uint8(a2)
	if uint32(base.I32_wrap_i64(a2)) < uint32(aE) {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
	Fn10157(m, b+2720, b+144, 455032, 4443000)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	Fn10157(m, b+2720, b+128, 511176, 4443072)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = f
	if d != 0 {
		goto ag
	}
	v = 0
ah:
	if v == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[31])))
	if int32(uint32(P)>>16) != v {
		goto v
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aG = c + bV
	aH = P & 65535
	aI = 3
	aJ = aH << (uint(aI) % 32)
	dp = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(aG+aJ+P&65528)+8)) = dp
	*(*uint8)(unsafe.Add(a, uint32(aG+aH+aJ&524224))) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < uint32(aI) {
		goto w
	}
	Fn10056(m, d)
	a = m.M
w:
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c6
	Fn10157(m, b+2720, b+80, 455032, 4443216)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	Fn10157(m, b+2720, b+64, 222304, 4443288)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = f
	if d != 0 {
		goto ai
	}
	w = 0
aj:
	if w == 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[32])))
	if int32(uint32(Q)>>16) != w {
		goto x
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aK = c + b0
	aL = Q & 65535
	aM = 3
	aN = aL << (uint(aM) % 32)
	dq = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(aK+aN+Q&65528)+8)) = dq
	*(*uint8)(unsafe.Add(a, uint32(aK+aL+aN&524224))) = uint8(U)
	if uint32(base.I32_wrap_i64(U)) < uint32(aM) {
		goto y
	}
	Fn10056(m, d)
	a = m.M
y:
	aO = 0
	dr = *(*float64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dc == 7 {
		goto ak
	}
	j = aO
al:
	if j == 0 {
		x = aO
		goto am
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	x = b2
am:
	if x == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[33])))
	if int32(uint32(R)>>16) != x {
		goto z
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aP = c + b3
	aQ = R & 65535
	aR = 3
	aS = aQ << (uint(aR) % 32)
	ds = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(aP+aS+R&65528)+8)) = ds
	*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aS&524224))) = uint8(a7)
	if uint32(base.I32_wrap_i64(a7)) < uint32(aR) {
		goto c
	}
	Fn10056(m, j)
	a = m.M
c:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	m.G0 = b + 2736
	return
A:
	if aT == 0 {
		goto f
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b8
	bf = Fn10003(m, b+544)
	a = m.M
	if bf == 0 {
		goto f
	}
	goto e
B:
	Fn10017(m, 42, 96824)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	d = base.I32_trunc_sat_f64_u(f)
	goto D
g:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cc
	Fn9166(m, b+2720, b+480, 440760, b+464, 4442280, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto h
F:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	l = bk
	goto G
i:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ci
	Fn9166(m, b+2720, b+448, 130592, b+432, 4442352, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto H
I:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	n = bo
	goto J
j:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cm
	Fn9166(m, b+2720, b+416, 182856, b+400, 4442424, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto K
L:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	o = bs
	goto M
k:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cq
	Fn9166(m, b+2720, b+384, 455032, b+368, 4442496, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto N
O:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	p = bw
	goto P
l:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cu
	Fn9166(m, b+2720, b+352, 511176, b+336, 4442568, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto Q
R:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	q = bA
	goto S
m:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cy
	Fn9166(m, b+2720, b+320, 222304, b+304, 4442640, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto T
U:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	r = bE
	goto V
n:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cC
	Fn9166(m, b+2720, b+288, 484224, b+272, 4442712, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto W
X:
	h = base.I32_trunc_sat_f64_u(dk)
	goto Y
o:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cH
	Fn9166(m, b+2720, b+256, 130592, b+240, 4442784, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto p
aa:
	i = base.I32_trunc_sat_f64_u(dm)
	goto ab
q:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cM
	Fn9166(m, b+2720, b+224, 182856, b+208, 4442856, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto r
b:
	Fn9120(m, b+608, 2)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cR
	goto s
ad:
	if S == 0 {
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cP
	bO = Fn10003(m, b+192)
	a = m.M
	if bO != 0 {
		goto s
	}
	goto b
ae:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	u = bP
	goto af
t:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cV
	Fn9166(m, b+2720, b+176, 455032, b+160, 4442928, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto u
ag:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	v = bU
	goto ah
v:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	Fn9166(m, b+2720, b+112, 511176, b+96, 4443144, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto w
ai:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = bZ
	goto aj
x:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = db
	Fn9166(m, b+2720, b+48, 222304, b+32, 4443360, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto y
ak:
	j = base.I32_trunc_sat_f64_u(dr)
	goto al
z:
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dg
	Fn9166(m, b+2720, b+16, 484224, b, 4443432, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, b, ai, aj, ak, al, am, an, ao, ap, aq, y, z, g, ar, A int32
	var as, at, au, B, av, aw, C, i, e, ax, ay, D, az, aA, aB, aC int32
	var aD, aE, j, k, E, F, aF, aG, aH, aI, aJ, aK, aL, G, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, H, l, f, aU, I, aV, aW, aX, aY, aZ int32
	var a0, n, o, J, a1, a2, a3, a4, K, L, d, a5, a6, N, a7, a8 int32
	var a9, ba int32
	var c, bb, bc, bd, be, O, P, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, Q, R, br, bs, bt, S, bu, bv, bw, bx, by, bz, bA int64
	var h, T, bB, bC, bD, bE, p, s, U, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, V, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, W, X, b5, b6, b7, b8, q, b9, ca, cb, cc, cd int64
	var r, t, ce, cf, cg, ch, Y, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, Z, aa, ab, ct, cu, cv, cw, cx, ac, cy, cz, cA, cB, cC int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, ad, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, ae, af, cY, cZ, c0, c1, ag, c2, c3, c4 int64
	var c5, c6 int64
	var c7, c8, c9, u, v, da, db, w, x, dc, dd, de, df, dg, dh float64
	ah = m.G0
	b = ah - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ai-(b+1280)) < 131073 {
		goto c
	}
	Fn8678(m, b+1280)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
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
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = be
	Fn10157(m, b+1232, b+864, 593288, 4546392)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = P
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	Fn9870(m, b+1264, b+848, b+832, b+816)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bk
	Fn10157(m, b+1248, b+800, 139696, 4546464)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bm
	an = Fn10129(m, b+784, 102208, 10)
	a = m.M
	if an != 0 {
		goto l
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bo
	ao = Fn10129(m, b+320, 593944, 8)
	a = m.M
	if ao == 0 {
		goto m
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bq
	Fn10157(m, b+1024, b+304, 214592, 4546536)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	Fn10157(m, b+1216, b+288, 368, 4546608)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bs
	y = 2
	Fn9120(m, b+1184, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	g = z + base.I32_trunc_sat_f64_u(c7)
	ar = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693349289642950656
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = c8
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bt)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	if A != 0 {
		goto n
	}
	as = Fn10115(m, 593976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(as)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bw
	Fn9394(m, b+1024, b+272, 2347728, b+256)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
o:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
b:
	m.G0 = b + 3328
	return
a:
	return
d:
	Fn10017(m, 42, 97192)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 97192)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b4
	Fn10157(m, b+1024, b+768, 594128, 4546968)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = W
	aJ = Fn10129(m, b+752, 123784, 5)
	a = m.M
	if aJ == 0 {
		goto f
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b6
	aK = Fn10129(m, b+736, 593944, 8)
	a = m.M
	if aK == 0 {
		goto f
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b8
	Fn10157(m, b+1216, b+720, 262976, 4547040)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = q
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b9
	if q == 0 {
		goto d
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	G = base.I32_trunc_sat_f64_u(db)
	if q != 7 {
		goto p
	}
	if G == 0 {
		goto d
	}
p:
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cb
	Fn10157(m, b+1184, b+704, 214592, 4547112)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cd
	Fn10157(m, b+1024, b+688, 128032, 4547184)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if r == 0 {
		goto q
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if r != 7 {
		t = r
		x = w
		goto g
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		t = r
		x = w
		goto g
	}
q:
	t = 7
	x = float64(0)
g:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cf
	Fn10157(m, b+1152, b+672, 183536, 4547256)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ch
	Fn10157(m, b+1024, b+656, 368, 4547328)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if Y == 0 {
		goto h
	}
	if Y != 7 {
		goto r
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.I32_trunc_sat_f64_u(dc) == 0 {
		goto h
	}
r:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cj
	Fn10157(m, b+1120, b+640, 183536, 4547400)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cl
	Fn10157(m, b+1104, b+624, 368, 4547472)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cn
	Fn10157(m, b+1088, b+608, 3152, 4547544)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if co&4294967167 != 67 {
		goto s
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cq
t:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4681425292198150144
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 4693351351227252736
	Fn10143(m, b+1136, 3, b+928)
	a = m.M
u:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cu
	H = 4
	Fn9120(m, b+1024, H)
	a = m.M
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cw
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	f = l + base.I32_trunc_sat_f64_u(dd)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4693351213788299264
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693350870190915584
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = x
	aU = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aU)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(t)
	de = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = de
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(cx)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	if I != 0 {
		goto v
	}
	aV = Fn10115(m, 594232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(aV)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cA
	Fn9394(m, b+1024, b+576, 2347872, b+560)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
w:
	if base.I32_wrap_i64(q) != 72 {
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l+G)+12))
	if aX == 0 {
		goto y
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cC
	Fn10157(m, b+1056, b+480, 111680, 4547616)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cI
	Fn9870(m, b+1072, b+464, b+448, b+432)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
m:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	Fn10157(m, b+1024, b+240, 262976, 4546680)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h
	T = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = T
	if h == 0 {
		goto e
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	B = base.I32_trunc_sat_f64_u(c9)
	if h != 7 {
		goto z
	}
	if B == 0 {
		goto e
	}
z:
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	Fn10157(m, b+1200, b+224, 214592, 4546752)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	Fn10157(m, b+1184, b+208, 128032, 4546824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if p == 0 {
		goto A
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if p != 7 {
		s = p
		v = u
		goto j
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		s = p
		v = u
		goto j
	}
A:
	s = 7
	v = float64(0)
j:
	C = 4
	Fn9120(m, b+1168, C)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	da = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	e = i + base.I32_trunc_sat_f64_u(da)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(s)
	ax = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(ax)
	ay = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4693343929523765248
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693349701959811072
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	if D != 0 {
		goto B
	}
	az = Fn10115(m, 594080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(az)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	Fn9394(m, b+1024, b+192, 2347800, b+176)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
C:
	if base.I32_wrap_i64(h) != 72 {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i+B)+12))
	if aB == 0 {
		goto E
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	Fn10157(m, b+1120, b+96, 111680, 4546896)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	Fn9870(m, b+1024, b+80, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
n:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(A)
	goto o
B:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(D)
	goto C
D:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	Fn10157(m, b+1088, b+160, 111680, 6259560)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	Fn9870(m, b+1152, b+144, b+128, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto k
E:
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	j = Fn10049(m, aE, 72)
	a = m.M
	k = i + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	E = 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + E
	F = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	Fn10109(m, j, F, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(j)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	Fn9301(m, b+1024, b+E, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto k
f:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cX
	Fn10157(m, b+1024, b+368, 183536, 4547688)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ae
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cZ
	K = 5
	Fn9120(m, b+1200, K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	df = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	d = L + base.I32_trunc_sat_f64_u(df)
	a5 = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a5)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681760093488807936
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = dg
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693342142817370112
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(c0)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	a6 = 707
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(a6)
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = dh
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(c1)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(K)
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[38])))
	if N != 0 {
		goto F
	}
	a7 = Fn10115(m, 594280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(a7)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c4
	Fn9394(m, b+1024, b+352, 2347944, b+336)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
G:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 0
	goto u
s:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cs
	Fn9072(m, b+1024, b+592)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto t
v:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(I)
	goto w
x:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cP
	Fn10157(m, b+1040, b+544, 111680, 6259632)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cV
	Fn9870(m, b+1024, b+528, b+512, b+496)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto i
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	n = Fn10049(m, a0, 72)
	a = m.M
	o = l + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	J = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cK
	Fn10109(m, n, J, b+416)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(n)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cN
	Fn9301(m, b+1072, b+400, b+384)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto i
F:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	goto G
}
func Fn4549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var a5, b, a6, a7, I, c, k, a8, l, x, a9, J, K, L, ba, N int32
	var n, bb, o, y, bc, O, P, Q, bd, be, bf, bg, R, p, bh, q int32
	var z, bi, S, T, U, bj, bk, V, bl, bm, bn, bo, W, bp, bq, br int32
	var bs, X, r, bt, s, A, bu, Y, Z, aa, bv, bw, ab, bx, t, by int32
	var ac, bz, bA, bB, bC, bD, bE, ad, bF, bG, bH, bI, bJ, bK int32
	var d, bL, bM, bN, bO, bP, bQ, ae, af, bR, bS, bT, bU, ag, ah, bV int64
	var bW, bX, bY, ai, bZ, b0, aj, b1, b2, b3, b4, b5, b6, b7, b8, ak int64
	var al, am, b9, ca, cb, cc, cd, ce, cf, cg, ch, an, ci, cj, ck, cl int64
	var u, cm, ao, v, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var ap, aq, ar, cz, cA, cB, as, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, cO, at, cP, cQ, cR, cS, cT, cU, au, cV, cW, cX, av int64
	var aw, cY, cZ, c0, c1, ax, ay, az, aA, aB, c2, B, aC, aD, aE, aF int64
	var c3, C, aG, aH, aI, aJ, c4, D, aK, aL, aM, aN, c5, E, aO, aP int64
	var aQ, aR, c6, F, aS, aT, aU, aV, c7, G, c8, c9, da, db, dc, dd int64
	var aW int64
	var de, df, dg, dh, aX, aY, aZ, a0, di, dj, dk, dl, H, dm, a1, w float64
	var a2, dn, do, dp, dq, a3, a4, dr, e, f, g, h, i, j float64
	_ = bp
	a5 = m.G0
	b = a5 - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a6-(b+848)) < 131073 {
		goto k
	}
	Fn8678(m, b+848)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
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
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bM
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	de = *(*float64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bN == 7 {
		goto A
	}
	k = I
B:
	if k == 0 {
		l = I
		goto C
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a8
C:
	if l == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[39])))
	if int32(uint32(x)>>16) != l {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	J = c + a9
	K = x & 65535
	L = K << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bO
	df = *(*float64)(unsafe.Add(a, uint32(J+L+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = df
D:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ae
	N = 0
	dg = *(*float64)(unsafe.Add(a, uint32(l2)))
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bR == 7 {
		goto E
	}
	n = N
F:
	if n == 0 {
		o = N
		goto G
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bb
G:
	if o == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[40])))
	if int32(uint32(y)>>16) != o {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	O = c + bc
	P = y & 65535
	Q = P << 3
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bS
	dh = *(*float64)(unsafe.Add(a, uint32(O+Q+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = dh
H:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ah
	bV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bX
	Fn9870(m, b+832, b+560, b+544, b+528)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(ai+-1) {
		goto I
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto n
	}
b:
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if an == 0 {
		goto o
	}
	if an != 7 {
		goto J
	}
	dl = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dl) == 0 {
		goto o
	}
J:
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cj
	Fn10157(m, b+816, b+384, 135424, 3590376)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cl
	u = *(*int64)(unsafe.Add(a, uint32(b)+824))
	H = *(*float64)(unsafe.Add(a, uint32(b)+816))
	Fn10157(m, b+800, b+368, 139696, 3590448)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+800))
	W = base.I32_trunc_sat_f64_u(H)
	if W != 0 {
		goto K
	}
	ao = 2
L:
	bp = base.B2i32(u == 0)
	if u == 0 {
		goto M
	}
	v = u
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = v
	if W != 0 {
		goto O
	}
	a1 = float64(0)
P:
	if u == 0 {
		goto Q
	}
	w = H
R:
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = w
	if 1 < uint64(v+-1) {
		goto S
	}
	a2 = float64(0)
	if base.F64_gt(w, a2)|base.F64_lt(w, a2) == 1 {
		goto p
	}
c:
	at = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(at+-1) {
		goto T
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto q
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(l1)
	ad = c + l1
	au = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	dr = *(*float64)(unsafe.Add(a, uint32(ad)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	cV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cV
	Fn10157(m, b+784, b+112, 376, 3590736)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cX
	Fn8763(m, b+688, b+96)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	aw = 4688561534979276800
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	cY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c1
	Fn9218(m, b+768, b+80, b+64, b+48)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ax
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto e
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto U
	}
	aA = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aA) {
		goto V
	}
	aB = aA
W:
	B = aB
r:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aD = aC + -1
	if 3 < uint64(aD) {
		goto f
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto X
	}
	aE = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aE) {
		goto Y
	}
	aF = aE
Z:
	C = aF
s:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aH = aG + -1
	if 3 < uint64(aH) {
		goto g
	}
	switch base.I32_wrap_i64(aH) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aa
	}
	aI = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aI) {
		goto ab
	}
	aJ = aI
ac:
	D = aJ
t:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = D
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	aK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aL = aK + -1
	if 3 < uint64(aL) {
		goto h
	}
	switch base.I32_wrap_i64(aL) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ad
	}
	aM = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aM) {
		goto ae
	}
	aN = aM
af:
	E = aN
u:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	aO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	aP = aO + -1
	if 3 < uint64(aP) {
		goto i
	}
	switch base.I32_wrap_i64(aP) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ag
	}
	aQ = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aQ) {
		goto ah
	}
	aR = aQ
ai:
	F = aR
v:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = F
	j = *(*float64)(unsafe.Add(a, uint32(l8)))
	aS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto j
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aj
	}
	aU = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(aU) {
		goto ak
	}
	aV = aU
al:
	G = aV
w:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = da
	Fn9895(m, b+2896, b+32, b+16, b, 6, b+608)
	a = m.M
	bI = m.ExcPending
	if bI == 0 {
		aW = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
		*(*int64)(unsafe.Add(a, uint32(l0))) = aW
		m.G0 = b + 2912
		return
	}
a:
	return
A:
	k = base.I32_trunc_sat_f64_u(de)
	goto B
l:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	Fn9162(m, b+2896, b+592, 305904, 3590088)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto D
E:
	n = base.I32_trunc_sat_f64_u(dg)
	goto F
m:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bU
	Fn9162(m, b+2896, b+576, 304280, 3590160)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto H
n:
	aj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(aj+-1) {
		goto am
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l7)))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto x
	}
	goto b
I:
	if ai == 0 {
		goto b
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b0
	bf = Fn10003(m, b+512)
	a = m.M
	if bf == 0 {
		goto b
	}
	goto n
x:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b4
	R = 0
	di = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 7 {
		goto an
	}
	p = R
ao:
	if p == 0 {
		q = R
		goto ap
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bh
ap:
	if q == 0 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[41])))
	if int32(uint32(z)>>16) != q {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	S = c + bi
	T = z & 65535
	U = T << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = b6
	dj = *(*float64)(unsafe.Add(a, uint32(S+U+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = dj
aq:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	bk = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	V = c + bk
	dk = *(*float64)(unsafe.Add(a, uint32(V)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dk
	am = int64(*(*uint8)(unsafe.Add(a, uint32(V)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = am
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b9
	Fn10157(m, b+736, b+464, 301440, 3590304)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cc
	Fn9876(m, b+2896, b+448, b+432, b+416, b+400)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
am:
	if aj == 0 {
		goto b
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b2
	bg = Fn10003(m, b+496)
	a = m.M
	if bg == 0 {
		goto b
	}
	goto x
an:
	p = base.I32_trunc_sat_f64_u(di)
	goto ao
y:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b8
	Fn9162(m, b+2896, b+480, 245448, 3590232)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto aq
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96968)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ao = 0
	goto L
M:
	v = ao
	goto N
O:
	a1 = H
	goto P
Q:
	w = a1
	goto R
p:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cq
	br = Fn10129(m, b+336, 3120, 3)
	a = m.M
	if br != 0 {
		goto as
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cs
	bs = Fn10129(m, b+320, 3128, 3)
	a = m.M
	if bs == 0 {
		goto c
	}
as:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cu
	X = 0
	dn = *(*float64)(unsafe.Add(a, uint32(l2)))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cv == 7 {
		goto at
	}
	r = X
au:
	if r == 0 {
		s = X
		goto av
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bt
av:
	if s == 0 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[42])))
	if int32(uint32(A)>>16) != s {
		goto z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	Y = c + bu
	Z = A & 65535
	aa = Z << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cw
	do = *(*float64)(unsafe.Add(a, uint32(Y+aa+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = do
aw:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	bw = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	ab = c + bw
	dp = *(*float64)(unsafe.Add(a, uint32(ab)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dp
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	cz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	Fn10157(m, b+2896, b+288, 301472, 3590592)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cB
	Fn9120(m, b+720, 2)
	a = m.M
	dq = *(*float64)(unsafe.Add(a, uint32(b)+720))
	t = c + base.I32_trunc_sat_f64_u(dq)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(cm)
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = dm
	by = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(by)
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if ac != 0 {
		goto ax
	}
	bz = Fn10115(m, 309520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(bz)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	cC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cE
	Fn9394(m, b+2896, b+272, 2224968, b+256)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
ay:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cH
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	Fn9933(m, b+2896, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
S:
	if v == 0 {
		goto c
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	bq = Fn10003(m, b+352)
	a = m.M
	if bq == 0 {
		goto c
	}
	goto p
at:
	r = base.I32_trunc_sat_f64_u(dn)
	goto au
z:
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cy
	Fn9162(m, b+2896, b+304, 245448, 3590520)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto aw
ax:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(ac)
	goto ay
q:
	bD = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bD == 0 {
		goto ar
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cU
	Fn9166(m, b+2896, b+144, 127936, b+128, 3590664, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto d
T:
	if at == 0 {
		goto d
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cQ
	bC = Fn10003(m, b+160)
	a = m.M
	if bC == 0 {
		goto d
	}
	goto q
e:
	B = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto r
U:
	if base.F64_ge(e, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
az:
	c2 = Fn9997(m, e)
	a = m.M
	B = c2
	goto r
V:
	aB = 9221120237041090560
	goto W
f:
	C = aC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto s
X:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
aA:
	c3 = Fn9997(m, f)
	a = m.M
	C = c3
	goto s
Y:
	aF = 9221120237041090560
	goto Z
g:
	D = aG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
aa:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
aB:
	c4 = Fn9997(m, g)
	a = m.M
	D = c4
	goto t
ab:
	aJ = 9221120237041090560
	goto ac
h:
	E = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto u
ad:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
aC:
	c5 = Fn9997(m, h)
	a = m.M
	E = c5
	goto u
ae:
	aN = 9221120237041090560
	goto af
i:
	F = aO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto v
ag:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
aD:
	c6 = Fn9997(m, i)
	a = m.M
	F = c6
	goto v
ah:
	aR = 9221120237041090560
	goto ai
j:
	G = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto w
aj:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aE
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto j
	}
aE:
	c7 = Fn9997(m, j)
	a = m.M
	G = c7
	goto w
ak:
	aV = 9221120237041090560
	goto al
}
func Fn5186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aq, a, ar, as, d, at, au, av, j, e, q, r, k, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var f, s, t, a5, a6, a7, a8, a9, ba, bb, bc, l, g, bd, be, bf int32
	var bg, bh, bi int32
	var c, bj, bk, bl, bm, bn, bo, u, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, v, bB, bC, bD, bE, bF, bG, n, bH, bI, bJ, w int64
	var x, bK, bL, y, bM, bN, z, A, bO, bP, B, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, h, b2, b3, b4, b5, C, D, b6, b7 int64
	var o, b8, E, b9, ca, cb, cc, cd, ce, cf, cg, ch, F, ci, cj, G int64
	var H, ck, cl, cm, cn, I, J, co, cp, K, cq, cr, cs, ct, L, N int64
	var cu, cv, O, cw, cx, P, Q, cy, cz, cA, i, cB, cC, cD, cE, cF int64
	var cG, cH, cI, R, S, cJ, cK, cL, cM, T, cN, cO, cP, cQ, cR, U int64
	var V, cS, cT, cU, cV, W, X, Y, Z, aa, ab, ac, cW, cX, cY, cZ int64
	var ad, ae, p, af, ag, ah, ai, aj, c0, c1, c2, c3, ak, al, am, an float64
	var ao, ap, c4, c5 float64
	aq = m.G0
	a = aq - 3568
	m.G0 = a
	if 33030144 <= uint32(a+1504) {
		goto i
	}
	ar = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ar-(a+1504)) < 131073 {
		goto i
	}
	Fn8678(m, a+1504)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
i:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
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
	d = Fn10114(m, l1, 2)
	b = m.M
	bj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bk
	Fn10157(m, a+1488, a+1008, 101584, 4289064)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bo
	Fn9881(m, a+1248, a+992, a+976)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(u+-1) {
		goto o
	}
	ad = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto j
	}
c:
	cc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cd
	Fn10157(m, a+1472, a+544, 101488, 4290648)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ch
	Fn9881(m, a+1184, a+528, a+512)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	if 1 < uint64(F+-1) {
		goto p
	}
	ak = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto k
	}
b:
	W = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(b, uint32(l0))) = W
	m.G0 = a + 3568
	return
a:
	return
e:
	X = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = X
	Fn10157(m, a+1392, a+64, 454800, 4291008)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Z = 4691878349243416576
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ab
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cX
	Fn9870(m, a+1040, a+48, a+32, a+16)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a))) = cZ
	Fn10015(m, a)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 37
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	e = j + d
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(q)
	r = j + q
	k = int32(*(*uint8)(unsafe.Add(b, uint32(r)+16)))
	p = *(*float64)(unsafe.Add(b, uint32(r)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = base.I64_extend_i32_u(k) & 255
	if 1 < uint32((k+-1)&255) {
		goto q
	}
	af = float64(0)
	if base.F64_gt(p, af)|base.F64_lt(p, af) != 1 {
		goto f
	}
d:
	bD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bE
	Fn10157(m, a+1472, a+864, 214592, 4289280)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bG
	Fn10157(m, a+3552, a+848, 146776, 4289352)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = n
	bH = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bH
	if 1 < uint64(n+-1) {
		goto r
	}
	ai = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto l
	}
m:
	C = 4684288695354785792
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = D
	b6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = D
	Fn9900(m, a+3552, a+608, a+592)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = o
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = b8
	if o == 0 {
		goto s
	}
	if o != 7 {
		goto n
	}
	c3 = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	if base.I32_trunc_sat_f64_u(c3) != 0 {
		goto n
	}
s:
	Fn10017(m, 42, 97192)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if u == 0 {
		goto c
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bq
	av = Fn10003(m, a+960)
	b = m.M
	if av == 0 {
		goto c
	}
	goto j
f:
	bt = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bu
	Fn10157(m, a+1456, a+928, 214592, 4289136)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(b, uint32(a)+1464))
	if ay != 9 {
		goto t
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bw
	Fn8799(m, a+1440, a+896)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
u:
	v = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	if 1 < uint64(v+-1) {
		goto v
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto c
	}
	goto d
q:
	if k&255 == 0 {
		goto f
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bs
	aw = Fn10003(m, a+944)
	b = m.M
	if aw != 0 {
		goto d
	}
	goto f
t:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = by
	Fn10157(m, a+3552, a+912, 46288, 4289208)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bA
	goto u
v:
	if v == 0 {
		goto d
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bC
	aB = Fn10003(m, a+880)
	b = m.M
	if aB != 0 {
		goto c
	}
	goto d
l:
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = w
	x = 4684283197796646912
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = x
	bK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = w
	Fn9900(m, a+1424, a+816, a+800)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c0 = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = c0
	y = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto w
	}
	Fn10056(m, d)
	b = m.M
w:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bN
	Fn10157(m, a+3552, a+784, 462880, 4289424)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = z
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bP
	Fn9881(m, a+1408, a+768, a+752)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c1 = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	*(*float64)(unsafe.Add(b, uint32(e)+24)) = c1
	B = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*uint8)(unsafe.Add(b, uint32(e)+32)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto x
	}
	Fn10056(m, d)
	b = m.M
x:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bR
	Fn9551(m, a+3552, a+736)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bT
	aJ = 0
	aK = *(*int32)(unsafe.Add(b, _consts[12]))
	aL = Fn10113(m, aK+3955, d)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(aL)
	c2 = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	aM = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(c2))+12))
	if aM == aJ {
		goto y
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bV
	Fn10157(m, a+1344, a+720, 167048, 4289712)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = b1
	Fn9870(m, a+1376, a+704, a+688, a+672)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
r:
	if n == 0 {
		goto m
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bJ
	aE = Fn10003(m, a+832)
	b = m.M
	if aE == 0 {
		goto m
	}
	goto l
y:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = h
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = h
	Fn9190(m, a+1376, a+656, a+640, a+624)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
n:
	aS = *(*int32)(unsafe.Add(b, _consts[12]))
	aT = Fn10113(m, aS+3956, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(aT)
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = E
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cb
	Fn9892(m, a+3552, a+576, a+560)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
k:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = G
	H = 4684283197796646912
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = H
	ck = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = G
	Fn9900(m, a+1312, a+480, a+464)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cn
	Fn10157(m, a+3552, a+448, 103928, 4290720)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = I
	co = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cp
	Fn9881(m, a+1152, a+432, a+416)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if 1 < uint64(K+-1) {
		goto z
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 37
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	s = *(*int32)(unsafe.Add(b, uint32(f+d)))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(s)
	P = 4682414852663148544
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = Q
	t = f + s
	cy = int64(*(*uint8)(unsafe.Add(b, uint32(t)+80)))
	c4 = *(*float64)(unsafe.Add(b, uint32(t)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = Q
	Fn9900(m, a+1376, a+320, a+304)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cE
	Fn9870(m, a+1360, a+288, a+272, a+256)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cG
	Fn10157(m, a+1344, a+240, 261248, 4290864)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(a)+1352))
	if a8 != 72 {
		goto A
	}
	c5 = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	a9 = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(c5))+12))
	if a9 == 0 {
		goto B
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cI
	Fn10157(m, a+1280, a+160, 111680, 4290936)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = R
	S = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = R
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cM
	Fn9870(m, a+1296, a+144, a+128, a+112)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
p:
	if F == 0 {
		goto b
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cj
	aX = Fn10003(m, a+496)
	b = m.M
	if aX == 0 {
		goto b
	}
	goto k
g:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ct
	Fn10157(m, a+3552, a+384, 99080, 4290792)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = L
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cv
	Fn9881(m, a+1136, a+368, a+352)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	if 1 < uint64(O+-1) {
		goto C
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto h
	}
	goto e
z:
	if K == 0 {
		goto g
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cr
	a1 = Fn10003(m, a+400)
	b = m.M
	if a1 != 0 {
		goto h
	}
	goto g
C:
	if O == 0 {
		goto e
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cx
	a4 = Fn10003(m, a+336)
	b = m.M
	if a4 == 0 {
		goto e
	}
	goto h
A:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cR
	Fn10157(m, a+1264, a+224, 111680, 6242640)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = U
	V = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = U
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cV
	Fn9870(m, a+1328, a+208, a+192, a+176)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
B:
	bc = int32(*(*uint8)(unsafe.Add(b, _consts[37])))
	l = Fn10049(m, bc, 72)
	b = m.M
	g = f + l
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = -536561674348360
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = l + 16
	*(*int32)(unsafe.Add(b, uint32(g))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = base.F64_convert_i32_u(l)
	T = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = T
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cP
	Fn9301(m, a+1296, a+96, a+80)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aI, b, aJ, aK, aL, d, f, aM, E, aN, aO, aP, w, x, F, y int32
	var g, G, aQ, aR, H, aS, aT, aU, aV, I, aW, aX, J, j, aY, K int32
	var L, N, o, aZ, a0, O, a1, a2, a3, a4, P, a5, a6, a7, p, a8 int32
	var Q, a9, ba, bb, l, q, bc, e, R, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, S, T, bm, bn, bo, bp, bq, br, bs int32
	var c, bt, bu, U, bv, r, bw, bx, by, bz, bA, bB, V, W, bC, bD int64
	var bE, bF, h, bG, bH, i, X, Y, bI, bJ, bK, bL, bM, bN, z, bO int64
	var Z, aa, s, ab, bP, bQ, bR, bS, bT, ac, bU, bV, bW, t, bX, bY int64
	var bZ, b0, b1, b2, ad, b3, b4, b5, b6, b7, b8, b9, u, ca, cb, cc int64
	var cd, ce, cf, cg, ae, ch, ci, cj, v, ck, cl, cm, cn, co, cp, cq int64
	var cr, af, cs, ct, cu, cv, ag, cw, cx, cy, cz, cA, cB, cC, cD, ah int64
	var ai, aj, cE, A, ak, al, cF, cG, am, B, cH, an, cI, cJ, ao, C int64
	var ap, cK, cL, aq, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, ar, as, at, au, av, aw, ax, k, ay, cZ, c0 int64
	var c1, c2, c3, az, c4, c5, aA, aB, D, c6, aC, aD, c7, c8, c9, da float64
	var db, n, dc, aE, aF, dd, de, aG, aH float64
	aI = m.G0
	b = aI - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1568) {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aJ-(b+1568)) < 131073 {
		goto i
	}
	Fn8678(m, b+1568)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
i:
	c = 0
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
	aL = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = d + l1
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	E = d + aM
	c1 = *(*float64)(unsafe.Add(a, uint32(E)+1608))
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(E)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = c1
	Fn9120(m, b+1552, 2)
	a = m.M
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = c2
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bu
	c3 = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	az = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = az
	U = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = U
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bv
	Fn10157(m, b+1456, b+872, 677592, 5837352)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = r
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bB
	Fn9876(m, b+1552, b+856, b+840, b+824, b+808)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = V
	c4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if W == 72 {
		w = 0
		goto q
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bD
	Fn9115(m, b+1536, b+792)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bF
	Fn10116(m, b+776)
	a = m.M
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	w = base.I32_trunc_sat_f64_u(c5)
q:
	x = d + w
	F = base.I32_trunc_sat_f64_u(c4)
	y = d + F
	g = aL
r:
	if W != 72 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if G <= g {
		goto b
	}
	if uint32(G) <= uint32(g) {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(aQ) <= uint32(g) {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+aR+g<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = h
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = B
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cH
	if base.I32_wrap_i64(B) != 0 {
		ao = B
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(F)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cI
	Fn9424(m, b+1504, b+200, g)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	ao = cJ
u:
	S = b + 1504
	T = g + 1
	C = ao
v:
	dd = *(*float64)(unsafe.Add(a, uint32(S)))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = dd
	de = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = C
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ap
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
	Fn9886(m, b+1136, b+184, b+168)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(aq+-1) {
		goto w
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto j
	}
k:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if cU&4294967167 != 67 {
		goto x
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cW
l:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4695455404165955584
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = 4695455472885432320
	Fn10143(m, b+1184, 3, b+1072)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = av
	aw = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aw
	ax = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ax
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = k
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	Fn9118(m, b+1056, b+72, b+56, b+40, b+24)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c0
	Fn10015(m, b+8)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = am
	goto d
b:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if bL != 0 {
		goto y
	}
	if w == 0 {
		goto z
	}
y:
	Fn10117(m)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bN
	Fn9116(m, b+1184, b+728)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
z:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	D = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = D
	z = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = z
	j = d + J
	c6 = *(*float64)(unsafe.Add(a, uint32(j)+2120))
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2128)))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = z
	aC = *(*float64)(unsafe.Add(a, uint32(j)+1592))
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1600)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = aC
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1616)))
	aD = *(*float64)(unsafe.Add(a, uint32(j)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = aD
	Fn9120(m, b+1392, 2)
	a = m.M
	c7 = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = c7
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ab
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ab
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bT
	Fn9876(m, b+1360, b+712, b+696, b+680, b+664)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	K = 0
	L = 2
	N = Fn10106(m, K, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+N))) = K
	Fn9120(m, b+1344, L)
	a = m.M
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	o = d + base.I32_trunc_sat_f64_u(c8)
	aZ = 72
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(aZ)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = base.F64_convert_i32_u(N)
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(a0)
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if O != 0 {
		goto A
	}
	a1 = Fn10115(m, 839224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(a1)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ac
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bW
	Fn9394(m, b+1184, b+648, 2536224, b+632)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
B:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = t
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b2
	Fn9876(m, b+1328, b+616, b+600, b+584, b+568)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	P = d + a4
	c9 = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = c9
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ad
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b3
	Fn10157(m, b+1296, b+552, 721384, 5837424)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b9
	Fn9870(m, b+1280, b+536, b+520, b+504)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = u
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cf
	Fn9876(m, b+1264, b+488, b+472, b+456, b+440)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	Fn9120(m, b+1248, 2)
	a = m.M
	db = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	p = d + base.I32_trunc_sat_f64_u(db)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(cg)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = da
	a8 = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(a8)
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if Q != 0 {
		goto C
	}
	a9 = Fn10115(m, 839248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(a9)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cj
	Fn9394(m, b+1184, b+424, 2536296, b+408)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
D:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = v
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cp
	Fn9876(m, b+1184, b+392, b+376, b+360, b+344)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cr
	af = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	n = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	l = b + 896
	q = b + 328
	bc = m.G0
	e = bc - 48
	m.G0 = e
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if R == 6 {
		goto E
	}
	if R != 33 {
		goto F
	}
	cs = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ct
	Fn8721(m, e+32, e+16)
	a = m.M
	cu = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = cv
	Fn8779(m, l, e)
	a = m.M
m:
	m.G0 = e + 48
	ag = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(ag+-1) {
		goto G
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto n
	}
o:
	Fn10017(m, 42, 243456)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bH
	Fn9207(m, b+1440, b+760)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aT) < 3 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(aU) <= 2 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+aV)+16))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i
f:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(Y+-1) {
		goto I
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		goto g
	}
	goto b
t:
	if h&4398046511104 != 0 {
		H = b + 1184
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
e:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = X
	goto f
H:
	if i&4398046511104 != 0 {
		I = b + 1152
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
g:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	S = b + 1440
	T = g
	C = bK
	goto v
I:
	if Y == 0 {
		goto g
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bJ
	aW = Fn10003(m, b+744)
	a = m.M
	if aW != 0 {
		goto b
	}
	goto g
A:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(O)
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(Q)
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = *(*float64)(unsafe.Add(a, uint32(q)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+base.I32_trunc_sat_f64_u(dc))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(bf)>>4) & 1)
	goto m
F:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto m
n:
	Fn9120(m, b+1232, 4)
	a = m.M
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cz
	Fn10157(m, b+1216, b+296, 376, 5837496)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	Fn9306(m, b+1184, b+280, b+264)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ah = af + -1
	if 3 < uint64(ah) {
		goto h
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto J
	}
	ai = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ai) {
		goto K
	}
	aj = ai
L:
	A = aj
p:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	Fn9895(m, l0, b+248, b+232, b+216, 1, b+888)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.G0 = b + 3616
	return
G:
	if ag == 0 {
		goto o
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cx
	bg = Fn10003(m, b+312)
	a = m.M
	if bg == 0 {
		goto o
	}
	goto n
h:
	A = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto p
J:
	if base.F64_ge(n, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
M:
	cE = Fn9997(m, n)
	a = m.M
	A = cE
	goto p
K:
	aj = 9221120237041090560
	goto L
j:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	Fn9074(m, b+1120, b+136)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cT
	Fn8736(m, b+1184, b+120, b+104)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = T
	goto r
w:
	if aq == 0 {
		goto k
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cN
	bn = Fn10003(m, b+152)
	a = m.M
	if bn == 0 {
		goto k
	}
	goto j
x:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	Fn9072(m, b+1184, b+88)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, aW, aX, G, c, g, aY, h, w, aZ, H, I, J, a0, K int32
	var i, a1, j, x, a2, L, N, O, a3, a4, a5, a6, e, a7, a8, a9 int32
	var P, k, ba, l, y, bb, Q, R, S, bc, bd, be, T, n, bf, o int32
	var z, bg, U, V, W, bh, bi, bj, X, p, bk, q, A, bl, Y, Z int32
	var aa, bm, bn, bo, bp, ab, bq, ac, r, br, s, B, bs, ad, ae, af int32
	var bt, bu, bv, bw, ag, t, bx, u, C, by, ah, ai, aj, bz, bA, bB int32
	var bC, bD int32
	var d, bE, bF, bG, bH, ak, al, bI, bJ, bK, bL, am, an, bM, bN, bO int64
	var bP, bQ, bR, ao, bS, bT, ap, bU, bV, bW, bX, aq, bY, bZ, ar, b0 int64
	var b1, as, at, b2, b3, b4, b5, au, av, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, aw, ax, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, ay, az, cs, ct, cu, cv, cw, cx, aA, cy, cz, aB, cA, cB, cC int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, D, E, cO, cP, cQ int64
	var cR, v, aC, cS, cT, cU, aD, cV, cW, aE, cX, cY, cZ, c0, aF, aG int64
	var c1, c2, c3, c4, c5, c6, aH, c7, c8, aI, f, aJ, c9, da, db, dc int64
	var dd, de, df int64
	var dg, dh, di, dj, aK, aL, dk, F, dl, aM, aN, dm, dn, do, dp, dq float64
	var dr, aO, aP, ds, dt, du, dv, aQ, aR, aS, dw, dx, aT, aU, dy float64
	aV = m.G0
	b = aV - 3056
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aW-(b+992)) < 131073 {
		goto i
	}
	Fn8678(m, b+992)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	G = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bE == 7 {
		goto t
	}
	g = G
u:
	if g == 0 {
		h = G
		goto v
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aY
v:
	if h == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[48])))
	if int32(uint32(w)>>16) != h {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	H = c + aZ
	I = w & 65535
	J = I << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bF
	dh = *(*float64)(unsafe.Add(a, uint32(H+J+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dh
w:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	K = 0
	di = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto x
	}
	i = K
y:
	if i == 0 {
		j = K
		goto z
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a1
z:
	if j == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[49])))
	if int32(uint32(x)>>16) != j {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	L = c + a2
	N = x & 65535
	O = N << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bJ
	dj = *(*float64)(unsafe.Add(a, uint32(L+O+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dj
A:
	am = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	Fn10157(m, b+928, b+672, 128040, 3381792)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bR
	Fn5585(m, b+3040, b, b+656, b+640, b+624)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if 1 < uint64(ao+-1) {
		goto B
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) != 1 {
		goto c
	}
C:
	e = c + l1
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ap
	dk = *(*float64)(unsafe.Add(a, uint32(e)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dk
	if ap == 0 {
		goto D
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bX
	Fn9166(m, b+944, b+592, 304, b+576, 3381864, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	F = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = F
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aq
	dl = *(*float64)(unsafe.Add(a, uint32(e)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dl
	if aq != 9 {
		goto E
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bZ
	Fn8778(m, b+784, b+480)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(ar+-1) {
		goto F
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto l
	}
m:
	X = 0
	dq = *(*float64)(unsafe.Add(a, uint32(l2)))
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if co == 7 {
		goto G
	}
	p = X
H:
	if p == 0 {
		q = X
		goto I
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bk
I:
	if q == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[50])))
	if int32(uint32(A)>>16) != q {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	Y = c + bl
	Z = A & 65535
	aa = Z << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cp
	dr = *(*float64)(unsafe.Add(a, uint32(Y+aa+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dr
J:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = az
	cs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	Fn8800(m, b+3040, b+352, b+336)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cv
K:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cx
L:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(aA+-1) {
		goto M
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		goto d
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = F
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aB
	ds = *(*float64)(unsafe.Add(a, uint32(e)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ds
	if aB != 9 {
		goto O
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cB
	Fn9604(m, b+3040, b+288)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cD
P:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cJ
	ac = 0
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cK == 7 {
		goto Q
	}
	r = ac
R:
	if r == 0 {
		s = ac
		goto S
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = br
S:
	if s == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[51])))
	if int32(uint32(B)>>16) != s {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ad = c + bs
	ae = B & 65535
	af = ae << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cL
	du = *(*float64)(unsafe.Add(a, uint32(ad+af+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = du
T:
	D = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cR
	Fn9870(m, b+848, b+256, b+240, b+224)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	dv = *(*float64)(unsafe.Add(a, uint32(e)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dv
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = v
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+736)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	cS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cU
	Fn9870(m, b+768, b+208, b+192, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(aD+-1) {
		goto U
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) != 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 3056
	return
a:
	return
t:
	g = base.I32_trunc_sat_f64_u(dg)
	goto u
j:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bH
	Fn9162(m, b+3040, b+704, 45304, 3381648)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto w
x:
	i = base.I32_trunc_sat_f64_u(di)
	goto y
k:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bL
	Fn9162(m, b+3040, b+688, 245536, 3381720)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto A
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
B:
	if ao == 0 {
		goto c
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bT
	a6 = Fn10003(m, b+608)
	a = m.M
	if a6 != 0 {
		goto C
	}
	goto c
D:
	Fn10017(m, 42, 96824)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cd
	Fn10157(m, b+816, b+560, 97168, 6204408)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	T = 0
	do = *(*float64)(unsafe.Add(a, uint32(l2)))
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ce == 7 {
		goto V
	}
	n = T
W:
	if n == 0 {
		o = T
		goto X
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bf
X:
	if o == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[52])))
	if int32(uint32(z)>>16) != o {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	U = c + bg
	V = z & 65535
	W = V << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cf
	dp = *(*float64)(unsafe.Add(a, uint32(U+W+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dp
Y:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ax
	ci = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aw
	Fn9870(m, b+3040, b+528, b+512, b+496)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cn
	goto L
l:
	as = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	Fn10157(m, b+896, b+448, 97168, 3381936)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	P = 0
	dm = *(*float64)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b2 == 7 {
		goto Z
	}
	k = P
aa:
	if k == 0 {
		l = P
		goto ab
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ba
ab:
	if l == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[53])))
	if int32(uint32(y)>>16) != l {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Q = c + bb
	R = y & 65535
	S = R << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = b3
	dn = *(*float64)(unsafe.Add(a, uint32(Q+S+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dn
ac:
	au = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = av
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = au
	Fn9870(m, b+3040, b+416, b+400, b+384)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cb
	goto K
F:
	if ar == 0 {
		goto m
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	a8 = Fn10003(m, b+464)
	a = m.M
	if a8 == 0 {
		goto m
	}
	goto l
Z:
	k = base.I32_trunc_sat_f64_u(dm)
	goto aa
q:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	Fn9162(m, b+3040, b+432, 45304, 3382008)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto ac
V:
	n = base.I32_trunc_sat_f64_u(do)
	goto W
p:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ch
	Fn9162(m, b+3040, b+544, 45304, 6204480)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto Y
G:
	p = base.I32_trunc_sat_f64_u(dq)
	goto H
n:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cr
	Fn9162(m, b+3040, b+368, 45304, 3382080)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto J
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
M:
	if aA == 0 {
		goto d
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cz
	bo = Fn10003(m, b+320)
	a = m.M
	if bo != 0 {
		goto N
	}
	goto d
O:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cF
	ab = 304
	Fn10157(m, b+3040, b+ab, ab, 3382152)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cH
	goto P
Q:
	r = base.I32_trunc_sat_f64_u(dt)
	goto R
o:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cN
	Fn9162(m, b+3040, b+272, 264936, 3382224)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto T
h:
	ag = 0
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cX == 7 {
		goto ad
	}
	t = ag
ae:
	if t == 0 {
		u = ag
		goto af
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bx
af:
	if u == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[54])))
	if int32(uint32(C)>>16) != u {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ah = c + by
	ai = C & 65535
	aj = ai << 3
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cY
	dx = *(*float64)(unsafe.Add(a, uint32(ah+aj+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dx
ag:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	Fn9874(m, b+832, b+128, b+112, b+96)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c6
	Fn5582(m, b+976, l1, b+80)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(aH+-1) {
		goto ah
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto b
	}
s:
	de = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	goto g
e:
	aS = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if aE != 1 {
		goto ai
	}
	if base.F64_eq(aS, float64(92)) != 0 {
		goto f
	}
	goto h
U:
	if aD == 0 {
		goto e
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cW
	bw = Fn10003(m, b+160)
	a = m.M
	if bw != 0 {
		goto f
	}
	goto e
ai:
	if base.I32_wrap_i64(aE) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(aS) != 92 {
		goto h
	}
	goto f
ad:
	t = base.I32_trunc_sat_f64_u(dw)
	goto ae
r:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c0
	Fn9162(m, b+3040, b+144, 45304, 3382296)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto ag
b:
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+400)))
	dy = *(*float64)(unsafe.Add(a, uint32(e)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aI
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = da
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	db = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = db
	Fn9876(m, b+3040, b+48, b+32, b+16, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dd
	goto s
ah:
	if aH == 0 {
		goto b
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	bC = Fn10003(m, b+64)
	a = m.M
	if bC != 0 {
		goto s
	}
	goto b
	goto b
}
func Fn5830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, b, as, at, t, u, f, n, au, av, v, o, w, c, x, aw int32
	var ax, y, ay, p, az, aA, aB, z, aC, aD, aE, e, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, i, j, A, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, k, l, B, C, bi int32
	var d, bj, bk, bl, bm, D, bn, bo, E, bp, bq, br, bs, g, bt, bu int64
	var bv, bw, h, F, G, bx, by, bz, bA, bB, H, I, bC, J, bD, q int64
	var r, K, L, N, bE, bF, O, bG, bH, P, bI, bJ, Q, R, bK, bL int64
	var S, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, T, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, U, V, cb, cc, W int64
	var X, cd, ce, cf, cg, ch, ci, Y, cj, ck, cl, cm, cn, Z, aa, co int64
	var cp, ab, ac, cq, cr, cs, ct, cu, cv, cw, cx, cy, ad, ae, s, cz int64
	var cA, cB, af, ag, cC, cD, cE, cF, ah, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, ai, aj, cO, cP, ak, al, cQ, cR, cS, cT, cU, cV, am, cW, cX int64
	var cY int64
	var cZ, c0, an, ao, c1, c2, c3, c4, ap, c5, c6, c7, c8, c9, aq, da float64
	var db, dc, dd, de float64
	ar = m.G0
	b = ar - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(as-(b+1136)) < 131073 {
		goto k
	}
	Fn8678(m, b+1136)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
k:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	t = 0
	u = Fn10106(m, t, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	n = u + f
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bk
	Fn10157(m, b+1104, b+832, 214592, 5404560)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bm
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bl
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bo
	E = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1112)))
	if E == 72 {
		goto r
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bq
	Fn9115(m, b+1088, b+816)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bs
	Fn10116(m, b+800)
	a = m.M
r:
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	v = base.I32_trunc_sat_f64_u(cZ)
	o = f + v
	w = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	c = 0
b:
	if E != 72 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x <= c {
		goto d
	}
	if uint32(x) <= uint32(c) {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aw) <= uint32(c) {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+ax+c<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = g
f:
	I = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = I
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bC
	if base.I32_wrap_i64(I) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(v)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	bD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bD
	Fn9424(m, b+1056, b+736, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
u:
	e = c + 1
g:
	q = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	Fn10157(m, b+3184, b+720, 704528, 5404632)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	Fn10157(m, b+3184, b+704, 128016, 5404704)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	N = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if N == 0 {
		c = e
		goto b
	}
	if N != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(c2) == 0 {
		c = e
		goto b
	}
v:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	Fn10157(m, b+3184, b+688, 128016, 5404776)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	O = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if O == 0 {
		c = e
		goto b
	}
	if O != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(c3) == 0 {
		c = e
		goto b
	}
w:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bH
	Fn10157(m, b+3184, b+672, 128040, 5404848)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	P = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if P == 0 {
		c = e
		goto b
	}
	if P != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(c4) == 0 {
		c = e
		goto b
	}
x:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bJ
	Fn10157(m, b+3184, b+656, 704528, 5404920)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Q
	Fn10157(m, b+3184, b+640, 128016, 5404992)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bL
	ap = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	S = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	Fn10157(m, b+1024, b+624, 128016, 5405064)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ap
	if S != 1 {
		goto l
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if bM != 1 {
		goto l
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.F64_gt(ap, c5) != 0 {
		goto m
	}
c:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cn
	Fn10157(m, b+3184, b+320, 704528, 5405568)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	Fn10157(m, b+3184, b+304, 128016, 5405640)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cp
	aq = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	Fn10157(m, b+3184, b+288, 128016, 5405712)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ac
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = aq
	if ab != 1 {
		goto n
	}
	if ac != 1 {
		goto n
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.F64_lt(aq, da) == 0 {
		c = e
		goto b
	}
y:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cw
	Fn10157(m, b+3184, b+240, 704552, 5405784)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+3192))
	if a7 != 7 {
		goto z
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto o
	}
z:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cy
	Fn10157(m, b+3184, b+224, 704552, 5405856)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	Fn10157(m, b+3184, b+208, 128040, 5405928)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cz
	if s == 0 {
		c = e
		goto b
	}
	if s != 7 {
		goto A
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(dc) == 0 {
		c = e
		goto b
	}
A:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cB
	Fn10157(m, b+3184, b+192, 704552, 5406000)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	Fn10157(m, b+3184, b+176, 128040, 5406072)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cF
	Fn10157(m, b+3184, b+160, 128040, 5406144)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ah
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if cH != 1 {
		goto p
	}
	if ah != 1 {
		goto p
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+960))
	de = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_gt(dd, de) == 0 {
		c = e
		goto b
	}
o:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bf == 0 {
		goto B
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cN
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ai
	aj = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aj
	cO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	Fn9303(m, b+3184, b+112, b+96, -378767545)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	cQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(l0)))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	Fn9870(m, b+3184, b+80, b+64, b+48)
	a = m.M
	bh = m.ExcPending
	if bh == 0 {
		c = e
		goto b
	}
a:
	return
e:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = H
	goto f
d:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if bz != 0 {
		goto C
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(c1) == 0 {
		goto D
	}
C:
	Fn10117(m)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bB
	Fn9116(m, b+3184, b+752)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
D:
	m.G0 = b + 3200
	return
s:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bu
	Fn9207(m, b+3184, b+784)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bw
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	p = f + base.I32_trunc_sat_f64_u(c0)
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(az) < 3 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aA) <= 2 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+aB)+16))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h
i:
	G = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(G+-1) {
		goto F
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		e = c
		goto g
	}
	goto d
t:
	if g&4398046511104 != 0 {
		y = b + 3184
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
h:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = F
	goto i
E:
	if h&4398046511104 != 0 {
		z = b + 912
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
F:
	if G == 0 {
		e = c
		goto g
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = by
	aC = Fn10003(m, b+768)
	a = m.M
	if aC == 0 {
		e = c
		goto g
	}
	goto d
m:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bS
	Fn10157(m, b+3184, b+576, 704552, 5405136)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+3192))
	if aP != 7 {
		goto G
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.I32_trunc_sat_f64_u(c6) == 0 {
		goto j
	}
G:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bU
	Fn10157(m, b+1008, b+560, 704552, 5405208)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bW
	Fn10157(m, b+992, b+544, 128040, 5405280)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if T == 0 {
		goto c
	}
	if T != 7 {
		goto H
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(c7) == 0 {
		goto c
	}
H:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bY
	Fn10157(m, b+976, b+528, 704552, 5405352)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b0
	Fn10157(m, b+960, b+512, 128040, 5405424)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b2
	Fn10157(m, b+944, b+496, 128040, 5405496)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if b3 != 1 {
		goto q
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if b4 != 1 {
		goto q
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_lt(c8, c9) != 0 {
		goto j
	}
	goto c
l:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bQ
	aM = Fn10149(m, b+608, b+592)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 1 {
		goto c
	}
	goto m
j:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aX == 0 {
		goto I
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ca
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = U
	V = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = V
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cb
	Fn9303(m, b+3184, b+448, b+432, -378767545)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	cd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(l0)))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cd
	Fn9870(m, b+3184, b+416, b+400, b+384)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
q:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b8
	aV = Fn10149(m, b+480, b+464)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != -1 {
		goto c
	}
	goto j
I:
	i = Fn10049(m, w, 72)
	a = m.M
	j = f + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ci
	Fn10109(m, i, A, b+368)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(i)
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ck = *(*int64)(unsafe.Add(a, uint32(l0)))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cj
	Fn9301(m, b+3184, b+352, b+336)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
n:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cu
	a4 = Fn10149(m, b+272, b+256)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != -1 {
		c = e
		goto b
	}
	goto y
p:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cL
	bd = Fn10149(m, b+144, b+128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 1 {
		c = e
		goto b
	}
	goto o
B:
	k = Fn10049(m, w, 72)
	a = m.M
	l = f + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	B = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + B
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	Fn10109(m, k, C, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(k)
	cW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l0)))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	Fn9301(m, b+3184, b+B, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = e
	goto b
}
func Fn6988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ap, b, aq, ar, as, at, au, q, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, r, s, e, aF, t, aG, aH, aI, aJ, u, aK, v, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, w, x, f, aX, y, aY int32
	var aZ, a0, a1, a2, a3, z, A, g, B, a4, a5, d int32
	var c, a6, a7, a8, a9, ba, C, D, bb, bc, bd, be, bf, E, F, G int64
	var bg, bh, bi, bj, bk, bl, H, I, bm, bn, bo, bp, bq, br, l, bs int64
	var J, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, K, bM, bN, bO, bP, bQ, bR, n, bS, bT, L, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, N, O, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, P, cg, ch, ci, cj, h, o, ck, cl int64
	var cm, cn, co, Q, R, S, cp, cq, cr, cs, ct, cu, cv, cw, T, U int64
	var cx, V, cy, cz, cA, cB, cC, cD, W, X, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, Y, cR, cS, cT, Z, aa, ab, ac, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, ad, c6, c7, ae, c8 int64
	var c9, da, af, ag, j, db, dc, dd, ah, de, df, dg, dh, di int64
	var p, dj, ai, aj, ak, dk, dl, al, am, dm, dn, do, dp, dq, i, dr float64
	var ds, an, ao, dt, du, dv, dw, k, dx, dy float64
	ap = m.G0
	b = ap - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aq-(b+1232)) < 131073 {
		goto g
	}
	Fn8678(m, b+1232)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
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
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as != 195 {
		goto c
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a6 != 1 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ge(p, float64(0)) == 0 {
		goto c
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	dj = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = au + base.I32_trunc_sat_f64_u(dj)
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(p, base.F64_convert_i32_s(av)) == at {
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(p))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	ai = base.F64_convert_i32_u(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ai
	ak = ai
o:
	if base.F64_eq(ak, float64(123)) != 0 {
		goto h
	}
i:
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Z
	aa = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aa
	ab = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ac
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
	c2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c5
	Fn6987(m, b+1120, l1, b+896, b+880, b+864, b+848, b+832, b+816, b+800, b+784)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if ad == 0 {
		goto p
	}
	if ad != 7 {
		goto j
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(dv) != 0 {
		goto j
	}
p:
	Fn10017(m, 42, 96968)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	dh = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	m.G0 = b + 3312
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = k
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dc
	z = 2
	Fn9120(m, b+1168, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	g = A + base.I32_trunc_sat_f64_u(dx)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = k
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = dy
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(dd)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(z)
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[55])))
	if B != 0 {
		goto q
	}
	a4 = Fn10115(m, 266304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(a4)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	de = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	Fn9394(m, b+3296, b+160, 2212656, b+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = b + 1168
	goto b
h:
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if D == 1 {
		E = D
		goto r
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bc
	Fn9067(m, b+3296, b+736)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(l3))) = be
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	E = bf
r:
	if base.I32_wrap_i64(E) != 4 {
		goto s
	}
	F = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	Fn9085(m, b+1104, b+720)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bj
	Fn9070(m, b+3296, 0, b+704, b+688)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bl
t:
	H = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = I
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = I
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = br
	Fn9890(m, b+1200, b+672, b+656, b+640)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = l
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bs
	if l == 1 {
		goto u
	}
	if base.I32_wrap_i64(l) == 1 {
		goto k
	}
v:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bR
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = n
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bT
	L = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if base.I32_wrap_i64(L) == 4 {
		goto w
	}
	if n&4294967295 != 4 {
		goto x
	}
w:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bX
	Fn9070(m, b+1136, 1, b+448, b+432)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
y:
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = O
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	cc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	Fn6987(m, b+1152, l1, b+416, b+400, b+384, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if P == 0 {
		goto l
	}
	if P != 7 {
		goto z
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(dq) == 0 {
		goto l
	}
z:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	Fn10157(m, b+3296, b+288, 125304, 3058224)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cj
	h = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	i = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	Fn10157(m, b+3296, b+272, 125312, 3058296)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	o = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l3))) = dr
	if base.I32_wrap_i64(o) == 1 {
		Q = o
		goto A
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	Fn9067(m, b+3296, b+256)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cn
	co = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	Q = co
A:
	if base.I32_wrap_i64(Q) != 4 {
		goto B
	}
	R = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	Fn9085(m, b+1024, b+240)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cs
	Fn9070(m, b+3296, 0, b+224, b+208)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cu
C:
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cw
	if h == 1 {
		goto D
	}
	if base.I32_wrap_i64(h) != 7 {
		goto E
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		k = i
		j = h
		goto d
	}
E:
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	T = 4697535882029170688
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = T
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cx
	aR = Fn10149(m, b+192, b+176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 1 {
		k = i
		j = h
		goto d
	}
F:
	V = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(V+-1) {
		goto G
	}
	an = *(*float64)(unsafe.Add(a, uint32(l6)))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto m
	}
e:
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cN
	w = 2
	Fn9120(m, b+3296, w)
	a = m.M
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cP
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	f = x + base.I32_trunc_sat_f64_u(dt)
	aX = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	du = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = du
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cQ)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(w)
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	if y != 0 {
		goto H
	}
	aY = Fn10115(m, 266272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aY)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	Fn9394(m, b+3296, b+16, 2212584, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = b + 1184
	goto b
I:
	if base.I32_wrap_i64(C) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(aj) != 123 {
		goto i
	}
	goto h
c:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ba
	Fn9869(m, b+1216, b+928, b+912)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	C = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if C != 1 {
		goto I
	}
	ak = aj
	goto o
s:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	dk = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_add(dk, float64(1))
	goto t
k:
	J = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(J+-1) {
		goto J
	}
	al = *(*float64)(unsafe.Add(a, uint32(l6)))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto n
	}
f:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bI
	r = 2
	Fn9120(m, b+3296, r)
	a = m.M
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bK
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	e = s + base.I32_trunc_sat_f64_u(dm)
	aF = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = dn
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bL)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	if t != 0 {
		goto K
	}
	aG = Fn10115(m, 266208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aG)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	Fn9394(m, b+3296, b+512, 2212440, b+496)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = b + 1168
	goto b
u:
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.F64_ne(dl, float64(-1)) != 0 {
		goto v
	}
	goto k
n:
	bv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	Fn10157(m, b+1168, b+608, 125272, 3057936)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bG
	Fn9933(m, b+3296, b+592, b+576, b+560, b+544, b+528)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
J:
	if J == 0 {
		goto f
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bu
	aC = Fn10003(m, b+624)
	a = m.M
	if aC == 0 {
		goto f
	}
	goto n
K:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	d = b + 1168
	goto b
x:
	if L == 1 {
		u = b + 1200
		goto L
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bZ
	Fn9067(m, b+3296, b+480)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	u = b + 3296
L:
	do = *(*float64)(unsafe.Add(a, uint32(u)))
	if n == 1 {
		v = l3
		goto M
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	Fn9067(m, b+3280, b+464)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	v = b + 3280
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	dp = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_sub(do, dp)
	goto y
D:
	if base.F64_gt(i, float64(1.114111e+06)) == 0 {
		k = i
		j = 1
		goto d
	}
	goto F
l:
	Fn10017(m, 42, 96968)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	ds = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_add(ds, float64(1))
	goto C
m:
	cA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	Fn10157(m, b+1184, b+112, 125696, 3058368)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	cE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cL
	Fn9933(m, b+3296, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto e
G:
	if V == 0 {
		goto e
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cz
	aU = Fn10003(m, b+128)
	a = m.M
	if aU == 0 {
		goto e
	}
	goto m
H:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(y)
	d = b + 1184
	goto b
j:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c7
	Fn10157(m, b+3296, b+768, 125304, 3058440)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = da
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	Fn10157(m, b+3296, b+752, 125312, 3058512)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ag
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l3))) = ag
	k = dw
	j = ae
	goto d
q:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(B)
	d = b + 1168
	goto b
}
func Fn7318(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, L, N, O, e, f, P, Q, R, S, T, U, V, W, X int32
	var p, g, q, n, Y, Z, aa, r, ab, ac, ad, s, h, t, o, ae int32
	var af, ag, u, ah, ai, aj, ak, al, am, an, k, l, v, w, ao, ap int32
	var aq int32
	var d, ar, as, x, y, at, au, av, aw, ax, ay, az, aA, aB, aC, i int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var j, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, z, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, A, B, bq, C, br, bs, bt, bu, bv, D, bw, bx, by int64
	var E, F, bz, G, bA, bB, bC, bD, bE, bF, bG, bH, bI, H int64
	var c, bJ, I, J, bK, bL, bM float64
	_, _ = P, Q
	K = m.G0
	b = K - 2720
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+640)) < 131073 {
		goto h
	}
	Fn8678(m, b+640)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	O = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = base.B2i32(f != 72)
	Q = base.B2i32(f&-129 != 67)
	c = float64(0)
o:
	if f != 72 {
		goto p
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bJ))))
	J = base.F64_convert_i32_u(R)
q:
	if base.F64_lt(c, J) != 0 {
		goto i
	}
r:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2720
	return
a:
	return
i:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != 72 {
		goto s
	}
	bK = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bK))+12))
	if W == 0 {
		goto t
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	Fn10157(m, b+608, b+320, 111680, 3760800)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = c
	aB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	if f != 72 {
		goto u
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto j
	}
	g = base.I32_trunc_sat_f64_u(c)
v:
	if 2147483646 < uint32(g) {
		goto k
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto k
	}
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = base.I32_trunc_sat_f64_u(bL)
	n = e + q
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(Y) <= uint32(g) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(Z) <= uint32(g) {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aa+g<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i
e:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bz
	if base.I32_wrap_i64(F) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(q)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	bA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bA
	Fn9424(m, b+544, b+208, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
x:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bC
f:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	Fn9870(m, b+2704, b+192, b+176, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
l:
	c = base.F64_add(c, float64(1))
	goto o
y:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	T = Fn10149(m, b+448, b+432)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto r
	}
	goto i
p:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	Fn9872(m, b+2704, b+464)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = I
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = y
	if x != y {
		goto y
	}
	J = I
	goto q
d:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = E
	goto e
b:
	k = Fn10049(m, O, 72)
	a = m.M
	l = e + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	v = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + v
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	bu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	Fn10109(m, k, w, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(k)
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	Fn9301(m, b+2704, b+v, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto l
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bq
	if base.I32_wrap_i64(B) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(t)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	br = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	Fn9424(m, b+592, b+48, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
z:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bt
	goto b
g:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = A
	goto c
s:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	Fn10157(m, b+576, b+416, 111680, 6216288)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = c
	bf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bh
	Fn9878(m, b+528, b+400, b+384)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	Fn9870(m, b+2704, b+368, b+352, b+336)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto l
t:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = c
	if f != 72 {
		goto A
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	h = base.I32_trunc_sat_f64_u(c)
B:
	if 2147483646 < uint32(h) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto n
	}
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = base.I32_trunc_sat_f64_u(bM)
	o = e + t
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ae) <= uint32(h) {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(af) <= uint32(h) {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+ag+h<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = j
	goto c
u:
	if f&-129 != 67 {
		goto D
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	Fn9060(m, b+2704, b+272, b+256)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	goto f
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto E
	}
	p = 0
F:
	g = p
	goto v
E:
	p = -1
	goto F
k:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	Fn9878(m, b+560, b+240, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
w:
	if i&4398046511104 != 0 {
		r = b + 2704
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
D:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	Fn9878(m, b+2704, b+304, b+288)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	goto f
A:
	if f&-129 != 67 {
		goto G
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	Fn9060(m, b+2704, b+112, b+96)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a4
	goto b
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto H
	}
	s = 0
I:
	h = s
	goto B
H:
	s = -1
	goto I
n:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	Fn9878(m, b+2704, b+80, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aY
	goto b
C:
	if j&4398046511104 != 0 {
		u = b + 2704
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
G:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	Fn9878(m, b+2704, b+144, b+128)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	goto b
}
func Fn9136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, dg, b, ad, aU, aV, aW, ae, dh, di, dj, dk, dl, aX, t, aY int32
	var dm, dn, aZ, do, dp, F, af, a0, k, G, ag, a1, a2, a3, a4, ah int32
	var ai, u, a5, a6, a7, a8, a9, H, v, aj, ba, bb, bc, ak, al, bd int32
	var be, bf, bg, bh, am, bi, I, bj, dq, bk, an, J, dr, bl, ao, bm int32
	var bn, w, bo, bp, e, bq, c, l, K, ds, ap, x, br, bs, bt, bu int32
	var L, bv, dt, du, bw, bx, y, aq, dv, by, dw, bz, bA, dx, bB, N int32
	var dy, ar, as, O, bC, bD, dz, P, at, Q, dA, bE, z, bF, bG, dB int32
	var bH, bI, dC, bJ, au, dD, dE, bK, av, bL, bM, A, bN, dF, dG, aw int32
	var ax, ay, dH, bO, dI, n, dJ, bP, dK, dL, dM, az, R, dN, dO, bQ int32
	var bR, bS, bT, bU, o, dP, aA, aB, dQ, bV, p, aC, bW, bX, S, T int32
	var aD, dR, bY, U, aE, q, dS, dT, dU, dV, dW, B, bZ, V, aF, dX int32
	var b0, b1, b2, b3, dY, aG, b4, b5, b6, b7, b8, b9, ca, dZ, cb, cc int32
	var cd, aH, d0, W, ce, d1, cf, cg, d2, ch, ci, aI, cj, d3, d4, aJ int32
	var d5, d6, d7, d8, d9, ea, eb, X, ec, ck, aK, cl, ed, h, cm, aL int32
	var cn, co, ee, Y, ef, d, eg, cp, cq, cr, eh, ei, cs, aM, ej, ek int32
	var r, Z, aN, ct, el, em, en, eo, ep, eq, er, aa, C, f, cu, cv int32
	var es, cw, cx, cy, et, cz, cA, eu, cB, cC, ev, ew, ex, cD, ey, ez int32
	var aO, eA, eB, eC, aP, eD, eE, cE, eF, eG, eH, cF, eI, eJ, eK int32
	var ab, cG, cH, eL, eM, cI, cJ, cK, eN, eO, cL, cM, eP, eQ, cN, eR int64
	var eS, cO, cP, aQ, cQ, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var ac, e4, e5, e6, e7, aR, e8, cR, j, cS, e9, fa, fb, fc, cT, cU int64
	var fd, fe, cV, ff, fg, fh, cW, fi, fj, cX, fk, fl, fm, fn, fo, fp int64
	var fq, fr, fs, ft, D, cY, fu, fv, fw, cZ, c0, fx, fy, c1, fz, fA int64
	var fB, fC, fD, fE, c2, fF, fG, aS, fH, fI, c3 int64
	var c4, fJ, c5, aT, fK, fL, c6, c7, g, c8, fM, E, s, c9, da, fN float64
	var db, fO, fP, dc, fQ, dd, de, fR, fS, df float64
	_ = ep
	i = l4
	ab = 0
	dg = m.G0
	b = dg - 576
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ad = base.I32_wrap_i64(cG)
	if ad == 7 {
		cR = cG
		goto o
	}
	if ad != 36 {
		goto p
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = base.I32_trunc_sat_f64_u(fJ)
	aW = *(*int32)(unsafe.Add(a, uint32(aU+aV)))
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eM
	ae = Fn9209(m, b+464)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	if ae == -1 {
		goto E
	}
	if ae < aW {
		goto F
	}
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cI
g:
	aT = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if aQ == 1 {
		goto G
	}
	aX = base.I32_trunc_sat_f64_u(aT)
	t = base.I32_wrap_i64(aQ)
	if t != 0 {
		goto H
	}
	if aX == 0 {
		goto p
	}
H:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aT
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cQ
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eT
	aY = base.I32_wrap_i64(cQ)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	if t&-129 != 67 {
		goto q
	}
	if aY&-129 != 67 {
		goto q
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eX
	dm = Fn10130(m, b+320, b+304)
	a = m.M
	if dm != 0 {
		goto k
	}
d:
	Fn10017(m, 42, 4648)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 4648)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 4680)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
	m.G0 = b + 576
	return
o:
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = base.I32_wrap_i64(j)
	if F == 5 {
		e = 0
		goto r
	}
	af = base.I32_trunc_sat_f64_u(g)
	a0 = 2147483647
	if uint32(af) < uint32(a0) {
		goto J
	}
	k = a0
K:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*int32)(unsafe.Add(a, uint32(G+af)))
	if F != 67 {
		goto L
	}
	a1 = 1
	a2 = ag << (uint(a1) % 32)
	if a1 <= a2 {
		goto M
	}
	w = 374761393
l:
	bo = (int32(uint32(w)>>15) ^ w) * -2048144777
	bp = (int32(uint32(bo)>>13) ^ bo) * -1028477379
	e = int32(uint32(bp)>>16) ^ bp
r:
	c8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = base.I32_trunc_sat_f64_u(c8)
	if bq == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	l = c + bq
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if K != 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cR
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = c8
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = ds * 20
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = ap + x
	if F != 5 {
		goto O
	}
	if ap < 1 {
		goto a
	}
	bs = base.I32_trunc_sat_f64_u(g)
	bt = 2147483647
	if uint32(bs) < uint32(bt) {
		goto P
	}
	bu = bt
Q:
	L = x
R:
	bv = c + L
	dt = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	if dt != bu {
		goto S
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bv+18))))
	if du&255 == 5 {
		n = L
		goto f
	}
S:
	bw = L + 20
	if bw < br {
		L = bw
		goto R
	}
a:
	fh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fh
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cW
	cj = base.I32_wrap_i64(cW)
	if cj == 7 {
		goto s
	}
	if cj != 33 {
		goto T
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fj
	Fn8776(m, b+560, b+64)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto b
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(cX+-1) {
		goto U
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	da = float64(0)
	aJ = base.F64_gt(c9, da) | base.F64_lt(c9, da) ^ 1
t:
	db = base.F64_convert_i32_u(aJ)
V:
	if base.F64_ne(db, float64(0)) != 0 {
		goto I
	}
W:
	fo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fr
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ea = Fn9137(m, b+16, b, e, i)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	aa = d9
	C = ea
X:
	fF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fG
	fS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	f = base.I32_trunc_sat_f64_u(fS)
	cu = aa + f
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	df = *(*float64)(unsafe.Add(a, uint32(l3)))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+6)))
	if es != 0 {
		goto Y
	}
	cw = aa + cv + C*20
	*(*uint8)(unsafe.Add(a, uint32(cw)+17)) = uint8(aS)
	*(*float64)(unsafe.Add(a, uint32(cw)+8)) = df
Z:
	if uint32(base.I32_wrap_i64(aS)) < 3 {
		goto c
	}
	if f == 0 {
		goto c
	}
	et = 0
	cz = *(*int32)(unsafe.Add(a, _consts[58]))
	if cz == et {
		goto c
	}
	cA = int32(uint32(f) >> 4)
	if uint32(f) < uint32(cz) {
		goto aa
	}
	eu = *(*int32)(unsafe.Add(a, _consts[59]))
	cB = int32(uint32(f) >> 5)
	cC = eu + cB&134217472 + cB&224
	fH = *(*int64)(unsafe.Add(a, uint32(cC)))
	fI = *(*int64)(unsafe.Add(a, uint32(cC)+16))
	if fH&(int64(1)<<(uint(base.I64_extend_i32_u(cA))%64))&(fI^-1) == 0 {
		goto ab
	}
aa:
	ev = *(*int32)(unsafe.Add(a, _consts[60]))
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(ev+int32(uint32(f)>>9)))) = uint8(ew)
ab:
	ex = *(*int32)(unsafe.Add(a, _consts[61]))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ex+cA))))
	if cD == 7 {
		goto c
	}
	if cD == 246 {
		goto c
	}
	ey = 7
	ez = *(*int32)(unsafe.Add(a, _consts[62]))
	aO = int32(uint32(f) >> 13)
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez+aO))))
	switch eA + -1 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
c:
	if i&8 != 0 {
		goto h
	}
	cF = int32(uint32(e)>>3) & 252
	eI = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[63]))) = int32(int64(eI) | int64(int32(1)<<(uint(e)%32)))
	goto h
p:
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e7
	Fn9295(m, b+560, b+256)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aR
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l1))) = e8
	if base.I32_wrap_i64(aR) != 7 {
		goto h
	}
	cR = aR
	goto o
E:
	if base.I32_wrap_i64(cH) != 195 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = c4
	dk = *(*int32)(unsafe.Add(a, uint32(aU+base.I32_trunc_sat_f64_u(c4))))
	if dk != 6 {
		goto m
	}
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cN
	eR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eS
	cO = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cN
	dl = Fn10130(m, b+384, b+368)
	a = m.M
	if dl == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_s(aW)
	goto g
b:
	return
F:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(aV)
	c5 = base.F64_convert_i32_s(ae)
	if ad != 195 {
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = c5
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cJ
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cK
	eN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cK
	eO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eO
	Fn9060(m, b+544, b+416, b+400)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto b
	}
	goto g
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = c5
	cL = 67
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cL
	cM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cM
	eP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cM
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eQ
	Fn9060(m, b+544, b+448, b+432)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	goto g
m:
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cP
	goto g
u:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = c7
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(i)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e5
	aZ = Fn10151(m, b+288, b+272)
	a = m.M
	if aZ == 2 {
		goto d
	}
	if aZ != 0 {
		goto h
	}
	goto d
k:
	if t == 1 {
		goto af
	}
	c6 = float64(4)
ag:
	c7 = c6
	goto u
q:
	if t != aY {
		goto d
	}
	if t != 4 {
		goto ah
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e3
	dn = Fn10146(m, b+352, b+336)
	a = m.M
	if dn == 0 {
		goto k
	}
	goto d
G:
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eZ != 1 {
		goto d
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(aT, fK) != 0 {
		c7 = float64(0)
		goto u
	}
	goto d
ah:
	fL = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if aX != base.I32_trunc_sat_f64_u(fL) {
		goto d
	}
	goto k
af:
	c6 = float64(0)
	goto ag
J:
	k = af
	goto K
L:
	am = ag + k
	if ag < 4 {
		an = 374761393
		J = k
		goto ai
	}
	bi = 374761393
	I = k
aj:
	bj = I + 4
	dq = *(*int32)(unsafe.Add(a, uint32(G+4+I)))
	bk = base.I32_rotl(dq*-1028477379+bi, int32(17)) * 668265263
	if I+8 <= am {
		bi = bk
		I = bj
		goto aj
	}
	an = bk
	J = bj
ai:
	if am == J {
		ao = an
		goto ak
	}
	dr = *(*int32)(unsafe.Add(a, uint32(G+J)+4))
	bl = -1
	ao = base.I32_rotl(dr&int32(int64(bl<<(uint((am-J)<<3)%32))^int64(bl))*-1028477379+an, int32(17)) * 668265263
ak:
	bm = (int32(uint32(ao)>>15) ^ ao) * -2048144777
	bn = (int32(uint32(bm)>>13) ^ bm) * -1028477379
	e = int32(uint32(bn)>>16) ^ bn
	goto r
M:
	a3 = a2 + k
	a4 = 0
	ah = a4
	ai = 374761393
	u = k + 2
	a5 = a4
al:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(G+u+2))))
	a7 = int32(int64(a6&255<<(uint(ah)%32)) | int64(a5))
	a8 = ah + 8
	if a8 != 32 {
		H = a8
		v = ai
		aj = a7
		goto am
	}
	a9 = 0
	H = a9
	v = base.I32_rotl(a7*-1028477379+ai, int32(17)) * 668265263
	aj = a9
am:
	ba = int32(uint32(a6) >> 8)
	if ba == 0 {
		ak = H
		al = aj
		goto an
	}
	bb = int32(int64(ba<<(uint(H)%32)) | int64(aj))
	bc = H + 8
	if bc == 32 {
		goto ao
	}
	ak = bc
	al = bb
an:
	if a3 <= u {
		goto ap
	}
	bf = ak
	bg = v
	bh = al
aq:
	ah = bf
	ai = bg
	u = u + 2
	a5 = bh
	goto al
ap:
	if ak == 0 {
		w = v
		goto l
	}
	w = base.I32_rotl(al*-1028477379+v, int32(17)) * 668265263
	goto l
ao:
	bd = base.I32_rotl(bb*-1028477379+v, int32(17)) * 668265263
	be = 0
	if u < a3 {
		bf = be
		bg = bd
		bh = be
		goto aq
	}
	w = bd
	goto l
i:
	fs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ft
	ec = *(*int32)(unsafe.Add(a, _consts[64]))
	fO = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ck = c + base.I32_trunc_sat_f64_u(fO)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(ck)+6)))
	if aK != 0 {
		goto ar
	}
	cl = ck + 12
as:
	ed = *(*int32)(unsafe.Add(a, uint32(cl)))
	h = X + -1
	if aK != 0 {
		goto at
	}
	cm = 20
au:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+ed+h*cm+16))))
	if aL&2 != 0 {
		goto j
	}
	if aL&5 != i&7 {
		goto e
	}
	if aL&8 != 0 {
		goto j
	}
	if i&8 != 0 {
		goto e
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cn = c + base.I32_trunc_sat_f64_u(fP)
	co = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+6)))
	if ee != 0 {
		goto av
	}
	Y = b + 560
	ef = m.G0
	d = ef - 48
	m.G0 = d
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = eg + (co + h*20)
	dc = *(*float64)(unsafe.Add(a, uint32(cp)+8))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(cp)+17)))
	if D != 58 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = D
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = dc
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = D
	cY = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cY
	*(*int64)(unsafe.Add(a, uint32(d))) = cY
	Fn10127(m, d+32, d)
	a = m.M
	fu = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(Y))) = fv
ax:
	m.G0 = d + 48
ay:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	fx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fy
	Fn8764(m, b+480, b+128, b+112)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto b
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(c1+-1) {
		goto az
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+480))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) == 1 {
		goto j
	}
	goto e
aA:
	X = az + 1
	goto i
v:
	if aI != 0 {
		X = aI
		goto i
	}
	goto a
w:
	if base.F64_lt(s, float64(0)) != 0 {
		goto aB
	}
	ch = 2147483647
aC:
	if base.F64_ne(s, s) != 0 {
		goto aD
	}
	ci = ch
aE:
	aI = ci
	goto v
N:
	if F != 5 {
		goto aF
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if bP == 0 {
		goto a
	}
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[64]))
	dM = *(*int32)(unsafe.Add(a, uint32(c+dL+K*24)+8))
	az = dK
	R = dM + c + 17
aG:
	dN = *(*int32)(unsafe.Add(a, uint32(R+-5)))
	if dN != base.I32_trunc_sat_f64_u(g) {
		goto aH
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dO&255 == 5 {
		goto aA
	}
aH:
	bQ = az + 1
	if bP != bQ {
		az = bQ
		R = R + 12
		goto aG
	}
	goto a
f:
	if n == 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	s = base.F64_add(base.F64_div(base.F64_convert_i32_s(n-dJ), float64(20)), float64(1))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto w
	}
	aI = base.I32_trunc_sat_f64_s(s)
	goto v
O:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bx&8 != 0 {
		goto aI
	}
	if ap < 1 {
		goto a
	}
	y = x
aJ:
	aq = c + y
	dv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if dv != e {
		goto aK
	}
	by = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if by == base.I32_trunc_sat_f64_u(g) {
		n = y
		goto f
	}
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(aq+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(by)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cS
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fa
	dw = Fn10130(m, b+160, b+144)
	a = m.M
	if dw != 0 {
		n = y
		goto f
	}
aK:
	bz = y + 20
	if bz < br {
		y = bz
		goto aJ
	}
	goto a
P:
	bu = bs
	goto Q
aI:
	if bx&32 == 0 {
		goto aL
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fc
	bA = b + 560
	dx = 0
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	fM = *(*float64)(unsafe.Add(a, uint32(b+208)))
	N = bB + base.I32_trunc_sat_f64_u(fM)
	dy = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ar = bB + dy
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+19)))
	O = as & 31
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	bD = int32(1) << (uint(as) % 32)
	if bD < 16 {
		P = dx
		goto x
	}
	if 15 < uint32(O) {
		goto aM
	}
	E = base.F64_convert_i32_u(int32(5) << (uint(O) % 32))
aN:
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto y
	}
	P = base.I32_trunc_sat_f64_s(E)
x:
	at = int32(int64(ar) + int64(int32(20)<<(uint(as)%32)))
	if P == 0 {
		goto aO
	}
	base.MemoryFill(m, at, int32(0), P)
aO:
	if bC < 1 {
		goto aP
	}
	Q = 0
aQ:
	dA = *(*int32)(unsafe.Add(a, uint32(ar+Q*20)))
	bE = dA
aR:
	z = bE & int32(int64(int32(2)<<(uint(O)%32))+int64(int32(-1)))
	if bD < 32769 {
		goto aS
	}
	bF = 2
	bG = at + int32(uint32(z)>>(uint(bF)%32))*20 + z<<(uint(bF)%32)&12
	dB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dB != 0 {
		goto z
	}
	bH = Q + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	au = bH
aT:
	if au != bC {
		Q = au
		goto aQ
	}
aP:
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(bA))) = cT
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = cT
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	dE = dD & 223
	*(*uint8)(unsafe.Add(a, uint32(N)+4)) = uint8(dE)
aL:
	bK = c + x
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+19)))
	bL = int32(int64(bK) + int64(int32(20)<<(uint(av)%32)))
	bM = e
aU:
	A = bM & int32(int64(int32(2)<<(uint(av)%32))+int64(int32(-1)))
	if int32(1)<<(uint(av)%32) < 32769 {
		goto aV
	}
	bN = 2
	dF = *(*int32)(unsafe.Add(a, uint32(bL+int32(uint32(A)>>(uint(bN)%32))*20+A<<(uint(bN)%32)&12)))
	aw = dF
aW:
	if aw == 0 {
		goto a
	}
	ax = x + -20 + aw*20
	ay = c + ax
	dH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dH != e {
		goto aX
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bO == base.I32_trunc_sat_f64_u(g) {
		n = ax
		goto f
	}
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(bO)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cU
	fd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fe
	dI = Fn10130(m, b+192, b+176)
	a = m.M
	if dI != 0 {
		n = ax
		goto f
	}
aX:
	bM = A + 1
	goto aU
y:
	dz = Fn10005(m, E)
	a = m.M
	P = dz
	goto x
aM:
	E = base.F64_convert_i32_s(int32(10) << (uint(O) % 32))
	goto aN
aY:
	bJ = Q + 1
	*(*uint16)(unsafe.Add(a, uint32(bI))) = uint16(bJ)
	au = bJ
	goto aT
z:
	bE = z + 1
	goto aR
aS:
	bI = at + z>>3*20 + z<<1&14
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if dC == 0 {
		goto aY
	}
	goto z
aV:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(bL+A>>3*20+A<<1&14))))
	aw = dG
	goto aW
aF:
	if K == 1 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, _consts[64]))
	bS = K * 24
	bT = bR + bS
	bU = c + bT
	o = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+6)))
	if 11 < uint32(o) {
		goto aZ
	}
	if o == 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	aA = 0
	aB = c + dP + 8
a0:
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dQ == e {
		goto a1
	}
	bV = aA + 1
	if o != bV {
		aA = bV
		aB = aB + 12
		goto a0
	}
	goto a
A:
	d1 = *(*int32)(unsafe.Add(a, uint32(c+ce+bS)+8))
	cf = c + d1 + W*12
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg == base.I32_trunc_sat_f64_u(g) {
		X = W
		goto i
	}
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(cf+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(cg)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cV
	ff = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fg
	d2 = Fn10130(m, b+240, b+224)
	a = m.M
	if d2 == 0 {
		goto a
	}
	X = W
	goto i
a1:
	W = aA + 1
	ce = bR
	goto A
aZ:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = p + bT
	bW = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	S = 32
a2:
	T = S << 1
	if S < o<<1 {
		S = T
		goto a2
	}
	aD = S + -1
	if bW != 0 {
		b4 = bW
		goto a3
	}
	if uint32(T) < 8193 {
		goto a4
	}
	dR = Fn10019(m, T, 0)
	a = m.M
	B = dR
n:
	bZ = 2147483647
	if uint32(B) < uint32(bZ) {
		goto a5
	}
	V = bZ
a6:
	if o < 1 {
		goto a7
	}
	aF = 0
a8:
	dX = *(*int32)(unsafe.Add(a, uint32(p+bX+8+aF*12)))
	b0 = dX
a9:
	b1 = b0 & aD
	b2 = 1
	b3 = p + V + b1<<(uint(b2)%32)
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	if dY != 0 {
		b0 = b1 + b2
		goto a9
	}
	aG = aF + 1
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(aG)
	if aG < o {
		aF = aG
		goto a8
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = V
	b4 = V
a3:
	b5 = p + b4
	b6 = e & aD
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b5+b6<<1))))
	if b7 == 0 {
		goto B
	}
	b8 = b7
	b9 = b6
ba:
	ca = b8 & 65535
	dZ = *(*int32)(unsafe.Add(a, uint32(p+bX+-4+ca*12)))
	if dZ == e {
		goto bb
	}
	cb = 1
	cc = (b9 + cb) & aD
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(b5+cc<<(uint(cb)%32)))))
	if cd == 0 {
		goto B
	}
	b8 = cd
	b9 = cc
	goto ba
C:
	if aH == 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[64]))
	W = aH
	ce = d0
	goto A
a4:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T)>>3))+uint32(_consts[65]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[66]))))
	aE = bY * 12
	q = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[67])))
	dS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[68])))
	if uint32(dS) <= uint32(q) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[67]))) = q + U
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[61]))
	dV = 254
	*(*uint8)(unsafe.Add(a, uint32(dU+int32(uint32(q)>>4)))) = uint8(dV)
	if U == dT {
		B = q
		goto n
	}
	base.MemoryFill(m, p+q, int32(0), U)
	B = q
	goto n
bc:
	dW = Fn10019(m, U, 0)
	a = m.M
	B = dW
	goto n
a5:
	V = B
	goto a6
B:
	aH = 0
	goto C
bb:
	aH = ca
	goto C
aB:
	ch = -2147483648
	goto aC
aD:
	ci = 0
	goto aE
s:
	d7 = *(*int32)(unsafe.Add(a, _consts[0]))
	fN = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+base.I32_trunc_sat_f64_u(fN))+4)))
	db = base.F64_convert_i32_u(d8 & 1)
	goto V
T:
	fm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fn
	Fn9295(m, b+544, b+32)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if d6 != 7 {
		goto W
	}
	goto s
U:
	if base.B2i32(cX == 0) != 0 {
		aJ = 1
		goto t
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fl
	d4 = Fn10003(m, b+48)
	a = m.M
	aJ = base.B2i32(d4 == 0)
	goto t
j:
	fB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fC
	cs = b + 560
	aM = b + 80
	ej = 0
	ek = m.G0
	r = ek - 32
	m.G0 = r
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	fR = *(*float64)(unsafe.Add(a, uint32(aM)))
	aN = Z + base.I32_trunc_sat_f64_u(fR)
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+6)))
	if ct == ej {
		goto bd
	}
	el = *(*int32)(unsafe.Add(a, _consts[64]))
	em = *(*int32)(unsafe.Add(a, uint32(Z+el+ct*24)+8))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(Z+em+h*12+16))))
	if i == en {
		goto be
	}
	fD = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(r))) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fE
	Fn9159(m, r+16, r)
	a = m.M
bd:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if eo&16 == 0 {
		goto bf
	}
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = eq + 1
bf:
	er = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*uint8)(unsafe.Add(a, uint32(Z+er+h*20)+16)) = uint8(i)
be:
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = c2
	*(*int64)(unsafe.Add(a, uint32(cs))) = c2
	m.G0 = r + 32
	aa = c
	C = h
	goto X
ar:
	cl = c + ec + aK*24 + 8
	goto as
at:
	cm = 12
	goto au
av:
	cq = c + co
	cr = h << 3
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(cq+h+cr&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fw
	fQ = *(*float64)(unsafe.Add(a, uint32(cq+cr+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = fQ
	goto ay
aw:
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = D
	*(*float64)(unsafe.Add(a, uint32(Y))) = dc
	goto ax
az:
	if c1 == 0 {
		goto e
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fA
	ei = Fn10003(m, b+96)
	a = m.M
	if ei == 0 {
		goto e
	}
	goto j
Y:
	cx = aa + cv
	cy = C << 3
	*(*float64)(unsafe.Add(a, uint32(cx+cy+C&-8+8))) = df
	*(*uint8)(unsafe.Add(a, uint32(cx+C+cy&-64))) = uint8(aS)
	goto Z
D:
	eH = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(eH+int32(uint32(f)>>4)))) = uint8(ey)
	goto c
ad:
	if f&8191 != 0 {
		goto c
	}
	goto D
ac:
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[70]))
	aP = eC + aO*12
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	if eD&8 == eB {
		cE = aO
		goto bg
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	cE = eE
bg:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	eG = base.I32_rem_u_s(f-cE<<13, eF)
	if eG == 0 {
		goto D
	}
	goto c
	goto c
}
func Fn9776(m *base.Module, l0 int32) {
	b := m.M
	var ay, a, az, aA, aB, aC, f, g, aD, aE, aF, aG, aH, aI, B, h int32
	var C, t, aJ, aK, aL, D, aM, aN, aO, aP, aQ, E, i, F, u, aR int32
	var aS, aT, G, aU, aV, aW, aX, aY, aZ, H, j, I, v, a0, a1, a2 int32
	var J, a3, a4, a5, a6, a7, a8, a9, ba, w, bb, K, q, bc, bd, be int32
	var L, r, N, O, x, bf, bg, p, P, Q, bh, bi, bj, R, S, T int32
	var U, V, bk, W, X, bl int32
	var c, Y, bm, bn, s, Z, aa, bo, bp, bq, y, br, bs, bt, bu, k int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var ab, ac, bL, ad, bM, bN, bO, ae, bP, bQ, af, bR, bS, l, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var ag, ah, cb, ai, cc, cd, ce, aj, ak, cf, cg, ch, ci, al, am, an int64
	var ao, n, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, ap, aq, cz, ar, cA, cB, cC, cD, as, at, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, au, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, av, c8, c9, da, db int64
	var dc int64
	var d, dd, de, z, df, dg, e, dh, di, dj, dk, dl, o, dm, dn, aw float64
	var A, ax float64
	_, _ = aD, aE
	ay = m.G0
	a = ay - 3264
	m.G0 = a
	if 33030144 <= uint32(a+1200) {
		goto l
	}
	az = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(az-(a+1200)) < 131073 {
		goto l
	}
	Fn8678(m, a+1200)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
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
	Y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	bm = *(*int64)(unsafe.Add(b, _consts[71]))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bm
	bn = *(*int64)(unsafe.Add(b, _consts[72]))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	Fn9870(m, l0, a+784, a+768, a+752)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = s
	Z = 4697495994667892736
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = s
	aa = 4697887764404764672
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = s
	Fn9644(m, a+1168, a+736, a+720)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	g = *(*int32)(unsafe.Add(b, uint32(a)+1176))
	aD = base.B2i32(g != 72)
	aE = base.B2i32(g&-129 != 67)
	d = float64(0)
w:
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = d
	if g != 72 {
		goto x
	}
	dd = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	aF = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(dd))))
	z = base.F64_convert_i32_u(aF)
	y = 1
y:
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = y
	if y != 1 {
		goto z
	}
	if base.F64_lt(d, z) != 0 {
		goto m
	}
A:
	m.G0 = a + 3264
	return
a:
	return
x:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bp
	Fn9872(m, a+3248, a+704)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	de = *(*float64)(unsafe.Add(b, uint32(a)+3248))
	z = de
	y = bq
	goto y
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = d
	if g != 72 {
		goto B
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto n
	}
	h = base.I32_trunc_sat_f64_u(d)
C:
	if 2147483646 < uint32(h) {
		goto o
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto o
	}
	df = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	C = base.I32_trunc_sat_f64_u(df)
	t = f + C
	aJ = *(*int32)(unsafe.Add(b, uint32(t)))
	if uint32(aJ) <= uint32(h) {
		goto c
	}
	aK = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if uint32(aK) <= uint32(h) {
		goto c
	}
	aL = *(*int32)(unsafe.Add(b, uint32(t)+4))
	k = *(*int64)(unsafe.Add(b, uint32(f+aL+h<<3)))
	if k == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(k) {
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = k
d:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ac
	bL = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bL
	if base.I32_wrap_i64(ac) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_convert_i32_u(C)
	ad = 72
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ad
	bM = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bM
	Fn9424(m, a+1104, a+560, h)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
E:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bO
e:
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ae
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bQ
	af = 4697488332446236672
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ae
	Fn9879(m, a+1152, a+544, a+528)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = d
	bR = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bS
	if g != 72 {
		goto F
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	i = base.I32_trunc_sat_f64_u(d)
G:
	if 2147483646 < uint32(i) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto q
	}
	dg = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	F = base.I32_trunc_sat_f64_u(dg)
	u = f + F
	aR = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(aR) <= uint32(i) {
		goto f
	}
	aS = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(aS) <= uint32(i) {
		goto f
	}
	aT = *(*int32)(unsafe.Add(b, uint32(u)+4))
	l = *(*int64)(unsafe.Add(b, uint32(f+aT+i<<3)))
	if l == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(l) {
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = l
g:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ah
	cb = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cb
	if base.I32_wrap_i64(ah) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_convert_i32_u(F)
	ai = 72
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ai
	cc = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cc
	Fn9424(m, a+1088, a+416, i)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
I:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ce
h:
	aj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aj
	ak = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ak
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ak
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ci
	Fn9874(m, a+3248, a+400, a+384, a+368)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = am
	an = 4630263366890291200
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = an
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = al
	e = Fn9549(m, a+352, a+336)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = d
	if g != 72 {
		goto J
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto r
	}
	j = base.I32_trunc_sat_f64_u(d)
K:
	if 2147483646 < uint32(j) {
		goto s
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto s
	}
	dh = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	I = base.I32_trunc_sat_f64_u(dh)
	v = f + I
	a0 = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(a0) <= uint32(j) {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(a1) <= uint32(j) {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(v)+4))
	n = *(*int64)(unsafe.Add(b, uint32(f+a2+j<<3)))
	if n == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(n) {
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = n
j:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aq
	cz = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cz
	if base.I32_wrap_i64(aq) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_convert_i32_u(I)
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ar
	cA = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cA
	Fn9424(m, a+1040, a+224, j)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
M:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cC
k:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if cD != 1 {
		goto N
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	di = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_add(di, float64(1))
O:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cL
	Fn9877(m, a+1024, a+176, a+160)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(a)+1032))
	if a9 != 1 {
		goto P
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = cN
Q:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cR
	w = *(*int32)(unsafe.Add(b, uint32(a)+1144))
	if w == 72 {
		goto R
	}
	if w == 81 {
		goto S
	}
	if w != 0 {
		goto T
	}
	Fn10017(m, 42, 1103048)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	br = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bu
	aH = Fn10149(m, a+688, a+672)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != -1 {
		goto A
	}
	goto m
c:
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ab
	goto d
B:
	if g&-129 != 67 {
		goto U
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bC
	Fn9060(m, a+3248, a+624, a+608)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bE
	goto e
n:
	if base.F64_gt(d, float64(0)) != 0 {
		goto V
	}
	B = 0
W:
	h = B
	goto C
V:
	B = -1
	goto W
o:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = by
	Fn9878(m, a+1120, a+592, a+576)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto e
D:
	if k&4398046511104 != 0 {
		D = a + 3248
		*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
U:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bI
	Fn9878(m, a+3248, a+656, a+640)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bK
	goto e
f:
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ag
	goto g
F:
	if g&-129 != 67 {
		goto X
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = b2
	Fn9060(m, a+3248, a+480, a+464)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = b4
	goto h
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Y
	}
	E = 0
Z:
	i = E
	goto G
Y:
	E = -1
	goto Z
q:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bW
	Fn9878(m, a+3248, a+448, a+432)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bY
	goto h
H:
	if l&4398046511104 != 0 {
		G = a + 3248
		*(*int64)(unsafe.Add(b, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto g
X:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = b8
	Fn9878(m, a+3248, a+512, a+496)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ca
	goto h
i:
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ap
	goto j
J:
	if g&-129 != 67 {
		goto aa
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cq
	Fn9060(m, a+3248, a+288, a+272)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cs
	goto k
r:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ab
	}
	H = 0
ac:
	j = H
	goto K
ab:
	H = -1
	goto ac
s:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cm
	Fn9878(m, a+1056, a+256, a+240)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto k
L:
	if n&4398046511104 != 0 {
		J = a + 3248
		*(*int64)(unsafe.Add(b, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto j
aa:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cw
	Fn9878(m, a+3248, a+320, a+304)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cy
	goto k
N:
	as = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = as
	at = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = at
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = at
	Fn9558(m, a+3248, a+208, a+192)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cH
	goto O
P:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cP
	Fn9062(m, a+3248, a+144)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto Q
b:
	d = base.F64_add(d, float64(1))
	goto w
T:
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = e
	av = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = av
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = av
	da = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a))) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dc
	Fn9292(m, a+3248, a+32, a+16, a)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
S:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if cZ != 1 {
		goto ad
	}
	dk = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	o = dk
ae:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto t
	}
	r = base.I32_trunc_sat_f64_u(e)
af:
	if base.F64_ne(e, base.F64_convert_i32_u(r)) != 0 {
		goto b
	}
	dm = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	N = f + base.I32_trunc_sat_f64_u(dm)
	O = *(*int32)(unsafe.Add(b, uint32(N)))
	if O != -1 {
		V = O
		goto ag
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c5
	x = a + 112
	bf = 0
	bg = m.G0
	p = bg - 16
	m.G0 = p
	P = *(*int32)(unsafe.Add(b, _consts[0]))
	dn = *(*float64)(unsafe.Add(b, uint32(x)))
	Q = P + base.I32_trunc_sat_f64_u(dn)
	bh = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	bi = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	bj = *(*int32)(unsafe.Add(b, uint32(bh-bi+P)))
	if bj&2147483647 == 2147483646 {
		U = bf
		goto ah
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(x)+8))
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(x)))
	*(*int64)(unsafe.Add(b, uint32(p))) = c7
	R = Fn9061(m, p)
	b = m.M
	S = 0
	if S < R {
		goto ai
	}
	T = S
aj:
	U = T
ah:
	m.G0 = p + 16
	V = U
ag:
	if uint32(V) <= uint32(r) {
		goto b
	}
	bk = *(*int32)(unsafe.Add(b, uint32(N)+4))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
al:
	*(*uint8)(unsafe.Add(b, uint32(f+bk+r)+4)) = uint8(X)
	goto b
R:
	dj = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto u
	}
	q = base.I32_trunc_sat_f64_u(e)
am:
	if 2147483646 < uint32(q) {
		goto v
	}
	if base.F64_ne(e, base.F64_convert_i32_u(q)) != 0 {
		goto v
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cT
	Fn10112(m, base.I32_trunc_sat_f64_u(dj), q, a+48)
	b = m.M
	goto b
u:
	if base.F64_gt(e, float64(0)) != 0 {
		goto an
	}
	K = 0
ao:
	q = K
	goto am
an:
	K = -1
	goto ao
v:
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = e
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = au
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = au
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cY
	Fn9292(m, a+3248, a+96, a+80, a+64)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
ad:
	bd = *(*int32)(unsafe.Add(b, uint32(a)+1016))
	if bd != 1 {
		goto ap
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = c1
aq:
	dl = *(*float64)(unsafe.Add(b, uint32(a)+3248))
	o = dl
	goto ae
ap:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c3
	Fn9062(m, a+3248, a+128)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto aq
t:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ar
	}
	L = 0
as:
	r = L
	goto af
ar:
	L = -1
	goto as
ai:
	T = R
	goto aj
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		W = 0
		goto at
	}
	aw = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aw)), o)
	if base.F64_lt(A, float64(0)) != 0 {
		goto au
	}
	ax = A
av:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ax))
at:
	X = W
	goto al
au:
	ax = base.F64_add(A, aw)
	goto av
}
