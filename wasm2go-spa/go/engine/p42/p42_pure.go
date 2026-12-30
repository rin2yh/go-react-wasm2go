package p42

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p41"
	"unsafe"
)

func Fn69(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, a6, a7, a8, a9, af, X, ba, bb, ag, ah, bc, bd, be, bf, bg int64
	var Y, bh, bi, ai, aj, bj, bk, bl, bm, bn, Z, bo, bp, ak, al, bq int64
	var br, bs, bt, bu, aa, bv, bw, am, an, bx, by, bz, bA, bB, ab, bC int64
	var bD, ao, ap, bE, bF, bG, bH, bI, ac, bJ, bK, aq, ar, bL, bM, bN int64
	var bO, bP, ad, bQ, bR, as, at, bS, bT, bU, bV, bW, ae, bX, bY, au int64
	var av, bZ, b0, b1, b2, b3, aw, b4, ax, b5, ay, b6, az, b7, aA, b8 int64
	var b9, ca, aB, aC, cb, cc, aD, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, aE, aF, cu, cv, aG, cw, cx, cy int64
	var cz, cA, aH, cB, cC, cD, aI int64
	var cE, b, cF, cG, N, p, cH, cI, A, q, cJ, c, aJ, aK, cK, O int32
	var B, r, cL, d, aL, aM, cM, P, C, s, cN, e, aN, aO, cO, Q int32
	var D, t, cP, f, aP, aQ, cQ, R, E, u, cR, g, aR, aS, cS, S int32
	var F, v, cT, h, aT, aU, cU, T, G, w, cV, i, aV, aW, cW, U int32
	var H, x, cX, j, aX, aY, cY, V, cZ, aZ, c0, c1, k, c2, c3, c4 int32
	var c5, c6, c7, I, y, c8, l, a0, a1, c9, W, da, db, dc, dd, de int32
	var df, dg, J, z, dh, n, a2, a3, di, K, dj, a4, dk, dl int32
	var L, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA float64
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ float64
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, a5, d5 float64
	_, _ = cH, cI
	o = 0
	cE = m.G0
	b = cE - 832
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a7
	Fn572(m, b+816, l1, b+560)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a9
	Fn2612(m, b+784, b+544, 87784, 1138328)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+784))
	af = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if af != 1 {
		goto q
	}
	if base.F64_eq(L, float64(3)) != 0 {
		goto o
	}
	if base.F64_eq(L, float64(26)) != 0 {
		goto c
	}
	if base.F64_eq(L, float64(27)) != 0 {
		goto c
	}
	if base.F64_ne(L, float64(5)) != 0 {
		goto d
	}
c:
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	Fn99(m, b+816, l1, b+64)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
b:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	m.G0 = b + 832
	return
a:
	return
p:
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ct
	Fn55(m, b+816, l1, b+176)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	Fn54(m, b+816, l1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aE
	aF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cv
	J = b + 160
	z = b + 144
	dh = m.G0
	n = dh - 32
	m.G0 = n
	aG = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if aG != 1 {
		goto r
	}
	cw = *(*int64)(unsafe.Add(a, uint32(z)+8))
	d1 = *(*float64)(unsafe.Add(a, uint32(J)))
	d2 = *(*float64)(unsafe.Add(a, uint32(z)))
	K = base.B2i32(cw == 1) & base.F64_eq(d1, d2)
e:
	m.G0 = n + 32
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if K != 0 {
		goto s
	}
	a5 = float64(1)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = a5
	if K != 0 {
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = dj + l1
	d5 = *(*float64)(unsafe.Add(a, uint32(a4)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d5
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	cB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	Fn95(m, b+816, l1, b+128)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
u:
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cp
	Fn2612(m, b+768, b+272, 68448, 1138904)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cr
	Fn53(m, b+816, l1, b+256)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto b
v:
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cn
	Fn57(m, b+816, l1, b+320)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto b
w:
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cl
	Fn55(m, b+816, l1, b+368)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto b
x:
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ca
	Fn2612(m, b+768, b+464, 87936, 1138832)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cc
	I = b + 448
	y = b + 432
	c8 = m.G0
	l = c8 - 32
	m.G0 = l
	aD = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if aD != 1 {
		goto y
	}
	cd = *(*int64)(unsafe.Add(a, uint32(y)+8))
	dX = *(*float64)(unsafe.Add(a, uint32(I)))
	dY = *(*float64)(unsafe.Add(a, uint32(y)))
	W = base.B2i32(cd == 1) & base.F64_eq(dX, dY)
f:
	m.G0 = l + 32
	if W != 0 {
		goto b
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cj
	Fn55(m, b+816, l1, b+416)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
z:
	Fn48(m, b+816, l1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto b
o:
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	k = c1 + l1
	dT = *(*float64)(unsafe.Add(a, uint32(k)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dT
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	Fn53(m, b+816, l1, b+48)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(k)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dU
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(k)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b6
	Fn95(m, b+800, l1, b+32)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(k)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dV
	az = int64(*(*uint8)(unsafe.Add(a, uint32(k)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	Fn95(m, b+800, l1, b+16)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	dW = *(*float64)(unsafe.Add(a, uint32(k)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dW
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(k)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	Fn95(m, b+800, l1, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
d:
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = X
	ba = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	ag = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	A = b + 528
	q = b + 512
	cJ = m.G0
	c = cJ - 32
	m.G0 = c
	ah = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if ah != X {
		goto A
	}
	bc = *(*int64)(unsafe.Add(a, uint32(q)+8))
	dm = *(*float64)(unsafe.Add(a, uint32(A)))
	dn = *(*float64)(unsafe.Add(a, uint32(q)))
	O = base.B2i32(bc == 1) & base.F64_eq(dm, dn)
g:
	m.G0 = c + 32
	if O != 0 {
		goto z
	}
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	ai = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	B = b + 496
	r = b + 480
	cL = m.G0
	d = cL - 32
	m.G0 = d
	aj = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if aj != Y {
		goto B
	}
	bj = *(*int64)(unsafe.Add(a, uint32(r)+8))
	dq = *(*float64)(unsafe.Add(a, uint32(B)))
	dr = *(*float64)(unsafe.Add(a, uint32(r)))
	P = base.B2i32(bj == 1) & base.F64_eq(dq, dr)
h:
	m.G0 = d + 32
	if P != 0 {
		goto x
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	bo = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	ak = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	C = b + 400
	s = b + 384
	cN = m.G0
	e = cN - 32
	m.G0 = e
	al = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if al != Z {
		goto C
	}
	bq = *(*int64)(unsafe.Add(a, uint32(s)+8))
	du = *(*float64)(unsafe.Add(a, uint32(C)))
	dv = *(*float64)(unsafe.Add(a, uint32(s)))
	Q = base.B2i32(bq == 1) & base.F64_eq(du, dv)
i:
	m.G0 = e + 32
	if Q != 0 {
		goto w
	}
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aa
	bv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bw
	am = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	D = b + 352
	t = b + 336
	cP = m.G0
	f = cP - 32
	m.G0 = f
	an = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if an != aa {
		goto D
	}
	bx = *(*int64)(unsafe.Add(a, uint32(t)+8))
	dy = *(*float64)(unsafe.Add(a, uint32(D)))
	dz = *(*float64)(unsafe.Add(a, uint32(t)))
	R = base.B2i32(bx == 1) & base.F64_eq(dy, dz)
j:
	m.G0 = f + 32
	if R != 0 {
		goto v
	}
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ab
	bC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bD
	ao = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	E = b + 304
	u = b + 288
	cR = m.G0
	g = cR - 32
	m.G0 = g
	ap = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if ap != ab {
		goto E
	}
	bE = *(*int64)(unsafe.Add(a, uint32(u)+8))
	dC = *(*float64)(unsafe.Add(a, uint32(E)))
	dD = *(*float64)(unsafe.Add(a, uint32(u)))
	S = base.B2i32(bE == 1) & base.F64_eq(dC, dD)
k:
	m.G0 = g + 32
	if S != 0 {
		goto u
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ac
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	aq = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	F = b + 240
	v = b + 224
	cT = m.G0
	h = cT - 32
	m.G0 = h
	ar = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if ar != ac {
		goto F
	}
	bL = *(*int64)(unsafe.Add(a, uint32(v)+8))
	dG = *(*float64)(unsafe.Add(a, uint32(F)))
	dH = *(*float64)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(bL == 1) & base.F64_eq(dG, dH)
l:
	m.G0 = h + 32
	if T != 0 {
		goto p
	}
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bR
	as = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	G = b + 208
	w = b + 192
	cV = m.G0
	i = cV - 32
	m.G0 = i
	at = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if at != ad {
		goto G
	}
	bS = *(*int64)(unsafe.Add(a, uint32(w)+8))
	dK = *(*float64)(unsafe.Add(a, uint32(G)))
	dL = *(*float64)(unsafe.Add(a, uint32(w)))
	U = base.B2i32(bS == 1) & base.F64_eq(dK, dL)
m:
	m.G0 = i + 32
	if U != 0 {
		goto p
	}
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ae
	bX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	au = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	H = b + 112
	x = b + 96
	cX = m.G0
	j = cX - 32
	m.G0 = j
	av = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if av != ae {
		goto H
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(x)+8))
	dO = *(*float64)(unsafe.Add(a, uint32(H)))
	dP = *(*float64)(unsafe.Add(a, uint32(x)))
	V = base.B2i32(bZ == 1) & base.F64_eq(dO, dP)
n:
	m.G0 = j + 32
	if V == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = cZ + l1
	dS = *(*float64)(unsafe.Add(a, uint32(aZ)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dS
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	Fn53(m, b+816, l1, b+80)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
q:
	N = base.I32_trunc_sat_f64_u(L)
	p = base.I32_wrap_i64(af)
	cH = base.B2i32(p != 1)
	if p != 1 {
		goto I
	}
	if N == 3 {
		goto o
	}
I:
	if p != 1 {
		goto J
	}
	if N == 26 {
		goto c
	}
J:
	cI = base.B2i32(p != 1)
	if p != 1 {
		goto K
	}
	if N == 27 {
		goto c
	}
K:
	if p != 1 {
		goto d
	}
	if N == 5 {
		goto c
	}
	goto d
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = base.I32_wrap_i64(ah)
	if aK&-129 != 67 {
		goto L
	}
	if aJ&-129 == 67 {
		bd = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = bd
		be = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = be
		bf = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(c))) = bf
		bg = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = bg
		cK = Fn2594(m, c+16, c)
		a = m.M
		O = cK
		goto g
	}
L:
	if aK != aJ {
		O = 0
		goto g
	}
	do = *(*float64)(unsafe.Add(a, uint32(A)))
	dp = *(*float64)(unsafe.Add(a, uint32(q)))
	O = base.B2i32(base.I32_trunc_sat_f64_u(do) == base.I32_trunc_sat_f64_u(dp))
	goto g
B:
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aM = base.I32_wrap_i64(aj)
	if aM&-129 != 67 {
		goto M
	}
	if aL&-129 == 67 {
		bk = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = bk
		bl = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = bl
		bm = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(d))) = bm
		bn = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = bn
		cM = Fn2594(m, d+16, d)
		a = m.M
		P = cM
		goto h
	}
M:
	if aM != aL {
		P = 0
		goto h
	}
	ds = *(*float64)(unsafe.Add(a, uint32(B)))
	dt = *(*float64)(unsafe.Add(a, uint32(r)))
	P = base.B2i32(base.I32_trunc_sat_f64_u(ds) == base.I32_trunc_sat_f64_u(dt))
	goto h
C:
	aN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aO = base.I32_wrap_i64(al)
	if aO&-129 != 67 {
		goto N
	}
	if aN&-129 == 67 {
		br = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = br
		bs = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bs
		bt = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(e))) = bt
		bu = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bu
		cO = Fn2594(m, e+16, e)
		a = m.M
		Q = cO
		goto i
	}
N:
	if aO != aN {
		Q = 0
		goto i
	}
	dw = *(*float64)(unsafe.Add(a, uint32(C)))
	dx = *(*float64)(unsafe.Add(a, uint32(s)))
	Q = base.B2i32(base.I32_trunc_sat_f64_u(dw) == base.I32_trunc_sat_f64_u(dx))
	goto i
D:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aQ = base.I32_wrap_i64(an)
	if aQ&-129 != 67 {
		goto O
	}
	if aP&-129 == 67 {
		by = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = by
		bz = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = bz
		bA = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(f))) = bA
		bB = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = bB
		cQ = Fn2594(m, f+16, f)
		a = m.M
		R = cQ
		goto j
	}
O:
	if aQ != aP {
		R = 0
		goto j
	}
	dA = *(*float64)(unsafe.Add(a, uint32(D)))
	dB = *(*float64)(unsafe.Add(a, uint32(t)))
	R = base.B2i32(base.I32_trunc_sat_f64_u(dA) == base.I32_trunc_sat_f64_u(dB))
	goto j
E:
	aR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aS = base.I32_wrap_i64(ap)
	if aS&-129 != 67 {
		goto P
	}
	if aR&-129 == 67 {
		bF = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = bF
		bG = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = bG
		bH = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(g))) = bH
		bI = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = bI
		cS = Fn2594(m, g+16, g)
		a = m.M
		S = cS
		goto k
	}
P:
	if aS != aR {
		S = 0
		goto k
	}
	dE = *(*float64)(unsafe.Add(a, uint32(E)))
	dF = *(*float64)(unsafe.Add(a, uint32(u)))
	S = base.B2i32(base.I32_trunc_sat_f64_u(dE) == base.I32_trunc_sat_f64_u(dF))
	goto k
F:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aU = base.I32_wrap_i64(ar)
	if aU&-129 != 67 {
		goto Q
	}
	if aT&-129 == 67 {
		bM = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = bM
		bN = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = bN
		bO = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(h))) = bO
		bP = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = bP
		cU = Fn2594(m, h+16, h)
		a = m.M
		T = cU
		goto l
	}
Q:
	if aU != aT {
		T = 0
		goto l
	}
	dI = *(*float64)(unsafe.Add(a, uint32(F)))
	dJ = *(*float64)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(base.I32_trunc_sat_f64_u(dI) == base.I32_trunc_sat_f64_u(dJ))
	goto l
G:
	aV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aW = base.I32_wrap_i64(at)
	if aW&-129 != 67 {
		goto R
	}
	if aV&-129 == 67 {
		bT = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = bT
		bU = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = bU
		bV = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(i))) = bV
		bW = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = bW
		cW = Fn2594(m, i+16, i)
		a = m.M
		U = cW
		goto m
	}
R:
	if aW != aV {
		U = 0
		goto m
	}
	dM = *(*float64)(unsafe.Add(a, uint32(G)))
	dN = *(*float64)(unsafe.Add(a, uint32(w)))
	U = base.B2i32(base.I32_trunc_sat_f64_u(dM) == base.I32_trunc_sat_f64_u(dN))
	goto m
H:
	aX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aY = base.I32_wrap_i64(av)
	if aY&-129 != 67 {
		goto S
	}
	if aX&-129 == 67 {
		b0 = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = b0
		b1 = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = b1
		b2 = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(j))) = b2
		b3 = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = b3
		cY = Fn2594(m, j+16, j)
		a = m.M
		V = cY
		goto n
	}
S:
	if aY != aX {
		V = 0
		goto n
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(H)))
	dR = *(*float64)(unsafe.Add(a, uint32(x)))
	V = base.B2i32(base.I32_trunc_sat_f64_u(dQ) == base.I32_trunc_sat_f64_u(dR))
	goto n
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a1 = base.I32_wrap_i64(aD)
	if a1&-129 != 67 {
		goto T
	}
	if a0&-129 == 67 {
		ce = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(l))) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = ch
		c9 = Fn2594(m, l+16, l)
		a = m.M
		W = c9
		goto f
	}
T:
	if a1 != a0 {
		W = 0
		goto f
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(I)))
	d0 = *(*float64)(unsafe.Add(a, uint32(y)))
	W = base.B2i32(base.I32_trunc_sat_f64_u(dZ) == base.I32_trunc_sat_f64_u(d0))
	goto f
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a3 = base.I32_wrap_i64(aG)
	if a3&-129 != 67 {
		goto U
	}
	if a2&-129 == 67 {
		cx = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = cx
		cy = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = cy
		cz = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(n))) = cz
		cA = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = cA
		di = Fn2594(m, n+16, n)
		a = m.M
		K = di
		goto e
	}
U:
	if a3 != a2 {
		K = 0
		goto e
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(J)))
	d4 = *(*float64)(unsafe.Add(a, uint32(z)))
	K = base.B2i32(base.I32_trunc_sat_f64_u(d3) == base.I32_trunc_sat_f64_u(d4))
	goto e
s:
	a5 = float64(0)
	goto t
}
func Fn108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, P, Q, R, S, T, j, k, U, V, W, X, l, n, Y, Z int64
	var aa, ab, ac, ad, o, p, q, r, ae, af, h, ag, s, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, e, t, aD, aE, aF, aG, aH, aI, u, v, aJ, aK, w int64
	var x, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, b, aW, aX, aY, aZ, a0, y, z, a1, a2, a3, a4, A, B, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, C, D, E, i, f int32
	var bh, bi, bj, bk, d, bl, F, g, G, H, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu int32
	var bv, bw, I, J, K, L, N, O float64
	c = 0
	aV = m.G0
	b = aV - 560
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW != 7 {
		goto g
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bv) == 0 {
		goto b
	}
g:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Q
	Fn2612(m, b+480, b+416, 87784, 1126808)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if R != 1 {
		goto b
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_ne(bw, float64(4)) != 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	Fn2612(m, b+544, b+400, 87856, 1126880)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	Fn2612(m, b+464, b+384, 72688, 1126952)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	Fn2612(m, b+432, b+368, 72688, 1127024)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+464))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	J = *(*float64)(unsafe.Add(a, uint32(b)+432))
	n = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if n != 1 {
		goto h
	}
	if l != 1 {
		goto b
	}
	if base.F64_eq(I, J) != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn2612(m, b+448, b+80, 88000, 1127312)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+l1)))
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	as = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn758(m, l3, a8, b+64, b+48, b+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba == 0 {
		goto i
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn1531(m, b+544, b+16, 4488, b, 1127384, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
j:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	m.G0 = b + 560
	return
k:
	Fn2501(m, 42, 67560)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 42, 67560)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	Fn2612(m, b+544, b+240, 69488, 1127456)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	if 1 < uint64(e+-1) {
		goto m
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+464))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto e
	}
f:
	bg = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[2]))))
	i = D * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	if uint32(bh) <= uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))) = f + E
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = 72
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(f)>>4)))) = uint8(bj)
	d = f
o:
	bl = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	g = F + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	G = d + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	base.MemoryFill(m, F+G, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(C+d))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(d)
	H = C
p:
	bm = *(*int32)(unsafe.Add(a, uint32(H+l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	Fn100(m, b+496, bm, b+208, b+192)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if bo == 0 {
		goto l
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Fn1531(m, b+544, b+176, 30856, b+160, 1118096, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	Fn1531(m, b+544, b+144, 87808, b+128, 1118168, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aO
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br == 0 {
		goto k
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	Fn1531(m, b+544, b+112, 4488, b+96, 1127528, 1)
	a = m.M
	bs = m.ExcPending
	if bs == 0 {
		goto j
	}
a:
	return
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	Fn2612(m, b+544, b+320, 87856, 1127096)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	Fn2612(m, b+544, b+304, 72712, 1127168)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	Fn2612(m, b+544, b+288, 72712, 1127240)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	K = *(*float64)(unsafe.Add(a, uint32(b)+464))
	L = *(*float64)(unsafe.Add(a, uint32(b)+432))
	s = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if s != 1 {
		goto q
	}
	if h != 1 {
		goto b
	}
	if base.F64_eq(K, L) != 0 {
		goto d
	}
	goto b
h:
	y = base.I32_wrap_i64(l)
	z = base.I32_wrap_i64(n)
	if z&-129 != 67 {
		goto r
	}
	if y&-129 == 67 {
		goto s
	}
r:
	if z != y {
		goto b
	}
	if base.I32_trunc_sat_f64_u(I) == base.I32_trunc_sat_f64_u(J) {
		goto c
	}
	goto b
s:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	a1 = Fn2594(m, b+352, b+336)
	a = m.M
	if a1 == 0 {
		goto b
	}
	goto c
q:
	A = base.I32_wrap_i64(h)
	B = base.I32_wrap_i64(s)
	if B&-129 != 67 {
		goto t
	}
	if A&-129 == 67 {
		goto u
	}
t:
	if B != A {
		goto b
	}
	if base.I32_trunc_sat_f64_u(K) != base.I32_trunc_sat_f64_u(L) {
		goto b
	}
	goto d
u:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	a5 = Fn2594(m, b+272, b+256)
	a = m.M
	if a5 != 0 {
		goto d
	}
	goto b
i:
	Fn2501(m, 42, 67560)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	H = bf
	goto p
m:
	if e == 0 {
		goto f
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	be = Fn2487(m, b+224)
	a = m.M
	if be == 0 {
		goto f
	}
	goto e
n:
	bk = Fn2503(m, E, 72)
	a = m.M
	d = bk
	goto o
}
func Fn137(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, S, k, T, U, V, W, X, h, Y, Z, aa, ab, ac, ad, ae int64
	var e, af, ag, ah, ai, aj, ak, al, r, s, am, an, ao, ap, aq, ar int64
	var as, at, l, au, av, aw, ax, ay, az, aA, n, aB, aC, aD, aE, aF int64
	var aG, aH, aI, t, d, aJ, aK, aL, aM, aN, aO, u, v, aP, aQ, w int64
	var x, o int64
	var aR, b, aS, aT, aU, aV, aW, aX, y, aY, z, aZ, a0, A, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var B, C, D, be, f, E, bf, i, F, G, p, H, I, J, K, L float64
	var bg, N, g, O, P, Q, j, R, q float64
	c = 0
	aR = m.G0
	b = aR - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	if 1 < uint64(k+-1) {
		goto q
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto f
	}
g:
	be = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = be
r:
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = f
	if 1 < uint64(h+-1) {
		goto s
	}
	E = float64(0)
	if base.F64_gt(f, E)|base.F64_lt(f, E) == 1 {
		goto h
	}
	e = h
	i = f
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = i
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	if 1 < uint64(e+-1) {
		goto t
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+464))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto i
	}
c:
	m.G0 = b + 496
	return
f:
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	Fn2612(m, b+480, b+352, 94288, 1171376)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+480))
	X = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*float64)(unsafe.Add(a, uint32(l0))) = D
	f = D
	goto r
q:
	if k == 0 {
		goto g
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	aS = Fn2487(m, b+368)
	a = m.M
	if aS == 0 {
		goto g
	}
	goto f
a:
	return
h:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	Fn2612(m, b+448, b+320, 94288, 1171448)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	Fn1699(m, b+480, b+304)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = ae
	i = bf
	goto b
s:
	if h == 0 {
		e = 0
		i = f
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	aU = Fn2487(m, b+336)
	a = m.M
	if aU == 0 {
		e = h
		i = f
		goto b
	}
	goto h
i:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	y = Fn2593(m, b+272, 30872, 5)
	a = m.M
	if y != 0 {
		goto u
	}
	d = 2
	g = base.F64_convert_i32_u(y)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	if 1 < uint64(d+-1) {
		goto v
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+448))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto d
	}
k:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	u = 2
	bb = Fn2593(m, b+32, 93288, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	Q = base.F64_convert_i32_s(bb)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = Q
	v = u
	j = Q
w:
	R = float64(0)
	if base.F64_gt(j, R)|base.F64_lt(j, R) == 1 {
		o = v
		q = j
		goto l
	}
m:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	Fn2612(m, b+480, b+16, 93144, 1171880)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	bd = Fn2593(m, b, 2608, 4)
	a = m.M
	o = 2
	q = base.F64_convert_i32_s(bd)
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	goto c
t:
	if e == 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	aX = Fn2487(m, b+288)
	a = m.M
	if aX == 0 {
		goto c
	}
	goto i
u:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	Fn2612(m, b+480, b+256, 68448, 1171520)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	z = Fn2593(m, b+240, 86008, 4)
	a = m.M
	if z != 0 {
		A = z
		goto x
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	Fn2612(m, b+432, b+224, 68448, 1171592)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	a0 = Fn2593(m, b+208, 85984, 6)
	a = m.M
	A = a0
x:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	p = base.F64_convert_i32_s(A)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = p
	H = float64(0)
	if base.F64_gt(p, H)|base.F64_lt(p, H) != 0 {
		goto y
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	Fn2612(m, b+416, b+192, 68448, 1171664)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	a2 = Fn2593(m, b+176, 86000, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(a2)
y:
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	if 1 < uint64(l+-1) {
		goto z
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+432))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto e
	}
n:
	n = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	if 1 < uint64(n+-1) {
		goto A
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+416))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto o
	}
p:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	Fn2612(m, b+384, b+96, 68448, 1171808)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	t = 2
	a8 = Fn2593(m, b+80, 85952, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	N = base.F64_convert_i32_s(a8)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = N
	d = t
	g = N
	goto j
e:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	Fn2612(m, b+400, b+144, 68448, 1171736)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	a5 = Fn2593(m, b+128, 86024, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(a5)
	goto n
z:
	if l == 0 {
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	a3 = Fn2487(m, b+160)
	a = m.M
	if a3 != 0 {
		goto n
	}
	goto e
o:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = aE
	g = bg
	goto j
A:
	if n == 0 {
		goto p
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	a6 = Fn2487(m, b+112)
	a = m.M
	if a6 == 0 {
		goto p
	}
	goto o
d:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	if uint64(d+-1) < 2 {
		v = d
		j = g
		goto w
	}
	if d == 0 {
		goto m
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	ba = Fn2487(m, b+48)
	a = m.M
	if ba != 0 {
		o = d
		q = g
		goto l
	}
	goto m
v:
	if d == 0 {
		goto k
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	a9 = Fn2487(m, b+64)
	a = m.M
	if a9 == 0 {
		goto k
	}
	goto d
	goto d
}
func Fn177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, z, an, ao, r, A, ap, aq, ar, as, at, au, av, aw, B, ax int64
	var ay, az, C, aA, aB, aC, aD, aE, aF, aG, aH, aI, D, E, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, F, aR, aS, aT, aU, aV, G, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, H, bb, bc, bd int64
	var be, bf, I, bg, bh, bi, bj, bk, bl, bm int64
	var bn, b, bo, J, K, bp, L, N, s, i, bq, br, bs, bt, f, bu int32
	var O, j, P, bv, t, Q, bw, R, S, u, k, bx, by, bz, bA, l int32
	var bB, bC, n, T, U, V, c, bD, bE, W, bF, bG, bH, v, bI, bJ int32
	var bK, bL, bM, X, Y, Z, bN, aa, ab, ac, bO, bP, bQ, bR, bS, ad int32
	var bT, bU, bV, bW, o, bX, p, ae, bY, bZ, b0, b1, d, b2 int32
	var b3, w, af, b4, b5, ag, b6, b7, b8, g, ah, x, ai, h, aj, y float64
	var ak, al, b9, ca, q, am, cb float64
	e = 0
	bn = m.G0
	b = bn - 624
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if z != 7 {
		goto f
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(b3) == 0 {
		goto c
	}
f:
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	Fn2612(m, b+608, b+432, 82336, 1179152)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+608))
	r = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = w
	A = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	af = *(*float64)(unsafe.Add(a, uint32(l7)))
	if r != 1 {
		goto g
	}
	if A != 1 {
		goto c
	}
	if base.F64_eq(w, af) != 0 {
		goto d
	}
c:
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	b4 = *(*float64)(unsafe.Add(a, uint32(l7)))
	b5 = *(*float64)(unsafe.Add(a, uint32(l5)))
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[2]))))
	s = L * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	if uint32(bq) <= uint32(i) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3]))) = i + N
	br = *(*int32)(unsafe.Add(a, _consts[5]))
	bs = 72
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(i)>>4)))) = uint8(bs)
	f = i
i:
	bu = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	j = O + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	P = f + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	base.MemoryFill(m, O+P, int32(0), int32(32))
	ax = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	Fn2575(m, f, 0, b+64)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f+t))) = 1
	Q = b + 576
	bw = 5
	R = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[2]))))
	u = R * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if uint32(bx) <= uint32(k) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = k + S
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = 7
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(k)>>4)))) = uint8(bz)
	l = k
k:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_convert_i32_u(l)
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	n = bC + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(bw)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bB)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	T = l + 16
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto l
	}
	V = U
m:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = V
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	c = t + base.I32_trunc_sat_f64_u(b6)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = b7
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(av)
	bD = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = b5
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = b4
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(f)
	bE = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bE)
	W = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if W != 0 {
		goto n
	}
	bF = Fn2581(m, 96472)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(bF)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	Fn1456(m, b+608, b+48, 1062656, b+32)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
o:
	v = b + 576
	if B&4294967295 != 7 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(ag) == 0 {
		d = v
		goto b
	}
p:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn154(m, b+608, l1, b+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aG
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ != 7 {
		goto q
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		d = v
		goto b
	}
q:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn42(m, b+608, l1, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = v
b:
	bl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	m.G0 = b + 624
	return
r:
	Fn2501(m, 42, 67560)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if z == 0 {
		goto r
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	E = 4681362620035366912
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	Fn1139(m, b+592, b+384, b+368, -732955387)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if aL == 1 {
		X = b + 592
		goto s
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	Fn1001(m, b+496, b+352)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	X = b + 496
s:
	g = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
u:
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aO == 1 {
		aa = l5
		goto v
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	Fn1001(m, b+480, b+336)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aa = b + 480
v:
	h = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
x:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(ac | Z)
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	Fn1531(m, b+608, b+320, 96424, b+304, 1179728, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	Fn2612(m, b+608, b+288, 96448, 1179800)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+608))
	G = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = G
	*(*float64)(unsafe.Add(a, uint32(l3))) = al
	bQ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bQ != 7 {
		goto e
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(b9) != 0 {
		goto e
	}
	q = float64(0)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = q
	am = float64(0)
	if base.F64_gt(q, am)|base.F64_lt(q, am) != 1 {
		d = l2
		goto b
	}
	if base.I32_wrap_i64(G) != 72 {
		goto z
	}
	bS = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*int32)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(al))+12))
	if bT == bS {
		goto A
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	Fn2612(m, b+576, b+176, 68512, 1179872)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	Fn1682(m, b+608, b+160, b+144, b+128)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		d = l2
		goto b
	}
a:
	return
g:
	J = base.I32_wrap_i64(A)
	K = base.I32_wrap_i64(r)
	if K&-129 != 67 {
		goto B
	}
	if J&-129 == 67 {
		goto C
	}
B:
	if K != J {
		goto c
	}
	if base.I32_trunc_sat_f64_u(w) != base.I32_trunc_sat_f64_u(af) {
		goto c
	}
	goto d
C:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = as
	bp = Fn2594(m, b+416, b+400)
	a = m.M
	if bp != 0 {
		goto d
	}
	goto c
h:
	bt = Fn2503(m, N, 72)
	a = m.M
	f = bt
	goto i
j:
	bA = Fn2503(m, S, 7)
	a = m.M
	l = bA
	goto k
l:
	V = T
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(W)
	goto o
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		Y = 0
		goto D
	}
	ah = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ah)), g)
	if base.F64_lt(x, float64(0)) != 0 {
		goto E
	}
	ai = x
F:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
D:
	Z = Y
	goto u
E:
	ai = base.F64_add(x, ah)
	goto F
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		ab = 0
		goto G
	}
	aj = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aj)), h)
	if base.F64_lt(y, float64(0)) != 0 {
		goto H
	}
	ak = y
I:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
G:
	ac = ab
	goto x
H:
	ak = base.F64_add(y, aj)
	goto I
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	Fn1696(m, b+464, b+272, b+256)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+464))
	q = base.F64_convert_i32_u(base.B2i32(a0 == 1) & base.F64_eq(ca, float64(-1)))
	goto y
z:
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	Fn2612(m, b+608, b+240, 68512, 1470752)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cb
	I = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	bg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	Fn1682(m, b+608, b+224, b+208, b+192)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d = l2
	goto b
A:
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	o = Fn2481(m, bW, 72)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	p = ad + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn2575(m, o, ae, b+112)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(o)
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	Fn1136(m, b+608, b+96, b+80)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d = l2
	goto b
}
func Fn241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, ay, b, az, c, aA, D, aB, E, F, aC, aD, aE, o, G, aF int32
	var p, H, aG, aH, aI, aJ, q, I, aK, aL, aM, r, J, aN, aO, n int32
	var j, aP, g, K, L, aQ, s, t, k, aR, aS, d, N, u, aT, aU int32
	var aV, O, aW, aX, P, l, aY, aZ, e, Q, v, a0, a1, a2, R, a3 int32
	var a4, S, a5, T, U, a6, a7, a8, V, a9, W, X, ba, bb, bc, bd int32
	var be, bf, bg int32
	var f, bh, bi, Y, bj, bk, bl, bm, bn, Z, bo, bp, bq, br, aa, bs int64
	var bt, bu, bv, ab, bw, bx, by, bz, ac, ad, ae, bA, bB, bC, bD, af int64
	var ag, ah, bE, bF, ai, bG, bH, bI, bJ, bK, bL, bM, aj, h, ak, al int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, am, i, an, ao, bW, bX, bY int64
	var bZ, b0, b1, w, b2, b3, b4, b5, ap, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, aq int64
	var ck, cl, x, ar, y, as, z, A, at, B, au, cm, cn, co, cp, cq float64
	var cr, C, cs, ct, av, aw, cu, cv, cw float64
	ax = 0
	f = 0
	ay = m.G0
	b = ay - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	c = az + l1
	aA = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2736)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(c)+2728)) = f
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	if D == ax {
		goto l
	}
	if uint32(l1) < uint32(D) {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	E = int32(uint32(l1) >> 5)
	F = aB + E&134217472 + E&224
	bh = *(*int64)(unsafe.Add(a, uint32(F)))
	bi = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if bh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bi^-1) == 0 {
		goto l
	}
u:
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(l1)>>9)))) = uint8(aD)
l:
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	ck = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ck
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2832)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	cl = *(*float64)(unsafe.Add(a, uint32(c)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cl
	if Y == 0 {
		goto v
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	Fn1531(m, b+448, b+336, 67832, b+320, 1464272, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+2440))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2448)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = x
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Z != 1 {
		goto w
	}
	if o != 1 {
		goto b
	}
	if base.F64_ne(ar, x) != 0 {
		goto b
	}
c:
	Fn231(m, l3, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = 4613937818241073152
m:
	cv = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = cv
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(ap)
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto i
	}
	a8 = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	if V == a8 {
		goto i
	}
	if uint32(l1) < uint32(V) {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[11]))
	W = int32(uint32(l1) >> 5)
	X = a9 + W&134217472 + W&224
	b6 = *(*int64)(unsafe.Add(a, uint32(X)))
	b7 = *(*int64)(unsafe.Add(a, uint32(X)+16))
	if b6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b7^-1) == 0 {
		goto i
	}
x:
	ba = *(*int32)(unsafe.Add(a, _consts[10]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(l1)>>9)))) = uint8(bb)
i:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	if bc != 7 {
		goto n
	}
	cw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if base.I32_trunc_sat_f64_u(cw) != 0 {
		goto n
	}
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = 4607182418800017408
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	Fn2612(m, b+432, b+64, 69792, 1464416)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	Fn227(m, b+416, l1, b+48, b+32)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cj
	Fn235(m, b+496, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
n:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = b + 512
	return
d:
	z = base.F64_convert_i32_u(l1)
	A = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = A
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ab != 1 {
		goto y
	}
	if q != 1 {
		goto e
	}
	if base.F64_ne(at, A) != 0 {
		goto e
	}
o:
	Fn231(m, l3, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = z
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(aM)
	ac = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ac
	goto m
v:
	Fn2501(m, 42, 67560)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	y = *(*float64)(unsafe.Add(a, uint32(c)+2456))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2464)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = y
	as = *(*float64)(unsafe.Add(a, uint32(l3)))
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aa != 1 {
		goto z
	}
	if p != 1 {
		goto d
	}
	if base.F64_ne(as, y) != 0 {
		goto d
	}
	goto c
w:
	G = base.I32_wrap_i64(Z)
	if G&-129 != 67 {
		goto A
	}
	if o&127 == 67 {
		goto B
	}
A:
	if G != o {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ar) != base.I32_trunc_sat_f64_u(x) {
		goto b
	}
	goto c
B:
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	aF = Fn2594(m, b+304, b+288)
	a = m.M
	if aF != 0 {
		goto c
	}
	goto b
z:
	H = base.I32_wrap_i64(aa)
	if H&-129 != 67 {
		goto C
	}
	if p&127 == 67 {
		goto D
	}
C:
	if H != p {
		goto d
	}
	if base.I32_trunc_sat_f64_u(as) == base.I32_trunc_sat_f64_u(y) {
		goto c
	}
	goto d
D:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bv
	aG = Fn2594(m, b+272, b+256)
	a = m.M
	if aG == 0 {
		goto d
	}
	goto c
e:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = z
	ad = 37
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ad
	B = *(*float64)(unsafe.Add(a, uint32(c)+3432))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3440)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = B
	au = *(*float64)(unsafe.Add(a, uint32(l3)))
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ae != 1 {
		goto E
	}
	if r != 1 {
		goto f
	}
	if base.F64_ne(au, B) != 0 {
		goto f
	}
p:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(aO)
	af = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
q:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b5
	goto m
y:
	I = base.I32_wrap_i64(ab)
	if I&-129 != 67 {
		goto F
	}
	if q&127 == 67 {
		goto G
	}
F:
	if I != q {
		goto e
	}
	if base.I32_trunc_sat_f64_u(at) == base.I32_trunc_sat_f64_u(A) {
		goto o
	}
	goto e
G:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	aK = Fn2594(m, b+240, b+224)
	a = m.M
	if aK == 0 {
		goto e
	}
	goto o
f:
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bF
	n = b + 176
	j = b + 160
	aP = m.G0
	g = aP - 32
	m.G0 = g
	ai = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if ai != 1 {
		goto H
	}
	bG = *(*int64)(unsafe.Add(a, uint32(j)+8))
	cm = *(*float64)(unsafe.Add(a, uint32(n)))
	cn = *(*float64)(unsafe.Add(a, uint32(j)))
	s = base.B2i32(bG == 1) & base.F64_eq(cm, cn)
j:
	m.G0 = g + 32
	if s != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t != 33 {
		goto I
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	k = b + 368
	aR = 0
	aS = m.G0
	d = aS - 48
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = *(*float64)(unsafe.Add(a, uint32(b+144)))
	u = N + base.I32_trunc_sat_f64_u(cq)
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if aT == aR {
		goto J
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aU != 0 {
		goto K
	}
J:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
g:
	al = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al
	bN = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bN
	O = base.I32_wrap_i64(al)
	if O == 33 {
		goto L
	}
	if O != 6 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665034322607079424
r:
	m.G0 = d + 48
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	aW = Fn2593(m, b+128, 7576, 6)
	a = m.M
	C = base.F64_convert_i32_s(aW)
N:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = C
	if base.F64_eq(C, float64(0)) != 0 {
		goto k
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	Fn2612(m, b+400, b+112, 31232, 1464344)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if P != 33 {
		goto O
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	l = b + 352
	aY = 0
	aZ = m.G0
	e = aZ - 48
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	cs = *(*float64)(unsafe.Add(a, uint32(b+96)))
	v = Q + base.I32_trunc_sat_f64_u(cs)
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a0 == aY {
		goto P
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if a1 != 0 {
		goto Q
	}
P:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = am
h:
	ao = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ao
	bW = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bW
	R = base.I32_wrap_i64(ao)
	if R == 33 {
		goto R
	}
	if R != 6 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665034322607079424
s:
	m.G0 = e + 48
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	a3 = Fn2593(m, b+80, 7560, 8)
	a = m.M
	aw = base.F64_convert_i32_s(a3)
T:
	if base.F64_eq(aw, float64(0)) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4618441417868443648
U:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b1
	cu = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto q
	}
	a4 = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	if S == a4 {
		goto t
	}
	if uint32(l1) < uint32(S) {
		goto V
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[11]))
	T = int32(uint32(l1) >> 5)
	U = a5 + T&134217472 + T&224
	b2 = *(*int64)(unsafe.Add(a, uint32(U)))
	b3 = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if b2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b3^-1) == 0 {
		goto t
	}
V:
	a6 = *(*int32)(unsafe.Add(a, _consts[10]))
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(l1)>>9)))) = uint8(a7)
t:
	goto q
E:
	J = base.I32_wrap_i64(ae)
	if J&-129 != 67 {
		goto W
	}
	if r&127 == 67 {
		goto X
	}
W:
	if J != r {
		goto f
	}
	if base.I32_trunc_sat_f64_u(au) == base.I32_trunc_sat_f64_u(B) {
		goto p
	}
	goto f
X:
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	aN = Fn2594(m, b+208, b+192)
	a = m.M
	if aN == 0 {
		goto f
	}
	goto p
k:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
	goto U
H:
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = base.I32_wrap_i64(ai)
	if L&-129 != 67 {
		goto Y
	}
	if K&-129 == 67 {
		bH = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = bH
		bI = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = bI
		bJ = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(g))) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = bK
		aQ = Fn2594(m, g+16, g)
		a = m.M
		s = aQ
		goto j
	}
Y:
	if L != K {
		s = 0
		goto j
	}
	co = *(*float64)(unsafe.Add(a, uint32(n)))
	cp = *(*float64)(unsafe.Add(a, uint32(j)))
	s = base.B2i32(base.I32_trunc_sat_f64_u(co) == base.I32_trunc_sat_f64_u(cp))
	goto j
I:
	C = base.F64_convert_i32_u(base.B2i32(2 < uint32(t&-5)) & base.B2i32(t&-129 != 67))
	goto N
K:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(N+aV)))
	if h == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ak
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
		goto g
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto g
	}
	if h&4398046511104 != 0 {
		Fn2482(m, d+32, h)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
M:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665051914793123840
	goto r
L:
	bO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bP
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	cr = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cr))
	goto r
O:
	if P == 6 {
		goto Z
	}
	av = float64(0)
aa:
	aw = av
	goto T
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(Q+a2)))
	if i == 0 {
		an = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = an
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = an
		goto h
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
		goto h
	}
	if i&4398046511104 != 0 {
		Fn2482(m, e+32, i)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
S:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665051914793123840
	goto s
R:
	bX = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bY
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	ct = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ct))
	goto s
Z:
	av = float64(1)
	goto aa
}
func Fn485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, ao, b, A, B, C, D, E, F, ap, l, h, i, p, q, G int32
	var r, aq, H, ar, I, J, as, at, au, K, L, av, aw, N, s, t int32
	var n, O, ax, ay, P, az, Q, aA, R, S, e, c, T, f, d, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, o, U, aL, V, aM, W, X int32
	var aN, aO, aP, aQ, aR, u, v, w, aS, Y, Z, x, aa, ab, aT, y int32
	var aU, aV, aW, aX, aY int32
	var ac, z, aZ, g, a0, ad, ae, a1, a2, a3, af, a4, a5, a6 float64
	var j, ag, a7, a8, ah, a9, ba, ai, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var aj, ak, bz, bA, bB, bC, bD, bE, bF, al, bG, bH, bI, bJ, bK, am int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, an, bU, bV int64
	_, _, _, _ = aw, ax, aG, aJ
	k = 0
	ao = m.G0
	b = ao - 496
	m.G0 = b
	A = -1
	B = k
	C = k
	D = k
	E = k
	F = k
	ac = float64(0)
k:
	if A == 1 {
		e = B
		c = C
		T = D
		f = E
		d = F
		g = ac
		goto e
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ap
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	ag = 37
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(i)
	p = l + i
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+288)))
	z = *(*float64)(unsafe.Add(a, uint32(p)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+440)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	aZ = *(*float64)(unsafe.Add(a, uint32(h)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*uint8)(unsafe.Add(a, uint32(p)+288)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(p)+280)) = aZ
	r = b + 456
	if uint32(G) < 3 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+471)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = l
	aq = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	if H == aq {
		goto c
	}
	if uint32(i) < uint32(H) {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	I = int32(uint32(i) >> 5)
	J = ar + I&134217472 + I&224
	a7 = *(*int64)(unsafe.Add(a, uint32(J)))
	a8 = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if a7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(a8^-1) == 0 {
		goto c
	}
l:
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(i)>>9)))) = uint8(at)
c:
	au = 0
	K = *(*int32)(unsafe.Add(a, _consts[18]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = L
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = au
	av = *(*int32)(unsafe.Add(a, _consts[19]))
	if K < av {
		Q = L
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+471)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = l
	aw = 0
	N = *(*int32)(unsafe.Add(a, _consts[18]))
	s = *(*int32)(unsafe.Add(a, _consts[19]))
	if N <= s {
		O = s
		goto m
	}
	t = s
n:
	if t != 0 {
		goto o
	}
	n = 8
p:
	if n < N {
		t = n
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = n
	O = n
m:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[20]))
	P = Fn906(m, ay, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = P
	if P != 0 {
		goto q
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 496
	return
r:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto b
s:
	if am == 0 {
		goto t
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	goto b
a:
	aS = int32(m.ExcTag)
	bR = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aS == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
e:
	if T != 0 {
		goto w
	}
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a0
	if ah != 6 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+471)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	Fn1507(m, b+360, b+192)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if 1 < uint64(ai+-1) {
		goto y
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+360))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto g
	}
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+471)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	bz = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	Fn1565(m, b+328, b+80, b+64, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+328))
	af = a3
	al = bF
z:
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+440)) = af
A:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aK + -1
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+408)) = a4
	bG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 2
B:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	U = e + o
	*(*uint8)(unsafe.Add(a, uint32(U)+288)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(U)+280)) = g
	if uint32(d&255) < 3 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+471)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	aL = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	if V == aL {
		goto d
	}
	if uint32(o) < uint32(V) {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	W = int32(uint32(o) >> 5)
	X = aM + W&134217472 + W&224
	bH = *(*int64)(unsafe.Add(a, uint32(X)))
	bI = *(*int64)(unsafe.Add(a, uint32(X)+16))
	if bH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(bI^-1) == 0 {
		goto d
	}
C:
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(o)>>9)))) = uint8(aO)
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if aP != 1 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+471)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	Fn2499(m, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = *(*int32)(unsafe.Add(a, _consts[20]))
	R = aA + Q*164 + -164
	S = b + 292
	if S == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	e = l
	c = h
	T = 0
	f = r
	d = q
	g = z
	goto e
q:
	az = *(*int32)(unsafe.Add(a, _consts[18]))
	Q = az
	goto f
o:
	n = t << 1
	goto p
E:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aH + -1
	aj = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 1
	goto B
x:
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+471)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	bo = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	Fn2612(m, b+376, b+272, 7544, 1467728)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+471)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	bq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bx
	Fn1689(m, b+312, b+256, b+240, b+224, b+208)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+440)) = a2
	by = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	goto A
g:
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+471)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	bd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	Fn2612(m, b+392, b+160, 7544, 1094264)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+471)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	Fn1689(m, b+344, b+144, b+128, b+112, b+96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+352))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+344))
	af = a1
	al = bn
	goto z
y:
	if ai == 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+471)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	bb = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	aB = Fn2487(m, b+176)
	a = m.M
	if aB == 0 {
		goto h
	}
	goto g
D:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+428))
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aR != 2 {
		goto s
	}
	if am == 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+471)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	bL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	u = b + 32
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto i
	}
	if v&2147483519 == 67 {
		goto i
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a5) != 0) != 0 {
		w = u
		goto F
	}
i:
	w = b + 16
F:
	bP = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto b
u:
	Y = int32(bR)
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	x = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = b + 292
	ab = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ab == 0 {
		goto j
	}
	if aa == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if aT == aa {
		goto G
	}
	y = 0
H:
	if y != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(b)+492))
		aV = *(*int32)(unsafe.Add(a, uint32(b)+488))
		aW = *(*int32)(unsafe.Add(a, uint32(b)+484))
		a6 = *(*float64)(unsafe.Add(a, uint32(b)+472))
		aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+471)))
		A = y
		B = aU
		C = aV
		D = Z
		E = aW
		F = aX
		ac = a6
		goto k
	}
	Fn20(m, x, Z)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	y = ab
	goto H
t:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto b
}
func Fn565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, X, o, Y, Z, aa, ab, ac, ad, ae, af, ag, p, ah, ai, q int64
	var aj, h, i, ak, al, am, an, ao, ap, aq, ar, as, at, au, r, s int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, t int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, u, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, v int64
	var a6, b, a7, a8, a9, ba, w, x, j, bb, k, y, bc, bd, be, bf int32
	var bg, bh, z, bi, A, bj, bk, B, bl, bm, bn, C, bo, bp, bq, D int32
	var E, br, F, G, l, e, bs, bt, bu, bv, f, bw, bx, g, H, I int32
	var J, c, by, K, bz, bA, bB, bC, bD, L, bE, bF, bG, bH int32
	var N, O, bI, P, bJ, Q, n, bK, R, S, T, bL, U, bM, V, bN float64
	var W, bO, bP float64
	d = 0
	a6 = m.G0
	b = a6 - 592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if X&4294967167 != 67 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(o+-1) {
		goto g
	}
	N = *(*float64)(unsafe.Add(a, uint32(l5)))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto c
	}
d:
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	L = bD + l1
	bP = *(*float64)(unsafe.Add(a, uint32(L)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bP
	u = int64(*(*uint8)(unsafe.Add(a, uint32(L)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	Fn2612(m, b+560, b+64, 72408, 1100888)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	Fn2612(m, b+528, b+48, 72296, 1100960)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn1682(m, b+544, b+32, b+16, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bH == 0 {
		goto h
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
i:
	m.G0 = b + 592
	return
c:
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	Fn2612(m, b+544, b+416, 72896, 1099952)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	bI = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bI
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	Fn2612(m, b+560, b+400, 72824, 1100024)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	P = float64(0)
	p = *(*int64)(unsafe.Add(a, uint32(b)+568))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ba = Fn2593(m, b+384, 72904, 4)
	a = m.M
	if ba == 0 {
		goto j
	}
	n = P
	j = 195
e:
	bb = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	y = k + l1
	bK = *(*float64)(unsafe.Add(a, uint32(y)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bK
	q = int64(*(*uint8)(unsafe.Add(a, uint32(y)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	aj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	Fn2612(m, b+512, b+352, 72408, 1100096)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	Fn2612(m, b+528, b+336, 72296, 1100168)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	Fn2612(m, b+464, b+320, 72896, 1100240)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if ao&4294967167 != 67 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	Fn2612(m, b+496, b+304, 72896, 1100312)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	bg = Fn2593(m, b+288, 73024, 6)
	a = m.M
	if bg != 0 {
		goto f
	}
	at = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	Fn2612(m, b+464, b+272, 72896, 1100384)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	R = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = R
	z = base.I32_wrap_i64(r)
	S = R
k:
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	Fn2612(m, b+464, b+256, 72912, 1100456)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	T = float64(0)
	A = 0
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if ax&4294967167 != 67 {
		B = A
		U = T
		goto l
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	Fn2612(m, b+464, b+240, 72912, 1100528)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+464))
	B = bk
	U = bL
l:
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	Fn2612(m, b+464, b+224, 73040, 1100600)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aC&4294967167 != 67 {
		C = A
		V = T
		goto m
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	Fn2612(m, b+464, b+208, 73040, 1100672)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+464))
	C = bn
	V = bM
m:
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	Fn2612(m, b+464, b+192, 72928, 1100744)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aH&4294967167 == 67 {
		goto n
	}
	D = 0
	W = float64(0)
o:
	E = b + 480
	br = 5
	F = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[2]))))
	l = F * 12
	e = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	if uint32(bs) <= uint32(e) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3]))) = e + G
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	bu = 7
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(e)>>4)))) = uint8(bu)
	f = e
q:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(f)
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	g = bx + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(br)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	H = f + 16
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto r
	}
	J = I
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	bO = *(*float64)(unsafe.Add(a, uint32(b)+480))
	c = k + base.I32_trunc_sat_f64_u(bO)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = S
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = U
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = V
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = W
	by = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(by)
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	if K != 0 {
		goto t
	}
	bz = Fn2581(m, 73376)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(bz)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	Fn1456(m, b+464, b+160, 1055384, b+144)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
u:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn1689(m, b+464, b+128, b+112, b+96, b+80)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
g:
	if o == 0 {
		goto d
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	a7 = Fn2487(m, b+432)
	a = m.M
	if a7 == 0 {
		goto d
	}
	goto c
a:
	return
j:
	if p&4294967167 != 67 {
		n = P
		j = 0
		goto e
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	w = Fn2593(m, b+368, 72840, 15)
	a = m.M
	if w != 0 {
		goto v
	}
	x = -61
w:
	if w != 0 {
		goto x
	}
	Q = float64(0)
y:
	n = Q
	j = x
	goto e
v:
	x = base.I32_wrap_i64(p)
	goto w
x:
	Q = bJ
	goto y
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	z = bb
	S = float64(0)
	goto k
n:
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aJ
	Fn2612(m, b+464, b+176, 72928, 1100816)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	bN = *(*float64)(unsafe.Add(a, uint32(b)+464))
	D = bq
	W = bN
	goto o
p:
	bv = Fn2503(m, G, 7)
	a = m.M
	f = bv
	goto q
r:
	J = H
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(K)
	goto u
h:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto i
}
func Fn605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, l, n, N, O, P, i, Q, R, S, T, U, V, o, p, W int64
	var X, Y, Z, aa, ab, ac, ad, q, r, ae, af, s, t, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, j, u, aw int64
	var ax, v, ay, az, aA, aB, aC, w, aD, aE, aF, x, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, y, z, aO, aP, aQ, aR, A, B, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, C, D, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, E int64
	var bc, b, bd, F, G, f, k, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var g, e, bn, d, H, I, bo, h, bp, J, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, K, L float64
	c = 0
	bc = m.G0
	b = bc - 912
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	n = 4681155362093531136
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = n
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n
	Fn1696(m, b+800, b+624, b+608)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+808))
	bD = *(*float64)(unsafe.Add(a, uint32(b)+800))
	F = base.B2i32(P == 1) & base.F64_eq(bD, float64(0))
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if i == 0 {
		goto c
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = base.I32_trunc_sat_f64_u(bE)
	if i != 7 {
		goto h
	}
	if G == 0 {
		goto c
	}
h:
	f = base.I32_wrap_i64(i)
	if f == 2 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	k = 0
	be = Fn2593(m, b+592, k, k)
	a = m.M
	if be == k {
		goto i
	}
c:
	if F == 0 {
		goto j
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	Fn2612(m, b+880, b+64, 93416, 1155032)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = p
	W = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn1689(m, b+768, b+48, b+32, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 912
	return
a:
	return
d:
	C = 4681159210384228352
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	Fn1168(m, b+848, b+320, b+304)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	bb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	Fn1685(m, b+896, b+288, b+272, b+256)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
k:
	Fn2501(m, 42, 67560)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 42, 67560)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if F == 0 {
		goto m
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	Fn2612(m, b+880, b+240, 93416, 1155176)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	Fn1689(m, b+768, b+224, b+208, b+192, b+176)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
j:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	bh = Fn2593(m, b+160, 93432, 5)
	a = m.M
	if bh == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bi == 0 {
		goto l
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = r
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	Fn1531(m, b+880, b+144, 93448, b+128, 1155104, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
n:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Fn1685(m, b+896, b+112, b+96, b+80)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
m:
	if f != 1 {
		goto e
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	g = b + 576
	e = b + 560
	bn = m.G0
	d = bn - 32
	m.G0 = d
	v = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if v != j {
		goto o
	}
	ay = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bF = *(*float64)(unsafe.Add(a, uint32(g)))
	bG = *(*float64)(unsafe.Add(a, uint32(e)))
	h = base.B2i32(ay == 1) & base.F64_eq(bF, bG)
f:
	m.G0 = d + 32
	if h != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	J = bp + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(J)+960)))
	bJ = *(*float64)(unsafe.Add(a, uint32(J)+952))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	aD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aF
	Fn1686(m, b+688, b+544, b+528)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(x+-1) {
		goto p
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+688))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto d
	}
e:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
	bs = Fn2593(m, b+496, 93432, 5)
	a = m.M
	if bs == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bt == 0 {
		goto k
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	Fn1531(m, b+864, b+480, 93448, b+464, 1155248, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
o:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = base.I32_wrap_i64(v)
	if I&-129 != 67 {
		goto r
	}
	if H&-129 == 67 {
		az = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = az
		aA = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA
		aB = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(d))) = aB
		aC = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = aC
		bo = Fn2594(m, d+16, d)
		a = m.M
		h = bo
		goto f
	}
r:
	if I != H {
		h = 0
		goto f
	}
	bH = *(*float64)(unsafe.Add(a, uint32(g)))
	bI = *(*float64)(unsafe.Add(a, uint32(e)))
	h = base.B2i32(base.I32_trunc_sat_f64_u(bH) == base.I32_trunc_sat_f64_u(bI))
	goto f
p:
	if x == 0 {
		goto d
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aH
	br = Fn2487(m, b+512)
	a = m.M
	if br == 0 {
		goto d
	}
	goto e
q:
	if f < 6 {
		goto g
	}
	if base.B2i32(G == 0)&base.B2i32(f == 7) != 0 {
		goto g
	}
	if f|128 == 195 {
		goto g
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = y
	z = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = z
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	Fn1127(m, b+848, b+448, b+432)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
s:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	aS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	Fn1168(m, b+832, b+416, b+400)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	Fn1703(m, b+816, b+384)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	Fn1685(m, b+880, b+368, b+352, b+336)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aR
	goto s
}
func Fn646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, A, B, ak, al, C, am, an, ao, D, ap, aq, ar, E, as, u int64
	var F, j, G, at, au, av, aw, ax, H, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, I, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, J, K, aW, aX, aY, aZ, a0, a1, a2, a3, L, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, N int64
	var bf, b, d, f, bg, bh, O, P, Q, bi, bj, R, bk, S, T, v int32
	var k, bl, bm, bn, bo, l, bp, bq, n, U, V, W, e, br, X, bs int32
	var bt, bu, bv, Y, Z, w, o, bw, bx, by, bz, g, bA, aa, p, ab int32
	var bB, bC, bD, bE, ac, ad, ae, x, q, bF, bG, bH, bI, h, bJ, af int32
	var r, ag, bK, bL, bM, bN, bO, bP, bQ, s, bR, t, ah, bS, bT, bU int32
	var bV, bW, bX, bY, bZ int32
	var b0, i, ai, y, aj, b1, b2, b3, b4, z float64
	c = 0
	bf = m.G0
	b = bf - 672
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = d + l1
	b0 = *(*float64)(unsafe.Add(a, uint32(f)+2728))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b0
	if A == c {
		goto e
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	ak = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	C = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	Fn1139(m, b+576, b+432, b+416, -1554927784)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if am == 1 {
		O = b + 576
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ao
	Fn1001(m, b+656, b+400)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	O = b + 656
f:
	i = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
h:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(Q | 4)
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	Fn1531(m, b+608, b+384, 32800, b+368, 1279088, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	E = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2736)))
	b1 = *(*float64)(unsafe.Add(a, uint32(f)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	Fn2612(m, b+656, b+352, 87960, 1279160)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	F = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	if base.I32_wrap_i64(u) != 7 {
		goto c
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(b2) != 0 {
		goto c
	}
	R = b + 464
	bk = 4
	S = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[2]))))
	v = S * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if uint32(bl) <= uint32(k) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))) = k + T
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	bn = 7
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(k)>>4)))) = uint8(bn)
	l = k
j:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_convert_i32_u(l)
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	n = bq + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(bk)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bp)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	U = l + 16
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto k
	}
	W = V
l:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = W
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	e = d + base.I32_trunc_sat_f64_u(b3)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 117901063
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = j
	br = 4
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(br)
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if X != 0 {
		goto m
	}
	bs = Fn2581(m, 89040)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(bs)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn1456(m, b+640, b+96, 1058840, b+80)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
n:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ax
	H = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	b4 = *(*float64)(unsafe.Add(a, uint32(f)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b4
	if H == 0 {
		goto o
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn1531(m, b+656, b+64, 87960, b+48, 1279232, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aF
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[2]))))
	w = Y * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if uint32(bw) <= uint32(o) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))) = o + Z
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	by = 72
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(o)>>4)))) = uint8(by)
	g = o
q:
	bA = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	p = aa + g
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	ab = g + 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	base.MemoryFill(m, aa+ab, int32(0), int32(32))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn2575(m, g, 0, b+32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+g))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(g)
	bC = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if bC == 0 {
		goto r
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn1531(m, b+544, b+16, 88992, b, 1279304, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 672
	return
s:
	Fn2501(m, 42, 67560)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2501(m, 42, 67560)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2501(m, 42, 67560)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 67560)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		P = 0
		goto t
	}
	ai = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ai)), i)
	if base.F64_lt(y, float64(0)) != 0 {
		goto u
	}
	aj = y
v:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aj))
t:
	Q = P
	goto h
u:
	aj = base.F64_add(y, ai)
	goto v
c:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	Fn2612(m, b+656, b+336, 88992, 1279376)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = I
	z = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = z
	ac = base.I32_wrap_i64(I)
	if ac == 72 {
		goto w
	}
	if ac != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		goto d
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aP
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[2]))))
	x = ad * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(bF) <= uint32(q) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = q + ae
	bG = *(*int32)(unsafe.Add(a, _consts[5]))
	bH = 72
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(q)>>4)))) = uint8(bH)
	h = q
y:
	bJ = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	r = af + h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	ag = h + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, af+ag, int32(0), int32(32))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	Fn2575(m, h, 0, b+208)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+h))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(h)
	bL = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if bL == 0 {
		goto s
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	Fn1531(m, b+656, b+192, 88992, b+176, 1279448, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
i:
	bo = Fn2503(m, T, 7)
	a = m.M
	l = bo
	goto j
k:
	W = U
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(X)
	goto n
p:
	bz = Fn2503(m, Z, 72)
	a = m.M
	g = bz
	goto q
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	Fn2612(m, b+512, b+160, 68512, 1476872)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = be
	Fn1682(m, b+624, b+144, b+128, b+112)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
w:
	bN = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(z))+12))
	if bN == 0 {
		goto z
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	Fn2612(m, b+560, b+320, 68512, 1279520)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	Fn1682(m, b+656, b+304, b+288, b+272)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
x:
	bI = Fn2503(m, ae, 72)
	a = m.M
	h = bI
	goto y
z:
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	s = Fn2481(m, bQ, 72)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	t = d + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	Fn2575(m, s, ah, b+256)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(s)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	Fn1136(m, b+656, b+240, b+224)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn679(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b4, b, ah, v, b5, b6, O, w, b7, c, aS, aT, b8, ai, P, x int32
	var b9, d, aU, aV, ca, aj, Q, y, cb, e, aW, aX, cc, ak, R, z int32
	var cd, f, aY, aZ, ce, al, S, A, cf, g, a0, a1, cg, am, T, B int32
	var ch, h, a2, a3, ci, an, U, C, cj, i, a4, a5, ck, ao, V, D int32
	var cl, j, a6, a7, cm, ap, W, E, cn, k, a8, a9, co, aq, X, F int32
	var cp, l, ba, bb, cq, ar, Y, G, cr, n, bc, bd, cs, as, Z, H int32
	var ct, o, be, bf, cu, at, aa, I, cv, p, bg, bh, cw, au, ab, J int32
	var cx, q, bi, bj, cy, av, ac, K, cz, r, bk, bl, cA, aw, ad, L int32
	var cB, s, bm, bn, cC, ax, ae, bo, N, cD, t, bp, bq, cE, ay, af int32
	var cF, u, br, bs, cG, az int32
	var ag, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV float64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db float64
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr float64
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH float64
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ float64
	var bt, aA, bu, dR, dS, bv, dT, dU, dV, dW, dX, aB, bw, dY, dZ, bx int64
	var d0, d1, d2, d3, d4, aC, by, d5, d6, bz, d7, d8, d9, ea, eb, aD int64
	var bA, ec, ed, bB, ee, ef, eg, eh, ei, aE, bC, ej, ek, bD, el, em int64
	var en, eo, ep, aF, bE, eq, er, bF, es, et, eu, ev, ew, aG, bG, ex int64
	var ey, bH, ez, eA, eB, eC, eD, aH, bI, eE, eF, bJ, eG, eH, eI, eJ int64
	var eK, aI, bK, eL, eM, bL, eN, eO, eP, eQ, eR, aJ, bM, eS, eT, bN int64
	var eU, eV, eW, eX, eY, aK, bO, eZ, e0, bP, e1, e2, e3, e4, e5, aL int64
	var bQ, e6, e7, bR, e8, e9, fa, fb, fc, aM, bS, fd, fe, bT, ff, fg int64
	var fh, fi, fj, aN, bU, fk, fl, bV, fm, fn, fo, fp, fq, aO, bW, fr int64
	var fs, bX, ft, fu, fv, fw, fx, aP, bY, fy, fz, bZ, fA, fB, fC, fD int64
	var fE, aQ, b0, fF, fG, b1, fH, fI, fJ, fK, fL, aR, b2, fM, fN, b3 int64
	var fO, fP, fQ, fR, fS, fT, fU int64
	_, _ = b5, b6
	b4 = m.G0
	b = b4 - 864
	m.G0 = b
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt != 1 {
		goto y
	}
	if base.F64_eq(ag, float64(2)) != 0 {
		goto v
	}
	if base.F64_eq(ag, float64(8)) != 0 {
		goto w
	}
	if base.F64_eq(ag, float64(32)) != 0 {
		goto x
	}
	if base.F64_ne(ag, float64(256)) != 0 {
		goto c
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4638707616191610880
b:
	fT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fU
	m.G0 = b + 864
	return
z:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4625196817309499392
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4616189618054758400
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4607182418800017408
	goto b
c:
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	bu = 4647714815446351872
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bu
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aA
	O = b + 560
	w = b + 544
	b7 = m.G0
	c = b7 - 32
	m.G0 = c
	bv = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if bv != aA {
		goto A
	}
	dT = *(*int64)(unsafe.Add(a, uint32(w)+8))
	cH = *(*float64)(unsafe.Add(a, uint32(O)))
	cI = *(*float64)(unsafe.Add(a, uint32(w)))
	ai = base.B2i32(dT == 1) & base.F64_eq(cH, cI)
d:
	m.G0 = c + 32
	if ai != 0 {
		goto a
	}
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aB
	bw = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bw
	dY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	P = b + 528
	x = b + 512
	b9 = m.G0
	d = b9 - 32
	m.G0 = d
	bx = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if bx != aB {
		goto B
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	cL = *(*float64)(unsafe.Add(a, uint32(P)))
	cM = *(*float64)(unsafe.Add(a, uint32(x)))
	aj = base.B2i32(d0 == 1) & base.F64_eq(cL, cM)
e:
	m.G0 = d + 32
	if aj != 0 {
		goto a
	}
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aC
	by = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = by
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	Q = b + 496
	y = b + 480
	cb = m.G0
	e = cb - 32
	m.G0 = e
	bz = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if bz != aC {
		goto C
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	cP = *(*float64)(unsafe.Add(a, uint32(Q)))
	cQ = *(*float64)(unsafe.Add(a, uint32(y)))
	ak = base.B2i32(d7 == 1) & base.F64_eq(cP, cQ)
f:
	m.G0 = e + 32
	if ak != 0 {
		goto a
	}
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	bA = 4661225614328463360
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	R = b + 464
	z = b + 448
	cd = m.G0
	f = cd - 32
	m.G0 = f
	bB = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if bB != aD {
		goto D
	}
	ee = *(*int64)(unsafe.Add(a, uint32(z)+8))
	cT = *(*float64)(unsafe.Add(a, uint32(R)))
	cU = *(*float64)(unsafe.Add(a, uint32(z)))
	al = base.B2i32(ee == 1) & base.F64_eq(cT, cU)
g:
	m.G0 = f + 32
	if al != 0 {
		goto a
	}
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aE
	bC = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bC
	ej = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	S = b + 432
	A = b + 416
	cf = m.G0
	g = cf - 32
	m.G0 = g
	bD = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if bD != aE {
		goto E
	}
	el = *(*int64)(unsafe.Add(a, uint32(A)+8))
	cX = *(*float64)(unsafe.Add(a, uint32(S)))
	cY = *(*float64)(unsafe.Add(a, uint32(A)))
	am = base.B2i32(el == 1) & base.F64_eq(cX, cY)
h:
	m.G0 = g + 32
	if am != 0 {
		goto a
	}
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aF
	bE = 4670232813583204352
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bE
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	T = b + 400
	B = b + 384
	ch = m.G0
	h = ch - 32
	m.G0 = h
	bF = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if bF != aF {
		goto F
	}
	es = *(*int64)(unsafe.Add(a, uint32(B)+8))
	c1 = *(*float64)(unsafe.Add(a, uint32(T)))
	c2 = *(*float64)(unsafe.Add(a, uint32(B)))
	an = base.B2i32(es == 1) & base.F64_eq(c1, c2)
i:
	m.G0 = h + 32
	if an != 0 {
		goto a
	}
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aG
	bG = 4674736413210574848
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bG
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	U = b + 368
	C = b + 352
	cj = m.G0
	i = cj - 32
	m.G0 = i
	bH = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if bH != aG {
		goto G
	}
	ez = *(*int64)(unsafe.Add(a, uint32(C)+8))
	c5 = *(*float64)(unsafe.Add(a, uint32(U)))
	c6 = *(*float64)(unsafe.Add(a, uint32(C)))
	ao = base.B2i32(ez == 1) & base.F64_eq(c5, c6)
j:
	m.G0 = i + 32
	if ao != 0 {
		goto a
	}
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aH
	bI = 4679240012837945344
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bI
	eE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	V = b + 336
	D = b + 320
	cl = m.G0
	j = cl - 32
	m.G0 = j
	bJ = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if bJ != aH {
		goto H
	}
	eG = *(*int64)(unsafe.Add(a, uint32(D)+8))
	c9 = *(*float64)(unsafe.Add(a, uint32(V)))
	da = *(*float64)(unsafe.Add(a, uint32(D)))
	ap = base.B2i32(eG == 1) & base.F64_eq(c9, da)
k:
	m.G0 = j + 32
	if ap != 0 {
		goto a
	}
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aI
	bK = 4683743612465315840
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bK
	eL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	W = b + 304
	E = b + 288
	cn = m.G0
	k = cn - 32
	m.G0 = k
	bL = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if bL != aI {
		goto I
	}
	eN = *(*int64)(unsafe.Add(a, uint32(E)+8))
	dd = *(*float64)(unsafe.Add(a, uint32(W)))
	de = *(*float64)(unsafe.Add(a, uint32(E)))
	aq = base.B2i32(eN == 1) & base.F64_eq(dd, de)
l:
	m.G0 = k + 32
	if aq != 0 {
		goto a
	}
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aJ
	bM = 4688247212092686336
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bM
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	X = b + 272
	F = b + 256
	cp = m.G0
	l = cp - 32
	m.G0 = l
	bN = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if bN != aJ {
		goto J
	}
	eU = *(*int64)(unsafe.Add(a, uint32(F)+8))
	dh = *(*float64)(unsafe.Add(a, uint32(X)))
	di = *(*float64)(unsafe.Add(a, uint32(F)))
	ar = base.B2i32(eU == 1) & base.F64_eq(dh, di)
m:
	m.G0 = l + 32
	if ar != 0 {
		goto a
	}
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aK
	bO = 4692750811720056832
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bO
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	Y = b + 240
	G = b + 224
	cr = m.G0
	n = cr - 32
	m.G0 = n
	bP = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if bP != aK {
		goto K
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	dl = *(*float64)(unsafe.Add(a, uint32(Y)))
	dm = *(*float64)(unsafe.Add(a, uint32(G)))
	as = base.B2i32(e1 == 1) & base.F64_eq(dl, dm)
n:
	m.G0 = n + 32
	if as != 0 {
		goto a
	}
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aL
	bQ = 4697254411347427328
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	Z = b + 208
	H = b + 192
	ct = m.G0
	o = ct - 32
	m.G0 = o
	bR = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if bR != aL {
		goto L
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	dp = *(*float64)(unsafe.Add(a, uint32(Z)))
	dq = *(*float64)(unsafe.Add(a, uint32(H)))
	at = base.B2i32(e8 == 1) & base.F64_eq(dp, dq)
o:
	m.G0 = o + 32
	if at != 0 {
		goto a
	}
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	bS = 4701758010974797824
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bS
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	aa = b + 176
	I = b + 160
	cv = m.G0
	p = cv - 32
	m.G0 = p
	bT = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if bT != aM {
		goto M
	}
	ff = *(*int64)(unsafe.Add(a, uint32(I)+8))
	dt = *(*float64)(unsafe.Add(a, uint32(aa)))
	du = *(*float64)(unsafe.Add(a, uint32(I)))
	au = base.B2i32(ff == 1) & base.F64_eq(dt, du)
p:
	m.G0 = p + 32
	if au != 0 {
		goto a
	}
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aN
	bU = 4706261610602168320
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bU
	fk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	ab = b + 144
	J = b + 128
	cx = m.G0
	q = cx - 32
	m.G0 = q
	bV = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if bV != aN {
		goto N
	}
	fm = *(*int64)(unsafe.Add(a, uint32(J)+8))
	dx = *(*float64)(unsafe.Add(a, uint32(ab)))
	dy = *(*float64)(unsafe.Add(a, uint32(J)))
	av = base.B2i32(fm == 1) & base.F64_eq(dx, dy)
q:
	m.G0 = q + 32
	if av != 0 {
		goto a
	}
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aO
	bW = 4710765210229538816
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bW
	fr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	ac = b + 112
	K = b + 96
	cz = m.G0
	r = cz - 32
	m.G0 = r
	bX = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if bX != aO {
		goto O
	}
	ft = *(*int64)(unsafe.Add(a, uint32(K)+8))
	dB = *(*float64)(unsafe.Add(a, uint32(ac)))
	dC = *(*float64)(unsafe.Add(a, uint32(K)))
	aw = base.B2i32(ft == 1) & base.F64_eq(dB, dC)
r:
	m.G0 = r + 32
	if aw != 0 {
		goto a
	}
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aP
	bY = 4715268809856909312
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bY
	fy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	ad = b + 80
	L = b + 64
	cB = m.G0
	s = cB - 32
	m.G0 = s
	bZ = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if bZ != aP {
		goto P
	}
	fA = *(*int64)(unsafe.Add(a, uint32(L)+8))
	dF = *(*float64)(unsafe.Add(a, uint32(ad)))
	dG = *(*float64)(unsafe.Add(a, uint32(L)))
	ax = base.B2i32(fA == 1) & base.F64_eq(dF, dG)
s:
	m.G0 = s + 32
	if ax != 0 {
		goto a
	}
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	b0 = 4719772409484279808
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b0
	fF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	ae = b + 48
	bo = 32
	N = b + bo
	cD = m.G0
	t = cD - bo
	m.G0 = t
	b1 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if b1 != aQ {
		goto Q
	}
	fH = *(*int64)(unsafe.Add(a, uint32(N)+8))
	dJ = *(*float64)(unsafe.Add(a, uint32(ae)))
	dK = *(*float64)(unsafe.Add(a, uint32(N)))
	ay = base.B2i32(fH == 1) & base.F64_eq(dJ, dK)
t:
	m.G0 = t + 32
	if ay != 0 {
		goto a
	}
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	b2 = 4733283208366391296
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b2
	fM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fN
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	af = b + 16
	cF = m.G0
	u = cF - 32
	m.G0 = u
	b3 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if b3 != aR {
		goto R
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dN = *(*float64)(unsafe.Add(a, uint32(af)))
	dO = *(*float64)(unsafe.Add(a, uint32(b)))
	az = base.B2i32(fO == 1) & base.F64_eq(dN, dO)
u:
	m.G0 = u + 32
	if az == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4728779608739020800
	goto b
y:
	ah = base.I32_trunc_sat_f64_u(ag)
	v = base.I32_wrap_i64(bt)
	b5 = base.B2i32(v != 1)
	if v != 1 {
		goto S
	}
	if ah == 2 {
		goto v
	}
S:
	if v != 1 {
		goto T
	}
	if ah == 8 {
		goto w
	}
T:
	b6 = base.B2i32(v != 1)
	if v != 1 {
		goto U
	}
	if ah == 32 {
		goto x
	}
U:
	if v != 1 {
		goto c
	}
	if ah == 256 {
		goto a
	}
	goto c
A:
	aS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aT = base.I32_wrap_i64(bv)
	if aT&-129 != 67 {
		goto V
	}
	if aS&-129 == 67 {
		dU = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = dU
		dV = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = dV
		dW = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(c))) = dW
		dX = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = dX
		b8 = Fn2594(m, c+16, c)
		a = m.M
		ai = b8
		goto d
	}
V:
	if aT != aS {
		ai = 0
		goto d
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(O)))
	cK = *(*float64)(unsafe.Add(a, uint32(w)))
	ai = base.B2i32(base.I32_trunc_sat_f64_u(cJ) == base.I32_trunc_sat_f64_u(cK))
	goto d
B:
	aU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aV = base.I32_wrap_i64(bx)
	if aV&-129 != 67 {
		goto W
	}
	if aU&-129 == 67 {
		d1 = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = d1
		d2 = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = d2
		d3 = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(d))) = d3
		d4 = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = d4
		ca = Fn2594(m, d+16, d)
		a = m.M
		aj = ca
		goto e
	}
W:
	if aV != aU {
		aj = 0
		goto e
	}
	cN = *(*float64)(unsafe.Add(a, uint32(P)))
	cO = *(*float64)(unsafe.Add(a, uint32(x)))
	aj = base.B2i32(base.I32_trunc_sat_f64_u(cN) == base.I32_trunc_sat_f64_u(cO))
	goto e
C:
	aW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aX = base.I32_wrap_i64(bz)
	if aX&-129 != 67 {
		goto X
	}
	if aW&-129 == 67 {
		d8 = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = d8
		d9 = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = d9
		ea = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(e))) = ea
		eb = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = eb
		cc = Fn2594(m, e+16, e)
		a = m.M
		ak = cc
		goto f
	}
X:
	if aX != aW {
		ak = 0
		goto f
	}
	cR = *(*float64)(unsafe.Add(a, uint32(Q)))
	cS = *(*float64)(unsafe.Add(a, uint32(y)))
	ak = base.B2i32(base.I32_trunc_sat_f64_u(cR) == base.I32_trunc_sat_f64_u(cS))
	goto f
D:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aZ = base.I32_wrap_i64(bB)
	if aZ&-129 != 67 {
		goto Y
	}
	if aY&-129 == 67 {
		ef = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = ef
		eg = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = eg
		eh = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(f))) = eh
		ei = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = ei
		ce = Fn2594(m, f+16, f)
		a = m.M
		al = ce
		goto g
	}
Y:
	if aZ != aY {
		al = 0
		goto g
	}
	cV = *(*float64)(unsafe.Add(a, uint32(R)))
	cW = *(*float64)(unsafe.Add(a, uint32(z)))
	al = base.B2i32(base.I32_trunc_sat_f64_u(cV) == base.I32_trunc_sat_f64_u(cW))
	goto g
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a1 = base.I32_wrap_i64(bD)
	if a1&-129 != 67 {
		goto Z
	}
	if a0&-129 == 67 {
		em = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = em
		en = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = en
		eo = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(g))) = eo
		ep = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ep
		cg = Fn2594(m, g+16, g)
		a = m.M
		am = cg
		goto h
	}
Z:
	if a1 != a0 {
		am = 0
		goto h
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(S)))
	c0 = *(*float64)(unsafe.Add(a, uint32(A)))
	am = base.B2i32(base.I32_trunc_sat_f64_u(cZ) == base.I32_trunc_sat_f64_u(c0))
	goto h
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a3 = base.I32_wrap_i64(bF)
	if a3&-129 != 67 {
		goto aa
	}
	if a2&-129 == 67 {
		et = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = et
		eu = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = eu
		ev = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(h))) = ev
		ew = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = ew
		ci = Fn2594(m, h+16, h)
		a = m.M
		an = ci
		goto i
	}
aa:
	if a3 != a2 {
		an = 0
		goto i
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(T)))
	c4 = *(*float64)(unsafe.Add(a, uint32(B)))
	an = base.B2i32(base.I32_trunc_sat_f64_u(c3) == base.I32_trunc_sat_f64_u(c4))
	goto i
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a5 = base.I32_wrap_i64(bH)
	if a5&-129 != 67 {
		goto ab
	}
	if a4&-129 == 67 {
		eA = *(*int64)(unsafe.Add(a, uint32(U)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = eA
		eB = *(*int64)(unsafe.Add(a, uint32(U)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = eB
		eC = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(i))) = eC
		eD = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = eD
		ck = Fn2594(m, i+16, i)
		a = m.M
		ao = ck
		goto j
	}
ab:
	if a5 != a4 {
		ao = 0
		goto j
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(U)))
	c8 = *(*float64)(unsafe.Add(a, uint32(C)))
	ao = base.B2i32(base.I32_trunc_sat_f64_u(c7) == base.I32_trunc_sat_f64_u(c8))
	goto j
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a7 = base.I32_wrap_i64(bJ)
	if a7&-129 != 67 {
		goto ac
	}
	if a6&-129 == 67 {
		eH = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = eH
		eI = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = eI
		eJ = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(j))) = eJ
		eK = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = eK
		cm = Fn2594(m, j+16, j)
		a = m.M
		ap = cm
		goto k
	}
ac:
	if a7 != a6 {
		ap = 0
		goto k
	}
	db = *(*float64)(unsafe.Add(a, uint32(V)))
	dc = *(*float64)(unsafe.Add(a, uint32(D)))
	ap = base.B2i32(base.I32_trunc_sat_f64_u(db) == base.I32_trunc_sat_f64_u(dc))
	goto k
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a9 = base.I32_wrap_i64(bL)
	if a9&-129 != 67 {
		goto ad
	}
	if a8&-129 == 67 {
		eO = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = eO
		eP = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = eP
		eQ = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(k))) = eQ
		eR = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = eR
		co = Fn2594(m, k+16, k)
		a = m.M
		aq = co
		goto l
	}
ad:
	if a9 != a8 {
		aq = 0
		goto l
	}
	df = *(*float64)(unsafe.Add(a, uint32(W)))
	dg = *(*float64)(unsafe.Add(a, uint32(E)))
	aq = base.B2i32(base.I32_trunc_sat_f64_u(df) == base.I32_trunc_sat_f64_u(dg))
	goto l
J:
	ba = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bb = base.I32_wrap_i64(bN)
	if bb&-129 != 67 {
		goto ae
	}
	if ba&-129 == 67 {
		eV = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = eV
		eW = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = eW
		eX = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(l))) = eX
		eY = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = eY
		cq = Fn2594(m, l+16, l)
		a = m.M
		ar = cq
		goto m
	}
ae:
	if bb != ba {
		ar = 0
		goto m
	}
	dj = *(*float64)(unsafe.Add(a, uint32(X)))
	dk = *(*float64)(unsafe.Add(a, uint32(F)))
	ar = base.B2i32(base.I32_trunc_sat_f64_u(dj) == base.I32_trunc_sat_f64_u(dk))
	goto m
K:
	bc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bd = base.I32_wrap_i64(bP)
	if bd&-129 != 67 {
		goto af
	}
	if bc&-129 == 67 {
		e2 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = e2
		e3 = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = e3
		e4 = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(n))) = e4
		e5 = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = e5
		cs = Fn2594(m, n+16, n)
		a = m.M
		as = cs
		goto n
	}
af:
	if bd != bc {
		as = 0
		goto n
	}
	dn = *(*float64)(unsafe.Add(a, uint32(Y)))
	do = *(*float64)(unsafe.Add(a, uint32(G)))
	as = base.B2i32(base.I32_trunc_sat_f64_u(dn) == base.I32_trunc_sat_f64_u(do))
	goto n
L:
	be = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bf = base.I32_wrap_i64(bR)
	if bf&-129 != 67 {
		goto ag
	}
	if be&-129 == 67 {
		e9 = *(*int64)(unsafe.Add(a, uint32(Z)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = e9
		fa = *(*int64)(unsafe.Add(a, uint32(Z)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = fa
		fb = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(o))) = fb
		fc = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = fc
		cu = Fn2594(m, o+16, o)
		a = m.M
		at = cu
		goto o
	}
ag:
	if bf != be {
		at = 0
		goto o
	}
	dr = *(*float64)(unsafe.Add(a, uint32(Z)))
	ds = *(*float64)(unsafe.Add(a, uint32(H)))
	at = base.B2i32(base.I32_trunc_sat_f64_u(dr) == base.I32_trunc_sat_f64_u(ds))
	goto o
M:
	bg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bh = base.I32_wrap_i64(bT)
	if bh&-129 != 67 {
		goto ah
	}
	if bg&-129 == 67 {
		fg = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = fg
		fh = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = fh
		fi = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(p))) = fi
		fj = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = fj
		cw = Fn2594(m, p+16, p)
		a = m.M
		au = cw
		goto p
	}
ah:
	if bh != bg {
		au = 0
		goto p
	}
	dv = *(*float64)(unsafe.Add(a, uint32(aa)))
	dw = *(*float64)(unsafe.Add(a, uint32(I)))
	au = base.B2i32(base.I32_trunc_sat_f64_u(dv) == base.I32_trunc_sat_f64_u(dw))
	goto p
N:
	bi = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bj = base.I32_wrap_i64(bV)
	if bj&-129 != 67 {
		goto ai
	}
	if bi&-129 == 67 {
		fn = *(*int64)(unsafe.Add(a, uint32(ab)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = fn
		fo = *(*int64)(unsafe.Add(a, uint32(ab)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = fo
		fp = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(q))) = fp
		fq = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = fq
		cy = Fn2594(m, q+16, q)
		a = m.M
		av = cy
		goto q
	}
ai:
	if bj != bi {
		av = 0
		goto q
	}
	dz = *(*float64)(unsafe.Add(a, uint32(ab)))
	dA = *(*float64)(unsafe.Add(a, uint32(J)))
	av = base.B2i32(base.I32_trunc_sat_f64_u(dz) == base.I32_trunc_sat_f64_u(dA))
	goto q
O:
	bk = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bl = base.I32_wrap_i64(bX)
	if bl&-129 != 67 {
		goto aj
	}
	if bk&-129 == 67 {
		fu = *(*int64)(unsafe.Add(a, uint32(ac)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = fu
		fv = *(*int64)(unsafe.Add(a, uint32(ac)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = fv
		fw = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(r))) = fw
		fx = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = fx
		cA = Fn2594(m, r+16, r)
		a = m.M
		aw = cA
		goto r
	}
aj:
	if bl != bk {
		aw = 0
		goto r
	}
	dD = *(*float64)(unsafe.Add(a, uint32(ac)))
	dE = *(*float64)(unsafe.Add(a, uint32(K)))
	aw = base.B2i32(base.I32_trunc_sat_f64_u(dD) == base.I32_trunc_sat_f64_u(dE))
	goto r
P:
	bm = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bn = base.I32_wrap_i64(bZ)
	if bn&-129 != 67 {
		goto ak
	}
	if bm&-129 == 67 {
		fB = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = fB
		fC = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = fC
		fD = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(s))) = fD
		fE = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = fE
		cC = Fn2594(m, s+16, s)
		a = m.M
		ax = cC
		goto s
	}
ak:
	if bn != bm {
		ax = 0
		goto s
	}
	dH = *(*float64)(unsafe.Add(a, uint32(ad)))
	dI = *(*float64)(unsafe.Add(a, uint32(L)))
	ax = base.B2i32(base.I32_trunc_sat_f64_u(dH) == base.I32_trunc_sat_f64_u(dI))
	goto s
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bq = base.I32_wrap_i64(b1)
	if bq&-129 != 67 {
		goto al
	}
	if bp&-129 == 67 {
		fI = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = fI
		fJ = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = fJ
		fK = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(t))) = fK
		fL = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = fL
		cE = Fn2594(m, t+16, t)
		a = m.M
		ay = cE
		goto t
	}
al:
	if bq != bp {
		ay = 0
		goto t
	}
	dL = *(*float64)(unsafe.Add(a, uint32(ae)))
	dM = *(*float64)(unsafe.Add(a, uint32(N)))
	ay = base.B2i32(base.I32_trunc_sat_f64_u(dL) == base.I32_trunc_sat_f64_u(dM))
	goto t
R:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = base.I32_wrap_i64(b3)
	if bs&-129 != 67 {
		goto am
	}
	if br&-129 == 67 {
		fP = *(*int64)(unsafe.Add(a, uint32(af)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = fP
		fQ = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = fQ
		fR = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(u))) = fR
		fS = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = fS
		cG = Fn2594(m, u+16, u)
		a = m.M
		az = cG
		goto u
	}
am:
	if bs != br {
		az = 0
		goto u
	}
	dP = *(*float64)(unsafe.Add(a, uint32(af)))
	dQ = *(*float64)(unsafe.Add(a, uint32(b)))
	az = base.B2i32(base.I32_trunc_sat_f64_u(dP) == base.I32_trunc_sat_f64_u(dQ))
	goto u
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, u, as, at, au, av, aw, ax, v, w, ay, az, x, y, z, A int64
	var aA, aB, aC, aD, aE, aF, aG, aH, B, aI, aJ, C, aK, aL, aM, aN int64
	var D, aO, aP, aQ, aR, E, aS, aT, F, aU, aV, aW, aX, aY, G, H int64
	var I, J, aZ, a0, a1, a2, a3, a4, K int64
	var a5, b, a6, c, j, L, a7, a8, a9, ba, bb, bc, bd, be, N, O int32
	var P, Q, k, R, bf, i, l, S, bg, bh, T, U, bi, V, W, bj int32
	var X, Y, Z, bk, bl, aa, ab, bm, bn int32
	var n, ac, ad, ae, bo, bp, bq, af, br, e, ag, o, ah, p, ai, q float64
	var aj, ak, bs, f, al, r, am, an, bt, g, ao, s, ap, h, aq, t float64
	var ar, bu, bv, bw float64
	d = 0
	a5 = m.G0
	b = a5 - 576
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	c = a6 + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = n
	ac = base.F64_convert_i32_u(l1)
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u != 1 {
		goto h
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(ad, n) != 0 {
		goto e
	}
b:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	Fn2612(m, b+544, b+336, 90520, 1137608)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if ba != 7 {
		goto g
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto i
	}
g:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	Fn82(m, b+560, l1, b+320, b+304)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	bp = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bp
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	bq = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bq
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	Fn143(m, b+560, l1, b+288, b+272, b+256, b+240)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
i:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	Fn677(m, b+560, b+224, b+208)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	af = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = af
	if B == 1 {
		e = af
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	Fn1001(m, b+560, b+192)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+560))
	e = br
j:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	P = O & 2
	if P != 0 {
		goto m
	}
	Q = 1
	i = int32(uint32(P)>>(uint(Q)%32)) ^ Q
d:
	if i == 0 {
		goto n
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = q
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if D != 1 {
		goto o
	}
	if l != 1 {
		goto c
	}
	if base.F64_eq(aj, q) != 0 {
		goto f
	}
c:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn699(m, b+560, l1, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
n:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 576
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	if a8 != 1 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if base.F64_ne(ae, float64(2))&base.F64_ne(ae, float64(9)) == 0 {
		goto g
	}
	goto b
h:
	L = base.I32_wrap_i64(u)
	if L&-129 != 67 {
		goto p
	}
	if j&127 == 67 {
		goto q
	}
p:
	if L != j {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ad) == base.I32_trunc_sat_f64_u(n) {
		goto e
	}
	goto b
q:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	a7 = Fn2594(m, b+368, b+352)
	a = m.M
	if a7 == 0 {
		goto b
	}
	goto e
a:
	return
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		N = 0
		goto r
	}
	ag = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ag)), e)
	if base.F64_lt(o, float64(0)) != 0 {
		goto s
	}
	ah = o
t:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
r:
	O = N
	goto l
s:
	ah = base.F64_add(o, ag)
	goto t
m:
	p = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = p
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 1 {
		i = base.B2i32(k != 1) | base.F64_ne(ai, p)
		goto d
	}
	R = base.I32_wrap_i64(C)
	if R&-129 != 67 {
		goto u
	}
	if k&127 == 67 {
		aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
		aL = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
		aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
		aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
		bf = Fn2594(m, b+176, b+160)
		a = m.M
		i = base.B2i32(bf == 0)
		goto d
	}
u:
	if R != k {
		i = 1
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(ai) != base.I32_trunc_sat_f64_u(p))
	goto d
f:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	ak = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ak
	if E == 1 {
		f = ak
		goto v
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	Fn1001(m, b+560, b+112)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+560))
	f = bs
v:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
x:
	if U&2 != 0 {
		goto y
	}
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = an
	if F == 1 {
		g = an
		goto z
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	Fn1001(m, b+560, b+96)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+560))
	g = bt
z:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
B:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aW == 1 {
		X = l4
		goto C
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	Fn1001(m, b+400, b+80)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	X = b + 400
C:
	h = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
E:
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint8(bk)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = base.F64_convert_i32_s(Z | W)
y:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3360)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	aa = 1
	bu = *(*float64)(unsafe.Add(a, uint32(c)+3352))
	ab = base.B2i32(bl == aa) & base.F64_eq(bu, float64(4))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ab)
	if ab != aa {
		goto c
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	bv = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bv
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	bw = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bw
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	Fn143(m, b+480, l1, b+64, b+48, b+32, b+16)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
o:
	S = base.I32_wrap_i64(D)
	if S&-129 != 67 {
		goto F
	}
	if l&127 == 67 {
		goto G
	}
F:
	if S != l {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aj) == base.I32_trunc_sat_f64_u(q) {
		goto f
	}
	goto c
G:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	bg = Fn2594(m, b+144, b+128)
	a = m.M
	if bg == 0 {
		goto c
	}
	goto f
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		T = 0
		goto H
	}
	al = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), al)), f)
	if base.F64_lt(r, float64(0)) != 0 {
		goto I
	}
	am = r
J:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(am))
H:
	U = T
	goto x
I:
	am = base.F64_add(r, al)
	goto J
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		V = 0
		goto K
	}
	ao = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ao)), g)
	if base.F64_lt(s, float64(0)) != 0 {
		goto L
	}
	ap = s
M:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
K:
	W = V
	goto B
L:
	ap = base.F64_add(s, ao)
	goto M
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		Y = 0
		goto N
	}
	aq = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aq)), h)
	if base.F64_lt(t, float64(0)) != 0 {
		goto O
	}
	ar = t
P:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
N:
	Z = Y
	goto E
O:
	ar = base.F64_add(t, aq)
	goto P
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, n, o, ar, as, p, f, q, r, at, au int64
	var av, aw, ax, ay, az, aA, aB, s, g, t, u, aC, aD, aE, aF, aG int64
	var j, aH, aI, aJ, v, aK, aL, aM, aN, aO, aP, aQ, aR, w, x, y int64
	var z, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, A, B, a4 int64
	var a5, a6, a7, a8, a9, C, ba, bb, bc, bd, be, bf, D int64
	var bg, b, bh, bi, E, bj, bk, bl, bm, bn, bo, bp, F, h, bq, br int32
	var c, G, k, bs, bt, bu, H, bv, bw, I, i, bx, by, d, J, l int32
	var bz, bA, bB, K, bC, bD, bE, bF, bG, bH, bI, L, bJ, bK, bL, bM int32
	var bN int32
	var bO, bP, bQ, bR, bS, bT, N, O, bU, bV, P, Q, R, S, T, bW float64
	var U, V float64
	e = 0
	bg = m.G0
	b = bg - 736
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = X
	Fn2612(m, b+640, b+528, 87784, 1145888)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if Y != 1 {
		goto k
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(bO, float64(3)) != 0 {
		goto l
	}
k:
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bi + l1
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj != 7 {
		goto g
	}
	bP = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bP) == 0 {
		goto b
	}
g:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	Fn2612(m, b+640, b+464, 87784, 1149128)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if ab != 1 {
		goto h
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_ne(bQ, float64(3)) != 0 {
		goto h
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	Fn710(m, b+640, l1, b+448, b+432, b+416)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
b:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 736
	return
a:
	return
l:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	Fn710(m, b+640, l1, b+512, b+496, b+480)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
h:
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	Fn2612(m, b+640, b+400, 87784, 1149200)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if ak != 1 {
		goto d
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_ne(bR, float64(1)) != 0 {
		goto d
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	Fn2612(m, b+704, b+384, 87856, 1149272)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	Fn2612(m, b+640, b+368, 68448, 1149344)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	Fn2612(m, b+688, b+352, 91592, 1149416)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if F != 33 {
		goto m
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	h = b + 624
	bq = 0
	br = m.G0
	c = br - 48
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*float64)(unsafe.Add(a, uint32(b+336)))
	k = G + base.I32_trunc_sat_f64_u(bS)
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if bs == bq {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bt != 0 {
		goto o
	}
n:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
e:
	r = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	at = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at
	H = base.I32_wrap_i64(r)
	if H == 33 {
		goto p
	}
	if H != 6 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665034322607079424
i:
	m.G0 = c + 48
	aw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	bv = Fn2593(m, b+320, 7560, 8)
	a = m.M
	O = base.F64_convert_i32_s(bv)
r:
	if base.F64_ne(O, float64(0)) != 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	Fn2612(m, b+672, b+304, 91624, 1149488)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if I != 33 {
		goto s
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	i = b + 608
	bx = 0
	by = m.G0
	d = by - 48
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*float64)(unsafe.Add(a, uint32(b+288)))
	l = J + base.I32_trunc_sat_f64_u(bU)
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if bz == bx {
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bA != 0 {
		goto u
	}
t:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
f:
	u = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aC
	K = base.I32_wrap_i64(u)
	if K == 33 {
		goto v
	}
	if K != 6 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665034322607079424
j:
	m.G0 = d + 48
	aF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	bC = Fn2593(m, b+272, 7560, 8)
	a = m.M
	Q = base.F64_convert_i32_s(bC)
x:
	if base.F64_eq(Q, float64(0)) != 0 {
		goto d
	}
	R = *(*float64)(unsafe.Add(a, uint32(E)+3336))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(E)+3344)))
	if j != 7 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto c
	}
y:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	aH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	Fn1686(m, b+592, b+256, b+240)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(v+-1) {
		goto z
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+592))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto c
	}
d:
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn2612(m, b+640, b, 4488, 1150856)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+640))
	C = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l3))) = V
	if base.I32_wrap_i64(C) != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(V) != 0 {
		goto g
	}
	goto b
m:
	if F == 6 {
		goto A
	}
	N = float64(0)
B:
	O = N
	goto r
o:
	bu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int64)(unsafe.Add(a, uint32(G+bu)))
	if f == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn2482(m, c+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665051914793123840
	goto i
p:
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = av
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	bT = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bT))
	goto i
A:
	N = float64(1)
	goto B
c:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	Fn227(m, b+640, l1, b+208, b+192)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aR
	w = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	Fn707(m, l4, b, b+176)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	z = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = z
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn688(m, b+720, l1, b+160, b+144, b+128)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if bI == 7 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4607182418800017408
D:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	Fn618(m, b+640, l1, b+112, b+96, b+80, b+64)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	A = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = A
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	Fn677(m, b+640, b+48, b+32)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	Fn699(m, b+640, l1, b+16)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
s:
	if I == 6 {
		goto E
	}
	P = float64(0)
F:
	Q = P
	goto x
u:
	bB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = *(*int64)(unsafe.Add(a, uint32(J+bB)))
	if g == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = t
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = t
		goto f
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto f
	}
	if g&4398046511104 != 0 {
		Fn2482(m, d+32, g)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
w:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665051914793123840
	goto j
v:
	aD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aE
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	bV = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bV))
	goto j
E:
	P = float64(1)
	goto F
z:
	if v == 0 {
		goto c
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	bE = Fn2487(m, b+224)
	a = m.M
	if bE != 0 {
		goto d
	}
	goto c
C:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	bW = *(*float64)(unsafe.Add(a, uint32(b)+720))
	L = base.I32_trunc_sat_f64_u(bW)
	if L != 0 {
		goto G
	}
	U = float64(0)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = U
	if L == 0 {
		goto b
	}
	goto D
G:
	U = float64(1)
	goto H
}
func Fn736(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, s, t, d, u, v, w, x, y, z, e, A, B, C, h, i int64
	var D, E, F, G, H, I, f, J, K, L, N, j, k, O, P, Q int64
	var R, S, T, U, V, W int64
	var X, b, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, c int32
	var ai, l, n, o, p, aj, q, r, ak float64
	g = 0
	X = m.G0
	b = X - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	Fn2612(m, b+176, b+144, 82352, 1156688)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = ai
	if 1 < uint64(d+-1) {
		goto i
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto b
	}
f:
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	if 1 < uint64(e+-1) {
		goto j
	}
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn2612(m, b+176, b+64, 93952, 1156832)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = aj
	if 1 < uint64(f+-1) {
		goto k
	}
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto d
	}
e:
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Fn2612(m, b+176, b+16, 72672, 1156976)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if Q != 1 {
		c = l1
		goto h
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_ne(ak, float64(3)) != 0 {
		c = l1
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn2612(m, b+176, b, 91752, 1157048)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	c = b + 192
h:
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 208
	return
a:
	return
b:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	Fn2612(m, b+192, b+112, 82736, 1156760)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
i:
	if d == 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	Z = Fn2487(m, b+128)
	a = m.M
	if Z != 0 {
		goto f
	}
	goto b
c:
	h = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Fn1510(m, b+176, b+80, -199021106)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	goto g
j:
	if e == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	ab = Fn2487(m, b+96)
	a = m.M
	if ab != 0 {
		goto g
	}
	goto c
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn2612(m, b+176, b+32, 93952, 1156904)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l1))) = k
	goto e
k:
	if f == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	ae = Fn2487(m, b+48)
	a = m.M
	if ae == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, E, F, j, G, H, I, J, K, L, N, O, P, Q, k, R int64
	var S, T, U, V, l, W, X, Y, n, Z, aa, ab, ac, o, p, ad int64
	var ae, af, ag, ah, ai, q, r, aj, ak, s, al, t, u, am, an, ao int64
	var ap, aq, ar, v, as, at, w, e, x, au, av, aw, ax, ay, az, aA int64
	var y, aB, aC, z, aD, aE, A, aF, aG, B, aH, aI, aJ, aK, aL, aM int64
	var aN, aO int64
	var aP, b, aQ, aR, aS, aT, aU, aV, aW, d, aX, aY, aZ, g, a0, a1 int32
	var h, a2, a3, a4, a5, i, a6, a7, a8, a9, f, ba int32
	var bb, bc, bd, be, C, D, bf, bg, bh, bi, bj float64
	c = 0
	aP = m.G0
	b = aP - 672
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	Fn2612(m, b+656, b+400, 320, 1233800)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if j == 0 {
		goto b
	}
	if j != 7 {
		goto i
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto b
	}
i:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	Fn2612(m, b+640, b+384, 320, 1233872)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = J
	aS = Fn2593(m, b+368, 98520, 4)
	a = m.M
	if aS != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	Fn2612(m, b+528, b+352, 320, 1233944)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = O
	f = b + 640
f:
	aN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	m.G0 = b + 672
	return
a:
	return
j:
	Fn2501(m, 42, 67560)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	Fn2612(m, b+528, b+336, 88280, 1234016)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	R = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = R
	if base.I32_wrap_i64(k) != 7 {
		goto k
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(bc) == 0 {
		goto l
	}
k:
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	Fn2612(m, b+528, b+320, 88280, 1234088)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = V
	f = b + 640
	goto f
l:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	d = aW + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1632)))
	bd = *(*float64)(unsafe.Add(a, uint32(d)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	Fn2612(m, b+624, b+304, 99096, 1234160)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Y
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1648)))
	be = *(*float64)(unsafe.Add(a, uint32(d)+1640))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	if n != 1 {
		goto m
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aa
n:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	C = *(*float64)(unsafe.Add(a, uint32(b)+528))
	D = base.F64_add(C, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = D
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1648)) = uint8(aZ)
	*(*float64)(unsafe.Add(a, uint32(d)+1640)) = D
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g < 6 {
		goto c
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bf) == 0) != 0 {
		goto c
	}
	if g|128 == 195 {
		goto c
	}
	o = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	ad = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	Fn1127(m, b+528, b+272, b+256)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ag
o:
	q = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	aj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn1168(m, b+528, b+240, b+224)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	al = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = al
	h = base.I32_wrap_i64(s)
	if h < 6 {
		goto d
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bg) == 0) != 0 {
		goto d
	}
	if h|128 == 195 {
		goto d
	}
	t = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	Fn1127(m, b+528, b+208, b+192)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ap
p:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	as = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	w = 4681548437500461056
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Fn1168(m, b+608, b+176, b+160)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = C
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	x = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	Fn1408(m, b+576, b+144, b+128)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if av != 1 {
		goto g
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if aw != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	bh = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_add(bh, bi)
e:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aE
h:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	aF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	B = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1168(m, l2, b+48, b+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 == 0 {
		goto j
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn1531(m, b+528, b+16, 88280, b, 1234232, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aM
	f = b + 656
	goto f
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	Fn989(m, b+528, b+288)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto n
c:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ai
	goto o
d:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ar
	goto p
g:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	Fn1501(m, b+560, b+112, b+96)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if i < 6 {
		goto e
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bj) == 0) != 0 {
		goto e
	}
	if i|128 == 195 {
		goto e
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	z = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn1127(m, b+544, b+80, b+64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, n, V, W, X, Y, Z, aa, ab, ac, ad, o, p, ae, af, ag int64
	var ah, ai, aj, ak, al, am, an, d, ao, i, q, ap, aq, j, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, r, s, t, u, aB, aC, aD, aE int64
	var aF, aG, k, aH, v, aI, aJ, aK, aL, aM, aN, w, x, y, z, aO int64
	var aP, aQ, aR int64
	var aS, b, aT, aU, aV, aW, A, aX, B, C, aY, D, g, aZ, a0, a1 int32
	var a2, E, e, a3, a4, a5, F, a6, a7, a8, a9, G, H, ba, bb, I int32
	var J, bc, bd, be, K, L, bf int32
	var bg, bh, N, c, O, bi, bj, P, bk, l, Q, R, S, T, U, bl float64
	var bm, h float64
	f = 0
	aS = m.G0
	b = aS - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if n != 72 {
		goto l
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+base.I32_trunc_sat_f64_u(bg))))
	A = aT
	N = base.F64_convert_i32_u(aV)
m:
	if A != 0 {
		goto n
	}
	if base.F64_eq(N, float64(0)) != 0 {
		goto c
	}
n:
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	Fn795(m, b+432, b+320)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ab
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = base.I32_wrap_i64(n)
	c = float64(0)
o:
	if C == 72 {
		goto p
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	Fn1690(m, b+432, b+304)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+432))
	o = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = O
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	if o != p {
		goto q
	}
	if base.F64_lt(c, O) == 0 {
		goto c
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c
	if C&-129 != 67 {
		goto s
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	Fn1086(m, b+432, b+224, b+208)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
f:
	r = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn2612(m, b+384, b+144, 68448, 1284848)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	R = *(*float64)(unsafe.Add(a, uint32(b)+384))
	u = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if u != 1 {
		goto t
	}
	if t != 1 {
		goto a
	}
	if base.F64_eq(R, Q) != 0 {
		goto g
	}
a:
	c = base.F64_add(c, float64(1))
	goto o
l:
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	Fn1690(m, b+432, b+336)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		X = *(*int64)(unsafe.Add(a, uint32(b)+440))
		bh = *(*float64)(unsafe.Add(a, uint32(b)+432))
		A = base.B2i32(X != 1)
		N = bh
		goto m
	}
b:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 448
	return
c:
	h = float64(-1)
	goto d
s:
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	Fn1683(m, b+432, b+256, b+240)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	goto f
u:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto i
	}
	e = base.I32_trunc_sat_f64_u(c)
v:
	if 2147483646 < uint32(e) {
		goto j
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(a3) <= uint32(e) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(a4) <= uint32(e) {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(B+a5+e<<3)))
	if d == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(d) {
		goto w
	}
	j = 1
	l = base.F64_reinterpret_i64(d)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = l
	goto f
q:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	a0 = Fn2606(m, b+288, b+272)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 != -1 {
		goto c
	}
	goto r
p:
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = base.I32_trunc_sat_f64_u(bi)
	g = B + D
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(c, base.F64_convert_i32_u(aZ)) != 0 {
		goto u
	}
	goto c
i:
	if base.F64_gt(c, float64(0)) != 0 {
		goto x
	}
	E = 0
y:
	e = E
	goto v
x:
	E = -1
	goto y
j:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	Fn1683(m, b+368, b+192, b+176)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(D)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	Fn1583(m, b+432, b+160, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+432))
	j = aq
	l = bk
	goto k
w:
	if d&4398046511104 == 0 {
		goto z
	}
	F = b + 432
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+432))
	i = ao
	P = bj
A:
	if base.I32_wrap_i64(i) != 0 {
		j = i
		l = P
		goto k
	}
	goto e
z:
	i = int64(uint64(d)>>43) & 255
	P = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto A
g:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn2612(m, b+432, b+96, 94680, 1284920)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	S = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if k != 1 {
		goto B
	}
	if v != 1 {
		goto a
	}
	if base.F64_eq(T, S) != 0 {
		goto h
	}
	goto a
t:
	G = base.I32_wrap_i64(t)
	H = base.I32_wrap_i64(u)
	if H&-129 != 67 {
		goto C
	}
	if G&-129 == 67 {
		goto D
	}
C:
	if H != G {
		goto a
	}
	if base.I32_trunc_sat_f64_u(R) == base.I32_trunc_sat_f64_u(Q) {
		goto g
	}
	goto a
D:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	ba = Fn2594(m, b+128, b+112)
	a = m.M
	if ba == 0 {
		goto a
	}
	goto g
h:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	Fn2612(m, b+432, b+48, 91904, 1284992)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn795(m, b+432, b+32)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	U = *(*float64)(unsafe.Add(a, uint32(l5)))
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if z != 1 {
		goto E
	}
	if y != 1 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(bl, U) != 0 {
		h = c
		goto d
	}
	goto a
B:
	I = base.I32_wrap_i64(v)
	J = base.I32_wrap_i64(k)
	if J&-129 != 67 {
		goto F
	}
	if I&-129 == 67 {
		goto G
	}
F:
	if J != I {
		goto a
	}
	if base.I32_trunc_sat_f64_u(T) == base.I32_trunc_sat_f64_u(S) {
		goto h
	}
	goto a
G:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	bc = Fn2594(m, b+80, b+64)
	a = m.M
	if bc == 0 {
		goto a
	}
	goto h
E:
	K = base.I32_wrap_i64(y)
	L = base.I32_wrap_i64(z)
	if L&-129 != 67 {
		goto H
	}
	if K&-129 == 67 {
		goto I
	}
H:
	if L != K {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(bm) == base.I32_trunc_sat_f64_u(U) {
		h = c
		goto d
	}
	goto a
I:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	bf = Fn2594(m, b+16, b)
	a = m.M
	if bf != 0 {
		h = c
		goto d
	}
	goto a
	goto a
}
func Fn818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, s, t, Y, Z, u, aa, ab, ac, ad, v, ae, af, w, x, ag int64
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, f, as, at, au, av int64
	var aw, y, n, ax, z, ay, az, A, B, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, h, C, a3, a4, a5, a6, a7, a8, a9, D int64
	var ba, b, o, E, F, p, i, bb, bc, bd, be, d, bf, j, G, H int32
	var bg, I, bh, J, K, bi, k, bj, L, bk, N, O, bl, bm, bn, P int32
	var bo, Q, R, bp, bq, br, q, r, l, bs, bt, bu, bv, bw, bx, S int32
	var g, by, bz, bA, T, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, U int32
	var bL, bM, bN, bO, bP, bQ int32
	var bR, bS, V, e, W, bT, bU, X, bV, bW, bX float64
	c = 0
	ba = m.G0
	b = ba - 608
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[2]))))
	p = E * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	if uint32(bb) <= uint32(i) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3]))) = i + F
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = 37
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(i)>>4)))) = uint8(bd)
	d = i
p:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bf+d))) = l1
	j = d + 32
	G = 0
q:
	H = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	I = bg + j
	*(*uint8)(unsafe.Add(a, uint32(I+-16))) = uint8(H)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(I+-24))) = s
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	J = bh + j
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(J+-8))) = s
	K = G + 2
	if 2 != K {
		j = j + 32
		G = K
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bi+d)+4)) = 2
	k = o + d
	bR = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bR
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto d
	}
	bj = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	if L == bj {
		goto d
	}
	if uint32(d) < uint32(L) {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, _consts[11]))
	N = int32(uint32(d) >> 5)
	O = bk + N&134217472 + N&224
	Y = *(*int64)(unsafe.Add(a, uint32(O)))
	Z = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if Y&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(Z^-1) == 0 {
		goto d
	}
r:
	bl = *(*int32)(unsafe.Add(a, _consts[10]))
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(d)>>9)))) = uint8(bm)
d:
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = bS
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto e
	}
	bn = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	if P == bn {
		goto e
	}
	if uint32(d) < uint32(P) {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = int32(uint32(d) >> 5)
	R = bo + Q&134217472 + Q&224
	aa = *(*int64)(unsafe.Add(a, uint32(R)))
	ab = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if aa&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ab^-1) == 0 {
		goto e
	}
s:
	bp = *(*int32)(unsafe.Add(a, _consts[10]))
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(d)>>9)))) = uint8(bq)
e:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	Fn2612(m, b+592, b+416, 91784, 1195352)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	V = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = V
	q = base.I32_trunc_sat_f64_u(V)
	r = base.I32_wrap_i64(v)
	if r != 7 {
		goto t
	}
	if q == 0 {
		goto f
	}
t:
	l = o + q
	e = float64(0)
u:
	if r == 72 {
		goto v
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	Fn1690(m, b+592, b+400)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+592))
	w = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = W
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	if w != x {
		goto w
	}
	if base.F64_lt(e, W) != 0 {
		goto i
	}
f:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	Fn2612(m, b+592, b+80, 72672, 1195712)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if aZ != 1 {
		goto x
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(bW, float64(3)) != 0 {
		goto j
	}
x:
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	Fn2612(m, b+528, b+64, 91928, 1195784)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	h = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	if base.I32_wrap_i64(h) != 7 {
		goto y
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+560))
	U = base.I32_trunc_sat_f64_u(bX)
	if U == 0 {
		goto k
	}
	if h != 7 {
		goto b
	}
	if U != 0 {
		goto b
	}
z:
	Fn2501(m, 42, 68376)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	be = Fn2503(m, F, 37)
	a = m.M
	d = be
	goto p
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = X
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	Fn2612(m, b+592, b+240, 82112, 1195424)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	bV = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bV
	aF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	Fn2612(m, b+496, b+224, 68448, 1195496)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	Fn2612(m, b+480, b+208, 91808, 1195568)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	Fn2612(m, b+464, b+192, 91904, 1195640)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	Fn794(m, b+448, b+176)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	Fn2439(m, b+592, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto u
c:
	n = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	ax = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
	if base.I32_wrap_i64(n) != 0 {
		A = n
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(q)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	Fn1583(m, b+512, b+256, g)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+520))
	A = az
A:
	bU = *(*float64)(unsafe.Add(a, uint32(b)+512))
	B = A
	X = bU
	goto l
g:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
	goto c
h:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+592))
	B = aw
	X = bT
	goto l
v:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(e, base.F64_convert_i32_u(bx)) == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = e
	if base.F64_gt(e, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(e)
B:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(by) <= uint32(g) {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(bz) <= uint32(g) {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(o+bA+g<<3)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = e
	if r&-129 != 67 {
		goto D
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	Fn1086(m, b+592, b+320, b+304)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto h
w:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	bt = Fn2606(m, b+384, b+368)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != -1 {
		goto f
	}
	goto i
D:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	Fn1683(m, b+592, b+352, b+336)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto h
m:
	if base.F64_gt(e, float64(0)) != 0 {
		goto E
	}
	S = 0
F:
	g = S
	goto B
E:
	S = -1
	goto F
n:
	as = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	Fn1683(m, b+592, b+288, b+272)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto h
C:
	if f&4398046511104 != 0 {
		T = b + 592
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
j:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 608
	return
k:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn817(m, b+592, b+16, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto j
b:
	bL = *(*int32)(unsafe.Add(a, _consts[29]))
	bM = Fn2579(m, bL+769, d)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(bM)
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	Fn1700(m, b+592, b+48, b+32)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto k
y:
	if h == 0 {
		goto z
	}
	goto b
	goto b
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, aj, ak, al, am, z, an, ao, ap, A, i, B, C, aq, ar, as int64
	var at, au, av, aw, D, E, F, G, H, I, ax, ay, f, J, K, L int64
	var az, N, O, d, aA, aB, aC, aD, g, aE, aF, aG, aH, aI, aJ, P int64
	var aK, aL, aM, aN, r, aO, aP, aQ, aR, aS, aT, aU, aV, aW, Q, R int64
	var h, S, T, U, aX, e, aY, aZ, a0, a1 int64
	var a2, b, a3, a4, a5, V, j, a6, a7, c, W, s, a8, a9, ba, X int32
	var bb, bc, bd, be, Y, Z, aa, t, n, bf, bg, bh, k, o, ab, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, u, v, w, bv int32
	var ac, ad, ae, x, p, bw, bx, by, l, q, af, bz, bA, bB, bC int32
	var bD, bE, bF, ag, ah, bG, bH, bI, ai, bJ float64
	_ = bq
	y = 0
	a2 = m.G0
	b = a2 - 992
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = y
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	Fn2612(m, b+976, b+560, 101656, 1307528)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if a4 != 0 {
		goto c
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(bD) != 0 {
		goto c
	}
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am
	Fn2612(m, b+944, b+416, 69848, 1307600)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = z
	an = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = an
	V = base.I32_wrap_i64(z)
	if V != 33 {
		goto g
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ap
	j = b + 928
	a6 = 0
	a7 = m.G0
	c = a7 - 48
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(b+400)))
	s = W + base.I32_trunc_sat_f64_u(bE)
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a8 == a6 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if a9 != 0 {
		goto i
	}
h:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
b:
	C = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	X = base.I32_wrap_i64(C)
	if X == 33 {
		goto j
	}
	if X != 6 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665034322607079424
d:
	m.G0 = c + 48
	at = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = au
	bb = Fn2593(m, b+384, 7560, 8)
	a = m.M
	ah = base.F64_convert_i32_s(bb)
l:
	if base.F64_ne(ah, float64(0)) != 0 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	Fn1486(m, b+944, b+368)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = E
	F = 4674786990745452544
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	Fn1069(m, l4, b+352, b+336)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = 72
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[2]))))
	t = Z * 12
	n = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	if uint32(bf) <= uint32(n) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3]))) = n + aa
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(n)>>4)))) = uint8(Y)
	k = n
o:
	o = be + k
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = k + 16
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	H = 4643422322051514368
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	Fn2574(m, k, ab, b+320)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	Fn2575(m, k, 1, b+304)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	J = 4643422322051514368
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(k)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	az = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	Fn776(m, b+944, b+288, b+272, b+256, b+240)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = O
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	Fn984(m, b+672, b+224, b+208, b+192, b+176)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	Fn2499(m, b+160)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = 72
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[2]))))
	x = ad * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(bw) <= uint32(p) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = p + ae
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(p)>>4)))) = uint8(ac)
	l = p
q:
	q = bv + l
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l + 16
	af = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	Q = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	Fn2574(m, l, af, b+144)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	S = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(l)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	aX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	Fn776(m, b+960, b+128, b+112, b+96, b+80)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	aY = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	Fn984(m, b+832, b+64, b+48, b+32, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	Fn2499(m, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	Fn723(m, l4, l1, b+544)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bo != 7 {
		goto r
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto s
	}
r:
	bp = *(*int32)(unsafe.Add(a, _consts[29]))
	bq = Fn2579(m, bp+135, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	aE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aH
	Fn777(m, b+608, b+528, l1, b+512, b+496, b+480)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aJ
t:
	P = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = P
	aK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aK
	if base.I32_wrap_i64(P) != 7 {
		goto e
	}
	bH = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bH) != 0 {
		goto e
	}
	r = 7
	ai = float64(0)
u:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ai
	aO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bu == 0 {
		goto v
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	u = b + 448
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto f
	}
	if v&2147483519 == 67 {
		goto f
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bJ) != 0) != 0 {
		w = u
		goto w
	}
f:
	w = b + 432
w:
	aT = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
x:
	m.G0 = b + 992
	return
g:
	if V == 6 {
		goto y
	}
	ag = float64(0)
z:
	ah = ag
	goto l
i:
	ba = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = *(*int64)(unsafe.Add(a, uint32(W+ba)))
	if i == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
		goto b
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto b
	}
	if i&4398046511104 != 0 {
		Fn2482(m, c+32, i)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665051914793123840
	goto d
j:
	ar = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = as
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bF = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bF))
	goto d
y:
	ag = float64(1)
	goto z
n:
	bh = Fn2503(m, aa, Y)
	a = m.M
	k = bh
	goto o
s:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 0
	goto t
e:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	Fn2612(m, b+608, b+464, 87856, 1309184)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+608))
	r = aN
	ai = bI
	goto u
v:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto x
p:
	by = Fn2503(m, ae, ac)
	a = m.M
	l = by
	goto q
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var p, ai, b, z, A, h, i, aj, B, C, ak, al, D, q, r, k int32
	var E, am, an, F, ao, G, ap, H, I, J, aq, ar, as, K, g, f int32
	var at, au, L, s, N, c, t, O, d, av, aw, ax, ay, az, aA, P int32
	var aB, aC, aD, aE, aF, aG, aH, aI, Q, R, u, S, T, aJ, v, aK int32
	var aL, aM int32
	var e, aN, aO, U, aP, aQ, aR, aS, aT, V, aU, aV, aW, l, w, aX int64
	var aY, W, aZ, a0, a1, a2, a3, X, Y, a4, a5, Z, a6, n, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, o, aa, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, ab int64
	var bw, bx, ac, j, ad, x, ae, af, y, ag, ah float64
	_, _, _, _, _ = aj, al, am, aC, aE
	p = 0
	ai = m.G0
	b = ai - 560
	m.G0 = b
	z = -1
	A = p
	h = p
	i = p
i:
	if z == 1 {
		J = A
		goto d
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	aj = 0
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	C = B + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = C
	ak = *(*int32)(unsafe.Add(a, _consts[19]))
	if B < ak {
		G = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i
	al = 0
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	if D <= q {
		E = q
		goto j
	}
	r = q
k:
	if r != 0 {
		goto l
	}
	k = 8
m:
	if k < D {
		r = k
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = k
	E = k
j:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[20]))
	F = Fn906(m, an, E*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = F
	if F != 0 {
		goto n
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 560
	return
f:
	goto o
a:
	aI = int32(m.ExcTag)
	bv = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aI == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
d:
	if J != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	Fn2612(m, b+520, b+208, 87960, 1199096)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = U
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aP
	if base.I32_wrap_i64(U) != 7 {
		goto s
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+536))
	if base.I32_trunc_sat_f64_u(bw) == 0 {
		goto t
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	Fn2612(m, b+488, b+192, 88976, 1199168)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
u:
	V = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	aU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aU
	if base.I32_wrap_i64(V) != 7 {
		goto v
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+504))
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = h
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	Fn2612(m, b+424, b+176, 4208, 1199240)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	ac = *(*float64)(unsafe.Add(a, uint32(b)+472))
	K = base.I32_wrap_i64(l)
	g = h
	f = i
b:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = g
	aX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	Fn2612(m, b+408, b+160, 87784, 1199312)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = W
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	if W != 1 {
		goto w
	}
	L = b + 520
x:
	j = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
	c = g
z:
	if base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l2))
	d = f
B:
	if base.F64_ne(l2, base.F64_convert_i32_s(O&N)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = c
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	Fn2612(m, b+376, b+128, 88888, 1199384)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = c
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	Fn2612(m, b+360, b+112, 88912, 1199456)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Z
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a6
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = c
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	Fn1693(m, b+504, b+96, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if Z&4294967295 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = *(*int32)(unsafe.Add(a, _consts[20]))
	H = ap + G*164 + -164
	I = b + 292
	if I == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = 0
	goto d
n:
	ao = *(*int32)(unsafe.Add(a, _consts[18]))
	G = ao
	goto e
l:
	k = r << 1
	goto m
D:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = h
	bl = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	Fn2612(m, b+488, b+272, 4488, 1199672)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = h
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	Fn711(m, b+296, l1, b+256, b+240, b+224)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
t:
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 0
	goto u
c:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aD + -1
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = f
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	Fn1001(m, b+392, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	L = b + 392
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = f
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		s = 0
		goto E
	}
	ad = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ad)), j)
	if base.F64_lt(x, float64(0)) != 0 {
		goto F
	}
	ae = x
G:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
E:
	N = s
	c = s
	goto z
F:
	ae = base.F64_add(x, ad)
	goto G
A:
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = f
	if 9218868437227405311 < base.I64_reinterpret_f64(l2)&9223372036854775807 {
		t = 0
		goto H
	}
	af = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(l2, base.F64_mul(base.F64_trunc(base.F64_mul(l2, float64(2.3283064365386963e-10))), af)), l2)
	if base.F64_lt(y, float64(0)) != 0 {
		goto I
	}
	ag = y
J:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
H:
	O = t
	d = t
	goto B
I:
	ag = base.F64_add(y, af)
	goto J
g:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = c
	bf = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	Fn2612(m, b+312, b+32, 4208, 1199600)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	ah = *(*float64)(unsafe.Add(a, uint32(b)+520))
	if o != 1 {
		goto K
	}
	if l != 1 {
		g = c
		f = d
		goto b
	}
	if base.F64_ne(ah, ac) != 0 {
		g = c
		f = d
		goto b
	}
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = c
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	Fn1531(m, b+328, b+64, 89088, b+48, 1199528, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = be
	goto g
K:
	P = base.I32_wrap_i64(o)
	if P&-129 != 67 {
		goto L
	}
	if K&-129 == 67 {
		goto M
	}
L:
	if P != K {
		g = c
		f = d
		goto b
	}
	if base.I32_trunc_sat_f64_u(ah) != base.I32_trunc_sat_f64_u(ac) {
		g = c
		f = d
		goto b
	}
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	bh = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	aB = Fn2594(m, b+16, b)
	a = m.M
	if aB == 0 {
		g = c
		f = d
		goto b
	}
	goto c
p:
	Q = int32(bv)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	u = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 292
	T = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if T == 0 {
		goto h
	}
	if S == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aJ == S {
		goto N
	}
	v = 0
O:
	if v != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(b)+556))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+552))
		z = v
		A = R
		h = aK
		i = aL
		goto i
	}
	Fn20(m, u, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	v = T
	goto O
}
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bW, c, bX, d, E, aJ, bY, aK, F, bZ, G, H, aL, v, aM, aN int32
	var w, ab, b0, ac, ad, b1, aO, i, aP, I, o, J, ae, af, ag, ah int32
	var aQ, x, ai, b2, aR, j, f, aS, aT, aU, aV, aW, b3, p, y, b4 int32
	var b5, b6, aj, b7, aX, ak, K, b8, b9, aY, ca, cb, cc, cd, aZ, a0 int32
	var al, L, ce, cf, cg, a1, ch, q, z, ci, cj, ck, am, cl, a2, an int32
	var N, cm, cn, a3, co, cp, cq, cr, r, a4, s, a5, ao, a6, ap, O int32
	var P, Q, cs, a7, ct, a8, cu, cv, aq, ar, a9, as, at, ba, cw, bb int32
	var bc, bd, e, g, h, cx, cy, be, bf, b, bg, au, bh, bi, k, cz int32
	var cA, cB, cC, R, cD, cE, cF, cG, bj, bk, av, bl, bm, aw, bn, bo int32
	var ax, cH, cI, bp, bq, A, S, t, T, u, U, V, ay, cJ, cK, cL int32
	var br, az, cM, bs, cN, cO, bt, aA, cP, bu, cQ, cR, bv, aB, cS, bw int32
	var cT, cU, W, B, C, bx, aC, by, bz, bA, bB, bC int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, D, c5, c6, bD, aD, c7 int64
	var c8, bE, bF, aE, bG, aF, bH, bI, X, bJ, bK, bL, c9, da, db, bM int64
	var aG, dc, dd, bN, bO, aH, bP, aI, bQ, bR, Y, bS, bT, bU, de int64
	var df, Z, dg, aa, l, bV, n float64
	_, _, _, _, _, _ = b5, ca, cd, cj, co, cr
	bW = m.G0
	c = bW - 48
	m.G0 = c
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cV&4294967167 != 67 {
		goto x
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cX
y:
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	df = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = base.I32_trunc_sat_f64_u(df)
	aJ = *(*int32)(unsafe.Add(a, uint32(d+E)))
	if aJ != -1 {
		i = aJ
		goto z
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = c3
	Z = float64(0)
	bY = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = *(*float64)(unsafe.Add(a, uint32(c)))
	F = aK + base.I32_trunc_sat_f64_u(dg)
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(aK+(bZ-G)+-4)))
	if H < bY {
		l = Z
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if -1 < aL {
		ad = aL
		goto i
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	v = base.I32_wrap_i64(c4)
	if 83 <= v {
		goto A
	}
	w = 1
d:
	ab = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if -1 < ab {
		goto B
	}
	if H < G {
		l = Z
		goto b
	}
	aa = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(w)))
	if base.F64_gt(aa, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(aa, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ac = base.I32_trunc_sat_f64_s(aa)
C:
	if ac < 0 {
		l = Z
		goto b
	}
	ad = ac
i:
	l = base.F64_convert_i32_u(ad)
b:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aO = base.I32_trunc_sat_f64_s(l)
D:
	i = aO
z:
	aP = 2147483647
	if uint32(E) < uint32(aP) {
		goto E
	}
	I = aP
F:
	o = d + I
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if D != 67 {
		goto G
	}
	if 1 <= i {
		goto H
	}
	f = 0
l:
	bV = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_ne(bV, float64(0)) != 0 {
		goto I
	}
	aS = 9
J:
	if D != 67 {
		goto K
	}
	aT = aS
L:
	aU = f + aT*(i-f)
	aV = aU + 6
	if uint32(aV) < 8193 {
		goto M
	}
	aW = 195
	b3 = m.G0
	p = b3 - 32
	m.G0 = p
	y = aV
m:
	b4 = *(*int32)(unsafe.Add(a, _consts[9]))
	if b4 != 0 {
		goto N
	}
	Fn2505(m)
	a = m.M
	goto m
x:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cZ
	Fn982(m, c+32, c+16)
	a = m.M
	bX = m.ExcPending
	if bX == 0 {
		goto y
	}
n:
	return
A:
	if !(85 <= uint32(v)) {
		w = 2
		goto d
	}
	if !(87 <= uint32(v)) {
		w = 4
		goto d
	}
	if v == 90 {
		goto O
	}
	aM = 8
P:
	if v == 89 {
		goto Q
	}
	aN = aM
R:
	w = aN
	goto d
O:
	aM = 4
	goto P
Q:
	aN = 2
	goto R
j:
	b0 = Fn2490(m, aa)
	a = m.M
	ac = b0
	goto C
B:
	if ab*w+G <= H {
		ad = ab
		goto i
	}
	l = Z
	goto b
k:
	b1 = Fn2490(m, l)
	a = m.M
	aO = b1
	goto D
E:
	I = E
	goto F
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bC)
	m.G0 = c + 48
	return
a:
	if D == 67 {
		f = j
		goto l
	}
	if j == i {
		bC = E
		goto o
	}
	f = j
	goto l
G:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aQ
	if i < 1 {
		j = aQ
		goto a
	}
	x = 0
S:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(o+4+x))))
	if ai < 0 {
		j = x
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+32+int32(uint32(ai)>>3)&536870908)))
	if int32(uint32(b2)>>(uint(ai)%32))&1 == 0 {
		j = x
		goto a
	}
	aR = x + 1
	if i != aR {
		x = aR
		goto S
	}
	j = i
	goto a
H:
	J = 0
	ae = o + 4
T:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if uint32((af+-128)&65535) < 65440 {
		j = J
		goto a
	}
	switch int32(uint32(af+-32)>>5) + -1 {
	case 0:
		ag = l3
		goto p
	case 1:
		goto U
	default:
	}
	ag = l2
p:
	if int32(uint32(ag)>>(uint(af)%32))&1 == 0 {
		j = J
		goto a
	}
	ah = J + 1
	if ah < i {
		J = ah
		ae = ae + 2
		goto T
	}
	j = ah
	goto a
U:
	ag = l4
	goto p
e:
	a4 = 2147483647
	if uint32(r) < uint32(a4) {
		goto V
	}
	s = a4
W:
	if D != 67 {
		goto X
	}
	if f < 1 {
		goto c
	}
	a5 = f & 3
	if uint32(f) < 4 {
		ar = 0
		goto Y
	}
	ao = s
	a6 = 0
	ap = I
Z:
	O = d + ao
	P = 4
	Q = d + ap
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(Q+P))))
	*(*uint8)(unsafe.Add(a, uint32(O+P))) = uint8(cs)
	a7 = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(Q+a7))))
	*(*uint8)(unsafe.Add(a, uint32(O+5))) = uint8(ct)
	a8 = 8
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(Q+a8))))
	*(*uint8)(unsafe.Add(a, uint32(O+a7))) = uint8(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(Q+10))))
	*(*uint8)(unsafe.Add(a, uint32(O+7))) = uint8(cv)
	aq = a6 + P
	if f&2147483644 != aq {
		ao = ao + P
		a6 = aq
		ap = ap + a8
		goto Z
	}
	if a5 == 0 {
		goto c
	}
	ar = aq
Y:
	a9 = 4
	as = ar + s + d + a9
	at = I + ar<<1 + d + a9
	ba = a5
aa:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cw)
	bb = ba + -1
	if bb != 0 {
		as = as + 1
		at = at + 2
		ba = bb
		goto aa
	}
c:
	bd = s + f
	if i <= f {
		by = bd
		goto ab
	}
	e = d + 33544
	g = f
	h = bd
ac:
	if D != 67 {
		goto ad
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(o+g<<1)+4)))
	n = base.F64_convert_i32_u(cx)
ae:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto q
	}
	b = base.I32_trunc_sat_f64_s(n)
af:
	bg = b + -32
	if 95 < uint32(bg) {
		goto r
	}
	switch int32(uint32(bg)>>5) + -1 {
	case 0:
		au = l3
		goto s
	case 1:
		goto ag
	default:
	}
	au = l2
s:
	if int32(uint32(au)>>(uint(b)%32))&1 == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(d+h)+4)) = uint8(b)
	bh = h + 1
	if bh < h {
		goto ah
	}
	bi = bh
ai:
	B = g
	C = bi
f:
	bx = B + 1
	if bx < B {
		goto aj
	}
	aC = bx
ak:
	if aC < i {
		g = aC
		h = C
		goto ac
	}
	by = C
ab:
	bz = by - s
	bA = 0
	if bA < bz {
		goto al
	}
	bB = bA
am:
	*(*int32)(unsafe.Add(a, uint32(d+r))) = bB
	bC = r
	goto o
M:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU+13)>>3))+uint32(_consts[30]))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[2]))))
	al = aZ * 12
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	ce = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[4])))
	if uint32(ce) <= uint32(L) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3]))) = L + a0
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	cg = 195
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(L)>>4)))) = uint8(cg)
	r = L
	goto e
I:
	aS = 6
	goto J
K:
	aT = 3
	goto L
ao:
	r = aY
	goto e
ap:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = cb
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	c9 = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(c9) >> 20)
	cc = *(*int32)(unsafe.Add(a, _consts[33]))
	cd = Fn2475(m, cc, 16784746, p)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = p + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3]))) = K + aX
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(K)>>4)))) = uint8(aW)
	aY = K
	goto t
N:
	b5 = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[34]))
	c6 = *(*int64)(unsafe.Add(a, _consts[35]))
	bD = c5 + c6
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[36])))
	c7 = *(*int64)(unsafe.Add(a, _consts[37]))
	if c7 < 51 {
		aF = aD
		goto ar
	}
	c8 = *(*int64)(unsafe.Add(a, _consts[38]))
	bE = c8 << 1
	bF = 134217728
	if bE < bF {
		goto as
	}
	aE = bF
at:
	if aD < aE {
		goto au
	}
	bG = aD
av:
	aF = bG
ar:
	bH = 134217728
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	if uint64(bI) < uint64(bH) {
		goto aw
	}
	X = 0
ax:
	bJ = 1048576
	if uint64(bJ) < uint64(X) {
		goto ay
	}
	bK = bJ
az:
	if uint64(X) < uint64(aF) {
		goto aA
	}
	bL = aF
aB:
	if bD < bL {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[34])) = 0
	Fn2524(m, bD)
	a = m.M
aC:
	if uint32(y) < 8193 {
		goto aD
	}
	b6 = Fn2525(m, y, aW)
	a = m.M
	aY = b6
	goto t
as:
	aE = bE
	goto at
au:
	bG = aE
	goto av
aw:
	X = int64(uint64(bH-bI) >> 2)
	goto ax
ay:
	bK = X
	goto az
aA:
	bL = bK
	goto aB
aD:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[30]))))
	b7 = Fn2523(m, aj)
	a = m.M
	if b7 == 0 {
		goto ap
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[2]))))
	ak = aj * 12
	K = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	if uint32(b8) <= uint32(K) {
		y = aX
		goto m
	}
	goto aq
an:
	a1 = 195
	ch = m.G0
	q = ch - 32
	m.G0 = q
	z = a0
u:
	ci = *(*int32)(unsafe.Add(a, _consts[9]))
	if ci != 0 {
		goto aE
	}
	Fn2505(m)
	a = m.M
	goto u
aF:
	r = a3
	goto e
aG:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	de = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(de) >> 20)
	cq = *(*int32)(unsafe.Add(a, _consts[33]))
	cr = Fn2475(m, cq, 16784746, q)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = q + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3]))) = N + a2
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(N)>>4)))) = uint8(a1)
	a3 = N
	goto v
aE:
	cj = 0
	da = *(*int64)(unsafe.Add(a, _consts[34]))
	db = *(*int64)(unsafe.Add(a, _consts[35]))
	bM = da + db
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[36])))
	dc = *(*int64)(unsafe.Add(a, _consts[37]))
	if dc < 51 {
		aI = aG
		goto aI
	}
	dd = *(*int64)(unsafe.Add(a, _consts[38]))
	bN = dd << 1
	bO = 134217728
	if bN < bO {
		goto aJ
	}
	aH = bO
aK:
	if aG < aH {
		goto aL
	}
	bP = aG
aM:
	aI = bP
aI:
	bQ = 134217728
	bR = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	if uint64(bR) < uint64(bQ) {
		goto aN
	}
	Y = 0
aO:
	bS = 1048576
	if uint64(bS) < uint64(Y) {
		goto aP
	}
	bT = bS
aQ:
	if uint64(Y) < uint64(aI) {
		goto aR
	}
	bU = aI
aS:
	if bM < bU {
		goto aT
	}
	*(*int64)(unsafe.Add(a, _consts[34])) = 0
	Fn2524(m, bM)
	a = m.M
aT:
	if uint32(z) < 8193 {
		goto aU
	}
	ck = Fn2525(m, z, a1)
	a = m.M
	a3 = ck
	goto v
aJ:
	aH = bN
	goto aK
aL:
	bP = aH
	goto aM
aN:
	Y = int64(uint64(bQ-bR) >> 2)
	goto aO
aP:
	bT = Y
	goto aQ
aR:
	bU = bT
	goto aS
aU:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[30]))))
	cl = Fn2523(m, am)
	a = m.M
	if cl == 0 {
		goto aG
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[2]))))
	an = am * 12
	N = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	cm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	if uint32(cm) <= uint32(N) {
		z = a2
		goto u
	}
	goto aH
V:
	s = r
	goto W
X:
	if f == 0 {
		goto c
	}
	bc = 4
	base.MemoryCopy(m, d+s+bc, o+bc, f)
	goto c
ad:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(o+g)+4)))
	n = base.F64_convert_i32_u(cy)
	goto ae
q:
	if base.F64_lt(n, float64(0)) != 0 {
		goto aV
	}
	be = 2147483647
aW:
	if base.F64_ne(n, n) != 0 {
		goto aX
	}
	bf = be
aY:
	b = bf
	goto af
aV:
	be = -2147483648
	goto aW
aX:
	bf = 0
	goto aY
r:
	if base.F64_eq(bV, float64(0)) != 0 {
		goto aZ
	}
	k = d + h
	cz = 37
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(cz)
	if 255 < b {
		goto a0
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e+b>>4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e+b&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(cB)
	B = g
	C = h + 3
	goto f
ag:
	au = l4
	goto s
ah:
	bi = 2147483647
	goto ai
aZ:
	if b&-2048 != 55296 {
		goto a1
	}
	if 56319 < uint32(b) {
		goto w
	}
	bj = g + 1
	if bj == i {
		goto w
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(o+g<<1+6))))
	if uint32((bk+8192)&65535) <= 64511 {
		goto a2
	}
	aw = b<<10 + bk + -56613888
	bn = bj
a3:
	bo = 18
	ax = 1
	A = int32(uint32(aw)>>(uint(bo)%32)) | 240
	S = ax
	t = aw
	T = bn
	u = bo
	U = ax
	V = ax
g:
	ay = d + h
	cJ = 37
	*(*uint8)(unsafe.Add(a, uint32(ay)+4)) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e+A>>4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+5)) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e+A&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+6)) = uint8(cL)
	br = h + 3
	if U != 0 {
		goto a4
	}
	W = br
h:
	B = T
	C = W
	goto f
a0:
	cC = 117
	*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(cC)
	R = 15
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>12)&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(cD)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>8)&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>4)&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e+b&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(cG)
	B = g
	C = h + 6
	goto f
a5:
	bp = 12
	bq = 1
	A = int32(uint32(b)>>(uint(bp)%32)) | 224
	S = bq
	t = b
	T = g
	u = bp
	U = bq
	V = 0
	goto g
a2:
	Fn2501(m, 47, 33568)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2501(m, 47, 33568)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	if !(128 <= b) {
		av = 0
		A = b
		S = av
		t = b
		T = g
		u = av
		U = 0
		V = av
		goto g
	}
	if !(2047 < uint32(b)) {
		bl = 6
		bm = 0
		A = int32(uint32(b)>>(uint(bl)%32)) | 192
		S = bm
		t = b
		T = g
		u = bl
		U = 1
		V = bm
		goto g
	}
	if uint32(b) <= 65535 {
		goto a5
	}
	aw = b
	bn = g
	goto a3
a4:
	az = d + br
	cM = 37
	*(*uint8)(unsafe.Add(a, uint32(az)+4)) = uint8(cM)
	bs = int32(uint32(t) >> (uint(u+-6) % 32))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bs)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(az)+5)) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e+bs&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(az)+6)) = uint8(cO)
	bt = h + 6
	if S == 0 {
		W = bt
		goto h
	}
	aA = d + bt
	cP = 37
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(cP)
	bu = int32(uint32(t) >> (uint(u+-12) % 32))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bu)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+5)) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e+bu&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+6)) = uint8(cR)
	bv = h + 9
	if V == 0 {
		W = bv
		goto h
	}
	aB = d + bv
	cS = 37
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(cS)
	bw = int32(uint32(t) >> (uint(u+-18) % 32))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bw)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aB)+5)) = uint8(cT)
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(e+bw&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aB)+6)) = uint8(cU)
	W = h + 12
	goto h
aj:
	aC = 2147483647
	goto ak
al:
	bB = bz
	goto am
}
func Fn1128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, Q, i, p, e, q, R, S, r, s, T, U, j, t, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var k, am, an, u, v, ao, ap, w, x, aq, ar, y, z, as, at, A int64
	var B, au, av, C, D, aw, ax, ay, az, aA, aB, E, F, aC, aD int64
	var aE, b, l, f, aF, aG, aH, G, aI, aJ, aK, H, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, I, J, K, aT, L, N, O, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3 int32
	var a4, a5, n, P, o, a6, a7, g, h, a8, a9, ba float64
	c = 0
	aE = m.G0
	b = aE - 640
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = l + base.I32_trunc_sat_f64_u(a4)
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aF) < 2 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aG) < 2 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+aH)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aJ != 0 {
		goto k
	}
l:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
d:
	R = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	r = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	T = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	Fn1271(m, b+624, b+400, b+384)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+624))
	j = *(*int64)(unsafe.Add(a, uint32(b)+632))
	t = j & 4294967295
	if t != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn1267(m, l0, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	m.G0 = b + 640
	return
f:
	Fn2501(m, 42, 45672)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2501(m, 42, 45512)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 7248)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+aK)))
	if e != 0 {
		goto o
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	goto d
i:
	if d&4398046511104 == 0 {
		goto p
	}
	G = b + 624
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+632))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	i = Q
	n = a5
q:
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto c
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = n
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI == 0 {
		goto l
	}
	goto j
p:
	i = int64(uint64(d)>>43) & 255
	n = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto q
o:
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		H = b + 624
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
a:
	return
e:
	if t != 6 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	ad = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	Fn2439(m, b+624, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	k = *(*int64)(unsafe.Add(a, uint32(b)+632))
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	Fn1141(m, b+512, b+288, b+272)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aP != 0 {
		goto s
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto b
	}
s:
	u = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	Fn1139(m, b+624, b+256, b+240, 378559351)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aR != 2 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(a7) != 0 {
		goto b
	}
	w = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	Fn1090(m, b+624, b+224, b+208)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto g
	}
	K = base.I32_trunc_sat_f64_s(g)
t:
	y = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn1090(m, b+592, b+192, b+176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto h
	}
	O = base.I32_trunc_sat_f64_s(h)
u:
	if O|K == 0 {
		goto v
	}
	A = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn1139(m, b+624, b+160, b+144, 1217607948)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aV != 2 {
		goto b
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(a8) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = o
	C = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn1139(m, b+496, b+128, b+112, 344506837)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	Fn1082(m, b+624, b+96, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_ne(a9, float64(0)) != 0 {
		goto b
	}
	Fn2501(m, 42, 45584)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto m
g:
	if base.F64_lt(g, float64(0)) != 0 {
		goto w
	}
	I = 2147483647
x:
	if base.F64_ne(g, g) != 0 {
		goto y
	}
	J = I
z:
	K = J
	goto t
w:
	I = -2147483648
	goto x
y:
	J = 0
	goto z
h:
	if base.F64_lt(h, float64(0)) != 0 {
		goto A
	}
	L = 2147483647
B:
	if base.F64_ne(h, h) != 0 {
		goto C
	}
	N = L
D:
	O = N
	goto u
A:
	L = -2147483648
	goto B
C:
	N = 0
	goto D
v:
	E = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn1139(m, b+624, b+64, b+48, -1892672149)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if a0 != 0 {
		goto b
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(ba) != 0 {
		goto b
	}
	if base.I32_wrap_i64(k) != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn1136(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, C, ag, h, ah, ai, D, aj, ak, al, am, E, an, F, ao, ap int64
	var aq, ar, as, e, G, at, au, av, aw, H, ax, ay, az, aA, aB, q int64
	var d, aC, aD, aE, aF, I, J, aG, aH, f, K, L, N, aI, aJ, aK int64
	var aL, O, aM, aN, aO int64
	var aP, b, j, g, i, aQ, P, l, aR, aS, Q, R, r, S, aT, aU int32
	var s, t, aV, T, U, aW, V, W, aX, u, k, aY, aZ, a0, X, v int32
	var Y, n, a1, a2, Z, w, a3, a4, o, x, a5, a6, a7, aa, a8, ab int32
	var a9, ba, bb int32
	var bc, bd, p, ac, ad, be, y, bf, bg, z, A, ae, B, af float64
	c = 0
	aP = m.G0
	b = aP - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = j + base.I32_trunc_sat_f64_u(bc)
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aQ != 72 {
		goto b
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = base.I32_trunc_sat_f64_u(bd)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(P)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	l = *(*int32)(unsafe.Add(a, uint32(j+P)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	Fn1507(m, b+448, b+288)
	a = m.M
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[39]))
	Q = base.B2i32(-1 < l) & base.B2i32(aS == aR)
	p = *(*float64)(unsafe.Add(a, uint32(b)+448))
	h = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if h != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = p
	t = 1
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	Fn1129(m, b+432, b+240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	if base.I32_wrap_i64(E) != 7 {
		V = t
		W = 1
		goto n
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+416))
	T = t
	U = base.I32_trunc_sat_f64_u(be)
o:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j+U)+4)))
	V = T
	W = (aW ^ -1) & 1
n:
	if Q&(V|W) == 0 {
		goto b
	}
	if h == 0 {
		goto g
	}
p:
	if h != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto g
	}
q:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l)
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn1506(m, b+448, b+80, b+64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
g:
	if i < 1 {
		goto r
	}
	u = j
	k = 0
s:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aY) <= uint32(k) {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aZ) <= uint32(k) {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(u+a0)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	v = l + k
	y = base.F64_convert_i32_s(v)
	bf = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if -1 < v {
		n = v
		goto u
	}
	if base.F64_gt(y, float64(0)) != 0 {
		goto v
	}
	Y = 0
w:
	n = Y
u:
	if 2147483646 < uint32(n) {
		goto h
	}
	if base.F64_ne(y, base.F64_convert_i32_u(n)) != 0 {
		goto h
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn2578(m, base.I32_trunc_sat_f64_u(bf), n, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
x:
	Z = k + 1
	if i != Z {
		u = u + 8
		k = Z
		goto s
	}
r:
	af = base.F64_convert_i32_s(l + i)
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 464
	return
i:
	Fn2501(m, 42, 5200)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2501(m, 42, 5248)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto i
	}
	if q != 7 {
		goto A
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		goto i
	}
A:
	w = base.I32_wrap_i64(q)
	if uint32(w+-1) < 2 {
		goto j
	}
	if w == 195 {
		goto j
	}
	if w != 67 {
		goto B
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	Fn1365(m, b+416, b+224, b+208, b+192)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
C:
	I = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	Fn1122(m, b+448, b+176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(base.F64_add(z, base.F64_convert_i32_s(i)), float64(9.007199254740991e+15)) != 0 {
		goto z
	}
	if i < 1 {
		B = z
		goto D
	}
	o = 0
	x = j
	A = z
E:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = A
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(a5) <= uint32(o) {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(a6) <= uint32(o) {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(x+a7)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	ae = base.F64_add(A, float64(1))
	Fn1137(m, b+448, b+160, b+144, b+128)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ab = o + 1
	if i != ab {
		o = ab
		x = x + 8
		A = ae
		goto E
	}
	B = ae
D:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = B
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	aM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	Fn1506(m, b+448, b+112, b+96)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	af = B
	goto y
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = p
	R = base.I32_trunc_sat_f64_u(p)
	r = base.B2i32(h == 7) & base.B2i32(R == 0)
	S = base.I32_wrap_i64(h)
	if S == 7 {
		T = r
		U = R
		goto o
	}
	if S != 33 {
		t = r
		goto m
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	Fn1245(m, b+448, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(D+-1) {
		goto G
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ad = float64(0)
	s = base.F64_gt(ac, ad) | base.F64_lt(ac, ad) ^ 1
k:
	if Q&(r|(s^1)) == 0 {
		goto b
	}
	goto p
a:
	return
G:
	if base.B2i32(D == 0) != 0 {
		s = 1
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	aU = Fn2487(m, b+256)
	a = m.M
	s = base.B2i32(aU == 0)
	goto k
c:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	goto d
t:
	if e&4398046511104 != 0 {
		X = b + 448
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
v:
	Y = -1
	goto w
h:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = y
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn1126(m, b+352, b+48, b+32, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto x
B:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	goto C
e:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	goto f
F:
	if f&4398046511104 != 0 {
		aa = b + 448
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
}
func Fn1231(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, aj, ak, al, am, an, A, g, B, ao, ap, aq, ar, as, at, r int64
	var e, au, av, aw, ax, C, D, E, F, ay, az, G, H, aA, aB, I int64
	var J, aC, aD, aE, aF, aG, K, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, L, aU, aV, aW, N, aX, aY, aZ, a0, a1 int64
	var a2, b, a3, n, d, f, k, a4, a5, O, P, Q, a6, h, a7, a8 int32
	var R, S, s, o, a9, ba, bb, T, U, i, V, W, X, Y, bc, Z int32
	var aa, bd, ab, ac, be, bf, bg, ad, bh, bi, t, bj, bk, bl, u, bm int32
	var bn, ae, bo, bp, bq, p, v, w, x, af, ag, br, bs, y, z, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, j, bG, q, l, bH, ah, ai float64
	c = 0
	a2 = m.G0
	b = a2 - 560
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 != 72 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(bE)
	f = n + d
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k < 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(d)
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a4 < k {
		goto c
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	Fn1134(m, b+544, b+352)
	a = m.M
	bF = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_ne(bF, float64(0)) != 0 {
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	Fn1155(m, b+544, b+336)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto f
	}
	Q = base.I32_trunc_sat_f64_s(j)
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	h = 0
o:
	if uint32(h) < uint32(a6) {
		goto p
	}
	o = 0
e:
	if o&Q == 0 {
		goto c
	}
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 == 0 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ba != 0 {
		goto r
	}
q:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = A
d:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	U = Fn2577(m, d, k)
	a = m.M
	i = k + -1
	V = i << 3
	if V == 0 {
		goto s
	}
	W = 2147483647
	if uint32(U) < uint32(W) {
		goto t
	}
	X = W
u:
	Y = n + X
	base.MemoryCopy(m, Y, Y+8, V)
s:
	if d == 0 {
		goto b
	}
	bc = 0
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	if Z == bc {
		goto b
	}
	aa = int32(uint32(d) >> 4)
	if uint32(d) < uint32(Z) {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = int32(uint32(d) >> 5)
	ac = bd + ab&134217472 + ab&224
	aq = *(*int64)(unsafe.Add(a, uint32(ac)))
	ar = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if aq&(int64(1)<<(uint(base.I64_extend_i32_u(aa))%64))&(ar^-1) == 0 {
		goto w
	}
v:
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(d)>>9)))) = uint8(bf)
w:
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bg+aa))))
	if ad == 72 {
		goto b
	}
	if ad == 246 {
		goto b
	}
	bh = 72
	bi = *(*int32)(unsafe.Add(a, _consts[40]))
	t = int32(uint32(d) >> 13)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+t))))
	switch bj + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	v = p + d
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(w) <= uint32(i) {
		y = p
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(x) <= uint32(i) {
		y = p
		goto g
	}
	if uint32(w) < uint32(x) {
		goto z
	}
	af = x
A:
	ag = (af - i) << 3
	if ag == 0 {
		goto B
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)+4))
	base.MemoryFill(m, p+br+i<<3, int32(0), ag)
B:
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	y = bs
g:
	*(*int32)(unsafe.Add(a, uint32(y+d))) = i
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
h:
	m.G0 = b + 560
	return
i:
	Fn2501(m, 42, 5200)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto i
	}
	if r != 7 {
		goto C
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto i
	}
C:
	z = base.I32_wrap_i64(r)
	if uint32(z+-1) < 2 {
		goto j
	}
	if z == 195 {
		goto j
	}
	if z != 67 {
		goto D
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn1365(m, b+400, b+320, b+304, b+288)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
E:
	C = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	Fn1122(m, b+544, b+272)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_ne(q, float64(0)) != 0 {
		goto F
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn1506(m, b+544, b+16, b)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
		*(*int64)(unsafe.Add(a, uint32(l0))) = G
		goto h
	}
a:
	return
f:
	if base.F64_lt(j, float64(0)) != 0 {
		goto G
	}
	O = 2147483647
H:
	if base.F64_ne(j, j) != 0 {
		goto I
	}
	P = O
J:
	Q = P
	goto n
G:
	O = -2147483648
	goto H
I:
	P = 0
	goto J
K:
	o = R
	goto e
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if !(uint32(h) < uint32(a7)) {
		o = 0
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int64)(unsafe.Add(a, uint32(n+a8+h<<3)))
	if base.B2i32(an == 0) != 0 {
		o = 0
		goto e
	}
	R = 1
	S = h + R
	if S < h {
		goto L
	}
	s = S
M:
	if s < k {
		h = s
		goto o
	}
	goto K
L:
	s = 2147483647
	goto M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int64)(unsafe.Add(a, uint32(n+bb)))
	if g == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		T = b + 544
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
t:
	X = U
	goto u
k:
	bq = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(d)>>4)))) = uint8(bh)
	goto b
y:
	if d&8191 != 0 {
		goto b
	}
	goto k
x:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[41]))
	u = bl + t*12
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if bm&8 == bk {
		ae = t
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ae = bn
N:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	bp = base.I32_rem_u_s(d-ae<<13, bo)
	if bp == 0 {
		goto k
	}
	goto b
z:
	af = w
	goto A
D:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	goto E
F:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	Fn1124(m, b+480, b+256, b+240)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if base.F64_gt(q, float64(1)) == 0 {
		goto O
	}
	l = float64(1)
P:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = l
	aE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	Fn1123(m, b+544, b+224, b+208)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_add(l, float64(-1))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	bH = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(bH, float64(0)) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = l
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	Fn1124(m, b+416, b+160, b+144)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	Fn1137(m, b+544, b+128, b+112, b+96)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
l:
	ah = base.F64_add(l, float64(1))
	if base.F64_lt(ah, q) != 0 {
		l = ah
		goto P
	}
O:
	ai = base.F64_add(q, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ai
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	Fn1228(m, b+544, b+80, b+64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ai
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	Fn1506(m, b+544, b+48, b+32)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto h
Q:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	Fn1228(m, b+544, b+192, b+176)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1236(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, av, aw, ax, ay, az, aA, aB, u, e, aC, aD, aE, aF, I, J int64
	var aG, K, aH, aI, aJ, L, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, g, N, O, P, Q, aX, aY, aZ, R, a0, a1, a2 int64
	var a3, b, i, S, p, f, a4, c, n, j, a5, a6, T, U, V, a7 int32
	var k, a8, a9, W, X, v, o, h, Y, Z, aa, w, ab, x, ac, ad int32
	var ba, bb, ae, af, bc, ag, ah, bd, be, bf, ai, bg, bh, y, bi, bj int32
	var bk, z, bl, bm, aj, bn, bo, bp, q, A, B, C, ak, al, bq, br int32
	var D, E, bs, bt, bu, bv, bw, bx, am, an, r, F, by, bz, bA, ao int32
	var bB, ap, bC, bD, bE, bF int32
	var bG, bH, bI, l, bJ, s, aq, ar, as, G, t, bK, H, at, au float64
	d = 0
	a3 = m.G0
	b = a3 - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = base.I32_trunc_sat_f64_u(bG)
	p = i + S
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 != 72 {
		goto c
	}
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(bH)
	n = i + c
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	if j < 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(c)
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a5 < j {
		goto c
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	Fn1134(m, b+448, b+304)
	a = m.M
	bI = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(bI, float64(0)) != 0 {
		goto l
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	Fn1155(m, b+448, b+288)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto g
	}
	V = base.I32_trunc_sat_f64_s(l)
m:
	if j != 0 {
		goto n
	}
	o = 1
d:
	if o&V == 0 {
		goto c
	}
l:
	h = j + f
	if f < 1 {
		goto b
	}
	Y = Fn2577(m, c, h)
	a = m.M
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto o
	}
	aa = Z
p:
	w = i + aa
	ab = 3
	x = f << (uint(ab) % 32)
	ac = j << (uint(ab) % 32)
	if ac == 0 {
		goto q
	}
	base.MemoryCopy(m, w+x, w, ac)
q:
	ad = 0
	ba = Fn2577(m, S, ad)
	a = m.M
	if x == ad {
		goto r
	}
	base.MemoryCopy(m, w, i+ba, x)
r:
	if c == 0 {
		goto b
	}
	bb = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	if ae == bb {
		goto b
	}
	af = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ae) {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, _consts[11]))
	ag = int32(uint32(c) >> 5)
	ah = bc + ag&134217472 + ag&224
	aA = *(*int64)(unsafe.Add(a, uint32(ah)))
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(af))%64))&(aB^-1) == 0 {
		goto t
	}
s:
	bd = *(*int32)(unsafe.Add(a, _consts[10]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(c)>>9)))) = uint8(be)
t:
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bf+af))))
	if ai == 72 {
		goto b
	}
	if ai == 246 {
		goto b
	}
	bg = 72
	bh = *(*int32)(unsafe.Add(a, _consts[40]))
	y = int32(uint32(c) >> 13)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+y))))
	switch bi + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
b:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	A = q + c
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) <= uint32(h) {
		D = q
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(C) <= uint32(h) {
		D = q
		goto h
	}
	if uint32(B) < uint32(C) {
		goto w
	}
	ak = C
x:
	al = (ak - h) << 3
	if al == 0 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	base.MemoryFill(m, q+bq+h<<3, int32(0), al)
y:
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	D = br
h:
	*(*int32)(unsafe.Add(a, uint32(D+c))) = h
	au = base.F64_convert_i32_s(h)
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = au
	m.G0 = b + 464
	return
i:
	Fn2501(m, 42, 5200)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2501(m, 42, 38360)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2501(m, 45, 38408)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto i
	}
	if u != 7 {
		goto C
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto i
	}
C:
	E = base.I32_wrap_i64(u)
	if uint32(E+-1) < 2 {
		goto j
	}
	if E == 195 {
		goto j
	}
	if E != 67 {
		goto D
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	Fn1365(m, b+336, b+272, b+256, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
E:
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	Fn1122(m, b+448, b+224)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if f < 1 {
		goto F
	}
	aq = base.F64_convert_i32_u(f)
	ar = base.F64_add(s, aq)
	if base.F64_gt(ar, float64(9.007199254740991e+15)) != 0 {
		goto A
	}
	if base.F64_gt(ar, float64(4.294967295e+09)) == 0 {
		goto G
	}
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	if aG == 72 {
		goto B
	}
G:
	as = float64(0)
	if base.F64_gt(s, as) == 0 {
		goto H
	}
	G = s
I:
	t = base.F64_add(G, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = t
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	Fn1123(m, b+448, b+208, b+192)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_add(base.F64_add(G, aq), float64(-1))
	bK = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_eq(bK, float64(0)) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = t
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	aK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	Fn1124(m, b+352, b+144, b+128)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	Fn1137(m, b+448, b+112, b+96, b+80)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
K:
	if base.F64_gt(t, float64(0)) != 0 {
		G = t
		goto I
	}
H:
	am = 1
	if am < f {
		goto L
	}
	an = am
M:
	r = 0
	F = i
	H = as
N:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(by) <= uint32(r) {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(bz) <= uint32(r) {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(F+bA)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = H
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	Fn1137(m, b+448, b+64, b+48, b+32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ap = r + 1
	if an != ap {
		r = ap
		F = F + 8
		H = base.F64_add(H, float64(1))
		goto N
	}
F:
	at = base.F64_add(s, base.F64_convert_i32_s(f))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = at
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn1506(m, b+448, b+16, b)
	a = m.M
	bC = m.ExcPending
	if bC == 0 {
		au = at
		goto z
	}
a:
	return
g:
	if base.F64_lt(l, float64(0)) != 0 {
		goto P
	}
	T = 2147483647
Q:
	if base.F64_ne(l, l) != 0 {
		goto R
	}
	U = T
S:
	V = U
	goto m
P:
	T = -2147483648
	goto Q
R:
	U = 0
	goto S
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	k = 0
T:
	if uint32(k) < uint32(a7) {
		goto U
	}
	o = 0
	goto d
V:
	o = W
	goto d
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if !(uint32(k) < uint32(a8)) {
		o = 0
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	az = *(*int64)(unsafe.Add(a, uint32(i+a9+k<<3)))
	if base.B2i32(az == 0) != 0 {
		o = 0
		goto d
	}
	W = 1
	X = k + W
	if X < k {
		goto W
	}
	v = X
X:
	if v < j {
		k = v
		goto T
	}
	goto V
W:
	v = 2147483647
	goto X
o:
	aa = Y
	goto p
k:
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(c)>>4)))) = uint8(bg)
	goto b
v:
	if c&8191 != 0 {
		goto b
	}
	goto k
u:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[41]))
	z = bk + y*12
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if bl&8 == bj {
		aj = y
		goto Y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aj = bm
Y:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	bo = base.I32_rem_u_s(c-aj<<13, bn)
	if bo == 0 {
		goto k
	}
	goto b
w:
	ak = B
	goto x
D:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	goto E
J:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	Fn1228(m, b+448, b+176, b+160)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto K
L:
	an = f
	goto M
e:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N
	goto f
O:
	if g&4398046511104 != 0 {
		ao = b + 448
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
}
func Fn1277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, W, X, Y, bd, be, Z, bf, aa, bg, bh, bi, ab, g, ac, ad int64
	var ae, af, h, ag, ah, ai, bj, bk, aj, i, ak, al, am, v, w, bl int64
	var bm, bn, bo, an, ao, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, k, bF, ap, x, bG, aq int64
	var bH, b, bI, q, bJ, ar, bK, l, K, as, at, L, y, bL, bM, bN int32
	var bO, d, bP, z, au, av, bQ, aw, bR, ax, ay, bS, A, bT, bU, az int32
	var bV, aA, aB, bW, bX, bY, aC, aD, N, B, bZ, b0, b1, b2, n, b3 int32
	var aE, C, aF, aG, b4, b5, b6, b7, b8, b9, aH, aI, O, D, ca, cb int32
	var cc, cd, j, ce, aJ, E, aK, cf, o, cg, ch, ci, aL, cj, ck, cl int32
	var cm, aM, cn, r, P, co, c, aN, cp, aO, Q, cq, cr, cs, ct, cu int32
	var cv, aP, aQ, R, F, cw, cx, cy, cz, f, cA, aR, G, aS, cB, cC int32
	var cD, s, aT, aU, S, H, cE, cF, cG, cH, e, cI, aV, cJ, aW, cK int32
	var aX, cL, cM, aY, cN, aZ, a0, cO, cP, cQ, cR, cS, a1, a2, T, I int32
	var cT, cU, cV, cW, t, cX, a3, J, a4, cY, cZ, c0, U, c1, V, a5 int32
	var a6, a7, c2, c3, c4, c5, p, c6, c7, c8, a8, c9, da, db, a9, dc int32
	var dd, de int32
	var df, ba, dg, dh, di, bb, bc float64
	u = 0
	bH = m.G0
	b = bH - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bI != 6 {
		goto g
	}
	df = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(df) != 57624 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	ar = Fn2481(m, bJ, 32)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	l = q + ar
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = W
	X = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(l))) = X
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = W
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+34)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 32
	ba = base.F64_convert_i32_u(ar)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ba
	as = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[2]))))
	L = as * 12
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	if uint32(bL) <= uint32(y) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))) = y + at
	bM = *(*int32)(unsafe.Add(a, _consts[5]))
	bN = 37
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(y)>>4)))) = uint8(bN)
	d = y
l:
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bP+d))) = K
	z = d + 32
	au = 0
m:
	av = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = bQ + z
	*(*uint8)(unsafe.Add(a, uint32(aw+-16))) = uint8(av)
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(aw+-24))) = Y
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = bR + z
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(ax+-8))) = Y
	ay = au + 2
	if 2 != ay {
		z = z + 32
		au = ay
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bS+d)+4)) = 2
	A = q + d
	bT = 32
	*(*uint8)(unsafe.Add(a, uint32(A)+32)) = uint8(bT)
	*(*float64)(unsafe.Add(a, uint32(A)+24)) = ba
	bU = 0
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	if az == bU {
		goto h
	}
	if uint32(d) < uint32(az) {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = int32(uint32(d) >> 5)
	aB = bV + aA&134217472 + aA&224
	bd = *(*int64)(unsafe.Add(a, uint32(aB)))
	be = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	if bd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(be^-1) == 0 {
		goto h
	}
n:
	bW = *(*int32)(unsafe.Add(a, _consts[10]))
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(d)>>9)))) = uint8(bX)
h:
	bY = 2
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[2]))))
	N = aC * 12
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	bZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	if uint32(bZ) <= uint32(B) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3]))) = B + aD
	b0 = *(*int32)(unsafe.Add(a, _consts[5]))
	b1 = 72
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(B)>>4)))) = uint8(b1)
	n = B
p:
	b3 = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aE + n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	aF = n + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, aE+aF, int32(0), int32(32))
	aG = *(*int32)(unsafe.Add(a, _consts[43]))
	b4 = Fn2579(m, aG+2, d)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(b4)
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	bf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	Fn2578(m, n, 0, b+64)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn2579(m, aG+3, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(b7)
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	bg = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	Fn2578(m, n, 1, b+48)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[2]))))
	O = aH * 12
	D = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[3])))
	ca = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	if uint32(ca) <= uint32(D) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[3]))) = D + aI
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
	cc = 72
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(D)>>4)))) = uint8(cc)
	j = D
r:
	ce = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aJ + j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	aK = j + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	base.MemoryFill(m, aJ+aK, int32(0), int32(32))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	Fn2578(m, j, 0, b+32)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	o = q + n
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if cg == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ch != 0 {
		goto t
	}
s:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
c:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	Fn2578(m, j, 1, b+16)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ck) < 2 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 < uint32(cl) {
		goto v
	}
u:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
d:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ai
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn2578(m, j, 2, b)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bc = base.F64_convert_i32_u(j)
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = bc
	m.G0 = b + 432
	return
b:
	Fn2501(m, 42, 31392)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 31440)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2501(m, 42, 31240)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bk
	r = b + 416
	P = b + 272
	co = m.G0
	c = co - 48
	m.G0 = c
	aN = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aN == 6 {
		goto y
	}
	if aN != 33 {
		goto z
	}
	cp = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = *(*float64)(unsafe.Add(a, uint32(P)))
	Q = aO + base.I32_trunc_sat_f64_u(dg)
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cq == cp {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if cr != 0 {
		goto B
	}
A:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
f:
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	Fn1221(m, r, c)
	a = m.M
i:
	m.G0 = c + 48
	di = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(di, float64(0)) != 0 {
		goto x
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[2]))))
	R = aP * 12
	F = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	cw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	if uint32(cw) <= uint32(F) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3]))) = F + aQ
	cx = *(*int32)(unsafe.Add(a, _consts[5]))
	cy = 72
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(F)>>4)))) = uint8(cy)
	f = F
D:
	cA = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aR + f
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	aS = f + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, aR+aS, int32(0), int32(32))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	Fn2578(m, f, 1, b+256)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	Fn2578(m, f, 2, b+240)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[2]))))
	S = aT * 12
	H = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	cE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	if uint32(cE) <= uint32(H) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3]))) = H + aU
	cF = *(*int32)(unsafe.Add(a, _consts[5]))
	cG = 37
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(H)>>4)))) = uint8(cG)
	e = H
F:
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cI+e))) = cD
	aV = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = cJ + e + aV
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aW)+16)) = uint8(aV)
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cK+e)+4)) = 1
	aX = s + e
	cL = 72
	*(*uint8)(unsafe.Add(a, uint32(aX)+16)) = uint8(cL)
	bb = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(aX)+8)) = bb
	cM = 0
	aY = *(*int32)(unsafe.Add(a, _consts[9]))
	if aY == cM {
		goto j
	}
	if uint32(e) < uint32(aY) {
		goto G
	}
	cN = *(*int32)(unsafe.Add(a, _consts[11]))
	aZ = int32(uint32(e) >> 5)
	a0 = cN + aZ&134217472 + aZ&224
	bl = *(*int64)(unsafe.Add(a, uint32(a0)))
	bm = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	if bl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(bm^-1) == 0 {
		goto j
	}
G:
	cO = *(*int32)(unsafe.Add(a, _consts[10]))
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(cO+int32(uint32(e)>>9)))) = uint8(cP)
j:
	cQ = *(*int32)(unsafe.Add(a, _consts[43]))
	cR = Fn2579(m, cQ+4, e)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(cR)
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[2]))))
	T = a1 * 12
	I = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	cT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	if uint32(cT) <= uint32(I) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3]))) = I + a2
	cU = *(*int32)(unsafe.Add(a, _consts[5]))
	cV = 72
	*(*uint8)(unsafe.Add(a, uint32(cU+int32(uint32(I)>>4)))) = uint8(cV)
	t = I
I:
	cX = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	J = a3 + t
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 4
	a4 = t + 16
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	base.MemoryFill(m, a3+a4, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(t)
	bn = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	Fn2578(m, t, 0, b+224)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = 7
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	U = Fn2481(m, c0, cZ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	V = s + U
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(V))) = 281474976972800
	a5 = U + 16
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto J
	}
	a7 = a6
K:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 7
	an = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(U)
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	Fn1139(m, b+384, b+208, b+192, 132808088)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	Fn1148(m, b+288, b+176, b+160)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	by = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	Fn2446(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	Fn2578(m, f, 0, b+80)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	p = s + f
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(c6) < 2 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(c7) < 2 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = *(*int64)(unsafe.Add(a, uint32(s+c8)+8))
	if k == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(k) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	goto b
a:
	return
k:
	bO = Fn2503(m, at, 37)
	a = m.M
	d = bO
	goto l
o:
	b2 = Fn2503(m, aD, 72)
	a = m.M
	n = b2
	goto p
q:
	cd = Fn2503(m, aI, 72)
	a = m.M
	j = cd
	goto r
t:
	ci = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(q+ci)))
	if g == 0 {
		ac = 0
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		aL = b + 368
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
v:
	cm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(q+cm)+8))
	if h == 0 {
		ag = 0
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		aM = b + 368
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
y:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	dh = *(*float64)(unsafe.Add(a, uint32(P)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+base.I32_trunc_sat_f64_u(dh))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[42]))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(int32(uint32(cv)>>4) & 1)
	goto i
z:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto i
B:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i = *(*int64)(unsafe.Add(a, uint32(aO+cs)))
	if i == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ak
		goto f
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto f
	}
	if i&4398046511104 != 0 {
		Fn2482(m, c+32, i)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
C:
	cz = Fn2503(m, aQ, 72)
	a = m.M
	f = cz
	goto D
E:
	cH = Fn2503(m, aU, 37)
	a = m.M
	e = cH
	goto F
H:
	cW = Fn2503(m, a2, 72)
	a = m.M
	t = cW
	goto I
J:
	a7 = a5
	goto K
L:
	if k&4398046511104 == 0 {
		goto M
	}
	a8 = b + 288
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+296)))
	ap = bF
N:
	if ap != 6 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(c9) < 3 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(da) < 3 {
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(p)+4))
	x = *(*int64)(unsafe.Add(a, uint32(s+db)+16))
	if uint64(x) < 18444492273895866368 {
		goto e
	}
	if x&4398046511104 == 0 {
		goto O
	}
	a9 = b + 288
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+296)))
	aq = bG
P:
	if aq != 6 {
		goto e
	}
	bc = bb
	goto w
M:
	ap = int64(uint64(k)>>43) & 255
	goto N
O:
	aq = int64(uint64(x)>>43) & 255
	goto P
}
func Fn1319(m *base.Module) int32 {
	b := m.M
	var ac, a, j, ad, ae, c, af, i, k, l, n, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, o int32
	var p, q, r, s, t, ay, u, v, d, e, az, aA, w, x, f, g int64
	var aB, aC, y, z, A, B, aD, aE, C, D, E, F, aF, aG, G, H int64
	var I, J, aH, aI, K, L, aJ, aK, aL, aM, N, O, P, Q, aN, aO int64
	var R, S, T, U, aP, aQ, V, h, W, aR, aS, X, Y, Z, aT, aU int64
	var aV, aW, aX, aa, ab, aY, aZ, a0, a1 int64
	ac = m.G0
	a = ac - 1088
	m.G0 = a
	j = *(*int32)(unsafe.Add(b, _consts[45]))
	if j != 0 {
		o = j
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, _consts[0]))
	ae = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
	c = Fn2481(m, ae, 7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = ad + c
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(i))) = 281474977759232
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto c
	}
	n = l
d:
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[45])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(c)
	p = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = p
	q = 4678227362628763648
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = t
	ay = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = q
	Fn1312(m, a+1072, a+608, a+592, a+576, 10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	u = 4676043732536000512
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = v
	d = 4678225163605508096
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = e
	az = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aA
	Fn1519(m, a+1072, a+560, a+544, a+528, a+512, 3)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = 4676045931559256064
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = x
	f = 4678225163605508096
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = g
	aB = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aC
	Fn1519(m, a+1072, a+496, a+480, a+464, a+448, 3)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = 4675932681861595136
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = z
	A = 4678226263117135872
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = B
	aD = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aE
	Fn1312(m, a+1072, a+432, a+416, a+400, 10)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = 4665016730421035008
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = D
	E = 4678221865070624768
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = F
	aF = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aG
	Fn1312(m, a+1072, a+384, a+368, a+352, 10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	G = 4676058026187161600
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = H
	I = 4678224064093880320
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = J
	aH = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aI
	Fn1312(m, a+1072, a+336, a+320, a+304, 10)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = 4678220765558996992
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = L
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aK
	am = 0
	aL = *(*int64)(unsafe.Add(b, _consts[47]))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aL
	aM = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aM
	Fn1312(m, a+1072, a+288, a+272, a+256, am)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	N = 4676062424233672704
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = O
	P = 4678222964582252544
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Q
	aN = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aO
	Fn1312(m, a+1072, a+240, a+224, a+208, 10)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	R = 4644055640749113344
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = S
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = T
	U = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = U
	aP = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aQ
	Fn1312(m, a+1072, a+192, a+176, a+160, 2)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	V = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = V
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = h
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	aR = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aS
	Fn1312(m, a+1072, a+144, a+128, a+112, 2)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4625196817309499392
	ar = *(*int32)(unsafe.Add(b, _consts[49]))
	if ar != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[49])) = 1
	X = 4678147098279936000
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Y
	Fn1129(m, a+1072, a+96)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4644477853214179328
	at = Fn1319(m)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(at)
	Z = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Z
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aX
	Fn1516(m, a+1008, a+80, a+64, a+48, 0)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aa
	ab = 4678147098279936000
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ab
	aY = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a1
	*(*int64)(unsafe.Add(b, uint32(a))) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aa
	Fn1312(m, a+1072, a+32, a+16, a, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(b, _consts[45]))
	o = ax
b:
	m.G0 = a + 1088
	return o
a:
	return 0
c:
	n = k
	goto d
}
func Fn1325(m *base.Module) int32 {
	b := m.M
	var Z, a, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap int32
	var d, e, f, g, h, i, j, aq, ar, k, l, n, o, as, at, p int64
	var q, r, s, au, av, t, u, v, w, aw, ax, x, y, c, ay, az int64
	var z, A, B, C, aA, aB, D, E, F, G, aC, aD, H, I, J, K int64
	var aE, aF, L, N, O, P, aG, aH, Q, R, S, T, aI, aJ, U, V int64
	var W, X, aK, aL, Y, aM, aN, aO, aP, aQ int64
	Z = m.G0
	a = Z - 1024
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = d
	aa = *(*int32)(unsafe.Add(b, _consts[50]))
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[50])) = 1
	e = 4678150396814819328
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = f
	Fn1129(m, a+1008, a+576)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = g
	h = 4675963468187172864
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = h
	i = 9221120237041090560
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = i
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = j
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ar
	Fn1516(m, a+944, a+560, a+544, a+528, 0)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = 4676303217280155648
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = l
	n = 9218868437227405312
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = n
	o = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = o
	as = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = at
	Fn1516(m, a+944, a+512, a+496, a+480, 0)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = 4676306515815038976
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = q
	r = -4503599627370496
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = r
	s = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = s
	au = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = av
	Fn1516(m, a+944, a+464, a+448, a+432, 0)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = 4676309814349922304
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = u
	v = 9218868437227405311
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = v
	w = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = w
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ax
	Fn1516(m, a+944, a+416, a+400, a+384, 0)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = 4676312013373177856
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = y
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = az
	Fn1516(m, a+944, a+368, a+352, a+336, 0)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = 4676314212396433408
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = A
	B = 4845873199050653695
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = B
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = C
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aB
	Fn1516(m, a+944, a+320, a+304, a+288, 0)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 4676317510931316736
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = E
	F = -4377498837804122113
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = F
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = G
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aD
	Fn1516(m, a+944, a+272, a+256, a+240, 0)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = 4676320809466200064
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = I
	J = 4372995238176751616
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = J
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aF
	Fn1516(m, a+944, a+224, a+208, a+192, 0)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = 4675986557931356160
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = N
	O = 4678292233814802432
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aH
	Fn1516(m, a+944, a+176, a+160, a+144, 10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Q = 4676323008489455616
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = R
	S = 4678290034791546880
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = T
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aJ
	Fn1516(m, a+944, a+128, a+112, a+96, 10)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	U = 4676325207512711168
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = V
	W = 4678291134303174656
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = X
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aL
	Fn1516(m, a+944, a+80, a+64, a+48, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = 4644477853214179328
	an = Fn1326(m)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(an)
	Y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Y
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a))) = aQ
	Fn1516(m, a+944, a+32, a+16, a, 0)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = a + 1024
	return 57608
a:
	return 0
}
func Fn1366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, am, b, D, n, i, o, E, an, ao, ap, aq, ar, p, as, F int32
	var s, j, at, au, G, H, I, av, aw, J, x, y, q, K, ax, ay int32
	var L, az, N, aA, O, P, c, d, e, Q, k, t, aB, aC, R, aD int32
	var aE, aF, z, aG, aH, aI, S, aJ, u, aK, aL, T, aM, aN, aO, aP int32
	var aQ, A, U, aR, aS, V, W, B, X, Y, aT, C, aU, aV, aW, aX int32
	var l, Z, aa, ab, aY, aZ, a0, f, a1, a2, g, ac, a3, a4, v, a5 int64
	var a6, a7, a8, ad, a9, ba, h, ae, af, ag, w, bb, bc, bd, be, ah int64
	var bf, bg, ai, aj, bh, bi, bj, bk, bl, bm, bn int64
	var bo, ak, al, bp, bq float64
	_, _, _, _, _ = au, aw, ax, aE, aN
	r = 0
	am = m.G0
	b = am - 480
	m.G0 = b
	D = -1
	n = r
	i = r
	o = r
	E = r
m:
	if D == 1 {
		c = n
		d = i
		e = o
		Q = E
		goto i
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if an != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	Fn2501(m, 42, 31088)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 480
	return
b:
	goto p
a:
	aS = int32(m.ExcTag)
	bn = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aS == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
i:
	if Q != 0 {
		goto s
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	k = c + d
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if t == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aB == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+aC)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	u = t
d:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ba
	if uint32(u) < 2 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(aK) <= 1 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+aL)+8))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
f:
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = e
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	bd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn1689(m, b+272, b+136, b+120, b+104, b+88)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aO + -1
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ah+-1) {
		goto w
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto j
	}
	goto b
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap == 6 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	Fn2501(m, 42, 31128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto o
x:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	p = Fn2481(m, ar, 32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = p
	F = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	j = s + p
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = Z
	aa = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(j))) = aa
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = Z
	*(*uint8)(unsafe.Add(a, uint32(j)+34)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aa
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(p)
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	aY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	Fn1367(m, b+336, b+200)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 0
	G = *(*int32)(unsafe.Add(a, _consts[18]))
	H = G + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = H
	bo = *(*float64)(unsafe.Add(a, uint32(b)+336))
	I = base.I32_trunc_sat_f64_u(bo)
	av = *(*int32)(unsafe.Add(a, _consts[19]))
	if G < av {
		N = H
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = p
	aw = 0
	J = *(*int32)(unsafe.Add(a, _consts[18]))
	x = *(*int32)(unsafe.Add(a, _consts[19]))
	if J <= x {
		K = x
		goto y
	}
	y = x
z:
	if y != 0 {
		goto A
	}
	q = 8
B:
	if q < J {
		y = q
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = q
	K = q
y:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[20]))
	L = Fn906(m, ay, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = L
	if L != 0 {
		goto C
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aA = *(*int32)(unsafe.Add(a, _consts[20]))
	O = aA + N*164 + -164
	P = b + 220
	if P == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	c = s
	d = I
	e = p
	Q = 0
	goto i
C:
	az = *(*int32)(unsafe.Add(a, _consts[18]))
	N = az
	goto k
A:
	q = y << 1
	goto B
D:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	u = t
	goto d
s:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aF + -1
	a1 = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	a2 = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a2
	z = c + d
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(aG) < 2 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(aH) <= 1 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+aI)+8))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
h:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = e
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	Fn1682(m, b+224, b+184, b+168, b+152)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto v
t:
	if f&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = e
		R = b + 320
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		aD = *(*int32)(unsafe.Add(a, uint32(k)))
		u = aD
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	u = t
	goto d
g:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	goto h
E:
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = e
		S = b + 256
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
e:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	goto f
u:
	if h&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = e
		T = b + 304
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
j:
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bp) == 57624 {
		goto b
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	aj = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = e
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn1139(m, b+448, b+56, b+40, 132808088)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if A&-129 == 67 {
		goto b
	}
	if A < 6 {
		goto b
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+448))
	U = 0
	if base.B2i32(A != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bq) != U) == U {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = e
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	Fn1148(m, b+416, b+24, b+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
w:
	if ah == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = e
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	aP = Fn2487(m, b+72)
	a = m.M
	if aP == 0 {
		goto b
	}
	goto j
q:
	V = int32(bn)
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	B = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b + 220
	Y = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if Y == 0 {
		goto l
	}
	if X == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if aT == X {
		goto F
	}
	C = 0
G:
	if C != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(b)+476))
		aV = *(*int32)(unsafe.Add(a, uint32(b)+472))
		aW = *(*int32)(unsafe.Add(a, uint32(b)+468))
		D = C
		n = aV
		i = aW
		o = aU
		E = W
		goto m
	}
	Fn20(m, B, W)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	C = Y
	goto G
}
func Fn1523(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bs, b, H, bt, bu, t, I, ag, g, u, J, ah, ai, aj, ak, K int32
	var al, L, k, am, an, ao, ap, v, N, l, aq, ar, as, O, P, at int32
	var au, av, aw, ax, w, bv, ay, Q, bw, bx, by, R, x, az, aA, bz int32
	var aB, y, S, bA, aC, T, aD, aE, n, aF, aG, e, aH, c, h, z int32
	var bB, U, o, aI, aJ, aK, aL, A, aM, bC, bD, aN, aO, p, V, bE int32
	var aP, bF, aQ, aR, bG, aS, B, bH, W, X, C, aT, aU, bI, D, Y int32
	var E, bJ, aV, q, aW, aX, bK, aY, aZ, bL, a0, Z, bM, bN, a1, aa int32
	var a2, a3, r, a4, bO, bP, ab, ac, ad, bQ, a5, bR, i, bS, a6, bT int32
	var bU, F, a7, bV, bW, a8, a9, ba, bb, bc, G, bX, ae, af, bY, bd int32
	var be, bZ, bf, bg, b0, bh, bi, b1, bj, bk, bl, b2 int32
	var bm, b3, b4, b5, b6, f, b7, b8, b9, bn, ca, cb, cc, cd, bo, bp int64
	var ce, cf, bq, cg, ch, ci, cj, ck, cl int64
	var cm, d, br, cn, co, s, j float64
	bs = m.G0
	b = bs - 256
	m.G0 = b
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = base.I32_wrap_i64(bm)
	if H == 7 {
		goto n
	}
	if H == 72 {
		goto o
	}
	if H != 33 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	Fn1281(m, b+192, b+48, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bu != 0 {
		goto p
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(cm) == 0 {
		goto a
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
f:
	m.G0 = b + 256
	return
a:
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	Fn1090(m, l0, b+16, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto e
	}
	goto f
g:
	aH = base.I32_trunc_sat_f64_u(br)
	if aH == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + aH
	z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if z != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = br
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	U = bB * 20
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = U + o
	if t != 5 {
		goto r
	}
	if U < 1 {
		goto a
	}
	aJ = base.I32_trunc_sat_f64_u(d)
	aK = 2147483647
	if uint32(aJ) < uint32(aK) {
		goto s
	}
	aL = aK
t:
	A = o
u:
	aM = c + A
	bC = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if bC != aL {
		goto v
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aM+18))))
	if bD&255 == 5 {
		i = A
		goto b
	}
v:
	aN = A + 20
	if aN < aI {
		A = aN
		goto u
	}
	goto a
c:
	aF = (int32(uint32(n)>>15) ^ n) * -2048144777
	aG = (int32(uint32(aF)>>13) ^ aF) * -1028477379
	e = int32(uint32(aG)>>16) ^ aG
	goto g
w:
	R = J + g
	if J < 4 {
		y = g
		S = 374761393
		goto x
	}
	x = g
	az = 374761393
y:
	aA = x + 4
	bz = *(*int32)(unsafe.Add(a, uint32(u+4+x)))
	aB = base.I32_rotl(bz*-1028477379+az, int32(17)) * 668265263
	if x+8 <= R {
		x = aA
		az = aB
		goto y
	}
	y = aA
	S = aB
x:
	if R == y {
		T = S
		goto z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u+y)+4))
	aC = -1
	T = base.I32_rotl(bA&int32(int64(aC<<(uint((R-y)<<3)%32))^int64(aC))*-1028477379+S, int32(17)) * 668265263
z:
	aD = (int32(uint32(T)>>15) ^ T) * -2048144777
	aE = (int32(uint32(aD)>>13) ^ aD) * -1028477379
	e = int32(uint32(aE)>>16) ^ aE
	goto g
o:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b8
	w = Fn1083(m, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto e
	}
	if w == -1 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = ay + base.I32_trunc_sat_f64_u(cn)
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(bw) <= uint32(w) {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(bx) <= uint32(w) {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b9 = *(*int64)(unsafe.Add(a, uint32(ay+by+w<<3)))
	if b9 == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
n:
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = base.I32_wrap_i64(f)
	if t == 5 {
		e = 0
		goto g
	}
	I = base.I32_trunc_sat_f64_u(d)
	ag = 2147483647
	if uint32(I) < uint32(ag) {
		goto A
	}
	g = ag
B:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(u+I)))
	if t != 67 {
		goto w
	}
	ah = 1
	ai = J << (uint(ah) % 32)
	if ah <= ai {
		goto C
	}
	n = 374761393
	goto c
e:
	return
A:
	g = I
	goto B
C:
	aj = ai + g
	ak = 0
	K = ak
	al = ak
	L = 374761393
	k = g + 2
D:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(u+k+2))))
	an = int32(int64(am&255<<(uint(K)%32)) | int64(al))
	ao = K + 8
	if ao != 32 {
		v = ao
		N = an
		l = L
		goto E
	}
	ap = 0
	v = ap
	N = ap
	l = base.I32_rotl(an*-1028477379+L, int32(17)) * 668265263
E:
	aq = int32(uint32(am) >> 8)
	if aq == 0 {
		O = v
		P = N
		goto F
	}
	ar = int32(int64(aq<<(uint(v)%32)) | int64(N))
	as = v + 8
	if as == 32 {
		goto G
	}
	O = as
	P = ar
F:
	if aj <= k {
		goto H
	}
	av = O
	aw = P
	ax = l
I:
	K = av
	al = aw
	L = ax
	k = k + 2
	goto D
H:
	if O == 0 {
		n = l
		goto c
	}
	n = base.I32_rotl(P*-1028477379+l, int32(17)) * 668265263
	goto c
G:
	at = base.I32_rotl(ar*-1028477379+l, int32(17)) * 668265263
	au = 0
	if k < aj {
		av = au
		aw = au
		ax = at
		goto I
	}
	n = at
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
h:
	if bl == 0 {
		goto a
	}
	goto d
i:
	if base.F64_lt(j, float64(0)) != 0 {
		goto J
	}
	bj = 2147483647
K:
	if base.F64_ne(j, j) != 0 {
		goto L
	}
	bk = bj
M:
	bl = bk
	goto h
q:
	if t != 5 {
		goto N
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if a6 == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[51]))
	bU = *(*int32)(unsafe.Add(a, uint32(c+bT+z*24)+8))
	F = bU + c + 17
	a7 = a6
O:
	bV = *(*int32)(unsafe.Add(a, uint32(F+-5)))
	if bV != base.I32_trunc_sat_f64_u(d) {
		goto P
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bW&255 == 5 {
		goto d
	}
P:
	a8 = a7 + -1
	if a8 == 0 {
		goto a
	}
	F = F + 12
	a7 = a8
	goto O
b:
	if i == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = base.F64_add(base.F64_div(base.F64_convert_i32_s(i-bS), float64(20)), float64(1))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto i
	}
	bl = base.I32_trunc_sat_f64_s(j)
	goto h
r:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aO&8 != 0 {
		goto Q
	}
	if U < 1 {
		goto a
	}
	p = o
R:
	V = c + p
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if bE != e {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aP == base.I32_trunc_sat_f64_u(d) {
		i = p
		goto b
	}
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(V+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(aP)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	ca = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	bF = Fn2594(m, b+80, b+64)
	a = m.M
	if bF != 0 {
		i = p
		goto b
	}
S:
	aQ = p + 20
	if aQ < aI {
		p = aQ
		goto R
	}
	goto a
s:
	aL = aJ
	goto t
Q:
	if aO&32 == 0 {
		goto T
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cd
	aR = b + 240
	bG = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	co = *(*float64)(unsafe.Add(a, uint32(b+128)))
	B = aS + base.I32_trunc_sat_f64_u(co)
	bH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	W = aS + bH
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+19)))
	C = X & 31
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	aU = int32(1) << (uint(X) % 32)
	if aU < 16 {
		D = bG
		goto j
	}
	if 15 < uint32(C) {
		goto U
	}
	s = base.F64_convert_i32_u(int32(5) << (uint(C) % 32))
V:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto k
	}
	D = base.I32_trunc_sat_f64_s(s)
j:
	Y = int32(int64(W) + int64(int32(20)<<(uint(X)%32)))
	if D == 0 {
		goto W
	}
	base.MemoryFill(m, Y, int32(0), D)
W:
	if aT < 1 {
		goto X
	}
	E = 0
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(W+E*20)))
	aV = bJ
Z:
	q = aV & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if aU < 32769 {
		goto aa
	}
	aW = 2
	aX = Y + int32(uint32(q)>>(uint(aW)%32))*20 + q<<(uint(aW)%32)&12
	bK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bK != 0 {
		goto l
	}
	aY = E + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	Z = aY
ab:
	if Z != aT {
		E = Z
		goto Y
	}
X:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = bo
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = bo
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	bN = bM & 223
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(bN)
T:
	a1 = c + o
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+19)))
	a2 = int32(int64(a1) + int64(int32(20)<<(uint(aa)%32)))
	a3 = e
ac:
	r = a3 & int32(int64(int32(2)<<(uint(aa)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aa)%32) < 32769 {
		goto ad
	}
	a4 = 2
	bO = *(*int32)(unsafe.Add(a, uint32(a2+int32(uint32(r)>>(uint(a4)%32))*20+r<<(uint(a4)%32)&12)))
	ab = bO
ae:
	if ab == 0 {
		goto a
	}
	ac = o + -20 + ab*20
	ad = c + ac
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bQ != e {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if a5 == base.I32_trunc_sat_f64_u(d) {
		i = ac
		goto b
	}
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(a5)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	ce = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	bR = Fn2594(m, b+112, b+96)
	a = m.M
	if bR != 0 {
		i = ac
		goto b
	}
af:
	a3 = r + 1
	goto ac
k:
	bI = Fn2490(m, s)
	a = m.M
	D = bI
	goto j
U:
	s = base.F64_convert_i32_s(int32(10) << (uint(C) % 32))
	goto V
ag:
	a0 = E + 1
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(a0)
	Z = a0
	goto ab
l:
	aV = q + 1
	goto Z
aa:
	aZ = Y + q>>3*20 + q<<1&14
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if bL == 0 {
		goto ag
	}
	goto l
ad:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(a2+r>>3*20+r<<1&14))))
	ab = bP
	goto ae
N:
	if z == 1 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[51]))
	ba = z * 24
	bb = a9 + ba
	bc = c + bb
	G = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+6)))
	if 11 < uint32(G) {
		goto ah
	}
	if G == 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	ae = c + bX + 8
	af = 0
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bY == e {
		goto aj
	}
	bd = af + 1
	if G != bd {
		ae = ae + 12
		af = bd
		goto ai
	}
	goto a
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(c+bg+ba)+8))
	bh = c + b0 + bf*12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi == base.I32_trunc_sat_f64_u(d) {
		goto d
	}
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(bh+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(bi)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	cg = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	b1 = Fn2594(m, b+160, b+144)
	a = m.M
	if b1 == 0 {
		goto a
	}
	goto d
aj:
	bf = af + 1
	bg = a9
	goto m
ah:
	be = Fn1585(m, bb, G, e)
	a = m.M
	if be == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[51]))
	bf = be
	bg = bZ
	goto m
J:
	bj = -2147483648
	goto K
L:
	bk = 0
	goto M
}
func Fn1530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a3, b, e, c, f, s, a4, B, k, T, U, V, W, t, X, a5 int32
	var a6, Y, Z, l, C, a7, aa, a8, ab, ac, a9, ad, u, ba, D, E int32
	var v, ae, af, bb, w, F, x, bc, ag, n, ah, ai, bd, aj, ak, be int32
	var al, G, bf, bg, am, H, an, ao, o, ap, bh, bi, I, J, K, bj int32
	var aq, bk, i, bl, ar, as, at, bm, bn, bo, y, L, bp, bq, au, av int32
	var aw, ax, ay, az, z, br, N, O, bs, aA, aB, bt, A, aC, bu, aD int32
	var aE, bv, aF, d, bw, P, aG, bx, p, aH, by, aI, bz, aJ, aK, aL int32
	var bA, aM, aN, bB, aO, aP, bC, bD, bE, aQ, bF, bG, Q, bH, bI, bJ int32
	var R, bK, bL, aR, bM, bN, bO, bP, bQ int32
	var aS, g, aT, bR, bS, bT, bU, aU, aV, bV, bW, aW, bX, bY, bZ, b0 int64
	var S, b1, b2, b3, b4, q, aX, b5, aY, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch int64
	var aZ, h, ci, r, j, a0, a1, cj, a2 float64
	a3 = m.G0
	b = a3 - 288
	m.G0 = b
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(aS) != 7 {
		goto d
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aZ)
	if e == 0 {
		goto d
	}
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + e
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if s != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aZ
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	B = a4 * 20
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = B + k
	if base.I32_wrap_i64(g) != 5 {
		goto m
	}
	if B < 1 {
		goto e
	}
	U = base.I32_trunc_sat_f64_u(h)
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto n
	}
	W = V
o:
	t = k
p:
	X = c + t
	a5 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if a5 != W {
		goto q
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(X+18))))
	if a6&255 == 5 {
		i = t
		goto c
	}
q:
	Y = t + 20
	if Y < T {
		t = Y
		goto p
	}
e:
	d = 0
a:
	if d == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, _consts[51]))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if P != 0 {
		goto r
	}
	aG = f + 12
s:
	bx = *(*int32)(unsafe.Add(a, uint32(aG)))
	p = d + -1
	if P != 0 {
		goto t
	}
	aH = 20
u:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+bx+p*aH+16))))
	if by&9 != 8 {
		goto d
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	Fn1504(m, b+272, b)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if bz != 0 {
		goto v
	}
	aJ = c + aI + p*20
	*(*uint8)(unsafe.Add(a, uint32(aJ)+17)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(aJ)+8)) = a0
w:
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto b
	}
	bA = 0
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	if aM == bA {
		goto b
	}
	aN = int32(uint32(e) >> 4)
	if uint32(e) < uint32(aM) {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, _consts[11]))
	aO = int32(uint32(e) >> 5)
	aP = bB + aO&134217472 + aO&224
	b1 = *(*int64)(unsafe.Add(a, uint32(aP)))
	b2 = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	if b1&(int64(1)<<(uint(base.I64_extend_i32_u(aN))%64))&(b2^-1) == 0 {
		goto y
	}
x:
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(e)>>9)))) = uint8(bD)
y:
	bE = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aN))))
	if aQ == 7 {
		goto b
	}
	if aQ == 246 {
		goto b
	}
	bF = 7
	bG = *(*int32)(unsafe.Add(a, _consts[40]))
	Q = int32(uint32(e) >> 13)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+Q))))
	switch bH + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
b:
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
f:
	m.G0 = b + 288
	return
d:
	a1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(q) != 58 {
		aY = q
		a2 = a1
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	Fn2591(m, b+272, b+112)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aY = b5
	a2 = cj
B:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aY
	*(*float64)(unsafe.Add(a, uint32(l4))) = a2
	if l5 == 0 {
		goto C
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	Fn1142(m, l0, b+96, b+80, b+64, l3)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto D
	}
	goto f
l:
	if base.I32_wrap_i64(g) != 5 {
		goto E
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if at != 0 {
		goto F
	}
	d = 0
	goto a
c:
	if i != 0 {
		goto G
	}
	d = 0
	goto a
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Z&8 != 0 {
		goto H
	}
	if B < 1 {
		goto e
	}
	l = k
I:
	C = c + l
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a7 != l3 {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if aa == base.I32_trunc_sat_f64_u(h) {
		i = l
		goto c
	}
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(C+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	bR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bS
	a8 = Fn2594(m, b+144, b+128)
	a = m.M
	if a8 != 0 {
		i = l
		goto c
	}
J:
	ab = l + 20
	if ab < T {
		l = ab
		goto I
	}
	goto e
n:
	W = U
	goto o
H:
	if Z&32 == 0 {
		goto K
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	ac = b + 272
	a9 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = *(*float64)(unsafe.Add(a, uint32(b+192)))
	u = ad + base.I32_trunc_sat_f64_u(ci)
	ba = *(*int32)(unsafe.Add(a, uint32(u)+12))
	D = ad + ba
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+19)))
	v = E & 31
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	af = int32(1) << (uint(E) % 32)
	if af < 16 {
		w = a9
		goto g
	}
	if 15 < uint32(v) {
		goto L
	}
	r = base.F64_convert_i32_u(int32(5) << (uint(v) % 32))
M:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto h
	}
	w = base.I32_trunc_sat_f64_s(r)
g:
	F = int32(int64(D) + int64(int32(20)<<(uint(E)%32)))
	if w == 0 {
		goto N
	}
	base.MemoryFill(m, F, int32(0), w)
N:
	if ae < 1 {
		goto O
	}
	x = 0
P:
	bc = *(*int32)(unsafe.Add(a, uint32(D+x*20)))
	ag = bc
Q:
	n = ag & int32(int64(int32(2)<<(uint(v)%32))+int64(int32(-1)))
	if af < 32769 {
		goto R
	}
	ah = 2
	ai = F + int32(uint32(n)>>(uint(ah)%32))*20 + n<<(uint(ah)%32)&12
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bd != 0 {
		goto i
	}
	aj = x + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	G = aj
S:
	if G != ae {
		x = G
		goto P
	}
O:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = aU
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = aU
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	bg = bf & 223
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(bg)
K:
	am = c + k
	H = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	an = int32(int64(am) + int64(int32(20)<<(uint(H)%32)))
	ao = l3
T:
	o = ao & int32(int64(int32(2)<<(uint(H)%32))+int64(int32(-1)))
	if int32(1)<<(uint(H)%32) < 32769 {
		goto U
	}
	ap = 2
	bh = *(*int32)(unsafe.Add(a, uint32(an+int32(uint32(o)>>(uint(ap)%32))*20+o<<(uint(ap)%32)&12)))
	I = bh
V:
	if I == 0 {
		goto e
	}
	J = k + -20 + I*20
	K = c + J
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if bj != l3 {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aq == base.I32_trunc_sat_f64_u(h) {
		i = J
		goto c
	}
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(K)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aq)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	bV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	bk = Fn2594(m, b+176, b+160)
	a = m.M
	if bk != 0 {
		i = J
		goto c
	}
W:
	ao = o + 1
	goto T
h:
	bb = Fn2490(m, r)
	a = m.M
	w = bb
	goto g
L:
	r = base.F64_convert_i32_s(int32(10) << (uint(v) % 32))
	goto M
X:
	al = x + 1
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(al)
	G = al
	goto S
i:
	ag = n + 1
	goto Q
R:
	ak = F + n>>3*20 + n<<1&14
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if be == 0 {
		goto X
	}
	goto i
U:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(an+o>>3*20+o<<1&14))))
	I = bi
	goto V
G:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = base.F64_add(base.F64_div(base.F64_convert_i32_s(i-bl), float64(20)), float64(1))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(j, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(j)
		goto a
	}
Y:
	if base.F64_lt(j, float64(0)) != 0 {
		goto Z
	}
	ar = 2147483647
aa:
	if base.F64_ne(j, j) != 0 {
		goto ab
	}
	as = ar
ac:
	d = as
	goto a
Z:
	ar = -2147483648
	goto aa
ab:
	as = 0
	goto ac
ad:
	d = L + 1
	goto a
E:
	if s != 1 {
		goto ae
	}
	d = 0
	goto a
F:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[51]))
	bo = *(*int32)(unsafe.Add(a, uint32(c+bn+s*24)+8))
	y = bo + c + 17
	L = bm
af:
	bp = *(*int32)(unsafe.Add(a, uint32(y+-5)))
	if bp != base.I32_trunc_sat_f64_u(h) {
		goto ag
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bq&255 == 5 {
		goto ad
	}
ag:
	au = L + 1
	if at != au {
		y = y + 12
		L = au
		goto af
	}
	d = 0
	goto a
ae:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[51]))
	ax = s * 24
	ay = aw + ax
	az = c + ay
	z = int32(*(*uint16)(unsafe.Add(a, uint32(az)+6)))
	if 11 < uint32(z) {
		goto ah
	}
	if z == 0 {
		d = av
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(az)+8))
	N = 0
	O = c + br + 8
ai:
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if bs == l3 {
		goto aj
	}
	aA = N + 1
	if z != aA {
		N = aA
		O = O + 12
		goto ai
	}
	d = 0
	goto a
j:
	bu = *(*int32)(unsafe.Add(a, uint32(c+aC+ax)+8))
	aD = c + bu + A*12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != base.I32_trunc_sat_f64_u(h) {
		goto ak
	}
	d = A
	goto a
aj:
	A = N + 1
	aC = aw
	goto j
ah:
	aB = Fn1585(m, ay, z, l3)
	a = m.M
	if aB == 0 {
		d = av
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[51]))
	A = aB
	aC = bt
	goto j
ak:
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(aD+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	bv = Fn2594(m, b+224, b+208)
	a = m.M
	if bv != 0 {
		goto al
	}
	aF = 0
am:
	d = aF
	goto a
al:
	aF = A
	goto am
r:
	aG = c + bw + P*24 + 8
	goto s
t:
	aH = 12
	goto u
v:
	aK = c + aI
	aL = p << 3
	*(*float64)(unsafe.Add(a, uint32(aK+aL+p&-8+8))) = a0
	*(*uint8)(unsafe.Add(a, uint32(aK+p+aL&-64))) = uint8(S)
	goto w
k:
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(e)>>4)))) = uint8(bF)
	goto b
A:
	if e&8191 != 0 {
		goto b
	}
	goto k
z:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[41]))
	R = bJ + Q*12
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if bK&8 == bI {
		aR = Q
		goto an
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aR = bL
an:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	bN = base.I32_rem_u_s(e-aR<<13, bM)
	if bN == 0 {
		goto k
	}
	goto b
C:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	Fn1274(m, l0, b+48, b+32, b+16, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		goto f
	}
D:
	return
}
func Fn1597(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, Z, aG, aH, aI, aJ, aK, aL, t, aa, E, ab, w, F, aM, aN int32
	var aO, aP, aQ, aR, u, ac, G, ad, x, ae, aS, f, aT, af, aU, aV int32
	var aW, aX, aY, aZ, ag, ah, ai, aj, y, H, I, J, a0, a1, i, ak int32
	var K, al, am, an, a2, g, a3, ao, d, a4, a5, j, ap, L, aq, N int32
	var ar, a6, a7, k, as, O, at, a8, a9, l, au, P, av, ba, bb, n int32
	var aw, Q, bc, R, z, e, bd, be, ax, A, bf, bg, bh, bi, bj, bk int32
	var bl, ay, az, bm, o, B, C, bn, h, bo, bp, p, aA, S, T, bq int32
	var br, q, aB, U, V, bs, bt, r, aC, W, X, bu, bv, s, aD, Y int32
	var aE, aF, c int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, v, bI, bJ, bK float64
	var bL, D float64
	_, _, _, _, _, _, _, _, _, _, _ = aG, aJ, aM, aP, aU, aX, a3, bg, bj, bm, bn
	b = *(*int32)(unsafe.Add(a, _consts[52]))
	if l0 != 120 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, _consts[53]))
	if Z <= b {
		E = -1
		goto d
	}
	bw = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto s
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, _consts[55]))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH+base.I32_trunc_sat_f64_u(bx)+b<<1)+4)))
	t = aI
t:
	aa = t + -48
	if uint32(aa) < 10 {
		w = aa
		goto e
	}
	if 5 < uint32(t+-97) {
		E = t
		goto d
	}
	w = t + -87
e:
	F = b + 1
	if Z <= F {
		G = -1
		goto f
	}
	bz = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto u
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, _consts[55]))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN+base.I32_trunc_sat_f64_u(bA)+F<<1)+4)))
	u = aO
v:
	ac = u + -48
	if uint32(ac) < 10 {
		x = ac
		goto g
	}
	if 5 < uint32(u+-97) {
		G = u
		goto f
	}
	x = u + -87
g:
	ae = -1
	if w < 0 {
		c = ae
		goto a
	}
	if x < 0 {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = b + 2
	return x + w<<4
a:
	return c
r:
	aS = 0
	f = *(*int32)(unsafe.Add(a, _consts[53]))
	aT = *(*int32)(unsafe.Add(a, _consts[56]))
	af = aT & 144
	if af == aS {
		goto c
	}
	if f <= b {
		goto c
	}
	bC = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(bC, float64(0)) != 0 {
		goto w
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = *(*float64)(unsafe.Add(a, _consts[55]))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(bD)+b<<1)+4)))
	ag = aW
x:
	if ag != 123 {
		goto c
	}
	if b+1 < f {
		goto y
	}
	return -1
d:
	if uint32(E+-65) < 6 {
		goto z
	}
	ab = -1
A:
	w = ab
	goto e
s:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, _consts[55]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+base.I32_trunc_sat_f64_u(by)+b)+4)))
	t = aL
	goto t
z:
	ab = E + -55
	goto A
f:
	if uint32(G+-65) < 6 {
		goto B
	}
	ad = -1
C:
	x = ad
	goto g
u:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, _consts[55]))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+base.I32_trunc_sat_f64_u(bB)+F)+4)))
	u = aR
	goto v
B:
	ad = G + -55
	goto C
c:
	g = -1
	if f <= b {
		c = g
		goto a
	}
	a3 = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*float64)(unsafe.Add(a, _consts[55]))
	d = ao + base.I32_trunc_sat_f64_u(bH)
	v = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(v, float64(0)) != 0 {
		goto D
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d+b<<1)+4)))
	j = a4
E:
	ap = j + -48
	if uint32(ap) < 10 {
		L = ap
		goto h
	}
	if 5 < uint32(j+-97) {
		goto F
	}
	L = j + -87
h:
	if f < b {
		goto G
	}
	aq = f
H:
	N = aq - b
	if N == 1 {
		c = g
		goto a
	}
	ar = b + 1
	if base.F64_ne(v, float64(0)) != 0 {
		goto I
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ar)+4)))
	k = a6
J:
	as = k + -48
	if uint32(as) < 10 {
		O = as
		goto i
	}
	if uint32(k+-97) < 6 {
		goto K
	}
	if uint32(k+-71) < 4294967290 {
		c = g
		goto a
	}
	O = k + -55
i:
	if N == 2 {
		c = g
		goto a
	}
	at = b + 2
	if base.F64_ne(v, float64(0)) != 0 {
		goto L
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+at)+4)))
	l = a8
M:
	au = l + -48
	if uint32(au) < 10 {
		P = au
		goto j
	}
	if uint32(l+-97) < 6 {
		goto N
	}
	if uint32(l+-71) < 4294967290 {
		c = g
		goto a
	}
	P = l + -55
j:
	if N == 3 {
		c = g
		goto a
	}
	av = b + 3
	if base.F64_ne(v, float64(0)) != 0 {
		goto O
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+av)+4)))
	n = ba
P:
	aw = n + -48
	if uint32(aw) < 10 {
		Q = aw
		goto k
	}
	if uint32(n+-97) < 6 {
		goto Q
	}
	if uint32(n+-71) < 4294967290 {
		c = g
		goto a
	}
	Q = n + -55
k:
	bc = 0
	R = 4
	z = b + R
	*(*int32)(unsafe.Add(a, _consts[52])) = z
	e = Q + (P+(L<<8+O<<(uint(R)%32)))<<(uint(R)%32)
	if af == bc {
		c = e
		goto a
	}
	if e&-1024 != 55296 {
		c = e
		goto a
	}
	if f <= z {
		c = e
		goto a
	}
	if base.F64_eq(v, float64(0)) != 0 {
		goto R
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(d+z<<1)+4)))
	ax = bd
S:
	if ax != 92 {
		c = e
		goto a
	}
	A = b + 5
	if f <= A {
		c = e
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[53]))
	if bf <= A {
		ay = -1
		goto l
	}
	bI = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(bI, float64(0)) != 0 {
		goto T
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*float64)(unsafe.Add(a, _consts[55]))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh+base.I32_trunc_sat_f64_u(bJ)+A<<1)+4)))
	az = bi
U:
	if az != 117 {
		c = e
		goto a
	}
	bm = 0
	o = *(*int32)(unsafe.Add(a, _consts[52]))
	B = o + 2
	*(*int32)(unsafe.Add(a, _consts[52])) = B
	C = *(*int32)(unsafe.Add(a, _consts[53]))
	if C <= B {
		goto b
	}
	bn = 0
	bL = *(*float64)(unsafe.Add(a, _consts[55]))
	h = ao + base.I32_trunc_sat_f64_u(bL)
	D = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(D, float64(0)) != 0 {
		goto V
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(h+B<<1)+4)))
	p = bo
W:
	aA = p + -48
	if uint32(aA) < 10 {
		S = aA
		goto m
	}
	if 5 < uint32(p+-97) {
		goto X
	}
	S = p + -87
m:
	T = o + 3
	if C <= T {
		goto b
	}
	if base.F64_ne(D, float64(0)) != 0 {
		goto Y
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h+T)+4)))
	q = bq
Z:
	aB = q + -48
	if uint32(aB) < 10 {
		U = aB
		goto n
	}
	if uint32(q+-97) < 6 {
		goto aa
	}
	if uint32(q+-71) < 4294967290 {
		goto b
	}
	U = q + -55
n:
	V = o + 4
	if C <= V {
		goto b
	}
	if base.F64_ne(D, float64(0)) != 0 {
		goto ab
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h+V)+4)))
	r = bs
ac:
	aC = r + -48
	if uint32(aC) < 10 {
		W = aC
		goto o
	}
	if uint32(r+-97) < 6 {
		goto ad
	}
	if uint32(r+-71) < 4294967290 {
		goto b
	}
	W = r + -55
o:
	X = o + 5
	if C <= X {
		goto b
	}
	if base.F64_ne(D, float64(0)) != 0 {
		goto ae
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h+X)+4)))
	s = bu
af:
	aD = s + -48
	if uint32(aD) < 10 {
		Y = aD
		goto p
	}
	if uint32(s+-97) < 6 {
		goto ag
	}
	if uint32(s+-71) < 4294967290 {
		goto b
	}
	Y = s + -55
p:
	aE = 4
	aF = Y + (W+(S<<8+U<<(uint(aE)%32)))<<(uint(aE)%32)
	if uint32(aF+-57344) < 4294966272 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = o + 6
	return e<<10 + aF + -56613888
w:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, _consts[55]))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+base.I32_trunc_sat_f64_u(bE)+b)+4)))
	ag = aZ
	goto x
y:
	ah = 0
	bF = *(*float64)(unsafe.Add(a, _consts[55]))
	ai = base.I32_trunc_sat_f64_u(bF)
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, _consts[54]))
	y = ah
	H = ai + b<<1 + aj + 6
	I = ah
	J = -2 - b
ah:
	if base.F64_eq(bG, float64(0)) != 0 {
		goto ai
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	i = a0
aj:
	if i == 125 {
		goto ak
	}
	ak = i + -48
	if uint32(ak) < 10 {
		K = ak
		goto q
	}
	if 5 < uint32(i+-97) {
		goto al
	}
	K = i + -87
q:
	al = K + I<<4
	if al <= 1114111 {
		goto am
	}
	return -1
an:
	return -1
ak:
	if y != 0 {
		goto ao
	}
	return -1
ai:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+b+aj+5+y))))
	i = a1
	goto aj
al:
	if uint32(i+-71) < 4294967290 {
		goto an
	}
	K = i + -55
	goto q
am:
	am = -1
	an = y + 1
	if f+(b^-1) != an {
		y = an
		H = H + 2
		I = al
		J = J + am
		goto ah
	}
	c = am
	goto a
ao:
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = a2 - J
	return I
D:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+b)+4)))
	j = a5
	goto E
F:
	if uint32(j+-71) < 4294967290 {
		c = g
		goto a
	}
	L = j + -55
	goto h
G:
	aq = b
	goto H
I:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d+ar<<1)+4)))
	k = a7
	goto J
K:
	O = k + -87
	goto i
L:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d+at<<1)+4)))
	l = a9
	goto M
N:
	P = l + -87
	goto j
O:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(d+av<<1)+4)))
	n = bb
	goto P
Q:
	Q = n + -87
	goto k
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d+z)+4)))
	ax = be
	goto S
l:
	az = ay
	goto U
T:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = *(*float64)(unsafe.Add(a, _consts[55]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(bK)+A)+4)))
	ay = bl
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[52])) = o
	c = e
	goto a
V:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h+B)+4)))
	p = bp
	goto W
X:
	if uint32(p+-71) < 4294967290 {
		goto b
	}
	S = p + -55
	goto m
Y:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(h+T<<1)+4)))
	q = br
	goto Z
aa:
	U = q + -87
	goto n
ab:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(h+V<<1)+4)))
	r = bt
	goto ac
ad:
	W = r + -87
	goto o
ae:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(h+X<<1)+4)))
	s = bv
	goto af
ag:
	Y = s + -87
	goto p
}
func Fn1662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var fk, b, aF, fl, fm, bL, bM, aG, fn, fo, aH, bN, J, aI, aJ, bO int32
	var bP, aK, as, aL, fp, fq, bQ, bR, aM, fr, fs, aN, bS, K, aO, aP int32
	var bT, bU, bV, L, aQ, ft, fu, bW, bX, aR, fv, fw, aS, bY, N, aT int32
	var aU, bZ, b0, b1, aV, fx, fy, b2, b3, aW, fz, fA, aX, b4, O, aY int32
	var aZ, b5, b6, a0, a1, fB, fC, b7, b8, a2, fD, fE, a3, b9, P, a4 int32
	var a5, ca, cb, a6, cc, cd, ce, cf, a7, a8, a9, q, h, B, at, x int32
	var cg, ch, ci, z, cj, fF, Q, ck, cl, cm, cn, ba, fG, R, co, fH int32
	var cp, S, T, U, bb, bc, bd, be, bf, fI, fJ, cq, cr, bg, fK, fL int32
	var bh, cs, V, bi, bj, ct, cu, bk, fM, fN, fO, cv, fP, W, cw, cx int32
	var cy, cz, C, fQ, fR, fS, fT, cA, fU, X, cB, cC, fV, Y, cD, cE int32
	var cF, cG, cH, cI, fW, cJ, Z, cK, cL, cM, cN, cO, D, au, cP, fX int32
	var fY, cQ, aa, cR, cS, bl, cT, cU, cV, av, cW, fZ, ab, cX, cY, cZ int32
	var c0, c1, i, c2, c3, c4, c5, ac, f0, ad, c6, c7, f1, ae, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, E, di, bm, bn, f2, af, dj, dk int32
	var f3, dl, ag, dm, f4, dn, ah, do, f5, dp, ai, dq, dr, ds, dt, du int32
	var F, dv, dw, j, f6, c, dx, dy, dz, dA, aj, dB, f7, ak, dC, dD int32
	var dE, dF int32
	var f8, bo, dG, dH, dI, dJ, f9, bp, dK, dL, dM, dN, ga, bq, dO, dP int64
	var dQ, dR, gb, br, dS, dT, dU, dV, dW, gc, bs, dX, dY, dZ, d0, d1 int64
	var bt, aw, ax, r, l, n, s, d, d2, d3, gd, d4, ge, d5, d6, gf int64
	var gg, d7, d8, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, al int64
	var am, an, ao, bu, bv, bw, bx, by, bz, gu, bA, d9, ea, eb, ec, gv int64
	var ed, t, ee, gw, gx, ay, az, gy, gz, ef, eg, eh, ei, ej, ek, el int64
	var em, en, eo, gA, ep, eq, gB, bB, er, u, es, gC, gD, aA, aB, gE int64
	var gF, et, aC, eu, ev, gG, ew, gH, ex, ey, gI, gJ, ez, eA, gK, gL int64
	var gM, gN, o, g, eB, gO, gP, G, A, bC, eC, eD, gQ, eE, gR, eF int64
	var gS, gT, eG, eH, eI, y, p, bD, eJ, eK, eL, gU, eM, gV, eN, eO int64
	var eP, gW, gX, eQ, v, eR, gY, gZ, aD, aE, eS, eT, g0, eU, g1, eV int64
	var eW, g2, eX, g3, g4, bE, bF, bG, bH, e, bI, eY, eZ, e0, g5, g6 int64
	var e1, e2, g7, g8, g9, ha, hb, hc, e3, e4, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, w, k, f, bJ, e5, e6, e7, e8, hn, ho, e9, fa int64
	var hp, hq, ap, aq, hr, hs, ht, hu, fb, fc, hv, fd, hw, fe, ff, hx int64
	var hy, fg, fh, hz, hA, hB, hC, H, I int64
	var bK, fi, fj, ar float64
	fk = m.G0
	b = fk - 416
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aF == fl {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aF + 1
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aK = fm
D:
	as = 0
	switch aK + -46 {
	case 0:
		b1 = as
		goto l
	default:
		a7 = aK
		a8 = as
		a9 = as
		bt = 0
	case 2:
		goto E
	}
m:
	aw = 0
	q = a7
	h = as
	B = a8
	at = a9
	ax = bt
	r = 4611404543450677248
	l = aw
	n = aw
	s = aw
	x = 0
	d = aw
n:
	cg = q + -48
	if uint32(cg) < 10 {
		ci = q
		goto o
	}
	ch = q | 32
	if q == 46 {
		goto F
	}
	if 5 < uint32(ch+-97) {
		goto p
	}
F:
	if q != 46 {
		ci = ch
		goto o
	}
	if B != 0 {
		goto p
	}
	bb = h
	bc = 1
	bd = at
	bu = d
	bv = r
	bw = l
	bx = n
	by = s
	be = x
	bz = d
G:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if bf == fI {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bf + 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	q = fJ
	h = bb
	B = bc
	at = bd
	ax = bu
	r = bv
	l = bw
	n = bx
	s = by
	x = be
	d = bz
	goto n
C:
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bo = f8 + base.I64_extend_i32_s(bL-bM)
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dG == 0 {
		goto I
	}
	if dG <= bo {
		aH = bL
		bN = bM
		goto J
	}
I:
	aG = Fn1656(m, l1)
	a = m.M
	if -1 < aG {
		goto K
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aH = fn
	bN = fo
J:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aH
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bo + base.I64_extend_i32_s(bN-aH)
	bP = -1
L:
	aK = bP
	goto D
K:
	dH = bo + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dI == 0 {
		aJ = aI
		goto q
	}
	dJ = dI - dH
	if base.I64_extend_i32_s(aI-J) <= dJ {
		aJ = aI
		goto q
	}
	aJ = J + base.I32_wrap_i64(dJ)
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aJ
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dH + base.I64_extend_i32_s(bO-J)
	if uint32(bO) < uint32(J) {
		goto M
	}
	*(*uint8)(unsafe.Add(a, uint32(J+-1))) = uint8(aG)
M:
	bP = aG
	goto L
r:
	a7 = cd
	a8 = ce
	a9 = cf
	bt = 0
	goto m
l:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aV == fx {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aV + 1
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	a0 = fy
O:
	if a0 == 48 {
		goto P
	}
	cd = a0
	ce = 1
	cf = b1
	goto r
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aL == fp {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aL + 1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bV = fq
R:
	L = bV
s:
	if L == 48 {
		goto S
	}
	if L != 46 {
		goto T
	}
	b1 = 1
	goto l
Q:
	f9 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bp = f9 + base.I64_extend_i32_s(bQ-bR)
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dK == 0 {
		goto U
	}
	if dK <= bp {
		aN = bQ
		bS = bR
		goto V
	}
U:
	aM = Fn1656(m, l1)
	a = m.M
	if -1 < aM {
		goto W
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aN = fr
	bS = fs
V:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aN
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bp + base.I64_extend_i32_s(bS-aN)
	bU = -1
X:
	bV = bU
	goto R
W:
	dL = bp + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dM = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dM == 0 {
		aP = aO
		goto t
	}
	dN = dM - dL
	if base.I64_extend_i32_s(aO-K) <= dN {
		aP = aO
		goto t
	}
	aP = K + base.I32_wrap_i64(dN)
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aP
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dL + base.I64_extend_i32_s(bT-K)
	if uint32(bT) < uint32(K) {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(K+-1))) = uint8(aM)
Y:
	bU = aM
	goto X
T:
	cd = L
	ce = 0
	cf = 1
	goto r
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aQ != ft {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aQ + 1
		fu = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
		L = fu
		goto s
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bq = ga + base.I64_extend_i32_s(bW-bX)
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dO == 0 {
		goto Z
	}
	if dO <= bq {
		aS = bW
		bY = bX
		goto aa
	}
Z:
	aR = Fn1656(m, l1)
	a = m.M
	if -1 < aR {
		goto ab
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aS = fv
	bY = fw
aa:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aS
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bq + base.I64_extend_i32_s(bY-aS)
	b0 = -1
ac:
	L = b0
	goto s
ab:
	dP = bq + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dQ == 0 {
		aU = aT
		goto u
	}
	dR = dQ - dP
	if base.I64_extend_i32_s(aT-N) <= dR {
		aU = aT
		goto u
	}
	aU = N + base.I32_wrap_i64(dR)
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aU
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dP + base.I64_extend_i32_s(bZ-N)
	if uint32(bZ) < uint32(N) {
		goto ad
	}
	*(*uint8)(unsafe.Add(a, uint32(N+-1))) = uint8(aR)
ad:
	b0 = aR
	goto ac
N:
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	br = gb + base.I64_extend_i32_s(b2-b3)
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dS == 0 {
		goto ae
	}
	if dS <= br {
		aX = b2
		b4 = b3
		goto af
	}
ae:
	aW = Fn1656(m, l1)
	a = m.M
	if -1 < aW {
		goto ag
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aX = fz
	b4 = fA
af:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aX
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = br + base.I64_extend_i32_s(b4-aX)
	b6 = -1
ah:
	a0 = b6
	goto O
ag:
	dT = br + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dU == 0 {
		aZ = aY
		goto v
	}
	dV = dU - dT
	if base.I64_extend_i32_s(aY-O) <= dV {
		aZ = aY
		goto v
	}
	aZ = O + base.I32_wrap_i64(dV)
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aZ
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dT + base.I64_extend_i32_s(b5-O)
	if uint32(b5) < uint32(O) {
		goto ai
	}
	*(*uint8)(unsafe.Add(a, uint32(O+-1))) = uint8(aW)
ai:
	b6 = aW
	goto ah
P:
	dW = 0
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if a1 == fB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a1 + 1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a6 = fC
al:
	d1 = dW + -1
	if a6 == 48 {
		dW = d1
		goto aj
	}
	cc = 1
	a7 = a6
	a8 = cc
	a9 = cc
	bt = d1
	goto m
ak:
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bs = gc + base.I64_extend_i32_s(b7-b8)
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dX == 0 {
		goto am
	}
	if dX <= bs {
		a3 = b7
		b9 = b8
		goto an
	}
am:
	a2 = Fn1656(m, l1)
	a = m.M
	if -1 < a2 {
		goto ao
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	a3 = fD
	b9 = fE
an:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = a3
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bs + base.I64_extend_i32_s(b9-a3)
	cb = -1
ap:
	a6 = cb
	goto al
ao:
	dY = bs + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dZ == 0 {
		a5 = a4
		goto w
	}
	d0 = dZ - dY
	if base.I64_extend_i32_s(a4-P) <= d0 {
		a5 = a4
		goto w
	}
	a5 = P + base.I32_wrap_i64(d0)
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = a5
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dY + base.I64_extend_i32_s(ca-P)
	if uint32(ca) < uint32(P) {
		goto aq
	}
	*(*uint8)(unsafe.Add(a, uint32(P+-1))) = uint8(a2)
aq:
	cb = a2
	goto ap
p:
	if at != 0 {
		goto ar
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gv < 0 {
		goto as
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -1
	if l5 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -2
	if B == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -3
h:
	cv = b + 96
	fP = m.G0
	W = fP - 16
	m.G0 = W
	ed = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(l4)))
	t = ed & 9223372036854775807
	if 9214364837600034815 < uint64(t+-4503599627370496) {
		goto at
	}
	ay = int64(uint64(t)>>4) + 4323455642275676160
	az = t << 60
i:
	*(*int64)(unsafe.Add(a, uint32(cv))) = az
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = ay | ed&int64(-9223372036854775807-1)
	m.G0 = W + 16
	gy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	gz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	H = gz
	I = gy
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	m.G0 = b + 416
	return
o:
	if 57 < q {
		goto au
	}
	z = cg
av:
	if 7 < d {
		goto aw
	}
	T = z + h<<4
	al = r
	am = l
	an = n
	ao = s
	U = x
e:
	bb = T
	bc = B
	bd = 1
	bu = ax
	bv = al
	bw = am
	bx = an
	by = ao
	be = U
	bz = d + 1
	goto G
au:
	z = ci + -87
	goto av
aw:
	if 29 < uint64(d) {
		goto ax
	}
	cj = b + 48
	fF = m.G0
	Q = fF - 16
	m.G0 = Q
	if z != 0 {
		goto ay
	}
	d2 = 0
	d5 = d2
	d6 = d2
az:
	*(*int64)(unsafe.Add(a, uint32(cj))) = d5
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = d6
	m.G0 = Q + 16
	Fn2653(m, b+32, s, r, 0, 4610278643543834624)
	a = m.M
	ba = 16
	gf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Fn2653(m, b+ba, gf, gg, d7, d8)
	a = m.M
	gh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fG = m.G0
	R = fG - ba
	m.G0 = R
	Fn2655(m, R, gh, gi, l, n)
	a = m.M
	gj = *(*int64)(unsafe.Add(a, uint32(R)+8))
	gk = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gj
	m.G0 = R + ba
	gl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gm = *(*int64)(unsafe.Add(a, uint32(b)))
	T = h
	al = d8
	am = gm
	an = gl
	ao = d7
	U = x
	goto e
ax:
	if z == 0 {
		T = h
		al = r
		am = l
		an = n
		ao = s
		U = x
		goto e
	}
	if x != 0 {
		T = h
		al = r
		am = l
		an = n
		ao = s
		U = x
		goto e
	}
	Fn2653(m, b+80, s, r, 0, 4611123068473966592)
	a = m.M
	co = b + 64
	gn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fH = m.G0
	cp = 16
	S = fH - cp
	m.G0 = S
	Fn2655(m, S, gn, gp, l, n)
	a = m.M
	gq = *(*int64)(unsafe.Add(a, uint32(S)+8))
	gr = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(co))) = gr
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = gq
	m.G0 = S + cp
	gs = *(*int64)(unsafe.Add(a, uint32(b)+72))
	gt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	T = h
	al = r
	am = gt
	an = gs
	ao = s
	U = 1
	goto e
ay:
	ck = 31
	cl = z >> (uint(ck) % 32)
	cm = z ^ cl - cl
	d3 = 0
	cn = base.I32_clz(cm) ^ ck
	Fn2670(m, Q, base.I64_extend_i32_u(cm), d3, 112-cn)
	a = m.M
	gd = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if z < 0 {
		goto aA
	}
	d4 = d3
aB:
	ge = *(*int64)(unsafe.Add(a, uint32(Q)))
	d5 = ge
	d6 = base.I64_extend_i32_u(cn)<<48 + (gd ^ 281474976710656) + 4611404543450677248 | d4
	goto az
aA:
	d4 = int64(-9223372036854775807 - 1)
	goto aB
H:
	gu = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bA = gu + base.I64_extend_i32_s(cq-cr)
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if d9 == 0 {
		goto aC
	}
	if d9 <= bA {
		bh = cq
		cs = cr
		goto aD
	}
aC:
	bg = Fn1656(m, l1)
	a = m.M
	if -1 < bg {
		goto aE
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bh = fK
	cs = fL
aD:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = bh
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bA + base.I64_extend_i32_s(cs-bh)
	cu = -1
aF:
	q = cu
	h = bb
	B = bc
	at = bd
	ax = bu
	r = bv
	l = bw
	n = bx
	s = by
	x = be
	d = bz
	goto n
aE:
	ea = bA + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if eb == 0 {
		bj = bi
		goto y
	}
	ec = eb - ea
	if base.I64_extend_i32_s(bi-V) <= ec {
		bj = bi
		goto y
	}
	bj = V + base.I32_wrap_i64(ec)
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = bj
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = ea + base.I64_extend_i32_s(ct-V)
	if uint32(ct) < uint32(V) {
		goto aG
	}
	*(*uint8)(unsafe.Add(a, uint32(V+-1))) = uint8(bg)
aG:
	cu = bg
	goto aF
ar:
	if 7 < d {
		C = h
		goto z
	}
	ef = 0
	eg = (ef - d) & 7
	if base.B2i32(eg == ef) == 0 {
		goto aH
	}
	cz = h
	el = d
aI:
	if uint64(d+-1) < 7 {
		C = cz
		goto z
	}
	em = el + -8
aJ:
	en = em + 8
	if en != 0 {
		em = en
		goto aJ
	}
	C = 0
z:
	if q&-33 != 80 {
		goto aK
	}
	eo = Fn1663(m, l1, l5)
	a = m.M
	if eo != int64(-9223372036854775807-1) {
		bB = eo
		goto A
	}
	if l5 == 0 {
		goto aL
	}
	gA = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if -1 < gA {
		goto B
	}
aM:
	bB = 0
A:
	if C != 0 {
		goto aN
	}
	cA = b + 112
	fU = m.G0
	X = fU - 16
	m.G0 = X
	er = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(l4)))
	u = er & 9223372036854775807
	if 9214364837600034815 < uint64(u+-4503599627370496) {
		goto aO
	}
	aA = int64(uint64(u)>>4) + 4323455642275676160
	aB = u << 60
j:
	*(*int64)(unsafe.Add(a, uint32(cA))) = aB
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = aA | er&int64(-9223372036854775807-1)
	m.G0 = X + 16
	gE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	gF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	H = gF
	I = gE
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(fM - fN)
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = fO
	goto h
as:
	if l5 != 0 {
		goto h
	}
	goto x
at:
	if !(uint64(t) < 9218868437227405312) {
		ay = int64(uint64(t)>>4) | 9223090561878065152
		az = t << 60
		goto i
	}
	if base.B2i32(t == 0) != 0 {
		ee = 0
		ay = ee
		az = ee
		goto i
	}
	cw = base.I32_wrap_i64(base.I64_clz(t))
	Fn2670(m, W, t, 0, cw+49)
	a = m.M
	gw = *(*int64)(unsafe.Add(a, uint32(W)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(W)))
	ay = base.I64_extend_i32_u(15361-(cw+117)&127)<<48 | (gw ^ 281474976710656)
	az = gx
	goto i
aH:
	cx = h
	eh = d
	ei = eg
aP:
	ej = eh + 1
	cy = cx << 4
	ek = ei + -1
	if ek != 0 {
		cx = cy
		eh = ej
		ei = ek
		goto aP
	}
	cz = cy
	el = ej
	goto aI
B:
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fT + -1
	goto aM
aK:
	eq = 0
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gB < eq {
		bB = eq
		goto A
	}
	goto B
aL:
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = ep
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(fQ - fR)
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = fS
	H = ep
	I = 0
	goto a
aN:
	if B != 0 {
		goto aQ
	}
	et = d
aR:
	aC = et<<2 + bB + -32
	if aC <= base.I64_extend_i32_u(0-l3) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 68
	cC = b + 160
	fV = m.G0
	Y = fV - 16
	m.G0 = Y
	if l4 != 0 {
		goto aT
	}
	eu = 0
	ex = eu
	ey = eu
aU:
	*(*int64)(unsafe.Add(a, uint32(cC))) = ex
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = ey
	m.G0 = Y + 16
	gI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ez = -1
	eA = 9223090561878065151
	Fn2653(m, b+144, gI, gJ, ez, eA)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn2653(m, b+128, gK, gL, ez, eA)
	a = m.M
	gM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	gN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	H = gN
	I = gM
	goto a
aO:
	if !(uint64(u) < 9218868437227405312) {
		aA = int64(uint64(u)>>4) | 9223090561878065152
		aB = u << 60
		goto j
	}
	if base.B2i32(u == 0) != 0 {
		es = 0
		aA = es
		aB = es
		goto j
	}
	cB = base.I32_wrap_i64(base.I64_clz(u))
	Fn2670(m, X, u, 0, cB+49)
	a = m.M
	gC = *(*int64)(unsafe.Add(a, uint32(X)+8))
	gD = *(*int64)(unsafe.Add(a, uint32(X)))
	aA = base.I64_extend_i32_u(15361-(cB+117)&127)<<48 | (gC ^ 281474976710656)
	aB = gD
	goto j
aS:
	if aC < base.I64_extend_i32_s(l3+-226) {
		goto aV
	}
	if C < 0 {
		bl = C
		y = l
		p = n
		bD = aC
		goto aW
	}
	cH = C
	o = l
	g = n
	eB = aC
aX:
	cI = b + 400
	fW = m.G0
	cJ = 16
	Z = fW - cJ
	m.G0 = Z
	Fn2655(m, Z, o, g, 0, -4611967493404098560)
	a = m.M
	gO = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	gP = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(cI))) = gP
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = gO
	m.G0 = Z + cJ
	G = 0
	A = 4611123068473966592
	bC = g & 9223372036854775807
	eC = 9223090561878065152
	if bC == eC {
		goto aY
	}
	cK = base.B2i32(uint64(eC) < uint64(bC))
aZ:
	if cK != 0 {
		D = 16998400
		goto b
	}
	if base.B2i32(G|o|(4611123068473966592|bC) == 0) == 0 {
		goto a0
	}
	D = 16998408
b:
	eD = *(*int64)(unsafe.Add(a, uint32(D)))
	if eD&4294967296 == 0 {
		goto a1
	}
	au = base.I32_wrap_i64(eD)
a2:
	cP = b + 384
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	fX = base.B2i32(-1 < au)
	if -1 < au {
		goto a3
	}
	eE = o
a4:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if -1 < au {
		goto a5
	}
	eF = g
a6:
	fY = m.G0
	cQ = 16
	aa = fY - cQ
	m.G0 = aa
	Fn2655(m, aa, o, g, eE, eF)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	gT = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = gT
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = gS
	m.G0 = aa + cQ
	cR = cH << 1
	cS = cR | fX
	eG = eB + -1
	eH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	if -1 < cR {
		cH = cS
		o = eI
		g = eH
		eB = eG
		goto aX
	}
	bl = cS
	y = eI
	p = eH
	bD = eG
aW:
	eJ = bD + base.I64_extend_i32_u(32-l3)
	cT = base.I32_wrap_i64(eJ)
	cU = 0
	if cU < cT {
		goto a7
	}
	cV = cU
a8:
	if eJ < base.I64_extend_i32_u(l2) {
		goto a9
	}
	av = l2
ba:
	if uint32(av) < 113 {
		goto bb
	}
	cW = b + 368
	fZ = m.G0
	ab = fZ - 16
	m.G0 = ab
	if l4 != 0 {
		goto bc
	}
	eK = 0
	eN = eK
	eO = eK
bd:
	*(*int64)(unsafe.Add(a, uint32(cW))) = eN
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = eO
	m.G0 = ab + 16
	eP = 0
	gW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	gX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	bE = eP
	bF = gW
	bG = gX
	bH = eP
be:
	dc = b + 320
	e = 0
	bI = p & 9223372036854775807
	eY = 9223090561878065152
	if bI == eY {
		goto bf
	}
	dd = base.B2i32(uint64(eY) < uint64(bI))
bg:
	if dd != 0 {
		E = 16998400
		goto c
	}
	if base.B2i32(e|y|(0|bI) == 0) == 0 {
		goto bh
	}
	E = 16998408
c:
	eZ = *(*int64)(unsafe.Add(a, uint32(E)))
	if eZ&4294967296 == 0 {
		goto bi
	}
	di = base.I32_wrap_i64(eZ)
bj:
	bm = base.B2i32(bl&1 == 0) & (base.B2i32(uint32(av) < 32) & base.B2i32(di != 0))
	bn = bl | bm
	f2 = m.G0
	af = f2 - 16
	m.G0 = af
	if bn != 0 {
		goto bk
	}
	e0 = 0
	e1 = e0
	e2 = e0
bl:
	*(*int64)(unsafe.Add(a, uint32(dc))) = e1
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = e2
	m.G0 = af + 16
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	Fn2653(m, b+304, bG, bF, g7, g8)
	a = m.M
	dk = b + 272
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	ha = *(*int64)(unsafe.Add(a, uint32(b)+312))
	f3 = m.G0
	dl = 16
	ag = f3 - dl
	m.G0 = ag
	Fn2655(m, ag, g9, ha, bE, bH)
	a = m.M
	hb = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(dk))) = hc
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = hb
	m.G0 = ag + dl
	if bm != 0 {
		goto bm
	}
	e3 = y
bn:
	if bm != 0 {
		goto bo
	}
	e4 = p
bp:
	Fn2653(m, b+288, bG, bF, e3, e4)
	a = m.M
	dm = b + 256
	hd = *(*int64)(unsafe.Add(a, uint32(b)+288))
	he = *(*int64)(unsafe.Add(a, uint32(b)+296))
	hf = *(*int64)(unsafe.Add(a, uint32(b)+272))
	hg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	f4 = m.G0
	dn = 16
	ah = f4 - dn
	m.G0 = ah
	Fn2655(m, ah, hd, he, hf, hg)
	a = m.M
	hh = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	hi = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = hi
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = hh
	m.G0 = ah + dn
	do = b + 240
	hj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	hk = *(*int64)(unsafe.Add(a, uint32(b)+264))
	f5 = m.G0
	dp = 16
	ai = f5 - dp
	m.G0 = ai
	Fn2655(m, ai, hj, hk, bE, bH^int64(-9223372036854775807-1))
	a = m.M
	hl = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	hm = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(do))) = hm
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = hl
	m.G0 = ai + dp
	w = *(*int64)(unsafe.Add(a, uint32(b)+240))
	k = *(*int64)(unsafe.Add(a, uint32(b)+248))
	f = 0
	bJ = k & 9223372036854775807
	e5 = 9223090561878065152
	if bJ == e5 {
		goto bq
	}
	dq = base.B2i32(uint64(e5) < uint64(bJ))
br:
	if dq != 0 {
		F = 16998400
		goto d
	}
	if base.B2i32(f|w|(0|bJ) == 0) == 0 {
		goto bs
	}
	F = 16998408
d:
	e6 = *(*int64)(unsafe.Add(a, uint32(F)))
	if e6&4294967296 == 0 {
		goto bt
	}
	dv = base.I32_wrap_i64(e6)
bu:
	if dv != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 68
bv:
	dw = b + 224
	j = base.I32_wrap_i64(bD)
	f6 = m.G0
	c = f6 - 80
	m.G0 = c
	if j < 16384 {
		goto bw
	}
	Fn2653(m, c+32, w, k, 0, 9222809086901354496)
	a = m.M
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if 32767 <= uint32(j) {
		goto bx
	}
	ap = e8
	aq = e7
	aj = j + -16383
f:
	Fn2653(m, c, ap, aq, 0, base.I64_extend_i32_u(aj+16383)<<48)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(dw))) = hs
	m.G0 = c + 80
	ht = *(*int64)(unsafe.Add(a, uint32(b)+232))
	hu = *(*int64)(unsafe.Add(a, uint32(b)+224))
	H = hu
	I = ht
	goto a
aQ:
	et = ax
	goto aR
aT:
	cD = 31
	cE = l4 >> (uint(cD) % 32)
	cF = l4 ^ cE - cE
	ev = 0
	cG = base.I32_clz(cF) ^ cD
	Fn2670(m, Y, base.I64_extend_i32_u(cF), ev, 112-cG)
	a = m.M
	gG = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if l4 < 0 {
		goto by
	}
	ew = ev
bz:
	gH = *(*int64)(unsafe.Add(a, uint32(Y)))
	ex = gH
	ey = base.I64_extend_i32_u(cG)<<48 + (gG ^ 281474976710656) + 4611404543450677248 | ew
	goto aU
by:
	ew = int64(-9223372036854775807 - 1)
	goto bz
aV:
	*(*int32)(unsafe.Add(a, _consts[57])) = 68
	dB = b + 208
	f7 = m.G0
	ak = f7 - 16
	m.G0 = ak
	if l4 != 0 {
		goto bA
	}
	fb = 0
	fe = fb
	ff = fb
bB:
	*(*int64)(unsafe.Add(a, uint32(dB))) = fe
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = ff
	m.G0 = ak + 16
	hx = *(*int64)(unsafe.Add(a, uint32(b)+208))
	hy = *(*int64)(unsafe.Add(a, uint32(b)+216))
	fg = 0
	fh = 281474976710656
	Fn2653(m, b+192, hx, hy, fg, fh)
	a = m.M
	hz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	hA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn2653(m, b+176, hz, hA, fg, fh)
	a = m.M
	hB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	hC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	H = hC
	I = hB
	goto a
aY:
	cK = base.B2i32(o != G)
	goto aZ
a0:
	if A&g < 0 {
		goto bC
	}
	if g == A {
		goto bD
	}
	cL = base.B2i32(g < A)
bE:
	if cL == 0 {
		goto bF
	}
	D = 16998416
	goto b
bG:
	if o^G|(g^A) == 0 {
		goto bH
	}
	cO = 16998424
bI:
	D = cO
	goto b
bF:
	if o^G|(g^A) == 0 {
		goto bJ
	}
	cN = 16998424
bK:
	D = cN
	goto b
bC:
	if g == A {
		goto bL
	}
	cM = base.B2i32(A < g)
bM:
	if cM == 0 {
		goto bG
	}
	D = 16998416
	goto b
bD:
	cL = base.B2i32(uint64(o) < uint64(G))
	goto bE
bL:
	cM = base.B2i32(uint64(G) < uint64(o))
	goto bM
bJ:
	cN = 16998408
	goto bK
bH:
	cO = 16998408
	goto bI
a1:
	au = -1
	goto a2
a3:
	eE = gQ
	goto a4
a5:
	eF = gR
	goto a6
bb:
	c1 = b + 352
	bK = float64(1)
	i = 144 - av
	if i < 1024 {
		goto bN
	}
	fi = base.F64_mul(bK, float64(8.98846567431158e+307))
	if 2047 <= uint32(i) {
		goto bO
	}
	ar = fi
	ac = i + -1023
g:
	f0 = m.G0
	ad = f0 - 16
	m.G0 = ad
	eQ = base.I64_reinterpret_f64(base.F64_mul(ar, base.F64_reinterpret_i64(base.I64_extend_i32_u(ac+1023)<<52)))
	v = eQ & 9223372036854775807
	if 9214364837600034815 < uint64(v+-4503599627370496) {
		goto bP
	}
	aD = int64(uint64(v)>>4) + 4323455642275676160
	aE = v << 60
k:
	*(*int64)(unsafe.Add(a, uint32(c1))) = aE
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = aD | eQ&int64(-9223372036854775807-1)
	m.G0 = ad + 16
	c7 = b + 336
	f1 = m.G0
	ae = f1 - 16
	m.G0 = ae
	if l4 != 0 {
		goto bQ
	}
	eS = 0
	eV = eS
	eW = eS
bR:
	*(*int64)(unsafe.Add(a, uint32(c7))) = eV
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = eW
	m.G0 = ae + 16
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	bE = g4
	bF = eX
	bG = g3
	bH = g2&9223372036854775807 | eX&int64(-9223372036854775807-1)
	goto be
a7:
	cV = cT
	goto a8
a9:
	av = cV
	goto ba
bc:
	cX = 31
	cY = l4 >> (uint(cX) % 32)
	cZ = l4 ^ cY - cY
	eL = 0
	c0 = base.I32_clz(cZ) ^ cX
	Fn2670(m, ab, base.I64_extend_i32_u(cZ), eL, 112-c0)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if l4 < 0 {
		goto bS
	}
	eM = eL
bT:
	gV = *(*int64)(unsafe.Add(a, uint32(ab)))
	eN = gV
	eO = base.I64_extend_i32_u(c0)<<48 + (gU ^ 281474976710656) + 4611404543450677248 | eM
	goto bd
bS:
	eM = int64(-9223372036854775807 - 1)
	goto bT
bN:
	if -1023 < i {
		ar = bK
		ac = i
		goto g
	}
	fj = base.F64_mul(bK, float64(2.004168360008973e-292))
	if uint32(i) <= 4294965304 {
		goto bU
	}
	ar = fj
	ac = i + 969
	goto g
bO:
	c2 = 3069
	if uint32(i) < uint32(c2) {
		goto bV
	}
	c3 = c2
bW:
	ar = base.F64_mul(fi, float64(8.98846567431158e+307))
	ac = c3 + -2046
	goto g
bV:
	c3 = i
	goto bW
bU:
	c4 = -2960
	if uint32(c4) < uint32(i) {
		goto bX
	}
	c5 = c4
bY:
	ar = base.F64_mul(fj, float64(2.004168360008973e-292))
	ac = c5 + 1938
	goto g
bX:
	c5 = i
	goto bY
bP:
	if !(uint64(v) < 9218868437227405312) {
		aD = int64(uint64(v)>>4) | 9223090561878065152
		aE = v << 60
		goto k
	}
	if base.B2i32(v == 0) != 0 {
		eR = 0
		aD = eR
		aE = eR
		goto k
	}
	c6 = base.I32_wrap_i64(base.I64_clz(v))
	Fn2670(m, ad, v, 0, c6+49)
	a = m.M
	gY = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	gZ = *(*int64)(unsafe.Add(a, uint32(ad)))
	aD = base.I64_extend_i32_u(15361-(c6+117)&127)<<48 | (gY ^ 281474976710656)
	aE = gZ
	goto k
bQ:
	c8 = 31
	c9 = l4 >> (uint(c8) % 32)
	da = l4 ^ c9 - c9
	eT = 0
	db = base.I32_clz(da) ^ c8
	Fn2670(m, ae, base.I64_extend_i32_u(da), eT, 112-db)
	a = m.M
	g0 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if l4 < 0 {
		goto bZ
	}
	eU = eT
b0:
	g1 = *(*int64)(unsafe.Add(a, uint32(ae)))
	eV = g1
	eW = base.I64_extend_i32_u(db)<<48 + (g0 ^ 281474976710656) + 4611404543450677248 | eU
	goto bR
bZ:
	eU = int64(-9223372036854775807 - 1)
	goto b0
bf:
	dd = base.B2i32(y != e)
	goto bg
bh:
	if e&p < 0 {
		goto b1
	}
	if p == e {
		goto b2
	}
	de = base.B2i32(p < e)
b3:
	if de == 0 {
		goto b4
	}
	E = 16998416
	goto c
b5:
	if y^e|(p^e) == 0 {
		goto b6
	}
	dh = 16998424
b7:
	E = dh
	goto c
b4:
	if y^e|(p^e) == 0 {
		goto b8
	}
	dg = 16998424
b9:
	E = dg
	goto c
b1:
	if p == e {
		goto ca
	}
	df = base.B2i32(e < p)
cb:
	if df == 0 {
		goto b5
	}
	E = 16998416
	goto c
b2:
	de = base.B2i32(uint64(y) < uint64(e))
	goto b3
ca:
	df = base.B2i32(uint64(e) < uint64(y))
	goto cb
b8:
	dg = 16998408
	goto b9
b6:
	dh = 16998408
	goto b7
bi:
	di = 1
	goto bj
bk:
	dj = base.I32_clz(bn) ^ 31
	Fn2670(m, af, base.I64_extend_i32_u(bn), 0, 112-dj)
	a = m.M
	g5 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	g6 = *(*int64)(unsafe.Add(a, uint32(af)))
	e1 = g6
	e2 = base.I64_extend_i32_u(dj)<<48 + (g5 ^ 281474976710656) + 4611404543450677248
	goto bl
bm:
	e3 = 0
	goto bn
bo:
	e4 = 0
	goto bp
bq:
	dq = base.B2i32(w != f)
	goto br
bs:
	if f&k < 0 {
		goto cc
	}
	if k == f {
		goto cd
	}
	dr = base.B2i32(k < f)
ce:
	if dr == 0 {
		goto cf
	}
	F = 16998416
	goto d
cg:
	if w^f|(k^f) == 0 {
		goto ch
	}
	du = 16998424
ci:
	F = du
	goto d
cf:
	if w^f|(k^f) == 0 {
		goto cj
	}
	dt = 16998424
ck:
	F = dt
	goto d
cc:
	if k == f {
		goto cl
	}
	ds = base.B2i32(f < k)
cm:
	if ds == 0 {
		goto cg
	}
	F = 16998416
	goto d
cd:
	dr = base.B2i32(uint64(w) < uint64(f))
	goto ce
cl:
	ds = base.B2i32(uint64(f) < uint64(w))
	goto cm
cj:
	dt = 16998408
	goto ck
ch:
	du = 16998408
	goto ci
bt:
	dv = 1
	goto bu
bw:
	if -16383 < j {
		ap = w
		aq = k
		aj = j
		goto f
	}
	Fn2653(m, c+64, w, k, 0, 32088147345014784)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	fa = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if uint32(j) <= 4294934644 {
		goto cn
	}
	ap = fa
	aq = e9
	aj = j + 16269
	goto f
bx:
	Fn2653(m, c+16, e8, e7, 0, 9222809086901354496)
	a = m.M
	dx = 49149
	if uint32(j) < uint32(dx) {
		goto co
	}
	dy = dx
cp:
	hn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ap = ho
	aq = hn
	aj = dy + -32766
	goto f
co:
	dy = j
	goto cp
cn:
	Fn2653(m, c+48, fa, e9, 0, 32088147345014784)
	a = m.M
	dz = -48920
	if uint32(dz) < uint32(j) {
		goto cq
	}
	dA = dz
cr:
	hp = *(*int64)(unsafe.Add(a, uint32(c)+56))
	hq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ap = hq
	aq = hp
	aj = dA + 32538
	goto f
cq:
	dA = j
	goto cr
bA:
	dC = 31
	dD = l4 >> (uint(dC) % 32)
	dE = l4 ^ dD - dD
	fc = 0
	dF = base.I32_clz(dE) ^ dC
	Fn2670(m, ak, base.I64_extend_i32_u(dE), fc, 112-dF)
	a = m.M
	hv = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if l4 < 0 {
		goto cs
	}
	fd = fc
ct:
	hw = *(*int64)(unsafe.Add(a, uint32(ak)))
	fe = hw
	ff = base.I64_extend_i32_u(dF)<<48 + (hv ^ 281474976710656) + 4611404543450677248 | fd
	goto bB
cs:
	fd = int64(-9223372036854775807 - 1)
	goto ct
}
func Fn1720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var y, bL, b, ad, g, aA, aB, i, C, h, aC, r, l, o, j, k int32
	var ae, aD, aE, bM, aF, P, af, u, bN, bO, bP, aG, aH, aI, bQ, bR int32
	var bS, n, bT, bU, bV, ag, bW, bX, bY, ah, bZ, b0, aJ, b1, b2, b3 int32
	var b4, c, Q, b5, v, aK, aL, aM, aN, aO, R, aP, S, T, ai, aQ int32
	var aR, aj, aS, ak, aT, aU, b6, D, b7, b8, aV, al, am, E, aW, b9 int32
	var ca, aX, cb, aY, aZ, f, z, F, G, a0, a1, cc, H, cd, a2, ce int32
	var a3, a4, cf, cg, ch, a5, a6, ci, cj, ck, cl, I, cm, a7, cn, a8 int32
	var a9, co, cp, cq, an, ao, ba, bb, cr, bc, bd, ap, U, cs, ct, cu int32
	var cv, s, cw, cx, cy, aq, cz, cA, cB, ar, cC, cD, be, cE, cF, cG int32
	var cH, V, cI, as, d, J, bf, w, bg, bh, bi, bj, bk, W, bl, X int32
	var Y, at, bm, bn, au, bo, av, bp, bq, cJ, cK, K, cL, cM, br, aw int32
	var ax, L, bs, cN, cO, bt, cP, bu, bv, Z, e, t, x, bw, bx, cQ int32
	var N, cR, by, cS, bz, bA, cT, cU, cV, cW, cX, cY, cZ, bB, A, c0 int32
	var c1, bC, bD, aa, c2, c3, c4, c5, O, c6, bE, c7, bF, bG, c8, c9 int32
	var da, B, db, bH, bI, ay, bJ, bK, dc, az, dd, de, df, dg, dh, di int32
	var dj, dk int32
	var dl, dm, dn, do, dp, dq, p, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, ab, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, q, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, ac, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, ep, eq, er int64
	_, _, _, _, _, _, _ = b6, b8, b9, ch, cK, cM, cN
	y = 0
	bL = m.G0
	b = bL - 352
	m.G0 = b
	ad = l1 & 7
	if ad == 2 {
		goto u
	}
	g = 39
v:
	aA = l7 << 3
	aB = aA + 168
	i = aB
	C = b
	h = ad
	aC = -1
	r = y
	l = y
	o = y
	j = y
	k = y
	ae = y
w:
	switch aC + -1 {
	case 0:
		f = i
		z = h
		F = j
		G = k
		a0 = ae
		goto j
	case 1:
		Z = C
		e = r
		t = l
		x = o
		bw = ae
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 9
	switch ad + -2 {
	case 0, 2:
		goto x
	default:
	}
	if 1024 < uint32(aB) {
		goto y
	}
	an = C - (aA+183)&-16
	m.G0 = an
	as = an
	d = an
	J = o
	bf = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dT
	w = 0
	bg = b + 152
	bh = b + 136
	bi = b + 120
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = w
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = q
	dU = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(d))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dZ
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = l7
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = bf
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = w
	if l7 < 1 {
		goto l
	}
	bj = l7 & 3
	if uint32(l7) < 4 {
		bm = w
		goto A
	}
	bk = 0
	W = bk
	bl = bk
B:
	X = d + w + W
	Y = l8 + W
	d0 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(X+168))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(Y+8)))
	*(*int64)(unsafe.Add(a, uint32(X+176))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(Y+16)))
	*(*int64)(unsafe.Add(a, uint32(X+184))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(Y+24)))
	*(*int64)(unsafe.Add(a, uint32(X+192))) = d3
	at = bl + 4
	if l7&2147483644 != at {
		W = W + 32
		bl = at
		goto B
	}
	if bj == 0 {
		goto l
	}
	bm = at
A:
	bn = bm << 3
	au = w + bn + d + 168
	bo = bj
	av = l8 + bn
C:
	d4 = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(au))) = d4
	bp = 8
	bq = bo + -1
	if bq != 0 {
		au = au + bp
		bo = bq
		av = av + bp
		goto C
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	Fn2614(m, l0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		B = as
		goto a
	}
	cK = 0
	K = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = K + 1
	cL = *(*int32)(unsafe.Add(a, _consts[19]))
	if K < cL {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	cM = 0
	br = *(*int32)(unsafe.Add(a, _consts[18]))
	aw = *(*int32)(unsafe.Add(a, _consts[19]))
	if br <= aw {
		bs = aw
		goto D
	}
	ax = aw
E:
	if ax != 0 {
		goto F
	}
	L = 8
G:
	if L < br {
		ax = L
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = L
	bs = L
D:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[20]))
	bt = Fn906(m, cO, bs*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = bt
	if bt != 0 {
		goto m
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	g = 38
	goto v
H:
	m.G0 = b + 352
	return
f:
	goto H
a:
	db = int32(m.ExcTag)
	er = int64(m.ExcVals[0])
	m.ExcPending = 0
	if db == 0 {
		goto I
	}
	m.ExcPending = 1
J:
	return
k:
	if bw != 0 {
		goto K
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	bx = b + 72
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+136))
	switch cQ {
	case 0:
		goto b
	default:
	case 2:
		goto L
	}
	Fn2504(m, 16784443)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cj = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = G
	ck = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, _consts[59])) = ck
	dG = *(*int64)(unsafe.Add(a, _consts[60]))
	dH = *(*int64)(unsafe.Add(a, uint32(f)+96))
	*(*int64)(unsafe.Add(a, _consts[60])) = dH
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = dG
	dI = *(*int64)(unsafe.Add(a, _consts[61]))
	dJ = *(*int64)(unsafe.Add(a, uint32(f)+104))
	*(*int64)(unsafe.Add(a, _consts[61])) = dJ
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = dI
	cl = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, _consts[62])) = cl
	I = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if I == cj {
		goto h
	}
	cm = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a7 == cm {
		goto h
	}
	if uint32(I) < uint32(a7) {
		goto N
	}
	cn = *(*int32)(unsafe.Add(a, _consts[11]))
	a8 = int32(uint32(I) >> 5)
	a9 = cn + a8&134217472 + a8&224
	dK = *(*int64)(unsafe.Add(a, uint32(a9)))
	dL = *(*int64)(unsafe.Add(a, uint32(a9)+16))
	if dK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(I)>>4)))%64))&(dL^-1) == 0 {
		goto h
	}
N:
	co = *(*int32)(unsafe.Add(a, _consts[10]))
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(I)>>9)))) = uint8(cp)
h:
	*(*int64)(unsafe.Add(a, uint32(f)+136)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = G
	dM = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dM
	dN = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dN
	Fn2499(m, b+184)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		B = C
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(a6)
	ci = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ci)
	goto f
j:
	if a0 != 0 {
		goto M
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	a1 = b + 168
	cc = *(*int32)(unsafe.Add(a, uint32(f)+136))
	switch cc {
	case 0:
		goto c
	default:
	case 2:
		goto O
	}
	Fn2504(m, 16784443)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g
	aD = l7 << 3
	aE = aD + 168
	if uint32(aE) < 8193 {
		goto P
	}
	bM = Fn2503(m, aE, g)
	a = m.M
	n = bM
g:
	if n < 1 {
		goto d
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[9]))
	if bU == bT {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, _consts[40]))
	ag = int32(uint32(n) >> 13)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+ag))))
	switch bW + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
d:
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	c = b4 + n
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g
	Q = c + 116
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = Q
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dq
	v = 0
	aK = b + 232
	aL = b + 216
	aM = b + 200
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = v
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = p
	dr = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l7
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = b5
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = v
	if l7 < 1 {
		goto o
	}
	aN = l7 & 3
	if uint32(l7) < 4 {
		aQ = v
		goto S
	}
	aO = 0
	R = aO
	aP = aO
T:
	S = c + v + R
	T = l8 + R
	dx = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(S+168))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(T+8)))
	*(*int64)(unsafe.Add(a, uint32(S+176))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(T+16)))
	*(*int64)(unsafe.Add(a, uint32(S+184))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(T+24)))
	*(*int64)(unsafe.Add(a, uint32(S+192))) = dA
	ai = aP + 4
	if l7&2147483644 != ai {
		R = R + 32
		aP = ai
		goto T
	}
	if aN == 0 {
		goto o
	}
	aQ = ai
S:
	aR = aQ << 3
	aj = v + aR + c + 168
	aS = aN
	ak = l8 + aR
U:
	dB = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = dB
	aT = 8
	aU = aS + -1
	if aU != 0 {
		aj = aj + aT
		aS = aU
		ak = ak + aT
		goto U
	}
o:
	if l1&32 != 0 {
		goto V
	}
	a5 = Q
	a6 = g
	goto n
P:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD+175)>>3))+uint32(_consts[30]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[2]))))
	af = aF * 12
	u = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	bN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(bN) <= uint32(u) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = u + P
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	if g == 250 {
		goto X
	}
	aG = bO
Y:
	if uint32(g) < 196 {
		goto Z
	}
	aH = aG
aa:
	if g != 0 {
		goto ab
	}
	aI = -2
ac:
	*(*uint8)(unsafe.Add(a, uint32(bP+int32(uint32(u)>>4)))) = uint8(aI)
	if g != 0 {
		n = u
		goto g
	}
	if P == 0 {
		n = u
		goto g
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bR+u, bQ, P)
	n = u
	goto g
W:
	bS = Fn2503(m, P, g)
	a = m.M
	n = bS
	goto g
X:
	aG = g
	goto Y
Z:
	aH = g
	goto aa
ab:
	aI = aH
	goto ac
p:
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(n)>>4)))) = uint8(g)
	goto d
R:
	if n&8191 != 0 {
		goto d
	}
	goto p
Q:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[41]))
	ah = bY + ag*12
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	if bZ&8 == bX {
		aJ = ag
		goto ad
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aJ = b0
ad:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	b2 = base.I32_rem_u_s(n-aJ<<13, b1)
	if b2 == 0 {
		goto p
	}
	goto d
V:
	b6 = 0
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = D + 1
	b7 = *(*int32)(unsafe.Add(a, _consts[19]))
	if D < b7 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g
	b8 = 0
	aV = *(*int32)(unsafe.Add(a, _consts[18]))
	al = *(*int32)(unsafe.Add(a, _consts[19]))
	if aV <= al {
		aW = al
		goto ae
	}
	am = al
af:
	if am != 0 {
		goto ag
	}
	E = 8
ah:
	if E < aV {
		am = E
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = E
	aW = E
ae:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[20]))
	aX = Fn906(m, ca, aW*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = aX
	if aX != 0 {
		goto q
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cb = *(*int32)(unsafe.Add(a, _consts[20]))
	aY = cb + D*164
	aZ = b + 252
	if aZ == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	f = c
	z = D
	F = Q
	G = g
	a0 = 0
	goto j
ag:
	E = am << 1
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[18])) = z
	a5 = F
	a6 = G
	goto n
c:
	ch = Fn2622(m, f)
	a = m.M
	goto aj
O:
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = 0
	dC = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = dD
	H = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if H == 0 {
		goto c
	}
	cd = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a2 == cd {
		goto c
	}
	if uint32(H) < uint32(a2) {
		goto ak
	}
	ce = *(*int32)(unsafe.Add(a, _consts[11]))
	a3 = int32(uint32(H) >> 5)
	a4 = ce + a3&134217472 + a3&224
	dE = *(*int64)(unsafe.Add(a, uint32(a4)))
	dF = *(*int64)(unsafe.Add(a, uint32(a4)+16))
	if dE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(H)>>4)))%64))&(dF^-1) == 0 {
		goto c
	}
ak:
	cf = *(*int32)(unsafe.Add(a, _consts[10]))
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(H)>>9)))) = uint8(cg)
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	ao = 247
	ba = l7 << 3
	bb = ba + 168
	if uint32(bb) < 8193 {
		goto al
	}
	cr = Fn2503(m, bb, ao)
	a = m.M
	s = cr
r:
	if s < 1 {
		goto e
	}
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[9]))
	if cx == cw {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, _consts[40]))
	aq = int32(uint32(s) >> 13)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy+aq))))
	switch cz + -1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
e:
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	V = cH + s
	*(*int32)(unsafe.Add(a, uint32(V)+116)) = s
	cI = *(*int32)(unsafe.Add(a, uint32(V)+116))
	as = C
	d = V
	J = V
	bf = cI
	goto z
al:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba+175)>>3))+uint32(_consts[30]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[2]))))
	ap = bc * 12
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
	cs = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	if !(uint32(cs) <= uint32(U)) {
		*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3]))) = U + bd
		ct = 0
		cu = *(*int32)(unsafe.Add(a, _consts[5]))
		*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(U)>>4)))) = uint8(ct)
		s = U
		goto r
	}
	cv = Fn2503(m, bd, ao)
	a = m.M
	s = cv
	goto r
s:
	cG = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(s)>>4)))) = uint8(ao)
	goto e
an:
	if s&8191 != 0 {
		goto e
	}
	goto s
am:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[41]))
	ar = cB + aq*12
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	if cC&8 == cA {
		be = aq
		goto ao
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	be = cD
ao:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	cF = base.I32_rem_u_s(s-be<<13, cE)
	if cF == 0 {
		goto s
	}
	goto e
m:
	cP = *(*int32)(unsafe.Add(a, _consts[20]))
	bu = cP + K*164
	bv = b + 252
	if bv == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	Z = as
	e = d
	t = K
	x = J
	bw = 0
	goto k
F:
	L = ax << 1
	goto G
ap:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, _consts[59])) = c4
	eh = *(*int64)(unsafe.Add(a, _consts[60]))
	ei = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, _consts[60])) = ei
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = eh
	ej = *(*int64)(unsafe.Add(a, _consts[61]))
	ek = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, _consts[61])) = ek
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = ej
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, _consts[62])) = c5
	O = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if O == c3 {
		goto i
	}
	c6 = 0
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	if bE == c6 {
		goto i
	}
	if uint32(O) < uint32(bE) {
		goto aq
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[11]))
	bF = int32(uint32(O) >> 5)
	bG = c7 + bF&134217472 + bF&224
	el = *(*int64)(unsafe.Add(a, uint32(bG)))
	em = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	if el&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(O)>>4)))%64))&(em^-1) == 0 {
		goto i
	}
aq:
	c8 = *(*int32)(unsafe.Add(a, _consts[10]))
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c8+int32(uint32(O)>>9)))) = uint8(c9)
i:
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	en = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eo
	ep = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ep
	eq = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eq
	Fn1039(m, b+256, b+104, b+88)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		B = Z
		goto a
	}
	goto f
ar:
	cW = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = t
	if cV == cW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	d9 = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ec
	Fn1216(m, b+272, b+56, b+40)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		B = Z
		goto a
	}
	goto f
b:
	cV = Fn2622(m, e)
	a = m.M
	goto ar
L:
	*(*int64)(unsafe.Add(a, uint32(e)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 0
	d5 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = d6
	N = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if N == 0 {
		goto b
	}
	cR = 0
	by = *(*int32)(unsafe.Add(a, _consts[9]))
	if by == cR {
		goto b
	}
	if uint32(N) < uint32(by) {
		goto at
	}
	cS = *(*int32)(unsafe.Add(a, _consts[11]))
	bz = int32(uint32(N) >> 5)
	bA = cS + bz&134217472 + bz&224
	d7 = *(*int64)(unsafe.Add(a, uint32(bA)))
	d8 = *(*int64)(unsafe.Add(a, uint32(bA)+16))
	if d7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(N)>>4)))%64))&(d8^-1) == 0 {
		goto b
	}
at:
	cT = *(*int32)(unsafe.Add(a, _consts[10]))
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(N)>>9)))) = uint8(cU)
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	cY = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if cY == 0 {
		goto au
	}
	aa = e
av:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	ed = *(*int64)(unsafe.Add(a, uint32(aa)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(aa)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eg
	Fn2617(m, b+24, aa, b+8)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		B = Z
		goto a
	}
	goto f
au:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+128))
	bB = 0
	A = Fn2619(m, 247, cZ, bB)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+116))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+128))
	bC = c1 + 168
	if bC == bB {
		goto aw
	}
	base.MemoryCopy(m, A, e, bC)
aw:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(A)+132)) = bD
	*(*int32)(unsafe.Add(a, uint32(A)+116)) = c0
	*(*int32)(unsafe.Add(a, uint32(A)+112)) = bD
	aa = A
	goto av
I:
	bH = int32(er)
	m.G0 = B
	bI = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = b + 252
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bK == 0 {
		goto t
	}
	if bJ == 0 {
		goto t
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dc == bJ {
		goto ax
	}
	az = 0
ay:
	if az != 0 {
		dd = *(*int32)(unsafe.Add(a, uint32(b)+348))
		de = *(*int32)(unsafe.Add(a, uint32(b)+344))
		df = *(*int32)(unsafe.Add(a, uint32(b)+340))
		dg = *(*int32)(unsafe.Add(a, uint32(b)+336))
		dh = *(*int32)(unsafe.Add(a, uint32(b)+332))
		di = *(*int32)(unsafe.Add(a, uint32(b)+328))
		dj = *(*int32)(unsafe.Add(a, uint32(b)+324))
		i = de
		C = B
		h = dg
		aC = az
		r = di
		l = dj
		o = dh
		j = df
		k = dd
		ae = bI
		goto w
	}
	Fn20(m, ay, bI)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	az = bK
	goto ay
}
