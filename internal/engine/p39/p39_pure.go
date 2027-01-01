package p39

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p38"
	"unsafe"
)

func Fn203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aT, b, aU, aV, aW, aX, aY, T, U, aZ, a0, k, a1, a2, a3, V int32
	var a4, W, X, w, l, a5, a6, a7, a8, n, a9, ba, o, Y, Z, aa int32
	var d, bb, bc, ab, bd, be, e, bf, h, x, ac, y, bg, bh, bi, z int32
	var A, B, bj, bk, ad, ae, bl, bm, bn, bo, bp, bq, br, af, C, bs int32
	var bt, bu, ag, bv, ah, ai, D, p, bw, bx, by, bz, q, bA, bB, r int32
	var aj, ak, al, c, bC, am, bD, bE, f, bF, i, E, an, F, bG, bH int32
	var bI, G, H, I, bJ, bK, ao, ap, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV int32
	var g, bW, bX, j, bY, bZ, aq, b0, b1, J, b2, b3, b4, b5, ar, b6 int64
	var b7, as, K, L, b8, b9, ca, cb, cc, cd, ce, cf, cg, at, au, av int64
	var ch, aw, ci, cj, ck, cl, N, cm, cn, co, cp, ax, s, t, cq, cr int64
	var ay, cs, az, ct, cu, cv, cw, cx, cy, aA, O, aB, aC, cz, cA, cB int64
	var cC, cD, cE, cF, cG, aD, cH, aE, aF, cI, aG, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, aH, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, aI int64
	var P, aJ, Q, aK, aL, R, S, c4, c5, c6, c7, aM, aN, u, v, aO float64
	var c8, aP, aQ, aR, c9, da, db, dc, aS float64
	aT = m.G0
	b = aT - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU-(b+608)) < 131073 {
		goto c
	}
	Fn947(m, b+608)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bX
	Fn2675(m, b+576, b+464, 87840, 1367720)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	P = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = P
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	Fn2675(m, b+512, b+448, 87704, 1367792)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aq
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aJ
	if base.I32_wrap_i64(aq) != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		goto b
	}
h:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	Fn2675(m, b+512, b+432, 87840, 1367864)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	Q = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = Q
	if j != 1 {
		goto i
	}
	if J != 1 {
		goto b
	}
	if base.F64_ne(P, Q) != 0 {
		goto b
	}
d:
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 0
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b7
	Fn2675(m, b+512, b+384, 105664, 1367936)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	aK = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aK
	if base.I32_wrap_i64(as) != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		goto k
	}
j:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = float64(0)
	K = ar
	R = aL
	L = 7
	S = aL
e:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b9
	Fn2675(m, b+512, b+368, 90248, 1368008)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cb
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	Fn2675(m, b+512, b+352, 87664, 1368080)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ce
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	Fn2675(m, b+512, b+336, 91272, 1368152)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	V = b + 544
	a4 = 5
	W = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[3]))))
	w = W * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(a5) <= uint32(l) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = l + X
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	a7 = 7
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(l)>>4)))) = uint8(a7)
	n = l
m:
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_convert_i32_u(n)
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	o = ba + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(a4)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(a9)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	Y = n + 16
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto n
	}
	aa = Z
o:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = k + base.I32_trunc_sat_f64_u(c7)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cg)
	bb = 1799
	*(*uint16)(unsafe.Add(a, uint32(d)+19)) = uint16(bb)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = c5
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = c4
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = c6
	at = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = at
	bc = 5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bc)
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	if ab != 0 {
		goto p
	}
	bd = 0
	be = m.G0
	e = be - 32
	m.G0 = e
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[8])))
	x = Fn2635(m, h, h)
	a = m.M
	ac = h << 3
	if ac == bd {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+bg, y+109464, ac)
q:
	if h < 1 {
		goto r
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	z = 109464
	A = bh
	B = bi
s:
	au = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if au&-8796093022208 != -1618481116086272 {
		ad = B
		goto t
	}
	bj = Fn2644(m, base.I32_wrap_i64(au))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bj)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = av
	ch = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = ch
	Fn2641(m, x, A, e)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = bk
t:
	ae = A + 1
	if h != ae {
		z = z + 8
		A = ae
		B = ad
		goto s
	}
r:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(x)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	ci = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ck
	Fn1501(m, b+512, b+320, 1071224, b+304)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
u:
	switch base.I32_wrap_i64(K) {
	case 0:
		goto v
	default:
	case 7:
		goto w
	}
x:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cp
	Fn1577(m, b+512, b+288, 4208, b+272, 1368224, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	aN = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aN
	s = ax
	u = aN
	t = L
	v = S
y:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cr
	Fn2675(m, b+512, b+256, 4208, 1368296)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ay
	aO = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aO
	if base.I32_wrap_i64(ay) != 7 {
		K = s
		R = u
		L = t
		S = v
		goto e
	}
	if base.I32_trunc_sat_f64_u(aO) != 0 {
		K = s
		R = u
		L = t
		S = v
		goto e
	}
	switch base.I32_wrap_i64(s) {
	case 0:
		goto z
	default:
	case 7:
		goto A
	}
B:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cw
	Fn1577(m, b+512, b+240, 4208, b+224, 1368368, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+520))
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aB = cx
	aQ = c8
	C = k
	aC = t
	aR = v
C:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	Fn2675(m, b+512, b+208, 88664, 1368440)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cC
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	Fn2675(m, b+512, b+192, 91456, 1368512)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cF
	da = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	Fn2675(m, b+512, b+176, 97224, 1368584)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aD
	cH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cH
	db = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ag = b + 528
	bv = 5
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[3]))))
	D = ah * 12
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	bw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	if uint32(bw) <= uint32(p) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4]))) = p + ai
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	by = 7
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(p)>>4)))) = uint8(by)
	q = p
E:
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_convert_i32_u(q)
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	r = bB + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bv)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bA)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	aj = q + 16
	ak = 2147483647
	if uint32(aj) < uint32(ak) {
		goto F
	}
	al = ak
G:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = al
	dc = *(*float64)(unsafe.Add(a, uint32(b)+528))
	c = C + base.I32_trunc_sat_f64_u(dc)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(cD)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aR
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = c9
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aQ
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = da
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = db
	bC = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bC)
	am = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	if am != 0 {
		goto H
	}
	bD = 0
	bE = m.G0
	f = bE - 32
	m.G0 = f
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[10])))
	E = Fn2635(m, i, i)
	a = m.M
	an = i << 3
	if an == bD {
		goto I
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = *(*int32)(unsafe.Add(a, uint32(F+E)+4))
	base.MemoryCopy(m, F+bG, F+109520, an)
I:
	if i < 1 {
		goto J
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	G = 109520
	H = bH
	I = bI
K:
	aE = *(*int64)(unsafe.Add(a, uint32(I+G)))
	if aE&-8796093022208 != -1618481116086272 {
		ao = I
		goto L
	}
	bJ = Fn2644(m, base.I32_wrap_i64(aE))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bJ)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aF
	cI = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cI
	Fn2641(m, E, H, f)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = bK
L:
	ap = H + 1
	if i != ap {
		G = G + 8
		H = ap
		I = ao
		goto K
	}
J:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(E)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cL
	Fn1501(m, b+512, b+160, 1071296, b+144)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
M:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bM == 0 {
		goto N
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	Fn1577(m, b+512, b+128, 87840, b+112, 1368656, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
O:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	m.G0 = b + 2656
	return
a:
	return
P:
	Fn2564(m, 42, 67664)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2564(m, 42, 67664)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cR
	Fn2675(m, b+512, b+96, 105688, 1368728)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aH
	*(*float64)(unsafe.Add(a, uint32(l1))) = aS
	switch base.I32_wrap_i64(aH) {
	case 0:
		goto R
	default:
	case 7:
		goto S
	}
T:
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cZ
	Fn1577(m, b+512, b+48, 4208, b+32, 1368872, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if base.I32_wrap_i64(j) == 0 {
		goto P
	}
f:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c3
	Fn1577(m, b+512, b+16, 105688, b, 1368944, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto O
i:
	T = base.I32_wrap_i64(J)
	U = base.I32_wrap_i64(j)
	if U&-129 != 67 {
		goto U
	}
	if T&-129 == 67 {
		goto V
	}
U:
	if U != T {
		goto b
	}
	if base.I32_trunc_sat_f64_u(P) == base.I32_trunc_sat_f64_u(Q) {
		goto d
	}
	goto b
V:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b5
	aZ = Fn2657(m, b+416, b+400)
	a = m.M
	if aZ == 0 {
		goto b
	}
	goto d
g:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aB = O
	aQ = aP
	C = af
	aC = O
	aR = aP
	goto C
k:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cy
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aA
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	O = aA
	af = br
	goto g
l:
	a8 = Fn2566(m, X, 7)
	a = m.M
	n = a8
	goto m
n:
	aa = Y
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ab)
	goto u
v:
	Fn2564(m, 42, 67664)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if base.I32_trunc_sat_f64_u(R) != 0 {
		goto x
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cl
	N = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	aM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	s = N
	u = aM
	t = N
	v = aM
	goto y
z:
	Fn2564(m, 42, 67664)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto B
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cs
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = az
	O = az
	af = k
	goto g
D:
	bz = Fn2566(m, ai, 7)
	a = m.M
	q = bz
	goto E
F:
	al = aj
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(am)
	goto M
N:
	Fn2564(m, 42, 67664)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2564(m, 42, 67664)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if base.I32_trunc_sat_f64_u(aS) != 0 {
		goto T
	}
	if base.I32_wrap_i64(j) == 0 {
		goto Q
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	Fn1577(m, b+512, b+80, 105664, b+64, 1368800, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, s, k, B, n, t, u, o, C, D, ae, af, ag int32
	var ah, ai, aj, E, f, ak, al, am, F, an, ao, G, g, ap, aq, ar int32
	var H, as, at, au, av, I, aw, v, ax, ay, az, aA int32
	var d, p, aB, aC, e, aD, aE, J, K, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, h, aV, aW, aX, aY, L, N int64
	var aZ, O, a0, a1, a2, P, i, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, Q, R, bl, S, bm, bn, bo int64
	var w, bp, bq, br, bs, T, U, bt, bu, bv, bw, V, W, bx, by, X int64
	var bz, bA, bB, bC, bD, bE, x, q, bF, bG, bH, y int64
	var bI, Y, Z, c, j, aa, l, bJ, bK, bL, z, r, bM, A float64
	ab = m.G0
	b = ab - 2624
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+544)) < 131073 {
		goto l
	}
	Fn947(m, b+544)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p == d {
		goto m
	}
	if p&4294967167 == 67 {
		goto m
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = base.I32_trunc_sat_f64_u(bI)
	if base.B2i32(p != 7)|base.B2i32(s != 0) != 0 {
		goto x
	}
m:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
n:
	m.G0 = b + 2624
	return
a:
	return
x:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	B = k + l1
	Y = *(*float64)(unsafe.Add(a, uint32(B)+1656))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = Y
	n = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1664)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = base.I64_extend_i32_u(n)
	t = base.I32_trunc_sat_f64_u(Y)
	if n != 7 {
		goto o
	}
	if t != 0 {
		goto o
	}
	q = 7
	r = float64(0)
y:
	if q != 7 {
		y = q
		A = r
		goto p
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		y = q
		A = r
		goto p
	}
z:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	Fn2675(m, b+2608, b, 30584, 1224368)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	y = bH
	A = bM
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	goto n
o:
	u = k + s
	o = k + t
	Z = float64(0)
	C = base.I32_wrap_i64(p)
	D = 67
	c = Z
	e = 7
	j = Z
A:
	if n == 72 {
		goto B
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	Fn1737(m, b+2608, b+384)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	J = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = aa
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = K
	if J != K {
		goto C
	}
	if base.F64_lt(c, aa) != 0 {
		goto q
	}
r:
	if e == 0 {
		goto z
	}
	q = e
	r = j
	goto y
b:
	P = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if C != 72 {
		goto D
	}
	if P != 1 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto s
	}
	g = base.I32_trunc_sat_f64_u(l)
E:
	if 2147483646 < uint32(g) {
		goto t
	}
	if base.F64_ne(l, base.F64_convert_i32_u(g)) != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ap) <= uint32(g) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aq) <= uint32(g) {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = *(*int64)(unsafe.Add(a, uint32(k+ar+g<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = i
e:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	if base.I32_wrap_i64(R) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(s)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	Fn1555(m, b+464, b+128, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
G:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w == 0 {
		x = e
		z = j
		goto g
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	I = base.I32_trunc_sat_f64_u(bJ)
	if w != 7 {
		goto H
	}
	if I == 0 {
		x = e
		z = j
		goto g
	}
H:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	aw = Fn2656(m, b+112, 98320, 4)
	a = m.M
	if aw == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681492912163258368
	goto n
J:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto u
	}
	f = base.I32_trunc_sat_f64_u(c)
K:
	if 2147483646 < uint32(f) {
		goto v
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ak) <= uint32(f) {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(al) <= uint32(f) {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(k+am+f<<3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = h
i:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	if base.I32_wrap_i64(N) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(t)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	Fn1555(m, b+480, b+240, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
M:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	goto b
B:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(c, base.F64_convert_i32_u(aj)) != 0 {
		goto J
	}
	goto r
q:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = c
	if n&127 != D {
		goto N
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	Fn1071(m, b+2608, b+304, b+288)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	goto b
C:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	af = Fn2669(m, b+368, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		goto r
	}
	goto q
N:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	Fn1730(m, b+2608, b+336, b+320)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	goto b
u:
	if base.F64_gt(c, float64(0)) != 0 {
		goto O
	}
	E = 0
P:
	f = E
	goto K
O:
	E = -1
	goto P
h:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = L
	goto i
v:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	Fn1730(m, b+496, b+272, b+256)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
L:
	if h&4398046511104 != 0 {
		F = b + 2608
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
d:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = Q
	goto e
c:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	Fn1730(m, b+2608, b+192, b+176)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	goto f
D:
	if C&-129 != D {
		goto c
	}
	if P != 1 {
		goto c
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	Fn1071(m, b+2608, b+224, b+208)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	goto f
s:
	if base.F64_gt(l, float64(0)) != 0 {
		goto Q
	}
	G = 0
R:
	g = G
	goto E
Q:
	G = -1
	goto R
t:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	Fn1730(m, b+2608, b+160, b+144)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	goto f
F:
	if i&4398046511104 != 0 {
		H = b + 2608
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
g:
	c = base.F64_add(c, float64(1))
	e = x
	j = z
	goto A
I:
	if e == 0 {
		goto S
	}
	if e != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto w
	}
S:
	br = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bs
j:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+512))
	x = bE
	z = bL
	goto g
w:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = j
	v = base.I32_wrap_i64(w)
	if v < 6 {
		goto k
	}
	if base.B2i32(I == 0)&base.B2i32(v == 7) != 0 {
		goto k
	}
	if v|128 == 195 {
		goto k
	}
	T = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	bt = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn1255(m, b+2608, b+96, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bw
k:
	V = 4679921160291352576
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	bx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	Fn1296(m, b+2608, b+64, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bz
	if e != 1 {
		goto T
	}
	if X == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
		bK = *(*float64)(unsafe.Add(a, uint32(b)+464))
		*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_add(j, bK)
		goto j
	}
T:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	Fn1547(m, b+512, b+32, b+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bW, b, bX, bY, bZ, k, ai, aj, I, w, b0, b1, b2, b3, c, b4 int32
	var x, ak, al, b5, am, b6, an, J, b7, b8, ao, b9, f, ca, ap, cb int32
	var aq, ar, cc, cd, ce, as, cf, at, au, cg, ch, ci, av, cj, aw, ax int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ay, ct, az, q, cu, cv, d int32
	var aA, K, cw, cx, cy, aB, cz, cA, aC, r, cB, cC, e, aD, L, cD int32
	var cE, cF, aE, cG, cH, cI, aF, cJ, aG, aH, cK, cL, cM, cN, aI, cO int32
	var aJ, aK, cP, cQ, cR, s, aL, cS, aM, cT, aN, cU, aO, aP, cV, aQ int32
	var aR, N, y, cW, cX, cY, cZ, z, c0, c1, A, aS, aT, aU, l, c2 int32
	var c3, c4, aV, c5, c6, h, c7, t, O, aW, P, c8, c9, da, Q, R int32
	var S, db, dc, aX, aY, dd, de, df, aZ, dg, a0, a1, T, B, dh, di int32
	var dj, dk, C, dl, dm, D, a2, a3, a4, E, dn, a5, do, dp, i, dq int32
	var u, U, a6, V, dr, ds, dt, W, X, Y, du, dv, a7, a8, dw, dx int32
	var dy, a9, dz, ba, dA, bb, dB, bc, dC, bd, dD, be, bf, dE, bg, bh int32
	var Z, F, dF, dG, dH, dI, G, dJ, dK, H, bi, bj, bk, n, dL, dM int32
	var dN, bl, dO, dP, j, dQ, v, aa, bm, ab, dR, dS, dT, ac, ad, ae int32
	var dU, dV, bn, bo, dW int32
	var g, bp, bq, dX, dY, br, dZ, d0, bs, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, bt, ed, ee, ef, eg, eh, af, ei, ej, ek, el int64
	var em, en, bu, eo, ep, eq, bv, o, bw, bx, er, es, et, eu, ev, ew int64
	var ex, by, ey, ez, eA, bz, p, bA, bB, eB, eC, eD, eE, eF, eG, eH int64
	var ag, eI, eJ, eK, eL, eM, ah, eN, eO, eP, eQ, eR, bC, bD, eS, bE int64
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, bF, e6, e7 int64
	var bG, bH, e8, bI, e9, fa, fb, fc, fd, fe, ff, fg, fh, bJ, bK, fi int64
	var bL, fj, fk, fl, fm, fn, bM int64
	var fo, fp, fq, fr, bN, bO, fs, ft, bP, bQ, fu, fv, bR, bS, fw, fx float64
	var bT, fy, bU, fz, bV, fA float64
	bW = m.G0
	b = bW - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bX-(b+656)) < 131073 {
		goto j
	}
	Fn947(m, b+656)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
j:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	bZ = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[3]))))
	I = ai * 12
	w = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	if uint32(b0) <= uint32(w) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4]))) = w + aj
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	b2 = 37
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(w)>>4)))) = uint8(b2)
	c = w
n:
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b4+c))) = bZ
	x = c + 32
	ak = 0
o:
	al = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	am = b5 + x
	*(*uint8)(unsafe.Add(a, uint32(am+-16))) = uint8(al)
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(am+-24))) = bp
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	an = b6 + x
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(an+-8))) = bp
	J = ak + 2
	if 4 != J {
		x = x + 32
		ak = J
		goto o
	}
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = b8 + c + J<<4
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ao)+16)) = uint8(b7)
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b9+c)+4)) = 5
	f = k + c
	fo = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = fo
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(bq)
	if uint32(base.I32_wrap_i64(bq)) < 3 {
		goto e
	}
	ca = 0
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	if ap == ca {
		goto e
	}
	if uint32(c) < uint32(ap) {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = int32(uint32(c) >> 5)
	ar = cb + aq&134217472 + aq&224
	dX = *(*int64)(unsafe.Add(a, uint32(ar)))
	dY = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	if dX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dY^-1) == 0 {
		goto e
	}
p:
	cc = *(*int32)(unsafe.Add(a, _consts[13]))
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(cc+int32(uint32(c)>>9)))) = uint8(cd)
e:
	fp = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = fp
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(br)
	if uint32(base.I32_wrap_i64(br)) < 3 {
		goto f
	}
	ce = 0
	as = *(*int32)(unsafe.Add(a, _consts[12]))
	if as == ce {
		goto f
	}
	if uint32(c) < uint32(as) {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, _consts[14]))
	at = int32(uint32(c) >> 5)
	au = cf + at&134217472 + at&224
	dZ = *(*int64)(unsafe.Add(a, uint32(au)))
	d0 = *(*int64)(unsafe.Add(a, uint32(au)+16))
	if dZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(d0^-1) == 0 {
		goto f
	}
q:
	cg = *(*int32)(unsafe.Add(a, _consts[13]))
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(c)>>9)))) = uint8(ch)
f:
	fq = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = fq
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(bs)
	if uint32(base.I32_wrap_i64(bs)) < 3 {
		goto g
	}
	ci = 0
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	if av == ci {
		goto g
	}
	if uint32(c) < uint32(av) {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, _consts[14]))
	aw = int32(uint32(c) >> 5)
	ax = cj + aw&134217472 + aw&224
	d1 = *(*int64)(unsafe.Add(a, uint32(ax)))
	d2 = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	if d1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(d2^-1) == 0 {
		goto g
	}
r:
	ck = *(*int32)(unsafe.Add(a, _consts[13]))
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(c)>>9)))) = uint8(cl)
g:
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d4
	Fn2675(m, b+624, b+464, 16, 1200680)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d6
	Fn2675(m, b+608, b+448, 328, 1200752)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ea
	Fn1269(m, b+640, b+432, b+416)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ec
	Fn2675(m, b+560, b+400, 67120, 1472840)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = fr
	bt = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bt
	ed = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eh
	Fn1729(m, b+560, b+384, b+368, b+352)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = af
	ei = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ei
	if 1 < uint64(af+-1) {
		goto s
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+624))
	bO = float64(0)
	ay = base.F64_gt(bN, bO) | base.F64_lt(bN, bO) ^ 1
t:
	if ay == 0 {
		goto b
	}
	el = int64(*(*uint32)(unsafe.Add(a, uint32(b)+648)))
	if el == 0 {
		goto b
	}
u:
	em = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = en
	Fn2675(m, b+560, b+320, 6280, 1200824)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bu
	eo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eo
	az = base.I32_wrap_i64(bu)
	if az != 33 {
		goto v
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eq
	q = b + 544
	cu = 0
	cv = m.G0
	d = cv - 48
	m.G0 = d
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	fs = *(*float64)(unsafe.Add(a, uint32(b+304)))
	K = aA + base.I32_trunc_sat_f64_u(fs)
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if cw == cu {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if cx != 0 {
		goto x
	}
w:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bv
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bv
c:
	bx = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bx
	er = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = er
	aB = base.I32_wrap_i64(bx)
	if aB == 33 {
		goto y
	}
	if aB != 6 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665131079630323712
k:
	m.G0 = d + 48
	eu = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ev
	cz = Fn2656(m, b+288, 7648, 8)
	a = m.M
	bQ = base.F64_convert_i32_s(cz)
A:
	if base.F64_eq(bQ, float64(0)) != 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ex
	Fn2675(m, b+560, b+272, 6288, 1200896)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	ey = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ey
	aC = base.I32_wrap_i64(by)
	if aC != 33 {
		goto B
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eA
	r = b + 528
	cB = 0
	cC = m.G0
	e = cC - 48
	m.G0 = e
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	fu = *(*float64)(unsafe.Add(a, uint32(b+256)))
	L = aD + base.I32_trunc_sat_f64_u(fu)
	cD = *(*int32)(unsafe.Add(a, uint32(L)))
	if cD == cB {
		goto C
	}
	cE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if cE != 0 {
		goto D
	}
C:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bz
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bz
d:
	bB = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bB
	eB = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eB
	aE = base.I32_wrap_i64(bB)
	if aE == 33 {
		goto E
	}
	if aE != 6 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665131079630323712
l:
	m.G0 = e + 48
	eE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eF
	cG = Fn2656(m, b+240, 7648, 8)
	a = m.M
	bS = base.F64_convert_i32_s(cG)
G:
	if base.F64_eq(bS, float64(0)) != 0 {
		goto b
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eH
	Fn2675(m, b+560, b+224, 6280, 1200968)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ag
	eI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eI
	fw = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = fw
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto h
	}
	cI = 0
	aF = *(*int32)(unsafe.Add(a, _consts[12]))
	if aF == cI {
		goto h
	}
	if uint32(c) < uint32(aF) {
		goto H
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[14]))
	aG = int32(uint32(c) >> 5)
	aH = cJ + aG&134217472 + aG&224
	eJ = *(*int64)(unsafe.Add(a, uint32(aH)))
	eK = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	if eJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eK^-1) == 0 {
		goto h
	}
H:
	cK = *(*int32)(unsafe.Add(a, _consts[13]))
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(c)>>9)))) = uint8(cL)
h:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eM
	Fn2675(m, b+560, b+208, 6288, 1201040)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ah
	eN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eN
	fx = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = fx
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto i
	}
	cN = 0
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	if aI == cN {
		goto i
	}
	if uint32(c) < uint32(aI) {
		goto I
	}
	cO = *(*int32)(unsafe.Add(a, _consts[14]))
	aJ = int32(uint32(c) >> 5)
	aK = cO + aJ&134217472 + aJ&224
	eO = *(*int64)(unsafe.Add(a, uint32(aK)))
	eP = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	if eO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eP^-1) == 0 {
		goto i
	}
I:
	cP = *(*int32)(unsafe.Add(a, _consts[13]))
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(cP+int32(uint32(c)>>9)))) = uint8(cQ)
i:
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eR
	cR = 0
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	aL = Fn2544(m, cR, 6)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = aL + cS
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aM))) = s + 196
	cT = 0
	aN = Fn2544(m, cT, 6)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = aN + cU
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aO))) = s + 197
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 6
	bT = base.F64_convert_i32_u(aN)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bT
	aP = b + 576
	cV = 3
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[3]))))
	N = aQ * 12
	y = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	cW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	if uint32(cW) <= uint32(y) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4]))) = y + aR
	cX = *(*int32)(unsafe.Add(a, _consts[6]))
	cY = 7
	*(*uint8)(unsafe.Add(a, uint32(cX+int32(uint32(y)>>4)))) = uint8(cY)
	z = y
K:
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_convert_i32_u(z)
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	A = c1 + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(cV)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(c0)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	aS = z + 16
	aT = 2147483647
	if uint32(aS) < uint32(aT) {
		goto L
	}
	aU = aT
M:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aU
	fy = *(*float64)(unsafe.Add(a, uint32(b)+576))
	l = k + base.I32_trunc_sat_f64_u(fy)
	c2 = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(c2)
	c3 = 1542
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(c3)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_convert_i32_u(aL)
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = bT
	c4 = 3
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(c4)
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	if aV != 0 {
		goto N
	}
	c5 = 0
	c6 = m.G0
	h = c6 - 32
	m.G0 = h
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[18])))
	O = Fn2635(m, t, t)
	a = m.M
	aW = t << 3
	if aW == c5 {
		goto O
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	c8 = *(*int32)(unsafe.Add(a, uint32(P+O)+4))
	base.MemoryCopy(m, P+c8, P+97576, aW)
O:
	if t < 1 {
		goto P
	}
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = 97576
	R = c9
	S = da
Q:
	bC = *(*int64)(unsafe.Add(a, uint32(S+Q)))
	if bC&-8796093022208 != -1618481116086272 {
		aX = S
		goto R
	}
	db = Fn2644(m, base.I32_wrap_i64(bC))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(db)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bD
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bD
	eS = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = eS
	Fn2641(m, O, R, h)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = dc
R:
	aY = R + 1
	if t != aY {
		Q = Q + 8
		R = aY
		S = aX
		goto Q
	}
P:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(O)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	eT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eV
	Fn1501(m, b+560, b+192, 1062728, b+176)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
S:
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e1
	Fn1268(m, b+560, b+160, b+144, b+128)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e5
	Fn2675(m, b+560, b+112, 6248, 1201256)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bF
	bU = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bU
	aZ = b + 560
	dg = 2
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[3]))))
	T = a0 * 12
	B = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	dh = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	if uint32(dh) <= uint32(B) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))) = B + a1
	di = *(*int32)(unsafe.Add(a, _consts[6]))
	dj = 7
	*(*uint8)(unsafe.Add(a, uint32(di+int32(uint32(B)>>4)))) = uint8(dj)
	C = B
U:
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_convert_i32_u(C)
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
	D = dm + C
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(dg)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(dl)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 65536
	a2 = C + 16
	a3 = 2147483647
	if uint32(a2) < uint32(a3) {
		goto V
	}
	a4 = a3
W:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a4
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e7
	fz = *(*float64)(unsafe.Add(a, uint32(b)+576))
	E = k + base.I32_trunc_sat_f64_u(fz)
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(bF)
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = bU
	dn = 1
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(dn)
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	if a5 != 0 {
		goto X
	}
	do = 0
	dp = m.G0
	i = dp - 32
	m.G0 = i
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[21])))
	U = Fn2635(m, u, u)
	a = m.M
	a6 = u << 3
	if a6 == do {
		goto Y
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	dr = *(*int32)(unsafe.Add(a, uint32(V+U)+4))
	base.MemoryCopy(m, V+dr, V+97616, a6)
Y:
	if u < 1 {
		goto Z
	}
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[1]))
	W = 97616
	X = ds
	Y = dt
aa:
	bG = *(*int64)(unsafe.Add(a, uint32(Y+W)))
	if bG&-8796093022208 != -1618481116086272 {
		a7 = Y
		goto ab
	}
	du = Fn2644(m, base.I32_wrap_i64(bG))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(du)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bH
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bH
	e8 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = e8
	Fn2641(m, U, X, i)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = dv
ab:
	a8 = X + 1
	if u != a8 {
		W = W + 8
		X = a8
		Y = a7
		goto aa
	}
Z:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(U)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fb
	Fn1501(m, b+560, b+96, 1062800, b+80)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
ac:
	fc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fh
	Fn1268(m, b+560, b+64, b+48, b+32)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = 0
	a9 = Fn2544(m, dy, 6)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = a9 + dz
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ba))) = s + 198
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 6
	bV = base.F64_convert_i32_u(a9)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bV
	dA = 0
	bb = Fn2544(m, dA, 6)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = bb + dB
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bc))) = s + 199
	dC = 0
	bd = Fn2544(m, dC, 6)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	be = bd + dD
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(be))) = s + 200
	bf = b + 592
	dE = 3
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[3]))))
	Z = bg * 12
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	if uint32(dF) <= uint32(F) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4]))) = F + bh
	dG = *(*int32)(unsafe.Add(a, _consts[6]))
	dH = 7
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(F)>>4)))) = uint8(dH)
	G = F
ae:
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bf))) = base.F64_convert_i32_u(G)
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	H = dK + G
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(dE)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(dJ)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 65536
	bi = G + 16
	bj = 2147483647
	if uint32(bi) < uint32(bj) {
		goto af
	}
	bk = bj
ag:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bk
	fA = *(*float64)(unsafe.Add(a, uint32(b)+592))
	n = k + base.I32_trunc_sat_f64_u(fA)
	dL = 6
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(dL)
	dM = 1542
	*(*uint16)(unsafe.Add(a, uint32(n)+17)) = uint16(dM)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = bV
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = base.F64_convert_i32_u(bb)
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = base.F64_convert_i32_u(bd)
	dN = 3
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(dN)
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	if bl != 0 {
		goto ah
	}
	dO = 0
	dP = m.G0
	j = dP - 32
	m.G0 = j
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[23])))
	aa = Fn2635(m, v, v)
	a = m.M
	bm = v << 3
	if bm == dO {
		goto ai
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	dR = *(*int32)(unsafe.Add(a, uint32(ab+aa)+4))
	base.MemoryCopy(m, ab+dR, ab+97656, bm)
ai:
	if v < 1 {
		goto aj
	}
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = 97656
	ad = dS
	ae = dT
ak:
	bJ = *(*int64)(unsafe.Add(a, uint32(ae+ac)))
	if bJ&-8796093022208 != -1618481116086272 {
		bn = ae
		goto al
	}
	dU = Fn2644(m, base.I32_wrap_i64(bJ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(dU)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bK
	fi = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = fi
	Fn2641(m, aa, ad, j)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = dV
al:
	bo = ad + 1
	if v != bo {
		ac = ac + 8
		ad = bo
		ae = bn
		goto ak
	}
aj:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(aa)
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	fj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = fl
	Fn1501(m, b+560, b+16, 1062872, b)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
am:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fn
an:
	m.G0 = b + 2704
	return
a:
	return
m:
	b3 = Fn2566(m, aj, 37)
	a = m.M
	c = b3
	goto n
b:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto an
s:
	if af != 0 {
		goto ao
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if cr != 0 {
		goto u
	}
	goto b
ao:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ek
	cs = Fn2550(m, b+336)
	a = m.M
	ay = base.B2i32(cs == 0)
	goto t
v:
	if az == 6 {
		goto ap
	}
	bP = float64(0)
aq:
	bQ = bP
	goto A
x:
	cy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	o = *(*int64)(unsafe.Add(a, uint32(aA+cy)))
	if o == 0 {
		bw = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bw
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bw
		goto c
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
		goto c
	}
	if o&4398046511104 != 0 {
		Fn2545(m, d+32, o)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665148671816368128
	goto k
y:
	es = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = es
	et = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = et
	Fn1237(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	ft = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ft))
	goto k
ap:
	bP = float64(1)
	goto aq
B:
	if aC == 6 {
		goto ar
	}
	bR = float64(0)
as:
	bS = bR
	goto G
D:
	cF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aD+cF)))
	if p == 0 {
		bA = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bA
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bA
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
		goto d
	}
	if p&4398046511104 != 0 {
		Fn2545(m, e+32, p)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
F:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665148671816368128
	goto l
E:
	eC = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eD
	Fn1237(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	fv = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fv))
	goto l
ar:
	bR = float64(1)
	goto as
J:
	cZ = Fn2566(m, aR, 7)
	a = m.M
	z = cZ
	goto K
L:
	aU = aS
	goto M
N:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aV)
	goto S
T:
	dk = Fn2566(m, a1, 7)
	a = m.M
	C = dk
	goto U
V:
	a4 = a2
	goto W
X:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(a5)
	goto ac
ad:
	dI = Fn2566(m, bh, 7)
	a = m.M
	G = dI
	goto ae
af:
	bk = bi
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bl)
	goto am
}
func Fn423(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, ay, az, aA, aB, aC, w, j, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, h, p, aQ, c, x, aR, y, q, aS, aT int32
	var aU, aV, aW, aX, aY, z, aZ, A, B, r, k, a0, a1, a2, a3, l int32
	var a4, a5, n, C, D, E, a6, a7, a8, F, a9, s, G, H, ba, I int32
	var bb, t, J, K, bc, bd, L, be, N, O, bf, bg, bh, bi, bj, bk int32
	var bl, P, bm, Q, R, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by int32
	var d, bz, bA, bB, bC, S, T, bD, bE, U, V, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, W, X, bO, bP, o, bQ, bR, bS, bT, bU, bV, Y int64
	var Z, g, aa, ab, ac, ad, bW, bX, bY, bZ, b0, b1, b2, b3, ae, af int64
	var ag, ah, u, ai, aj, ak, al, v, am, an, b4, b5, ao, b6, b7, b8 int64
	var b9, ap, ca, aq, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var ar, cy, as, at, au, cz, cA, e, cB, f, cC, cD, av, aw, cE, cF float64
	var cG, cH, i float64
	ax = m.G0
	b = ax - 4784
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+656)) < 131073 {
		goto h
	}
	Fn947(m, b+656)
	a = m.M
	az = m.ExcPending
	if az != 0 {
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
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bA
	Fn2675(m, b+2736, b+496, 96272, 1185344)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ar = float64(0)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+2744))
	if aB != 7 {
		i = ar
		goto b
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.I32_trunc_sat_f64_u(cy) != 0 {
		i = ar
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bC
	Fn2675(m, b+2736, b+480, 96328, 1185416)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	as = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = as
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	j = w + l1
	T = S & 4294967295
i:
	if T != 72 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(as))))
	au = base.F64_convert_i32_u(aD)
u:
	if base.F64_gt(au, float64(0)) != 0 {
		goto j
	}
	i = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 4784
	return
a:
	return
d:
	Fn2564(m, 42, 68208)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bK
	Fn2675(m, b+2736, b+416, 82216, 1185488)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = cz
	if 33030144 <= uint32(b+2736) {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aI-(b+2736)) < 131073 {
		goto k
	}
	Fn947(m, b+2736)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
k:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bN
	Fn799(m, b+2720, b+400)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	Fn817(m, b+624, l1, b+384)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aM != 7 {
		goto l
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(cA) != 0 {
		goto l
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bP
	Fn2675(m, b+2736, b+304, 82216, 1185560)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = e
	o = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bQ
	Fn2675(m, b+2736, b+288, 16, 1185632)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cB
	bS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bT
	Fn2675(m, b+2736, b+272, 68552, 1185704)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bV
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	f = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	h = b + 528
	p = b + 256
	aQ = m.G0
	c = aQ - 48
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if x == 6 {
		goto v
	}
	if x != 33 {
		goto w
	}
	aR = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = *(*float64)(unsafe.Add(a, uint32(p)))
	q = y + base.I32_trunc_sat_f64_u(cC)
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if aS == aR {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aT != 0 {
		goto y
	}
x:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Z
c:
	ab = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	Fn1170(m, h, c)
	a = m.M
m:
	m.G0 = c + 48
	ad = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(ad+-1) {
		goto z
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto n
	}
	goto d
A:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bI
	aF = Fn2669(m, b+448, b+432)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == -1 {
		goto j
	}
	i = float64(1)
	goto b
t:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	Fn1737(m, b+2736, b+464)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	U = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = at
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = V
	if U != V {
		goto A
	}
	au = at
	goto u
B:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	Fn2675(m, b+544, b+48, 112352, 1472336)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	Fn1740(m, b+2736, b+32, b+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto i
l:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cl
	Fn164(m, b+640, l1, b+368)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if br != 7 {
		goto C
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(cH) == 0 {
		goto D
	}
C:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cn
	Fn420(m, b+2736, l1, b+352)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
D:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bt == 0 {
		goto E
	}
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cr
	Fn1577(m, b+592, b+336, 96272, b+320, 1185992, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	i = float64(0)
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	cD = *(*float64)(unsafe.Add(a, uint32(p)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(cD))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[24]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(aX)>>4) & 1)
	goto m
w:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto m
y:
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(y+aU)))
	if g == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aa
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aa
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn2545(m, c+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
n:
	z = b + 576
	aZ = 4
	A = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[3]))))
	r = A * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(a0) <= uint32(k) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = k + B
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = 7
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(k)>>4)))) = uint8(a2)
	l = k
G:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(l)
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	n = a5 + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(aZ)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a4)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	C = l + 16
	D = 2147483647
	if uint32(C) < uint32(D) {
		goto H
	}
	E = D
I:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	bY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	Fn2675(m, b+560, b+224, 328, 1185776)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	Fn1276(m, b+2736, b+208, b+192)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ae = Y + -1
	if 3 < uint64(ae) {
		goto e
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto J
	}
	af = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(af) {
		goto K
	}
	ag = af
L:
	u = ag
o:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	ai = o + -1
	if 3 < uint64(ai) {
		goto f
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto M
	}
	aj = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aj) {
		goto N
	}
	ak = aj
O:
	v = ak
p:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	am = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	Fn1765(m, b+608, b+176, b+160, b+144, 2, b+512)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[26]))) = cE
	ao = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = uint8(ao)
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto g
	}
	bd = 0
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	if L == bd {
		goto g
	}
	if uint32(l1) < uint32(L) {
		goto P
	}
	be = *(*int32)(unsafe.Add(a, _consts[14]))
	N = int32(uint32(l1) >> 5)
	O = be + N&134217472 + N&224
	b6 = *(*int64)(unsafe.Add(a, uint32(O)))
	b7 = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if b6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b7^-1) == 0 {
		goto g
	}
P:
	bf = *(*int32)(unsafe.Add(a, _consts[13]))
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(l1)>>9)))) = uint8(bg)
g:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b9
	Fn2675(m, b+2736, b+128, 82232, 1185848)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cF
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	ca = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	Fn2675(m, b+2736, b+112, 68240, 1185920)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cG
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	cb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	Fn1729(m, b+2736, b+96, b+80, b+64)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = uint8(bk)
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[26]))) = 0
	bl = 0
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	if P == bl {
		goto q
	}
	if uint32(l1) < uint32(P) {
		goto Q
	}
	bm = *(*int32)(unsafe.Add(a, _consts[14]))
	Q = int32(uint32(l1) >> 5)
	R = bm + Q&134217472 + Q&224
	cg = *(*int64)(unsafe.Add(a, uint32(R)))
	ch = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if cg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ch^-1) == 0 {
		goto q
	}
Q:
	bn = *(*int32)(unsafe.Add(a, _consts[13]))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(l1)>>9)))) = uint8(bo)
q:
	if T != 72 {
		goto B
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cj
	Fn1179(m, b+2736, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto i
z:
	if ad == 0 {
		goto d
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bX
	aY = Fn2550(m, b+240)
	a = m.M
	if aY == 0 {
		goto d
	}
	goto n
F:
	a3 = Fn2566(m, B, 7)
	a = m.M
	l = a3
	goto G
H:
	E = C
	goto I
e:
	u = Y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto o
J:
	if base.F64_ge(f, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
R:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	H = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
S:
	u = base.I64_extend_i32_u(H) | -2212217395085312
	goto o
K:
	ag = 9221120237041090560
	goto L
r:
	a8 = 0
	F = Fn2544(m, a8, 4)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	s = F + a9
	ah = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(f, float64(0))
	if uint64(ah) < 4294967296 {
		goto T
	}
	G = 2
U:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = G
	H = F
	goto S
T:
	G = 1
	goto U
f:
	v = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto p
M:
	if base.F64_ge(e, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
V:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	K = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
W:
	v = base.I64_extend_i32_u(K) | -2212217395085312
	goto p
N:
	ak = 9221120237041090560
	goto O
s:
	ba = 0
	I = Fn2544(m, ba, 4)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	t = I + bb
	al = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(al) < 4294967296 {
		goto X
	}
	J = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = J
	K = I
	goto W
X:
	J = 1
	goto Y
E:
	Fn2564(m, 42, 67664)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aY, b, aZ, a0, a1, a2, a3, z, A, B, a4, a5, C, D, E, a6 int32
	var a7, F, G, H, a8, I, J, a9, K, ba, bb, L, N, O, bc, P int32
	var Q, bd, be, bf, R, S, T, U, V, bg, bh, W, X, Y, Z, aa int32
	var bi, ab, ac, bj, bk, bl, bm, bn int32
	var d, ad, bo, bp, bq, br, bs, bt, ae, bu, bv, bw, n, bx, by, af int64
	var ag, bz, bA, bB, bC, bD, bE, bF, ah, bG, bH, bI, ai, aj, bJ, bK int64
	var ak, bL, bM, bN, bO, bP, al, bQ, bR, bS, bT, bU, am, bV, bW, an int64
	var bX, bY, bZ, ao, ap, b0, b1, aq, b2, b3, b4, ar, b5, b6, b7, as int64
	var at, au, av, b8, b9, ca, cb, cc, cd, aw, ax, ay int64
	var ce, g, az, p, aA, h, aB, q, aC, c, i, aD, r, aE, cf, e float64
	var aF, s, aG, cg, aH, j, aI, t, aJ, ch, f, aK, u, aL, ci, k float64
	var aM, v, aN, aO, w, aP, aQ, o, aR, l, aS, x, aT, aU, y, aV float64
	var aW, aX float64
	_ = a4
	aY = m.G0
	b = aY - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aZ-(b+640)) < 131073 {
		goto e
	}
	Fn947(m, b+640)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
h:
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if ad != 7 {
		goto i
	}
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ce) == 0 {
		goto c
	}
i:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	Fn2675(m, b+608, b+400, 87704, 1363040)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bt
	Fn2675(m, b+544, b+384, 87904, 1363112)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ae
	bu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bu
	if ae == 1 {
		z = b + 608
		goto j
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	Fn1126(m, b+544, b+368)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	z = b + 544
j:
	g = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
l:
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a4 = base.B2i32(n == 1)
	if n == 1 {
		C = l2
		goto m
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = by
	Fn1126(m, b+528, b+352)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	C = b + 528
m:
	h = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
o:
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if n != 1 {
		goto p
	}
	if base.F64_eq(c, base.F64_convert_i32_s(E&B)) != 0 {
		goto q
	}
p:
	if ad == 0 {
		goto r
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af
	ag = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ag
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	Fn1267(m, b+592, b+224, b+208, 652843861)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if bB == 1 {
		F = b + 592
		goto s
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	Fn1126(m, b+528, b+192)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	F = b + 528
s:
	i = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
u:
	if n == 1 {
		e = c
		goto v
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	Fn1126(m, b+480, b+176)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = cf
v:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
x:
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(J | H)
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn1577(m, b+544, b+160, 87904, b+144, 1363184, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(b)+632)))
	if ai != 7 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	cg = *(*float64)(unsafe.Add(a, uint32(b)+624))
	K = base.I32_trunc_sat_f64_u(cg)
	if K != 0 {
		goto z
	}
	aH = float64(0)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aH
	if K != 0 {
		goto f
	}
d:
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aX = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av != 1 {
		goto B
	}
	if au != 1 {
		goto b
	}
	if base.F64_eq(aW, aX) != 0 {
		goto c
	}
b:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cd
	Fn2675(m, b+544, b, 4488, 1363472)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		aw = *(*int64)(unsafe.Add(a, uint32(b)+552))
		*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
		ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
		*(*int64)(unsafe.Add(a, uint32(b)+608)) = ax
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aw
		*(*int64)(unsafe.Add(a, uint32(l1))) = ax
		goto h
	}
a:
	return
c:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	m.G0 = b + 2688
	return
C:
	Fn2564(m, 42, 67664)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2564(m, 42, 67664)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2564(m, 42, 67664)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto E
	}
	az = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), az)), g)
	if base.F64_lt(p, float64(0)) != 0 {
		goto F
	}
	aA = p
G:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
E:
	B = A
	goto l
F:
	aA = base.F64_add(p, az)
	goto G
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		D = 0
		goto H
	}
	aB = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aB)), h)
	if base.F64_lt(q, float64(0)) != 0 {
		goto I
	}
	aC = q
J:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
H:
	E = D
	goto o
I:
	aC = base.F64_add(q, aB)
	goto J
q:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(b)+632)))
	if am != 7 {
		goto g
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(ci) != 0 {
		goto g
	}
	o = float64(0)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = o
	aR = float64(0)
	if base.F64_gt(o, aR)|base.F64_lt(o, aR) != 1 {
		goto d
	}
	if am == 0 {
		goto C
	}
	ao = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	Fn1267(m, b+544, b+304, b+288, 652843861)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aq
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b2
	if aq == 1 {
		W = b + 560
		goto L
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b4
	Fn1126(m, b+528, b+272)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	W = b + 528
L:
	l = *(*float64)(unsafe.Add(a, uint32(W)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
N:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
P:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(aa | Y)
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	Fn1577(m, b+544, b+256, 87904, b+240, 1363400, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	goto d
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		G = 0
		goto Q
	}
	aD = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aD)), i)
	if base.F64_lt(r, float64(0)) != 0 {
		goto R
	}
	aE = r
S:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
Q:
	H = G
	goto u
R:
	aE = base.F64_add(r, aD)
	goto S
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		I = 0
		goto T
	}
	aF = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aF)), e)
	if base.F64_lt(s, float64(0)) != 0 {
		goto U
	}
	aG = s
V:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
T:
	J = I
	goto x
U:
	aG = base.F64_add(s, aF)
	goto V
f:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	ak = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn1267(m, b+560, b+128, b+112, 652843861)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if bL == 1 {
		L = b + 560
		goto W
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	Fn1126(m, b+544, b+96)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	L = b + 544
W:
	j = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
Y:
	if n == 1 {
		f = c
		goto Z
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	Fn1126(m, b+528, b+80)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+528))
	f = ch
Z:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(Q | O)
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	bS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	Fn1577(m, b+576, b+64, 87904, b+48, 1363256, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bU
	goto d
y:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4607182418800017408
	if ai == 0 {
		goto D
	}
	goto f
z:
	aH = float64(1)
	goto A
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		N = 0
		goto ac
	}
	aI = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aI)), j)
	if base.F64_lt(t, float64(0)) != 0 {
		goto ad
	}
	aJ = t
ae:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
ac:
	O = N
	goto Y
ad:
	aJ = base.F64_add(t, aI)
	goto ae
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		P = 0
		goto af
	}
	aK = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aK)), f)
	if base.F64_lt(u, float64(0)) != 0 {
		goto ag
	}
	aL = u
ah:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
af:
	Q = P
	goto ab
ag:
	aL = base.F64_add(u, aK)
	goto ah
g:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bW
	Fn2675(m, b+544, b+336, 87904, 1363328)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = an
	bX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bX
	if an == 1 {
		R = b + 592
		goto ai
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bZ
	Fn1126(m, b+544, b+320)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	R = b + 544
ai:
	k = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ak:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
am:
	if base.F64_ne(c, base.F64_convert_i32_s(V&T)) != 0 {
		goto an
	}
	aQ = float64(0)
ao:
	o = aQ
	goto K
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		S = 0
		goto ap
	}
	aM = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aM)), k)
	if base.F64_lt(v, float64(0)) != 0 {
		goto aq
	}
	aN = v
ar:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
ap:
	T = S
	goto ak
aq:
	aN = base.F64_add(v, aM)
	goto ar
al:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		U = 0
		goto as
	}
	aO = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aO)), c)
	if base.F64_lt(w, float64(0)) != 0 {
		goto at
	}
	aP = w
au:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
as:
	V = U
	goto am
at:
	aP = base.F64_add(w, aO)
	goto au
an:
	aQ = float64(1)
	goto ao
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		X = 0
		goto av
	}
	aS = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aS)), l)
	if base.F64_lt(x, float64(0)) != 0 {
		goto aw
	}
	aT = x
ax:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
av:
	Y = X
	goto N
aw:
	aT = base.F64_add(x, aS)
	goto ax
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		Z = 0
		goto ay
	}
	aU = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aU)), c)
	if base.F64_lt(y, float64(0)) != 0 {
		goto az
	}
	aV = y
aA:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
ay:
	aa = Z
	goto P
az:
	aV = base.F64_add(y, aU)
	goto aA
B:
	ab = base.I32_wrap_i64(au)
	ac = base.I32_wrap_i64(av)
	if ac&-129 != 67 {
		goto aB
	}
	if ab&-129 == 67 {
		goto aC
	}
aB:
	if ac != ab {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aW) != base.I32_trunc_sat_f64_u(aX) {
		goto b
	}
	goto c
aC:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	bj = Fn2657(m, b+32, b+16)
	a = m.M
	if bj != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn545(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, o, p, ae, af, ag, ah, ai, aj, q, r, ak, al, s, g int32
	var h, e, t, am, an, u, ao, v, ap, w, x, y, f, aq, d, ar int32
	var as, at, z, au, av, aw, ax, A, ay, az, aA, B, aB, aC, aD, aE int32
	var C, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, D, E, i, F, G, a0, j, a1, a2, a3 int32
	var c, a4, a5, a6, a7, a8, a9, H, I, ba, bb, J, K, L, N, bc int64
	var bd, O, P, be, bf, Q, R, bg, bh, S, T, bi, bj, bk, bl, k int64
	var bm, U, V, bn, bo, bp, bq, l, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, n, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, W int64
	var cc, X, Y, Z, aa, ab, ac float64
	_, _, _, _, _ = aj, al, am, aP, a2
	ad = m.G0
	b = ad - 2928
	m.G0 = b
	o = -1
	p = 0
n:
	if o == 1 {
		y = p
		goto e
	}
	if 33030144 <= uint32(b+880) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+880)) < 131073 {
		goto f
	}
	Fn947(m, b+880)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a5
	Fn2675(m, b+848, b+504, 68552, 1237688)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	Fn2675(m, b+688, b+488, 87856, 1237760)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = H
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	Fn2675(m, b+672, b+472, 87736, 1237832)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = 0
	q = *(*int32)(unsafe.Add(a, _consts[28]))
	r = q + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = r
	J = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
	if q < ak {
		v = r
		goto g
	}
	al = 0
	s = *(*int32)(unsafe.Add(a, _consts[28]))
	g = *(*int32)(unsafe.Add(a, _consts[29]))
	if s <= g {
		t = g
		goto o
	}
	h = g
p:
	if h != 0 {
		goto q
	}
	e = 8
r:
	if e < s {
		h = e
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = e
	t = e
o:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[30]))
	u = Fn943(m, an, t*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[30])) = u
	if u != 0 {
		goto s
	}
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2928
	return
a:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = a3 + -1
	goto i
t:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cb
	goto a
b:
	aZ = int32(m.ExcTag)
	b9 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aZ == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
e:
	if y != 0 {
		goto w
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if f|128 != 195 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+864))
	d = aq + base.I32_trunc_sat_f64_u(cc)
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ar + -3 {
	case 0:
		goto x
	default:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 5:
		goto A
	}
g:
	ap = *(*int32)(unsafe.Add(a, _consts[30]))
	w = ap + v*164 + -164
	x = b + 524
	if x == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	y = 0
	goto e
s:
	ao = *(*int32)(unsafe.Add(a, _consts[28]))
	v = ao
	goto g
q:
	e = h << 1
	goto r
B:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bX
	Fn2675(m, b+784, b+280, 97544, 1238264)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	bY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bY
	if 1 < uint64(n+-1) {
		goto C
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto j
	}
	goto a
w:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aQ + -1
	bK = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bP
	Fn2675(m, b+800, b+456, 4488, 1238480)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bV
	Fn774(m, b+528, l1, b+440, b+424, b+408)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto i
k:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bF
	Fn2675(m, b+768, b+328, 88128, 1238120)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if aM != 0 {
		goto D
	}
	Fn2564(m, 42, 67664)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto h
E:
	if l == 0 {
		goto d
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	aK = Fn2550(m, b+344)
	a = m.M
	if aK == 0 {
		goto d
	}
	goto k
l:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	Fn2675(m, b+784, b+40, 89440, 1237976)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	Fn1740(m, b+560, b+24, b+8)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto a
F:
	if k == 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	aH = Fn2550(m, b+56)
	a = m.M
	if aH == 0 {
		goto a
	}
	goto l
x:
	if f != 195 {
		goto G
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = aD
H:
	if C != 105 {
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	V = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	bn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	aF = Fn2657(m, b+392, b+376)
	a = m.M
	if aF == 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	Fn2675(m, b+544, b+360, 88128, 1238048)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = l
	br = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = br
	if 1 < uint64(l+-1) {
		goto E
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto k
	}
	goto d
c:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	Fn2675(m, b+576, b+72, 92240, 1237904)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = k
	bm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bm
	if 1 < uint64(k+-1) {
		goto F
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto l
	}
	goto a
A:
	if f != 195 {
		goto I
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = az
J:
	if B != 116 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	T = 4681138869419114496
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	bi = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	aB = Fn2657(m, b+200, b+184)
	a = m.M
	if aB == 0 {
		goto a
	}
	goto c
y:
	if f != 195 {
		goto K
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = aw
L:
	if A != 105 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	R = 4674239433954820096
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	bg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	ay = Fn2657(m, b+168, b+152)
	a = m.M
	if ay != 0 {
		goto c
	}
	goto a
z:
	if f != 195 {
		goto M
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = as
N:
	switch z&65535 + -98 {
	case 0:
		goto O
	default:
		goto a
	case 17:
		goto P
	}
M:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	z = at
	goto N
P:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	P = 4680873887116820480
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	be = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	av = Fn2657(m, b+136, b+120)
	a = m.M
	if av != 0 {
		goto c
	}
	goto a
O:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	N = 4680430234175012864
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = N
	bc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	au = Fn2657(m, b+104, b+88)
	a = m.M
	if au != 0 {
		goto c
	}
	goto a
K:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = ax
	goto L
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = aA
	goto J
G:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = aE
	goto H
D:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	Fn1577(m, b+752, b+312, 88128, b+296, 1238192, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
j:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b4
	Fn2675(m, b+736, b+248, 97544, 1238336)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aW != 0 {
		goto Q
	}
	Fn2564(m, 42, 67664)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	goto h
C:
	if n == 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b0
	aU = Fn2550(m, b+264)
	a = m.M
	if aU == 0 {
		goto a
	}
	goto j
Q:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	Fn1577(m, b+720, b+232, 99200, b+216, 1238408, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto t
u:
	D = int32(b9)
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	F = b + 524
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if G == 0 {
		goto m
	}
	if F == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a0 == F {
		goto R
	}
	j = 0
S:
	if j != 0 {
		goto T
	}
	Fn21(m, i, E)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	o = j
	p = E
	goto n
m:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	j = G
	goto S
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a3, b, a4, a5, a6, v, E, n, F, a7, a8, a9, ba, bb, bc, bd int32
	var be, w, bf, bg, x, bh, bi, G, H, I, y, o, bj, bk, bl, k int32
	var p, J, bm, K, bn, z, L, N, bo, bp, O, P, bq, Q, br, A int32
	var R, S, bs, T, bt, bu, bv, U, V, W, B, q, bw, bx, by, l int32
	var r, X, bz, Y, bA, C, Z, aa, bB, bC, ab, bD, bE, bF int32
	var h, bG, bH, ac, bI, bJ, bK, bL, ad, ae, af, bM, bN, ag, ah, ai int64
	var aj, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, ak, al, am int64
	var an, ao, ap, b0, b1, b2, b3, b4, b5, aq, ar, b6, b7, as, b8, b9 int64
	var at, ca, cb, au, av, cc, cd, ce, cf, cg, ch, aw, ax, ay, az, aA int64
	var aB, aC, s, aD, ci, cj, aE, aF, aG, aH, aI, t, aJ, i, aK, aL int64
	var aM, ck, aN, aO, c, cl, cm, aP, aQ, aR, aS, aT, aU, aV, u, aW int64
	var j, aX, aY, aZ, cn, d, co, cp, cq, cr int64
	var D, a0, a1, a2, cs, ct, e, f, g float64
	a3 = m.G0
	b = a3 - 3248
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a4-(b+1184)) < 131073 {
		goto i
	}
	Fn947(m, b+1184)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
i:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	Fn2675(m, b+1168, b+688, 68344, 1128968)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	E = v + l1
	D = *(*float64)(unsafe.Add(a, uint32(E)+2504))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2512)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = D
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if ac != 1 {
		goto r
	}
	if n != 1 {
		goto b
	}
	if base.F64_eq(a0, D) != 0 {
		goto c
	}
b:
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ad
	ae = 4678329617210146816
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ad
	Fn1553(m, b+928, b+480)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(af+-1) {
		goto s
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto j
	}
k:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bV
	Fn1740(m, b+1152, b+384, b+368)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
t:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bX
	bc = Fn2656(m, b+352, 68776, 15)
	a = m.M
	if bc == 0 {
		goto u
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bZ
	Fn1532(m, b+3232, b+336)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = al
	am = 4679465962477453312
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	Fn1051(m, b+1136, b+320, b+304)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if w < 6 {
		goto d
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cs) == 0) != 0 {
		goto d
	}
	if w|128 == 195 {
		goto d
	}
	ao = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	Fn1255(m, b+3232, b+288, b+272)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b3
v:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aq
	ar = 4679464313210011648
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b7
	Fn1296(m, b+1104, b+256, b+240)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if x < 6 {
		goto e
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ct) == 0) != 0 {
		goto e
	}
	if x|128 == 195 {
		goto e
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = as
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b9
	at = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	Fn1255(m, b+1088, b+224, b+208)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
w:
	au = 4679466512233267200
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = av
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	Fn1296(m, b+3232, b+192, b+176)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cf
x:
	G = 72
	H = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[3]))))
	y = H * 12
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	bj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if uint32(bj) <= uint32(o) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = o + I
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(o)>>4)))) = uint8(G)
	k = o
z:
	p = v + k
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	aw = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aw
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	J = b + 160
	e = *(*float64)(unsafe.Add(a, uint32(J)))
	ay = *(*int64)(unsafe.Add(a, uint32(J)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto f
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto A
	}
	aA = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aA) {
		goto B
	}
	aB = aA
C:
	s = aB
l:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	O = bp + k
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	if s == 0 {
		goto D
	}
	aD = s
E:
	*(*int64)(unsafe.Add(a, uint32(O+bo)+16)) = aD
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	P = b + 144
	f = *(*float64)(unsafe.Add(a, uint32(P)))
	aE = *(*int64)(unsafe.Add(a, uint32(P)+8))
	aF = aE + -1
	if 3 < uint64(aF) {
		goto g
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	aG = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aG) {
		goto G
	}
	aH = aG
H:
	t = aH
m:
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	T = bs + k
	*(*int32)(unsafe.Add(a, uint32(T))) = 2
	if t == 0 {
		goto I
	}
	aJ = t
J:
	*(*int64)(unsafe.Add(a, uint32(T+8)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	aK = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(k)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	ck = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	Fn841(m, b+3232, b+128, b+112, b+96, b+80)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aO
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn1109(m, b+752, b+64, b+48, b+32, b+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	Fn2562(m, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	U = 72
	V = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[3]))))
	B = V * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if uint32(bw) <= uint32(q) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4]))) = q + W
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(q)>>4)))) = uint8(U)
	l = q
L:
	r = v + l
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	aP = 4647829164655640576
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aP
	X = b + 640
	g = *(*float64)(unsafe.Add(a, uint32(X)))
	aR = *(*int64)(unsafe.Add(a, uint32(X)+8))
	aS = aR + -1
	if 3 < uint64(aS) {
		goto h
	}
	switch base.I32_wrap_i64(aS) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto M
	}
	aT = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aT) {
		goto N
	}
	aU = aT
O:
	u = aU
n:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = bC + l
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	if u == 0 {
		goto P
	}
	aW = u
Q:
	*(*int64)(unsafe.Add(a, uint32(ab+bB)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = j
	aX = 4647829164655640576
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = j
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(l)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cn
	Fn841(m, b+1136, b+624, b+608, b+592, b+576)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	co = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cp
	Fn1109(m, b+992, b+560, b+544, b+528, b+512)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cr
	Fn2562(m, b+496)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	F = base.I32_wrap_i64(ac)
	if F&-129 != 67 {
		goto R
	}
	if n&127 == 67 {
		goto S
	}
R:
	if F != n {
		goto b
	}
	if base.I32_trunc_sat_f64_u(a0) != base.I32_trunc_sat_f64_u(D) {
		goto b
	}
	goto c
S:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bL
	a7 = Fn2657(m, b+672, b+656)
	a = m.M
	if a7 != 0 {
		goto c
	}
	goto b
j:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	Fn2675(m, b+1120, b+448, 67144, 1129040)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aj
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	Fn1729(m, b+1152, b+432, b+416, b+400)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto t
s:
	if af == 0 {
		goto k
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	a8 = Fn2550(m, b+464)
	a = m.M
	if a8 == 0 {
		goto k
	}
	goto j
u:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ch
	goto x
d:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b5
	goto v
e:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cb
	goto w
y:
	bl = Fn2566(m, I, G)
	a = m.M
	k = bl
	goto z
f:
	s = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto l
A:
	if base.F64_ge(e, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
T:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
U:
	s = base.I64_extend_i32_u(N) | -2212217395085312
	goto l
B:
	aB = 9221120237041090560
	goto C
o:
	bm = 0
	K = Fn2544(m, bm, 4)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	z = K + bn
	aC = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(e, float64(0))
	if uint64(aC) < 4294967296 {
		goto V
	}
	L = 2
W:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = L
	N = K
	goto U
V:
	L = 1
	goto W
D:
	aD = -2243003720663040
	goto E
g:
	t = aE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
F:
	if base.F64_ge(f, float64(0)) == 0 {
		goto X
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
X:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	S = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
Y:
	t = base.I64_extend_i32_u(S) | -2212217395085312
	goto m
G:
	aH = 9221120237041090560
	goto H
p:
	bq = 0
	Q = Fn2544(m, bq, 4)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	A = Q + br
	aI = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(f, float64(0))
	if uint64(aI) < 4294967296 {
		goto Z
	}
	R = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = R
	S = Q
	goto Y
Z:
	R = 1
	goto aa
I:
	aJ = -2243003720663040
	goto J
K:
	by = Fn2566(m, W, U)
	a = m.M
	l = by
	goto L
h:
	u = aR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
M:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto h
	}
ab:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	aa = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ac:
	u = base.I64_extend_i32_u(aa) | -2212217395085312
	goto n
N:
	aU = 9221120237041090560
	goto O
q:
	bz = 0
	Y = Fn2544(m, bz, 4)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	C = Y + bA
	aV = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(g, float64(0))
	if uint64(aV) < 4294967296 {
		goto ad
	}
	Z = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Z
	aa = Y
	goto ac
ad:
	Z = 1
	goto ae
P:
	aW = -2243003720663040
	goto Q
}
func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aE, b, aF, aG, aH, aI, aJ, aK, aL, aM, aN, O, P, j, aO, Q int32
	var aP, aQ, s, aR, aS, t, aT, u, R, aU, aV, aW, aX, S, aY, T int32
	var U, v, k, aZ, a0, a1, a2, l, a3, a4, n, V, W, X, e, a5 int32
	var Y, a6, a7, f, a8, h, w, Z, x, a9, ba, bb, y, z, A, bc int32
	var bd, aa, ab, be, bf, bg, B, ac, bh, bi, bj, bk, ad, bl, ae, af int32
	var C, o, bm, bn, bo, bp, p, bq, br, q, ag, ah, ai, d, bs, aj int32
	var bt, bu, g, bv, i, D, ak, E, bw, bx, by, F, G, H, bz, bA int32
	var al, am, bB, bC, bD int32
	var c, bE, an, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, I, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, ao, b3, b4, b5 int64
	var ap, b6, b7, b8, b9, ca, cb, cc, cd, ce, aq, ar, as, cf, at, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, au, cv int64
	var cw, cx, cy, cz, cA, cB, cC, cD, J, av, aw, cE, ax, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, ay int64
	var az, aA, cS, aB, aC, r, cT, K, cU, L, cV, cW, aD, cX, cY, cZ float64
	var N, c0 float64
	aE = m.G0
	b = aE - 4832
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aF-(b+720)) < 131073 {
		goto c
	}
	Fn947(m, b+720)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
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
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bE&4294967167 != 67 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(an+-1) {
		goto g
	}
	az = *(*float64)(unsafe.Add(a, uint32(l5)))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto d
	}
b:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bD == 0 {
		goto h
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
i:
	m.G0 = b + 4832
	return
a:
	return
d:
	bH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bI
	Fn2675(m, b+2784, b+496, 71688, 1090952)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if bJ&4294967167 != 67 {
		goto b
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	Fn2675(m, b+2784, b+480, 71688, 1091024)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bM
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cS
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bO
	Fn2675(m, b+2784, b+464, 71616, 1091096)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	I = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = aB
	if 33030144 <= uint32(b+2784) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aL-(b+2784)) < 131073 {
		goto e
	}
	Fn947(m, b+2784)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
e:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bQ
	aN = Fn2656(m, b+448, 71696, 4)
	a = m.M
	if aN == 0 {
		goto j
	}
	j = 195
	r = float64(0)
f:
	bT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bU
	Fn2675(m, b+2784, b+416, 71704, 1091168)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Q = 0
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if bV&4294967167 != 67 {
		K = float64(0)
		s = Q
		goto k
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	Fn2675(m, b+688, b+400, 71704, 1091240)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+696)))
	cT = *(*float64)(unsafe.Add(a, uint32(b)+688))
	K = cT
	s = aQ
k:
	bY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	Fn2675(m, b+2784, b+384, 71720, 1091312)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if b0&4294967167 != 67 {
		L = float64(0)
		t = Q
		goto l
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b2
	Fn2675(m, b+2784, b+368, 71720, 1091384)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ao
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b3
	cU = *(*float64)(unsafe.Add(a, uint32(b)+688))
	L = cU
	t = base.I32_wrap_i64(ao)
l:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b5
	aT = Fn2656(m, b+352, 71744, 5)
	a = m.M
	if aT == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	R = u + l1
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(R)+112)))
	cV = *(*float64)(unsafe.Add(a, uint32(R)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	Fn2675(m, b+672, b+336, 71200, 1091456)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	Fn2675(m, b+640, b+320, 67960, 1091528)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	Fn2675(m, b+608, b+304, 71760, 1091600)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if cb&4294967167 == 67 {
		goto n
	}
	aq = 0
	aD = float64(0)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aD
	S = b + 576
	aY = 3
	T = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[3]))))
	v = T * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	if uint32(aZ) <= uint32(k) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4]))) = k + U
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	a1 = 7
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(k)>>4)))) = uint8(a1)
	l = k
q:
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_convert_i32_u(l)
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	n = a4 + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(aY)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a3)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	V = l + 16
	W = 2147483647
	if uint32(V) < uint32(W) {
		goto r
	}
	X = W
s:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	cX = *(*float64)(unsafe.Add(a, uint32(b)+576))
	e = u + base.I32_trunc_sat_f64_u(cX)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = L
	a5 = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(a5)
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	if Y != 0 {
		goto t
	}
	a6 = 0
	a7 = m.G0
	f = a7 - 32
	m.G0 = f
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[35])))
	w = Fn2635(m, h, h)
	a = m.M
	Z = h << 3
	if Z == a6 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = *(*int32)(unsafe.Add(a, uint32(x+w)+4))
	base.MemoryCopy(m, x+a9, x+71792, Z)
u:
	if h < 1 {
		goto v
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	y = 71792
	z = ba
	A = bb
w:
	ar = *(*int64)(unsafe.Add(a, uint32(A+y)))
	if ar&-8796093022208 != -1618481116086272 {
		aa = A
		goto x
	}
	bc = Fn2644(m, base.I32_wrap_i64(ar))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bc)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = as
	cf = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cf
	Fn2641(m, w, z, f)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = bd
x:
	ab = z + 1
	if h != ab {
		y = y + 8
		z = ab
		A = aa
		goto w
	}
v:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(w)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	cg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	Fn1501(m, b+2784, b+272, 1054520, b+256)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
y:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	cr = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	Fn2502(m, b+2784, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
g:
	if an == 0 {
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	aH = Fn2550(m, b+512)
	a = m.M
	if aH == 0 {
		goto b
	}
	goto d
j:
	if I&4294967167 != 67 {
		j = 0
		r = float64(0)
		goto f
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bS
	O = Fn2656(m, b+432, 71632, 15)
	a = m.M
	if O != 0 {
		goto z
	}
	P = -61
A:
	if O != 0 {
		goto B
	}
	aC = float64(0)
C:
	j = P
	r = aC
	goto f
z:
	P = base.I32_wrap_i64(I)
	goto A
B:
	aC = aB
	goto C
m:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cu
	bg = Fn2656(m, b+160, 71816, 6)
	a = m.M
	if bg == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l1)
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = B + l1
	au = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+112)))
	cY = *(*float64)(unsafe.Add(a, uint32(ac)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	cv = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	Fn2675(m, b+656, b+144, 71200, 1091744)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	Fn2675(m, b+624, b+128, 71096, 1091816)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	Fn2675(m, b+2784, b+112, 71832, 1091888)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if cA&4294967167 == 67 {
		goto D
	}
	J = 0
	N = float64(0)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = N
	ad = b + 560
	bl = 4
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[3]))))
	C = ae * 12
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	bm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	if uint32(bm) <= uint32(o) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = o + af
	bn = *(*int32)(unsafe.Add(a, _consts[6]))
	bo = 7
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(o)>>4)))) = uint8(bo)
	p = o
G:
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_convert_i32_u(p)
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	q = br + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(bl)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bq)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	ag = p + 16
	ah = 2147483647
	if uint32(ag) < uint32(ah) {
		goto H
	}
	ai = ah
I:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ai
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = B + base.I32_trunc_sat_f64_u(c0)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = L
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = N
	bs = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bs)
	aj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36])))
	if aj != 0 {
		goto J
	}
	bt = 0
	bu = m.G0
	g = bu - 32
	m.G0 = g
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[37])))
	D = Fn2635(m, i, i)
	a = m.M
	ak = i << 3
	if ak == bt {
		goto K
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+bw, E+71864, ak)
K:
	if i < 1 {
		goto L
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	F = 71864
	G = bx
	H = by
M:
	av = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if av&-8796093022208 != -1618481116086272 {
		al = H
		goto N
	}
	bz = Fn2644(m, base.I32_wrap_i64(av))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bz)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aw
	cE = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = cE
	Fn2641(m, D, G, g)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	al = bA
N:
	am = G + 1
	if i != am {
		F = F + 8
		G = am
		H = al
		goto M
	}
L:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(D)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	cF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	Fn1501(m, b+2784, b+80, 1054592, b+64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
O:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l4)))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	Fn1736(m, b+2784, b+48, b+32, b+16, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
n:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cd
	Fn2675(m, b+592, b+288, 71760, 1091672)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+600))
	cW = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aq = ce
	aD = cW
	goto o
p:
	a2 = Fn2566(m, U, 7)
	a = m.M
	l = a2
	goto q
r:
	X = V
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(Y)
	goto y
D:
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	Fn2675(m, b+576, b+96, 71832, 1091960)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+576))
	J = cD
	N = cZ
	goto E
F:
	bp = Fn2566(m, af, 7)
	a = m.M
	p = bp
	goto G
H:
	ai = ag
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aj)
	goto O
h:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto i
}
func Fn612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var az, b, aA, aB, n, h, aC, aD, c, z, o, aE, aF, aG, A, aH int32
	var aI, aJ, aK, aL, aM, aN, B, C, p, aO, q, D, aP, aQ, aR, aS int32
	var aT, E, aU, aV, aW, F, aX, G, aY, aZ, H, a0, a1, a2, I, a3 int32
	var J, a4, a5, K, a6, a7, a8, L, a9, N, ba, bb, O, bc, bd, be int32
	var P, Q, bf, R, S, r, j, bg, bh, bi, bj, k, bk, bl, l, T int32
	var U, V, d, bm, W, bn, bo, f, bp, i, s, X, t, bq, br, bs int32
	var u, v, w, bt, bu, Y, Z, bv, bw, bx int32
	var e, by, aa, bz, bA, ab, g, ac, ad, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, x, bO, bP, bQ, bR, ae, bS, af, ag, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, ah, ai, cB, aj, cC int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, ak int64
	var cR, cS, al, cT, cU, am, an, y, cV, cW, ao, ap, cX, aq, cY, ar float64
	var as, cZ, at, c0, au, av, c1, aw, c2, ax, c3, ay, c4 float64
	az = m.G0
	b = az - 4768
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+656)) < 131073 {
		goto d
	}
	Fn947(m, b+656)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if by&4294967167 != 67 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	n = base.I32_wrap_i64(aa)
	if n != 33 {
		goto h
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bA
	h = b + 544
	aC = 0
	aD = m.G0
	c = aD - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	cR = *(*float64)(unsafe.Add(a, uint32(b+496)))
	o = z + base.I32_trunc_sat_f64_u(cR)
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if aE == aC {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aF != 0 {
		goto j
	}
i:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab
c:
	ad = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	bB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bB
	A = base.I32_wrap_i64(ad)
	if A == 33 {
		goto k
	}
	if A != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
e:
	m.G0 = c + 48
	bE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bF
	aH = Fn2656(m, b+480, 7664, 6)
	a = m.M
	al = base.F64_convert_i32_s(aH)
m:
	if base.F64_eq(al, float64(0)) != 0 {
		goto b
	}
	if aa&4294967295 != 7 {
		goto n
	}
	cT = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cT) == 0 {
		goto b
	}
n:
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bH
	Fn2675(m, b+2720, b+464, 71688, 1093184)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if bI&4294967167 != 67 {
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bK
	Fn2675(m, b+2720, b+448, 71688, 1093256)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bL
	cU = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cU
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bN
	Fn2675(m, b+2720, b+432, 71616, 1093328)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = am
	if 33030144 <= uint32(b+2720) {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aL-(b+2720)) < 131073 {
		goto f
	}
	Fn947(m, b+2720)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
f:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	aN = Fn2656(m, b+416, 71696, 4)
	a = m.M
	if aN == 0 {
		goto o
	}
	p = 195
	y = float64(0)
g:
	aO = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	D = q + l1
	cV = *(*float64)(unsafe.Add(a, uint32(D)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cV
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(D)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	bS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	Fn2675(m, b+608, b+384, 71200, 1093400)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	Fn2675(m, b+592, b+368, 71080, 1093472)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bY
	Fn2675(m, b+528, b+352, 71704, 1093544)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bZ&4294967167 != 67 {
		E = 0
		ao = float64(0)
		goto p
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b1
	Fn2675(m, b+528, b+336, 71704, 1093616)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	cW = *(*float64)(unsafe.Add(a, uint32(b)+528))
	E = aT
	ao = cW
p:
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b3
	Fn2675(m, b+528, b+320, 71832, 1093688)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ap = float64(0)
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if b4&4294967167 != 67 {
		F = aO
		aq = ap
		goto q
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b6
	Fn2675(m, b+528, b+304, 71832, 1093760)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	cX = *(*float64)(unsafe.Add(a, uint32(b)+528))
	F = aW
	aq = cX
q:
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	Fn2675(m, b+528, b+288, 68552, 1093832)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	G = 0
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if b9&4294967167 != 67 {
		ar = ap
		H = G
		goto r
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cb
	Fn2675(m, b+528, b+272, 68552, 1093904)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	cY = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ar = cY
	H = aZ
r:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cd
	Fn2675(m, b+528, b+256, 71720, 1093976)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	as = float64(0)
	ce = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if ce&4294967167 != 67 {
		I = G
		at = as
		goto s
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cg
	Fn2675(m, b+528, b+240, 71720, 1094048)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	I = a2
	at = cZ
s:
	ch = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ci
	Fn2675(m, b+528, b+224, 71984, 1094120)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	J = 0
	cj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if cj&4294967167 != 67 {
		au = as
		K = J
		goto t
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cl
	Fn2675(m, b+528, b+208, 71984, 1094192)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	au = c0
	K = a5
t:
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cn
	Fn2675(m, b+528, b+192, 72008, 1094264)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	av = float64(0)
	co = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if co&4294967167 != 67 {
		L = J
		aw = av
		goto u
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	Fn2675(m, b+528, b+176, 72008, 1094336)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	L = a8
	aw = c1
u:
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cs
	Fn2675(m, b+528, b+160, 72024, 1094408)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	N = 0
	ct = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if ct&4294967167 != 67 {
		ax = av
		O = N
		goto v
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cv
	Fn2675(m, b+528, b+144, 72024, 1094480)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ax = c2
	O = bb
v:
	cw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	Fn2675(m, b+528, b+128, 72040, 1094552)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if cy&4294967167 != 67 {
		P = N
		ay = float64(0)
		goto w
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cA
	Fn2675(m, b+528, b+112, 72040, 1094624)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	P = be
	ay = c3
w:
	Q = b + 560
	bf = 16
	R = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	r = R * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(bg) <= uint32(j) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = j + S
	bh = *(*int32)(unsafe.Add(a, _consts[6]))
	bi = 7
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(j)>>4)))) = uint8(bi)
	k = j
y:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_convert_i32_u(k)
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	l = bl + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(bf)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bk)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	T = k + 16
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto z
	}
	V = U
A:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = q + base.I32_trunc_sat_f64_u(c4)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ao
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = y
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aq
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = ar
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = at
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = au
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = aw
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = ax
	*(*float64)(unsafe.Add(a, uint32(d)+96)) = ay
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(P)
	bm = 9
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bm)
	W = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	if W != 0 {
		goto B
	}
	bn = 0
	bo = m.G0
	f = bo - 32
	m.G0 = f
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[40])))
	s = Fn2635(m, i, i)
	a = m.M
	X = i << 3
	if X == bn {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*int32)(unsafe.Add(a, uint32(t+s)+4))
	base.MemoryCopy(m, t+bq, t+72072, X)
C:
	if i < 1 {
		goto D
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	u = 72072
	v = br
	w = bs
E:
	ah = *(*int64)(unsafe.Add(a, uint32(w+u)))
	if ah&-8796093022208 != -1618481116086272 {
		Y = w
		goto F
	}
	bt = Fn2644(m, base.I32_wrap_i64(ah))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bt)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ai
	cB = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cB
	Fn2641(m, s, v, f)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = bu
F:
	Z = v + 1
	if i != Z {
		u = u + 8
		v = Z
		w = Y
		goto E
	}
D:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(s)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	cC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	Fn1501(m, b+528, b+96, 1054736, b+80)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
G:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = cO
	Fn2502(m, b+528, b+64, b+48, b+32, b+16, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
b:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bx == 0 {
		goto H
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cQ
I:
	m.G0 = b + 4768
	return
a:
	return
h:
	al = base.F64_convert_i32_u(base.B2i32(2 < uint32(n&-5)) & base.B2i32(n&-129 != 67))
	goto m
j:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(z+aG)))
	if g == 0 {
		ac = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn2545(m, c+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto e
k:
	bC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bD
	Fn1237(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	cS = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cS))
	goto e
o:
	if x&4294967167 != 67 {
		p = 0
		y = float64(0)
		goto g
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bR
	B = Fn2656(m, b+400, 71632, 15)
	a = m.M
	if B != 0 {
		goto J
	}
	C = -61
K:
	if B != 0 {
		goto L
	}
	an = float64(0)
M:
	p = C
	y = an
	goto g
J:
	C = base.I32_wrap_i64(x)
	goto K
L:
	an = am
	goto M
x:
	bj = Fn2566(m, S, 7)
	a = m.M
	k = bj
	goto y
z:
	V = T
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(W)
	goto G
H:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto I
}
func Fn620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var at, b, au, av, aw, c, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, r, s, aK, t, u, v, aL, aM, aN, aO, w, x, y int32
	var aP, z, A, B, aQ, aR, aS, aT, aU, C, D, E, aV, F, G, H int32
	var aW, aX int32
	var aY, I, aZ, a0, a1, a2, J, a3, a4, a5, a6, a7, a8, K, a9, ba int64
	var bb, bc, L, bd, be, bf, bg, bh, bi, N, bj, bk, bl, bm, O, bn int64
	var bo, bp, bq, br, bs, P, bt, bu, bv, bw, Q, bx, by, bz, bA, bB int64
	var R, bC, bD, j, bE, bF, S, T, bG, bH, bI, bJ, bK, bL, bM, U int64
	var bN, bO, bP, bQ, bR, V, W, X, bS, bT, bU, bV, bW, bX, bY, Y int64
	var bZ, b0, b1, Z int64
	var b2, b3, aa, b4, b5, ab, b6, b7, ac, b8, b9, ad, ae, ca, d, af float64
	var k, ag, e, ah, l, ai, aj, f, ak, n, al, g, am, o, an, ao float64
	var h, ap, p, aq, i, ar, q, as float64
	at = m.G0
	b = at - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(au-(b+656)) < 131073 {
		goto b
	}
	Fn947(m, b+656)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	c = aw + l1
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aY
	b2 = *(*float64)(unsafe.Add(a, uint32(c)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b2
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b3
	if I != 1 {
		goto c
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a0
d:
	aa = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1680)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+1672)) = base.F64_add(aa, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aa
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	Fn1732(m, b+592, b+464, b+448, b+432)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a8
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b4
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b5
	if K != 1 {
		goto e
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ba
f:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1680)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+1672)) = base.F64_add(ab, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ab
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	Fn1732(m, b+592, b+400, b+384, b+368)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bi
	b6 = *(*float64)(unsafe.Add(a, uint32(c)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b6
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = N
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b7
	if N != 1 {
		goto g
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bk
h:
	ac = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1680)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(c)+1672)) = base.F64_add(ac, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ac
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = br
	Fn1732(m, b+592, b+336, b+320, b+304)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bs
	b8 = *(*float64)(unsafe.Add(a, uint32(c)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b8
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	b9 = *(*float64)(unsafe.Add(a, uint32(c)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b9
	if P != 1 {
		goto i
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bu
j:
	ad = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1680)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(c)+1672)) = base.F64_add(ad, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ad
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	bx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bB
	Fn1732(m, b+592, b+272, b+256, b+240)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1696)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	ae = *(*float64)(unsafe.Add(a, uint32(c)+1688))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ae
	if R == 1 {
		d = ae
		goto k
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bD
	Fn1126(m, b+592, b+224)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+592))
	d = ca
k:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
m:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if j == 1 {
		t = l5
		goto n
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bF
	Fn1126(m, b+576, b+208)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	t = b + 576
n:
	e = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
p:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	aj = base.F64_convert_i32_s(v | s)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aj
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1696)) = uint8(aL)
	*(*float64)(unsafe.Add(a, uint32(c)+1688)) = aj
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aM == 0 {
		goto q
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	T = 4680778229605203968
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	Fn1267(m, b+640, b+192, b+176, -1595575382)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if bI == 1 {
		w = b + 640
		goto r
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	Fn1126(m, b+576, b+160)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	w = b + 576
r:
	f = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
t:
	if j == 1 {
		z = l5
		goto u
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	Fn1126(m, b+528, b+144)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = b + 528
u:
	g = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
w:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_s(B | y)
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn1577(m, b+592, b+128, 87920, b+112, 1136672, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	Fn2675(m, b+592, b+96, 87704, 1136744)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+592))
	V = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(l2))) = ao
	switch base.I32_wrap_i64(V) {
	case 0:
		goto x
	default:
	case 7:
		goto y
	}
z:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	X = 4680778229605203968
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn1267(m, b+624, b+80, b+64, -1595575382)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bU == 1 {
		C = b + 624
		goto A
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	Fn1126(m, b+576, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	C = b + 576
A:
	h = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
C:
	if j == 1 {
		F = l5
		goto D
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	Fn1126(m, b+528, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	F = b + 528
D:
	i = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
F:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(H | E)
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1577(m, b+592, b+16, 87920, b, 1136816, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
G:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 2704
	return
a:
	return
c:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	Fn1114(m, b+608, b+480)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
e:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	Fn1114(m, b+592, b+416)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
g:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	Fn1114(m, b+592, b+352)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto h
i:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	Fn1114(m, b+592, b+288)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto j
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		r = 0
		goto H
	}
	af = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), af)), d)
	if base.F64_lt(k, float64(0)) != 0 {
		goto I
	}
	ag = k
J:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
H:
	s = r
	goto m
I:
	ag = base.F64_add(k, af)
	goto J
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		u = 0
		goto K
	}
	ah = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ah)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto L
	}
	ai = l
M:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
K:
	v = u
	goto p
L:
	ai = base.F64_add(l, ah)
	goto M
q:
	Fn2564(m, 42, 67664)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		x = 0
		goto N
	}
	ak = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ak)), f)
	if base.F64_lt(n, float64(0)) != 0 {
		goto O
	}
	al = n
P:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(al))
N:
	y = x
	goto t
O:
	al = base.F64_add(n, ak)
	goto P
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto Q
	}
	am = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), am)), g)
	if base.F64_lt(o, float64(0)) != 0 {
		goto R
	}
	an = o
S:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
Q:
	B = A
	goto w
R:
	an = base.F64_add(o, am)
	goto S
y:
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto G
	}
	goto z
x:
	Fn2564(m, 42, 67664)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		D = 0
		goto T
	}
	ap = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ap)), h)
	if base.F64_lt(p, float64(0)) != 0 {
		goto U
	}
	aq = p
V:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
T:
	E = D
	goto C
U:
	aq = base.F64_add(p, ap)
	goto V
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		G = 0
		goto W
	}
	ar = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ar)), i)
	if base.F64_lt(q, float64(0)) != 0 {
		goto X
	}
	as = q
Y:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(as))
W:
	H = G
	goto F
X:
	as = base.F64_add(q, ar)
	goto Y
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bj, b, bk, bl, bm, bn, W, bo, X, Y, F, u, bp, bq, br, bs int32
	var v, bt, bu, w, Z, aa, ab, h, i, bv, bw, ac, bx, by, j, bz int32
	var q, G, ad, H, bA, bB, bC, I, J, K, bD, bE, ae, af, bF, ag int32
	var n, bG, bH, bI, bJ, L, ah, k, ai, N, bK, bL, bM, aj, bN, bO int32
	var bP, bQ, bR, bS, bT, ak, al, am, O, x, bU, bV, bW, r, y, an int32
	var bX, ao, bY, P, ap, aq, bZ, b0, ar, as, at, au, av, Q, z, b1 int32
	var b2, b3, o, p, aw, b4, ax, b5, R, ay, az, b6, b7, aA, aB, b8 int32
	var aC, b9, S, aD, aE, ca, aF, cb, cc, cd, ce, cf int32
	var c, aG, cg, ch, s, ci, aH, aI, cj, aJ, ck, cl, cm, cn, co, aK int64
	var cp, cq, aL, cr, cs, ct, cu, cv, l, cw, T, aM, cx, cy, U, cz int64
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, aN, cR, cS, cT, cU, aO, cV, cW, aP, aQ, aR, aS, aT, A, aU int64
	var aV, cX, cY, aW, aX, aY, aZ, a0, B, a1, cZ, c0, a2, a3, a4, a5 int64
	var a6, C, a7, a8, D, a9, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var E, ba, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, bb int64
	var bc, bd, t, do, dp, be, d, bf, dq, bg, dr, bh, ds, V, bi, dt float64
	var e, f, g float64
	bj = m.G0
	b = bj - 2800
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bk-(b+720)) < 131073 {
		goto i
	}
	Fn947(m, b+720)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aG+-1) {
		goto v
	}
	bc = *(*float64)(unsafe.Add(a, uint32(l4)))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto j
	}
b:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cf == 0 {
		goto w
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dn
x:
	m.G0 = b + 2800
	return
a:
	return
j:
	Fn743(m, b+2784, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	t = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = t
	do = *(*float64)(unsafe.Add(a, uint32(l4)))
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	W = b + 688
	bo = 3
	X = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[3]))))
	F = X * 12
	u = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	bp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	if uint32(bp) <= uint32(u) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4]))) = u + Y
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	br = 7
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(u)>>4)))) = uint8(br)
	v = u
z:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(v)
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	w = bu + v
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(bo)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bt)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = 65536
	Z = v + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto A
	}
	ab = aa
B:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ab
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*float64)(unsafe.Add(a, uint32(b)+688))
	i = h + base.I32_trunc_sat_f64_u(dp)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(ci)
	bv = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = do
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = t
	bw = 3
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bw)
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	if ac != 0 {
		goto C
	}
	bx = 0
	by = m.G0
	j = by - 32
	m.G0 = j
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[42])))
	G = Fn2635(m, q, q)
	a = m.M
	ad = q << 3
	if ad == bx {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = *(*int32)(unsafe.Add(a, uint32(H+G)+4))
	base.MemoryCopy(m, H+bA, H+105256, ad)
D:
	if q < 1 {
		goto E
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	I = 105256
	J = bB
	K = bC
F:
	aH = *(*int64)(unsafe.Add(a, uint32(K+I)))
	if aH&-8796093022208 != -1618481116086272 {
		ae = K
		goto G
	}
	bD = Fn2644(m, base.I32_wrap_i64(aH))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(bD)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aI
	cj = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = cj
	Fn2641(m, G, J, j)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = bE
G:
	af = J + 1
	if q != af {
		I = I + 8
		J = af
		K = ae
		goto F
	}
E:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(G)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	ck = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cm
	Fn1501(m, b+2784, b+464, 1068128, b+448)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
H:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l4))) = co
	be = float64(0)
	ag = base.B2i32(s == 1) & base.F64_eq(t, be)
	n = h + l1
	d = be
I:
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aK
	bf = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bf
	if aK != 72 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	bG = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bf))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(bG)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = d
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aL
	cr = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if cr != aL {
		goto L
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if (base.F64_lt(d, dq)^-1|ag)&1 == 0 {
		goto k
	}
d:
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aO
	dt = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = dt
	if aO != 72 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = d
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	al = 72
	am = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[3]))))
	O = ak * 12
	x = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	if uint32(bU) <= uint32(x) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4]))) = x + am
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(x)>>4)))) = uint8(al)
	r = x
O:
	y = h + r
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cW
	an = b + 128
	e = *(*float64)(unsafe.Add(a, uint32(an)))
	aP = *(*int64)(unsafe.Add(a, uint32(an)+8))
	aQ = aP + -1
	if 3 < uint64(aQ) {
		goto e
	}
	switch base.I32_wrap_i64(aQ) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto P
	}
	aR = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aR) {
		goto Q
	}
	aS = aR
R:
	A = aS
l:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = b0 + r
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	if A == 0 {
		goto S
	}
	aU = A
T:
	*(*int64)(unsafe.Add(a, uint32(ar+bZ)+16)) = aU
	as = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	at = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	au = 72
	av = int32(*(*uint16)(unsafe.Add(a, uint32(at<<(uint(as)%32))+uint32(_consts[3]))))
	Q = at * 12
	z = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	if uint32(b1) <= uint32(z) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))) = z + av
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b2+int32(uint32(z)>>4)))) = uint8(au)
	o = z
V:
	p = h + o
	aV = 3
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	cX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cY
	aw = b + 112
	f = *(*float64)(unsafe.Add(a, uint32(aw)))
	aW = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	aX = aW + -1
	if uint64(aV) < uint64(aX) {
		goto f
	}
	switch base.I32_wrap_i64(aX) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto W
	}
	aY = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aY) {
		goto X
	}
	aZ = aY
Y:
	B = aZ
m:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = b7 + o
	*(*int32)(unsafe.Add(a, uint32(aA))) = 1
	if B == 0 {
		goto Z
	}
	a1 = B
aa:
	*(*int64)(unsafe.Add(a, uint32(aA+b6)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = -2243003720663040
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	aB = b + 96
	g = *(*float64)(unsafe.Add(a, uint32(aB)))
	a2 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	a3 = a2 + -1
	if 3 < uint64(a3) {
		goto g
	}
	switch base.I32_wrap_i64(a3) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ab
	}
	a4 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a4) {
		goto ac
	}
	a5 = a4
ad:
	C = a5
n:
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = ca + o
	*(*int32)(unsafe.Add(a, uint32(aF))) = 3
	if C == 0 {
		goto ae
	}
	a7 = C
af:
	*(*int64)(unsafe.Add(a, uint32(aF+16)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(p))) = 3
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(r)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	Fn1182(m, b+2784, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c8
ag:
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dl
	Fn818(m, b+2784, l1, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
v:
	if aG == 0 {
		goto b
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ch
	bm = Fn2550(m, b+480)
	a = m.M
	if bm == 0 {
		goto b
	}
	goto j
y:
	bs = Fn2566(m, Y, 7)
	a = m.M
	v = bs
	goto z
A:
	ab = Z
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ac)
	goto H
J:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	Fn1737(m, b+672, b+432)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto K
k:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = d
	bg = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bg
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(L)
	if L != 72 {
		goto ah
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto o
	}
	k = base.I32_trunc_sat_f64_u(d)
ai:
	if 2147483646 < uint32(k) {
		goto p
	}
	if base.F64_ne(d, base.F64_convert_i32_u(k)) != 0 {
		goto p
	}
	ai = base.I32_trunc_sat_f64_u(bg)
	N = h + ai
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(bK) <= uint32(k) {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(bL) <= uint32(k) {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	l = *(*int64)(unsafe.Add(a, uint32(h+bM+k<<3)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto aj
	}
	U = 1
	V = base.F64_reinterpret_i64(l)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = V
h:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cQ
	Fn2675(m, b+2784, b+272, 96904, 1306880)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = s
	if s != 1 {
		goto r
	}
	if aN != 1 {
		goto r
	}
	if base.F64_lt(t, bi) == 0 {
		goto d
	}
ak:
	d = base.F64_add(d, float64(1))
	goto I
L:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cv
	bI = Fn2669(m, b+416, b+400)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if (base.B2i32(bI != -1)|ag)&1 != 0 {
		goto d
	}
	goto k
ah:
	if L&127 != 67 {
		goto al
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cG
	Fn1071(m, b+2784, b+352, b+336)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cI
	goto h
o:
	if base.F64_gt(d, float64(0)) != 0 {
		goto am
	}
	ah = 0
an:
	k = ah
	goto ai
am:
	ah = -1
	goto an
p:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cC
	Fn1730(m, b+624, b+320, b+304)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto h
c:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ai)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	cx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cx
	Fn1555(m, b+2784, b+288, k)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	ds = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	U = cy
	V = ds
	goto q
aj:
	if l&4398046511104 == 0 {
		goto ao
	}
	aj = b + 2784
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	dr = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	T = cw
	bh = dr
ap:
	if base.I32_wrap_i64(T) != 0 {
		U = T
		V = bh
		goto q
	}
	goto c
ao:
	T = int64(uint64(l)>>43) & 255
	bh = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto ap
al:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cM
	Fn1730(m, b+2784, b+384, b+368)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cO
	goto h
r:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cU
	bS = Fn2669(m, b+256, b+240)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != -1 {
		goto d
	}
	goto ak
M:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = da
	Fn2675(m, b+608, b+224, 112368, 1479104)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = d
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	db = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dh
	Fn2502(m, b+2784, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dj
	goto ag
N:
	bW = Fn2566(m, am, al)
	a = m.M
	r = bW
	goto O
e:
	A = aP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto l
P:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
aq:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	aq = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ar:
	A = base.I64_extend_i32_u(aq) | -2212217395085312
	goto l
Q:
	aS = 9221120237041090560
	goto R
s:
	bX = 0
	ao = Fn2544(m, bX, 4)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	P = ao + bY
	aT = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(P))) = base.F64_lt(e, float64(0))
	if uint64(aT) < 4294967296 {
		goto as
	}
	ap = 2
at:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ap
	aq = ao
	goto ar
as:
	ap = 1
	goto at
S:
	aU = -2243003720663040
	goto T
U:
	b3 = Fn2566(m, av, au)
	a = m.M
	o = b3
	goto V
f:
	B = aW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
W:
	if base.F64_ge(f, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
au:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	az = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
av:
	B = base.I64_extend_i32_u(az) | -2212217395085312
	goto m
X:
	aZ = 9221120237041090560
	goto Y
t:
	b4 = 0
	ax = Fn2544(m, b4, 4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	R = ax + b5
	a0 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(R))) = base.F64_lt(f, float64(0))
	if uint64(a0) < 4294967296 {
		goto aw
	}
	ay = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ay
	az = ax
	goto av
aw:
	ay = 1
	goto ax
Z:
	a1 = -2243003720663040
	goto aa
g:
	C = a2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
ab:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
ay:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	aE = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
az:
	C = base.I64_extend_i32_u(aE) | -2212217395085312
	goto n
ac:
	a5 = 9221120237041090560
	goto ad
u:
	b8 = 0
	aC = Fn2544(m, b8, 4)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = aC + b9
	a6 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(S))) = base.F64_lt(g, float64(0))
	if uint64(a6) < 4294967296 {
		goto aA
	}
	aD = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aD
	aE = aC
	goto az
aA:
	aD = 1
	goto aB
ae:
	a7 = -2243003720663040
	goto af
w:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	goto x
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bL, b, bM, bN, O, bO, bP, bQ, f, ar, as, P, r, bR, bS, bT int32
	var bU, k, bV, at, s, au, av, t, bW, bX, bY, Q, aw, bZ, b0, b1 int32
	var ax, b2, ay, az, R, u, b3, b4, b5, b6, v, b7, b8, w, aA, aB int32
	var aC, g, b9, aD, ca, cb, h, cc, l, S, aE, T, cd, ce, cf, U int32
	var V, W, cg, ch, aF, aG, ci, aH, aI, X, x, cj, ck, cl, n, y int32
	var aJ, cm, aK, cn, Y, aL, aM, co, cp, aN, cq, cr, aO, cs, ct, aP int32
	var cu, aQ, aR, Z, z, cv, cw, cx, cy, A, cz, cA, B, aS, aT, aU int32
	var i, cB, aV, cC, cD, j, cE, o, aa, aW, ab, cF, cG, cH, ac, ad int32
	var ae, cI, cJ, aX, aY, cK, cL, cM, cN, aZ, a0, af, C, cO, cP, cQ int32
	var p, D, a1, cR, a2, cS, ag, a3, a4, cT, cU, a5, cV, cW, cX, a6 int32
	var a7, ah, E, cY, cZ, c0, c1, q, c2, a8, F, a9 int32
	var c, ba, bb, c3, c4, c5, c6, bc, c7, c8, bd, be, G, c9, da, db int64
	var dc, bf, dd, de, df, ai, bg, aj, dg, dh, di, dj, ak, bh, bi, dk int64
	var bj, dl, dm, dn, do, dp, dq, dr, bk, bl, bm, bn, bo, H, bp, bq int64
	var ds, dt, du, dv, dw, dx, dy, I, dz, br, bs, dA, bt, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, bu, bv, bw, bx int64
	var by, J, bz, bA, dQ, dR, dS, dT, dU, dV, dW, dX, dY, bB, dZ, d0 int64
	var d1, d2, d3, al, bC, am int64
	var d4, bD, K, an, ao, bE, bF, L, bG, N, bH, ap, bI, bJ, d5, d float64
	var bK, d6, e, d7, aq float64
	_ = bW
	bL = m.G0
	b = bL - 4752
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bM-(b+624)) < 131073 {
		goto f
	}
	Fn947(m, b+624)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 6 {
		goto b
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(O == 7)&base.B2i32(base.I32_trunc_sat_f64_u(d4) == 0) != 0 {
		goto b
	}
	if O|128 == 195 {
		goto b
	}
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ba
	bb = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bb
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	Fn1255(m, b+592, b+400, b+384)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
q:
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bc
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c8
	bd = 4681219133767942144
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bc
	Fn1296(m, b+608, b+368, b+352)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[3]))))
	P = ar * 12
	r = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	bR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	if uint32(bR) <= uint32(r) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = r + as
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	bT = 72
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(r)>>4)))) = uint8(bT)
	k = r
s:
	bV = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	s = at + k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 4
	au = k + 16
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	base.MemoryFill(m, at+au, int32(0), int32(32))
	av = f + k
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(k)
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if be != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(bD) == 0 {
		goto g
	}
t:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	bW = base.B2i32(33030144 <= uint32(b+2704))
	K = bD
	G = be
h:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dc
	Fn2675(m, b+2704, b+336, 87736, 1172312)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bf
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dd
	an = *(*float64)(unsafe.Add(a, uint32(b)+592))
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = df
	Fn2675(m, b+2704, b+320, 87664, 1172384)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ai
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	Q = base.B2i32(ai != 1)
	ao = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aw = Q | base.F64_ne(ao, float64(5))
	bE = base.F64_convert_i32_u(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bE
	if aw != 1 {
		L = bE
		goto u
	}
	bF = base.F64_convert_i32_u(Q | base.F64_ne(ao, float64(26)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bF
	L = bF
u:
	aj = bf & 4294967295
	bG = float64(0)
	if base.F64_gt(L, bG)|base.F64_lt(L, bG) != 0 {
		goto v
	}
	N = L
w:
	bH = float64(0)
	if base.F64_gt(N, bH)|base.F64_lt(N, bH) != 0 {
		ap = N
		goto x
	}
	ap = base.F64_convert_i32_u(base.B2i32(aj == 7) & base.B2i32(base.I32_trunc_sat_f64_u(an) == 0))
x:
	bI = float64(0)
	if base.F64_gt(ap, bI)|base.F64_lt(ap, bI) != 0 {
		goto c
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dj
	Fn479(m, b+560, l1, b+304, b+288)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if ak == 0 {
		goto i
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if ak != 7 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto i
	}
y:
	if 33030144 <= uint32(b+2704) {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b0-(b+2704)) < 131073 {
		goto j
	}
	Fn947(m, b+2704)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
j:
	ax = b + 448
	b2 = 3
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[3]))))
	R = ay * 12
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	if uint32(b3) <= uint32(u) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = u + az
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	b5 = 7
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(u)>>4)))) = uint8(b5)
	v = u
A:
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_convert_i32_u(v)
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	w = b8 + v
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(b2)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(b7)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = 65536
	aA = v + 16
	aB = 2147483647
	if uint32(aA) < uint32(aB) {
		goto B
	}
	aC = aB
C:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aC
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	g = f + base.I32_trunc_sat_f64_u(d5)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = bJ
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = an
	b9 = 3
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(b9)
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	if aD != 0 {
		goto D
	}
	ca = 0
	cb = m.G0
	h = cb - 32
	m.G0 = h
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[46])))
	S = Fn2635(m, l, l)
	a = m.M
	aE = l << 3
	if aE == ca {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	cd = *(*int32)(unsafe.Add(a, uint32(T+S)+4))
	base.MemoryCopy(m, T+cd, T+94592, aE)
E:
	if l < 1 {
		goto F
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	U = 94592
	V = ce
	W = cf
G:
	bh = *(*int64)(unsafe.Add(a, uint32(W+U)))
	if bh&-8796093022208 != -1618481116086272 {
		aF = W
		goto H
	}
	cg = Fn2644(m, base.I32_wrap_i64(bh))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(cg)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bi
	dk = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = dk
	Fn2641(m, S, V, h)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = ch
H:
	aG = V + 1
	if l != aG {
		U = U + 8
		V = aG
		W = aF
		goto G
	}
F:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(S)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	dl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dn
	Fn1501(m, b+2672, b+272, 1060352, b+256)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
I:
	do = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dp
	aH = 72
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[3]))))
	X = t * 12
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	cj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	if uint32(cj) <= uint32(x) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4]))) = x + aI
	ck = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(x)>>4)))) = uint8(aH)
	n = x
K:
	y = f + n
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	dq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dr
	aJ = b + 240
	d = *(*float64)(unsafe.Add(a, uint32(aJ)))
	bk = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	bl = bk + -1
	if 3 < uint64(bl) {
		goto d
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto L
	}
	bm = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(bm) {
		goto M
	}
	bn = bm
N:
	H = bn
k:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = cp + n
	*(*int32)(unsafe.Add(a, uint32(aN))) = 1
	if H == 0 {
		goto O
	}
	bp = H
P:
	*(*int64)(unsafe.Add(a, uint32(aN+co)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(n)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	ds = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = du
	Fn1184(m, b+528, b+224, b+208)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
i:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dy
	Fn479(m, b+2704, l1, b+192, b+176)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dz
	if I != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = 0
c:
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dY
	Fn2675(m, b+2704, b+16, 87664, 1172528)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bB
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dZ
	if bB != 1 {
		goto l
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(d7, float64(3)) != 0 {
		goto l
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d1
R:
	m.G0 = b + 4752
	return
a:
	return
b:
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c6
	goto q
r:
	bU = Fn2566(m, as, 72)
	a = m.M
	k = bU
	goto s
g:
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[3]))))
	ah = a6 * 12
	E = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	cY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5])))
	if uint32(cY) <= uint32(E) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4]))) = E + a7
	cZ = *(*int32)(unsafe.Add(a, _consts[6]))
	c0 = 72
	*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(E)>>4)))) = uint8(c0)
	q = E
T:
	c2 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	F = a8 + q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c2
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	a9 = q + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	base.MemoryFill(m, a8+a9, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	*(*int32)(unsafe.Add(a, uint32(f+q))) = 0
	goto R
v:
	N = base.F64_convert_i32_u(Q | base.F64_ne(ao, float64(27)))
	goto w
z:
	b6 = Fn2566(m, az, 7)
	a = m.M
	v = b6
	goto A
B:
	aC = aA
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aD)
	goto I
J:
	cl = Fn2566(m, aI, aH)
	a = m.M
	n = cl
	goto K
d:
	H = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
L:
	if base.F64_ge(d, float64(0)) == 0 {
		goto U
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
U:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	aM = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
V:
	H = base.I64_extend_i32_u(aM) | -2212217395085312
	goto k
M:
	bn = 9221120237041090560
	goto N
m:
	cm = 0
	aK = Fn2544(m, cm, 4)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = aK + cn
	bo = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(d, float64(0))
	if uint64(bo) < 4294967296 {
		goto W
	}
	aL = 2
X:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aL
	aM = aK
	goto V
W:
	aL = 1
	goto X
O:
	bp = -2243003720663040
	goto P
Q:
	bK = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	aO = base.B2i32(I != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bK) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(aO)
	if aO != 1 {
		goto c
	}
	if 33030144 <= uint32(b+2704) {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cs-(b+2704)) < 131073 {
		goto n
	}
	Fn947(m, b+2704)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
n:
	aP = b + 448
	cu = 3
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[3]))))
	Z = aQ * 12
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	if uint32(cv) <= uint32(z) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4]))) = z + aR
	cw = *(*int32)(unsafe.Add(a, _consts[6]))
	cx = 7
	*(*uint8)(unsafe.Add(a, uint32(cw+int32(uint32(z)>>4)))) = uint8(cx)
	A = z
Z:
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_convert_i32_u(A)
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	B = cA + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(cu)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(cz)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	aS = A + 16
	aT = 2147483647
	if uint32(aS) < uint32(aT) {
		goto aa
	}
	aU = aT
ab:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aU
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	i = f + base.I32_trunc_sat_f64_u(d6)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = bK
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = an
	cB = 3
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cB)
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	if aV != 0 {
		goto ac
	}
	cC = 0
	cD = m.G0
	j = cD - 32
	m.G0 = j
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[46])))
	aa = Fn2635(m, o, o)
	a = m.M
	aW = o << 3
	if aW == cC {
		goto ad
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	cF = *(*int32)(unsafe.Add(a, uint32(ab+aa)+4))
	base.MemoryCopy(m, ab+cF, ab+94592, aW)
ad:
	if o < 1 {
		goto ae
	}
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = 94592
	ad = cG
	ae = cH
af:
	br = *(*int64)(unsafe.Add(a, uint32(ae+ac)))
	if br&-8796093022208 != -1618481116086272 {
		aX = ae
		goto ag
	}
	cI = Fn2644(m, base.I32_wrap_i64(br))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(cI)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bs
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bs
	dA = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = dA
	Fn2641(m, aa, ad, j)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = cJ
ag:
	aY = ad + 1
	if o != aY {
		ac = ac + 8
		ad = aY
		ae = aX
		goto af
	}
ae:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(aa)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	dB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	Fn1501(m, b+2672, b+160, 1060352, b+144)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
ah:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dF
	cL = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if cL == 0 {
		goto ai
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dH
	Fn2675(m, b+496, b+128, 68616, 1172456)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	Fn1729(m, b+512, b+112, b+96, b+80)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
aj:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dW
	goto c
Y:
	cy = Fn2566(m, aR, 7)
	a = m.M
	A = cy
	goto Z
aa:
	aU = aS
	goto ab
ac:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aV)
	goto ah
ai:
	aZ = 72
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[3]))))
	af = t * 12
	C = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	cO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	if uint32(cO) <= uint32(C) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4]))) = C + a0
	cP = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cP+int32(uint32(C)>>4)))) = uint8(aZ)
	p = C
al:
	D = f + p
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	dO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	a1 = b + 64
	e = *(*float64)(unsafe.Add(a, uint32(a1)))
	bu = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	bv = bu + -1
	if 3 < uint64(bv) {
		goto e
	}
	switch base.I32_wrap_i64(bv) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto am
	}
	bw = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bw) {
		goto an
	}
	bx = bw
ao:
	J = bx
o:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = cU + p
	*(*int32)(unsafe.Add(a, uint32(a5))) = 1
	if J == 0 {
		goto ap
	}
	bz = J
aq:
	*(*int64)(unsafe.Add(a, uint32(a5+cT)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(p)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	Fn1264(m, b+2704, b+48, b+32)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dU
	goto aj
ak:
	cQ = Fn2566(m, a0, aZ)
	a = m.M
	p = cQ
	goto al
e:
	J = bu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto o
am:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
ar:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	a4 = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
as:
	J = base.I64_extend_i32_u(a4) | -2212217395085312
	goto o
an:
	bx = 9221120237041090560
	goto ao
p:
	cR = 0
	a2 = Fn2544(m, cR, 4)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = a2 + cS
	by = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.F64_lt(e, float64(0))
	if uint64(by) < 4294967296 {
		goto at
	}
	a3 = 2
au:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = a3
	a4 = a2
	goto as
at:
	a3 = 1
	goto au
ap:
	bz = -2243003720663040
	goto aq
l:
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d3
	Fn2675(m, b+2704, b, 4488, 1172600)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = al
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bC
	*(*int64)(unsafe.Add(a, uint32(l2))) = bC
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = al
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	am = al & 4294967295
	if am != 7 {
		K = aq
		G = am
		goto h
	}
	if base.I32_trunc_sat_f64_u(aq) != 0 {
		K = aq
		G = am
		goto h
	}
	goto g
S:
	c1 = Fn2566(m, a7, 72)
	a = m.M
	q = c1
	goto T
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, k, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, l, n, o, aq, ar, as, at, au, av, aw, ax, ay, p, q, r int32
	var az, aA, aB int32
	var c, aC, aD, aE, aF, aG, aH, aI, aJ, s, aK, aL, aM, aN, g, h int64
	var aO, aP, t, u, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, v, a3, w, a4, a5, a6, x, a7, a8, a9, y, ba, bb, bc, z int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, A, bx, by, bz, B, bA, bB, bC, C, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, D, E int64
	var bX, bY, F, G, bZ, b0, b1, b2, d, H, i, I, b3, b4, e, J float64
	var j, K float64
	L = m.G0
	b = L - 4656
	m.G0 = b
	k = 33030144
	if uint32(k) <= uint32(b+560) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+560)) < 131073 {
		goto e
	}
	Fn947(m, b+560)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
b:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	Fn2675(m, b+544, b+480, 87688, 1192832)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if Q != 7 {
		goto f
	}
k:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bX) != 0 {
		goto f
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aF
	Fn2675(m, b+528, b+464, 4488, 1192904)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if S != 7 {
		goto l
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(bY) == 0 {
		goto c
	}
l:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aH
	Fn2675(m, b+512, b+448, 4488, 1192976)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	Fn834(m, b+2608, b, b+432)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(s+-1) {
		goto m
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto c
	}
g:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	Fn2675(m, b+2608, b+400, 4488, 1193048)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l2))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	Fn2675(m, b+544, b+384, 87688, 1192832)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if Y == 7 {
		goto k
	}
f:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	Fn2675(m, b+2608, b+368, 87688, 1193120)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aR
	Fn2675(m, b+2608, b+352, 4488, 1193192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	ab = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if ab == 0 {
		goto n
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	Fn1577(m, b+2608, b+336, 4488, b+320, 1193264, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	Fn2675(m, b+2608, b+304, 87688, 1193336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a1
	f = b + 544
o:
	a2 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a2
	v = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	Fn2675(m, b+2608, b+288, 87664, 1193408)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	if w != 1 {
		goto p
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(bZ, float64(5)) != 0 {
		goto d
	}
p:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	Fn2675(m, b+2608, b+272, 87664, 1193480)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	if x != 1 {
		goto q
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_eq(b0, float64(6)) != 0 {
		goto d
	}
q:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	Fn2675(m, b+2608, b+256, 87664, 1193552)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ba
	if y != 1 {
		goto r
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_eq(b1, float64(18)) != 0 {
		goto d
	}
r:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	Fn2675(m, b+2608, b+240, 87664, 1193624)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bd
	if z != 1 {
		goto h
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_ne(b2, float64(27)) != 0 {
		goto h
	}
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	Fn2675(m, b+2608, b+224, 68552, 1193696)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bh
	if uint32(k) <= uint32(b+2608) {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+2608)) < 131073 {
		goto i
	}
	Fn947(m, b+2608)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
i:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	al = Fn2656(m, b+208, 88144, 4)
	a = m.M
	if al != 0 {
		goto b
	}
h:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am != 9 {
		goto s
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	Fn1083(m, b+2608, b+176)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bn
t:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bs == 1 {
		l = b + 528
		goto u
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	Fn1126(m, b+2608, b+160)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = b + 2608
u:
	d = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
w:
	if o&2 != 0 {
		goto b
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	Fn2675(m, b+2608, b+144, 87720, 1193840)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bx
	if base.I32_wrap_i64(A) != 7 {
		goto x
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(b3) == 0 {
		goto b
	}
x:
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	Fn2675(m, b+2608, b+128, 87664, 1193912)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	if B != 1 {
		goto y
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(b4, float64(4)) != 0 {
		goto b
	}
y:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	Fn2675(m, b+2608, b+112, 87720, 1193984)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bD
	if base.I32_wrap_i64(C) == 0 {
		goto z
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	Fn1577(m, b+2608, b+96, 4488, b+80, 1194056, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	Fn2675(m, b+496, b+64, 87720, 1194128)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		f = b + 496
		goto o
	}
a:
	return
z:
	Fn2564(m, 42, 67664)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2564(m, 42, 67664)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = b + 4656
	return
A:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn2675(m, b+2608, b, 87736, 1194272)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto j
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
m:
	if s == 0 {
		goto g
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	V = Fn2550(m, b+416)
	a = m.M
	if V == 0 {
		goto g
	}
	goto c
d:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av != 9 {
		goto B
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn1083(m, b+2608, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bN
C:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if bS == 1 {
		p = b + 544
		goto D
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	Fn1126(m, b+2608, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = b + 2608
D:
	e = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
F:
	if r&2 != 0 {
		goto b
	}
	goto A
s:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	Fn2675(m, b+2608, b+192, 32888, 1193768)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = br
	goto t
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto G
	}
	H = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), H)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto H
	}
	I = i
I:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
G:
	o = n
	goto w
H:
	I = base.F64_add(i, H)
	goto I
B:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	Fn2675(m, b+2608, b+48, 32888, 1194200)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bR
	goto C
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		q = 0
		goto J
	}
	J = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto K
	}
	K = j
L:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
J:
	r = q
	goto F
K:
	K = base.F64_add(j, J)
	goto L
}
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aR, b, aS, aT, aU, aV, aW, aX, aY, aZ, a0, g, f, D, E, F int32
	var u, k, a1, a2, a3, a4, h, a5, G, l, H, I, a6, J, a7, K int32
	var L, a8, a9, ba, n, v, N, bb, bc, bd, be, bf, bg, bh, O, P int32
	var Q, w, o, bi, bj, bk, i, p, R, bl, S, bm, x, T, U, bn int32
	var bo, V, bp, bq, br, bs, W, X, Y, y, q, bt, bu, bv, j, r int32
	var Z, bw, aa, bx, z, ab, ac, by, bz, ad, bA, bB, bC int32
	var c, A, bD, bE, ae, bF, af, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, ag, b0, b1, b2, b3 int64
	var b4, b5, B, C, ah, ai, b6, b7, b8, b9, ca, cb, cc, cd, aj, ak int64
	var al, am, ce, cf, cg, ch, ci, cj, ck, cl, an, ao, ap, aq, ar, s int64
	var as, at, au, av, cm, cn, co, cp, cq, aw, ax, ay, az, cr, cs, ct int64
	var cu, cv, cw, aA, aB, aC, aD, aE, t, aF, aG, cx, cy, cz, aH, aI int64
	var cA, cB, cC, cD, cE, cF, aJ int64
	var cG, cH, aK, cI, aL, aM, aN, aO, aP, aQ, d, e float64
	aR = m.G0
	b = aR - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aS-(b+832)) < 131073 {
		goto e
	}
	Fn947(m, b+832)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if A == c {
		goto b
	}
	if A != 7 {
		goto p
	}
	cG = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto b
	}
p:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	Fn2675(m, b+656, b+544, 87736, 1340144)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cH
	ae = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bF
	Fn2675(m, b+656, b+528, 68544, 1340216)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = af
	aK = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aK
	if base.I32_wrap_i64(af) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aK) != 0 {
		goto f
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bJ
	Fn2675(m, b+768, b+512, 87856, 1340288)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bN
	Fn850(m, b+752, l1, b+496, b+480)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bP
	Fn855(m, b+736, l1, b+464)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if aZ == 0 {
		goto q
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bT
	Fn1577(m, b+720, b+448, 68544, b+432, 1340360, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bV
f:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	f = g + l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))))
	if D != 7 {
		n = D
		goto g
	}
	cI = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	if base.I32_trunc_sat_f64_u(cI) == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 7
	aL = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aL
	v = 7
	aO = aL
s:
	N = base.I32_trunc_sat_f64_u(aO)
	if v&255 != 7 {
		goto t
	}
	if N == 0 {
		goto h
	}
t:
	if base.I32_wrap_i64(A) != 6 {
		goto u
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bZ
	Fn1553(m, b+640, b+336)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(ag+-1) {
		goto v
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto i
	}
j:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	P = 72
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[3]))))
	w = O * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(bi) <= uint32(o) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = o + Q
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(o)>>4)))) = uint8(P)
	i = o
x:
	p = g + i
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	ck = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cl
	R = b + 224
	d = *(*float64)(unsafe.Add(a, uint32(R)))
	an = *(*int64)(unsafe.Add(a, uint32(R)+8))
	ao = an + -1
	if 3 < uint64(ao) {
		goto c
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto y
	}
	ap = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ap) {
		goto z
	}
	aq = ap
A:
	s = aq
k:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	V = bo + i
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	if s == 0 {
		goto B
	}
	as = s
C:
	*(*int64)(unsafe.Add(a, uint32(V+bn)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = at
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(i)
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	co = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cm
	Fn1266(m, b+752, b+208, b+192, b+176)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
D:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cq
E:
	if v&255 != 72 {
		goto F
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+N)+12))
	if bq == 0 {
		goto G
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	Fn2675(m, b+704, b+96, 68616, 1340504)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	cr = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	Fn1729(m, b+736, b+80, b+64, b+48)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
b:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	m.G0 = b + 2880
	return
a:
	return
h:
	Fn2564(m, 42, 68480)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2564(m, 42, 67664)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aN = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(n) & 255
	if n&255 == 0 {
		goto h
	}
	v = n
	aO = aN
	goto s
r:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	E = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[3]))))
	u = E * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(a1) <= uint32(k) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = k + F
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = 72
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(k)>>4)))) = uint8(a3)
	h = k
I:
	a5 = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	l = G + h
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	H = h + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	base.MemoryFill(m, G+H, int32(0), int32(32))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(g+h))) = I
	aM = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aM
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 72
	a6 = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))) = uint8(a6)
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	if J == I {
		goto l
	}
	if uint32(l1) < uint32(J) {
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[14]))
	K = int32(uint32(l1) >> 5)
	L = a7 + K&134217472 + K&224
	bW = *(*int64)(unsafe.Add(a, uint32(L)))
	bX = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if bW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bX^-1) == 0 {
		goto l
	}
J:
	a8 = *(*int32)(unsafe.Add(a, _consts[13]))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(l1)>>9)))) = uint8(a9)
l:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))))
	n = ba
	goto g
H:
	a4 = Fn2566(m, F, 72)
	a = m.M
	h = a4
	goto I
u:
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cd
	Fn2675(m, b+688, b+416, 69440, 1480256)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ak
	al = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = al
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ce
	cg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ch
	Fn1736(m, b+656, b+400, b+384, b+368, b+352)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cj
	goto E
i:
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	Fn2675(m, b+656, b+304, 69440, 1340432)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = C
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	ai = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b6
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b9
	Fn1736(m, b+752, b+288, b+272, b+256, b+240)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto D
v:
	if ag == 0 {
		goto j
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b1
	bb = Fn2550(m, b+320)
	a = m.M
	if bb == 0 {
		goto j
	}
	goto i
w:
	bk = Fn2566(m, Q, P)
	a = m.M
	i = bk
	goto x
c:
	s = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
y:
	if base.F64_ge(d, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
K:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	U = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
L:
	s = base.I64_extend_i32_u(U) | -2212217395085312
	goto k
z:
	aq = 9221120237041090560
	goto A
m:
	bl = 0
	S = Fn2544(m, bl, 4)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	x = S + bm
	ar = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(d, float64(0))
	if uint64(ar) < 4294967296 {
		goto M
	}
	T = 2
N:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = T
	U = S
	goto L
M:
	T = 1
	goto N
B:
	as = -2243003720663040
	goto C
F:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	Fn2675(m, b+672, b+160, 68616, 1480328)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	Fn1729(m, b+656, b+144, b+128, b+112)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
G:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	X = 72
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[3]))))
	y = W * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	bt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if uint32(bt) <= uint32(q) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = q + Y
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(q)>>4)))) = uint8(X)
	j = q
P:
	r = g + j
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	cv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	Z = b + 32
	e = *(*float64)(unsafe.Add(a, uint32(Z)))
	aA = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	aB = aA + -1
	if 3 < uint64(aB) {
		goto d
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto Q
	}
	aC = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aC) {
		goto R
	}
	aD = aC
S:
	t = aD
n:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = bz + j
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	if t == 0 {
		goto T
	}
	aF = t
U:
	*(*int64)(unsafe.Add(a, uint32(ad+by)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(j)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	cx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	Fn1264(m, b+736, b+16, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
O:
	bv = Fn2566(m, Y, X)
	a = m.M
	j = bv
	goto P
d:
	t = aA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto n
Q:
	if base.F64_ge(e, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
V:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	ac = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
W:
	t = base.I64_extend_i32_u(ac) | -2212217395085312
	goto n
R:
	aD = 9221120237041090560
	goto S
o:
	bw = 0
	aa = Fn2544(m, bw, 4)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	z = aa + bx
	aE = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(e, float64(0))
	if uint64(aE) < 4294967296 {
		goto X
	}
	ab = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ab
	ac = aa
	goto W
X:
	ab = 1
	goto Y
T:
	aF = -2243003720663040
	goto U
}
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var G, a, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, d int32
	var al, e, am int32
	var c, an, ao, ap, aq, ar, as, at, au, f, g, h, i, av, aw, ax int64
	var ay, az, aA, j, k, aB, aC, l, n, o, p, q, r, s, t, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, u, aN, aO, v, w, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, x, y, aZ, a0, a1, a2, a3, a4 int64
	var z, A, a5, a6, a7, a8, a9, ba, B, C, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, D int64
	var br, bs, E, F, bt, bu, bv, bw, bx, by float64
	G = m.G0
	a = G - 3024
	m.G0 = a
	if 33030144 <= uint32(a+976) {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(H-(a+976)) < 131073 {
		goto b
	}
	Fn947(m, a+976)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	an = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ao
	Fn2675(m, a+944, a+608, 94696, 1299392)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aq
	Fn2675(m, a+928, a+592, 98672, 1299464)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = au
	Fn1740(m, a+960, a+576, a+560)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = f
	Fn2675(m, a+912, a+544, 103408, 1299536)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = h
	av = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ay
	Fn1729(m, a+912, a+528, a+512, a+496)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aA
	Fn2675(m, a+912, a+480, 103784, 1299608)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	aB = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aC
	Fn1740(m, l1, a+464, a+448)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = 4679412636163506176
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = n
	Fn1558(m, a+912, a+432, -199021106)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = o
	Fn2675(m, a+896, a+416, 103816, 1299680)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = r
	s = 4679412636163506176
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = q
	Fn1558(m, a+896, a+400, -199021106)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aE
	Fn2675(m, a+880, a+384, 103832, 1299752)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aG
	br = *(*float64)(unsafe.Add(b, uint32(a)+880))
	aH = *(*int64)(unsafe.Add(b, uint32(a)+888))
	Fn2675(m, a+864, a+368, 98792, 1299824)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if aH != 1 {
		goto c
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if aI != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 1
	bs = *(*float64)(unsafe.Add(b, uint32(a)+864))
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_add(br, bs)
j:
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(u+-1) {
		goto k
	}
	E = *(*float64)(unsafe.Add(b, uint32(l2)))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto d
	}
e:
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = x
	y = 4679412636163506176
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = x
	Fn1558(m, a+816, a+224, -199021106)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a0
	Fn2675(m, a+800, a+208, 103848, 1300040)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a2
	bv = *(*float64)(unsafe.Add(b, uint32(a)+800))
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	Fn2675(m, a+784, a+192, 103864, 1300112)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if a3 != 1 {
		goto f
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if a4 != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 1
	z = 4679412636163506176
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	bw = *(*float64)(unsafe.Add(b, uint32(a)+784))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_add(bv, bw)
	Fn1558(m, a+752, a+96, -199021106)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a6
	Fn2675(m, a+736, a+80, 103880, 1300184)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = a + 768
g:
	bx = *(*float64)(unsafe.Add(b, uint32(d)))
	bg = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if bg == 1 {
		e = a + 736
		goto l
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bi
	Fn1126(m, a+624, a+64)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = a + 624
l:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	by = *(*float64)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_sub(bx, by)
h:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a))) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bq
	Fn1736(m, a+640, a+48, a+32, a+16, a)
	b = m.M
	am = m.ExcPending
	if am == 0 {
		D = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(b, uint32(l0))) = D
		m.G0 = a + 3024
		return
	}
a:
	return
c:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aM
	Fn1547(m, a+848, a+352, a+336)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto j
d:
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = v
	w = 4679412636163506176
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = v
	Fn1558(m, a+816, a+304, -199021106)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aQ
	Fn2675(m, a+800, a+288, 103848, 1299896)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aS
	bt = *(*float64)(unsafe.Add(b, uint32(a)+800))
	aT = *(*int64)(unsafe.Add(b, uint32(a)+808))
	Fn2675(m, a+784, a+272, 98800, 1299968)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if aT != 1 {
		goto i
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if aU != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	bu = *(*float64)(unsafe.Add(b, uint32(a)+784))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_add(bt, bu)
	goto h
k:
	if u == 0 {
		goto e
	}
	aN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aO
	X = Fn2550(m, a+320)
	b = m.M
	if X == 0 {
		goto e
	}
	goto d
i:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aY
	Fn1547(m, a+832, a+256, a+240)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
f:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ba
	Fn1547(m, a+768, a+176, a+160)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = 4679412636163506176
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	bb = *(*int64)(unsafe.Add(b, uint32(a)+776))
	Fn1558(m, a+752, a+144, -199021106)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bd
	Fn2675(m, a+736, a+128, 103880, 1300184)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if bb == 1 {
		d = a + 768
		goto g
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bf
	Fn1126(m, a+640, a+112)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = a + 640
	goto g
}
func Fn1048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bK, bL, b, q, bM, bN, aq, bO, bP, J, ar, bQ, bR, as, at, au int32
	var av, bS, aw, r, bT, s, t, ax, l, ay, az, n, K, bU, L, N int32
	var bV, aA, aB, bW, bX, O, aC, bY, u, aD, d, e, aE, aF, bZ, aG int32
	var aH, P, v, b0, b1, b2, b3, f, aI, aJ, Q, R, w, x, y, b4 int32
	var aK, b5, aL, b6, b7, S, T, aM, U, V, aN, b8, aO, b9, ca, W int32
	var aP, cb, aQ, aR, g, aS, cc, h, o, cd, ce, cf, X, cg, aT, Y int32
	var z, ch, ci, aU, cj, ck, cl, cm, aV, aW, Z, A, cn, co, cp, aX int32
	var cq, i, p, cr, cs, ct, aa, cu, aY, ab, B, cv, cw, aZ, cx, cy int32
	var cz, cA, C, cB, cC, ac, a0, cD int32
	var ad, D, cE, ae, af, a1, j, a2, cF, E, a3, cG, cH, a4, cI, cJ int64
	var cK, ag, a5, cL, cM, a6, a7, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, ah, cZ, c0, c1, a8, c2, c3, a9, ba, c4, c5, c6, c7 int64
	var c8, c9, da, db, bb, dc, dd, bc, bd, de, df, dg, dh, di, dj, dk int64
	var dl, be, ai, dm, dn, bf, bg, aj, bh, ak, bi, bj, F, bk, bl, bm int64
	var do, dp, dq, bn, al, dr, ds, bo, bp, am, bq, an, br, bs, G, bt int64
	var bu, bv, dt, bw, du, dv, bx, by, dw, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, ao, bz, bA, dG, dH, dI, dJ, ap, H, dK, I, c float64
	var bB, k, bC, bD, dL, dM, dN, bE, bF, bG, dO, dP, bH, bI, bJ, dQ float64
	var dR float64
	_, _, _, _, _, _ = ce, cj, cm, cs, cx, cA
	bK = 0
	ad = 0
	bL = m.G0
	b = bL - 576
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = *(*float64)(unsafe.Add(a, uint32(l4)))
	bM = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(dC))))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(bM)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ad
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	cE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cE
	bN = Fn2668(m, b+432, b+416)
	a = m.M
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if bN != 1 {
		goto D
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ae != 0 {
		goto k
	}
	if af&4294967295 != 5 {
		goto k
	}
	dD = *(*float64)(unsafe.Add(a, uint32(l3)))
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a1
	j = *(*int64)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(dD))))
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a2
	cF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cF
	if base.I32_wrap_i64(a2) != 0 {
		goto m
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(dE) != 0 {
		goto m
	}
	ag = 195
	ao = float64(5088)
F:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(a5+-1) {
		goto G
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto n
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*float64)(unsafe.Add(a, uint32(l0))) = ao
g:
	m.G0 = b + 576
	return
o:
	if uint32(g) < 8193 {
		goto H
	}
	aS = 67
	cc = m.G0
	h = cc - 32
	m.G0 = h
	o = g
p:
	cd = *(*int32)(unsafe.Add(a, _consts[12]))
	if cd != 0 {
		goto I
	}
	Fn2568(m)
	a = m.M
	goto p
q:
	if base.F64_lt(k, float64(0)) != 0 {
		goto J
	}
	aQ = 2147483647
K:
	if base.F64_ne(k, k) != 0 {
		goto L
	}
	aR = aQ
M:
	g = aR
	goto o
r:
	aD = b + 560
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(d+u)))
	aE = e << 1
	aF = aE + 6
	if uint32(aF) < 8193 {
		goto N
	}
	bZ = Fn2566(m, aF, 67)
	a = m.M
	f = bZ
s:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto t
	}
	aI = e & 3
	if uint32(e) < 4 {
		T = 0
		goto O
	}
	aJ = 0
	Q = f
	R = u
P:
	w = d + Q
	x = 4
	y = d + R
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(y+x))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(b4)
	aK = 6
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	*(*uint16)(unsafe.Add(a, uint32(w+aK))) = uint16(b5)
	aL = 8
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(y+aK))))
	*(*uint16)(unsafe.Add(a, uint32(w+aL))) = uint16(b6)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(y+7))))
	*(*uint16)(unsafe.Add(a, uint32(w+10))) = uint16(b7)
	S = aJ + x
	if e&-4 != S {
		aJ = S
		Q = Q + aL
		R = R + x
		goto P
	}
	if aI == 0 {
		goto t
	}
	T = S
O:
	aM = 4
	U = T + u + d + aM
	V = f + T<<1 + d + aM
	aN = aI
Q:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(b8)
	aO = aN + -1
	if aO != 0 {
		U = U + 1
		V = V + 2
		aN = aO
		goto Q
	}
t:
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_convert_i32_u(f)
	dN = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bE = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dN))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bb+-1) {
		goto R
	}
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto u
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*float64)(unsafe.Add(a, uint32(l0))) = bE
	goto g
v:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(a8+-1) {
		goto S
	}
	bC = *(*float64)(unsafe.Add(a, uint32(l1)))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto w
	}
d:
	da = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	goto g
D:
	if ae != 0 {
		u = bK
		goto r
	}
	goto v
k:
	if af&4294967167 != 67 {
		goto T
	}
	dI = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = af
	ap = dI
U:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ap
	if ae == 0 {
		goto v
	}
	as = base.I32_trunc_sat_f64_u(ap)
	if base.I32_wrap_i64(ah) == 195 {
		u = as
		goto r
	}
	at = q + as
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != -1 {
		aB = au
		goto V
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c0
	av = b + 384
	H = float64(0)
	bS = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = *(*float64)(unsafe.Add(a, uint32(av)))
	r = aw + base.I32_trunc_sat_f64_u(dK)
	bT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(aw+(bT-s)+-4)))
	if t < bS {
		c = H
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < ax {
		N = ax
		goto x
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(av)+8))
	l = base.I32_wrap_i64(c1)
	if 83 <= l {
		goto W
	}
	n = 1
h:
	K = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < K {
		goto X
	}
	if t < s {
		c = H
		goto f
	}
	I = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(n)))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto y
	}
	L = base.I32_trunc_sat_f64_s(I)
Y:
	if L < 0 {
		c = H
		goto f
	}
	N = L
x:
	c = base.F64_convert_i32_u(N)
f:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aA = base.I32_trunc_sat_f64_s(c)
Z:
	aB = aA
V:
	bB = base.F64_convert_i32_s(aB)
	k = base.F64_add(base.F64_add(bB, bB), float64(4))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto q
	}
	g = base.I32_trunc_sat_f64_s(k)
	goto o
E:
	if j&4398046511104 != 0 {
		aq = b + 528
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto l
m:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	a3 = 4662333922049261568
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	cG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cH
	Fn1295(m, b+544, b+128, b+112)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	a4 = 4662351514235305984
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	cI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	Fn1295(m, b+448, b+96, b+80)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ag = cK
	ao = dF
	goto F
n:
	dG = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dG) == 57728 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ao
	a6 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	Fn1267(m, b+560, b+48, b+32, 132808088)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if J&-129 == 67 {
		goto b
	}
	if J < 6 {
		goto b
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ar = 0
	if base.B2i32(J != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dH) != ar) == ar {
		goto b
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cS
	Fn1276(m, b+528, b+16, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
G:
	if a5 == 0 {
		goto b
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	bO = Fn2550(m, b+64)
	a = m.M
	if bO == 0 {
		goto b
	}
	goto n
a:
	return
T:
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cT&4294967167 != 67 {
		goto aa
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cV
ab:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ah = cY
	ap = dJ
	goto U
aa:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cX
	Fn1107(m, b+560, b+400)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto ab
W:
	if !(85 <= uint32(l)) {
		n = 2
		goto h
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto h
	}
	if l == 90 {
		goto ac
	}
	ay = 8
ad:
	if l == 89 {
		goto ae
	}
	az = ay
af:
	n = az
	goto h
ac:
	ay = 4
	goto ad
ae:
	az = 2
	goto af
y:
	bU = Fn2553(m, I)
	a = m.M
	L = bU
	goto Y
X:
	if K*n+s <= t {
		N = K
		goto x
	}
	c = H
	goto f
z:
	bV = Fn2553(m, c)
	a = m.M
	aA = bV
	goto Z
w:
	dL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dL) == 57728 {
		goto d
	}
	a9 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	Fn1267(m, b+560, b+192, b+176, 132808088)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if O&-129 == 67 {
		goto d
	}
	if O < 6 {
		goto d
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aC = 0
	if base.B2i32(O != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dM) != aC) == aC {
		goto d
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c9
	Fn1276(m, b+528, b+160, b+144)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto d
S:
	if a8 == 0 {
		goto d
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c3
	bW = Fn2550(m, b+208)
	a = m.M
	if bW == 0 {
		goto d
	}
	goto w
N:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE+13)>>3))+uint32(_consts[49]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[3]))))
	P = aG * 12
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	if !(uint32(b0) <= uint32(v)) {
		*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = v + aH
		b1 = *(*int32)(unsafe.Add(a, _consts[6]))
		b2 = 67
		*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(v)>>4)))) = uint8(b2)
		f = v
		goto s
	}
	b3 = Fn2566(m, aH, 67)
	a = m.M
	f = b3
	goto s
u:
	dO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dO) == 57728 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 36
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bE
	bc = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	Fn1267(m, b+560, b+272, b+256, 132808088)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if W&-129 == 67 {
		goto c
	}
	if W < 6 {
		goto c
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aP = 0
	if base.B2i32(W != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dP) != aP) == aP {
		goto c
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dj
	Fn1276(m, b+528, b+240, b+224)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
R:
	if bb == 0 {
		goto c
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dd
	b9 = Fn2550(m, b+288)
	a = m.M
	if b9 == 0 {
		goto c
	}
	goto u
J:
	aQ = -2147483648
	goto K
L:
	aR = 0
	goto M
i:
	if g == 0 {
		goto ag
	}
	base.MemoryCopy(m, q+C, at, g)
ag:
	bH = base.F64_convert_i32_u(C)
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bw+-1) {
		goto ah
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto j
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*float64)(unsafe.Add(a, uint32(l0))) = bH
	goto g
H:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[49]))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[3]))))
	Z = aV * 12
	A = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	cn = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	if uint32(cn) <= uint32(A) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4]))) = A + aW
	co = *(*int32)(unsafe.Add(a, _consts[6]))
	cp = 67
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(A)>>4)))) = uint8(cp)
	C = A
	goto i
aj:
	C = aU
	goto i
ak:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = ck
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	do = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(do) >> 20)
	cl = *(*int32)(unsafe.Add(a, _consts[52]))
	cm = Fn2538(m, cl, 33561962, h)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = h + 32
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4]))) = z + aT
	ci = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ci+int32(uint32(z)>>4)))) = uint8(aS)
	aU = z
	goto A
I:
	ce = 0
	dk = *(*int64)(unsafe.Add(a, _consts[53]))
	dl = *(*int64)(unsafe.Add(a, _consts[54]))
	be = dk + dl
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	dm = *(*int64)(unsafe.Add(a, _consts[56]))
	if dm < 51 {
		ak = ai
		goto am
	}
	dn = *(*int64)(unsafe.Add(a, _consts[57]))
	bf = dn << 1
	bg = 134217728
	if bf < bg {
		goto an
	}
	aj = bg
ao:
	if ai < aj {
		goto ap
	}
	bh = ai
aq:
	ak = bh
am:
	bi = 134217728
	bj = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(bj) < uint64(bi) {
		goto ar
	}
	F = 0
as:
	bk = 1048576
	if uint64(bk) < uint64(F) {
		goto at
	}
	bl = bk
au:
	if uint64(F) < uint64(ak) {
		goto av
	}
	bm = ak
aw:
	if be < bm {
		goto ax
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn2587(m, be)
	a = m.M
ax:
	if uint32(o) < 8193 {
		goto ay
	}
	cf = Fn2588(m, o, aS)
	a = m.M
	aU = cf
	goto A
an:
	aj = bf
	goto ao
ap:
	bh = aj
	goto aq
ar:
	F = int64(uint64(bi-bj) >> 2)
	goto as
at:
	bl = F
	goto au
av:
	bm = bl
	goto aw
ay:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[49]))))
	cg = Fn2586(m, X)
	a = m.M
	if cg == 0 {
		goto ak
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[3]))))
	Y = X * 12
	z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5])))
	if uint32(ch) <= uint32(z) {
		o = aT
		goto p
	}
	goto al
ai:
	aX = 67
	cq = m.G0
	i = cq - 32
	m.G0 = i
	p = aW
B:
	cr = *(*int32)(unsafe.Add(a, _consts[12]))
	if cr != 0 {
		goto az
	}
	Fn2568(m)
	a = m.M
	goto B
aA:
	C = aZ
	goto i
aB:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cy
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	dt = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(dt) >> 20)
	cz = *(*int32)(unsafe.Add(a, _consts[52]))
	cA = Fn2538(m, cz, 33561962, i)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = i + 32
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4]))) = B + aY
	cw = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cw+int32(uint32(B)>>4)))) = uint8(aX)
	aZ = B
	goto C
az:
	cs = 0
	dp = *(*int64)(unsafe.Add(a, _consts[53]))
	dq = *(*int64)(unsafe.Add(a, _consts[54]))
	bn = dp + dq
	al = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	dr = *(*int64)(unsafe.Add(a, _consts[56]))
	if dr < 51 {
		an = al
		goto aD
	}
	ds = *(*int64)(unsafe.Add(a, _consts[57]))
	bo = ds << 1
	bp = 134217728
	if bo < bp {
		goto aE
	}
	am = bp
aF:
	if al < am {
		goto aG
	}
	bq = al
aH:
	an = bq
aD:
	br = 134217728
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(bs) < uint64(br) {
		goto aI
	}
	G = 0
aJ:
	bt = 1048576
	if uint64(bt) < uint64(G) {
		goto aK
	}
	bu = bt
aL:
	if uint64(G) < uint64(an) {
		goto aM
	}
	bv = an
aN:
	if bn < bv {
		goto aO
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn2587(m, bn)
	a = m.M
aO:
	if uint32(p) < 8193 {
		goto aP
	}
	ct = Fn2588(m, p, aX)
	a = m.M
	aZ = ct
	goto C
aE:
	am = bo
	goto aF
aG:
	bq = am
	goto aH
aI:
	G = int64(uint64(br-bs) >> 2)
	goto aJ
aK:
	bu = G
	goto aL
aM:
	bv = bu
	goto aN
aP:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[49]))))
	cu = Fn2586(m, aa)
	a = m.M
	if cu == 0 {
		goto aB
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[3]))))
	ab = aa * 12
	B = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	if uint32(cv) <= uint32(B) {
		p = aY
		goto B
	}
	goto aC
j:
	dQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dQ) == 57728 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 36
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bH
	bx = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	dw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	Fn1267(m, b+560, b+352, b+336, 132808088)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ac&-129 == 67 {
		goto e
	}
	if ac < 6 {
		goto e
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+560))
	a0 = 0
	if base.B2i32(ac != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dR) != a0) == a0 {
		goto e
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dB
	Fn1276(m, b+528, b+320, b+304)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto e
ah:
	if bw == 0 {
		goto e
	}
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dv
	cB = Fn2550(m, b+368)
	a = m.M
	if cB == 0 {
		goto e
	}
	goto j
	goto j
}
func Fn1284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f int32
	var g, h, c, d, i, j, k int64
	var l float64
	e = m.G0
	b = e - 80
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn1262(m, b+64, b+32)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.F64_eq(l, float64(0)) != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
b:
	m.G0 = b + 80
	return
a:
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_s(l2)
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn1249(m, l0, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
	return
}
func Fn1311(m *base.Module, l0 int32) int32 {
	a := m.M
	var jF, b, c, c2, c3, jG, jH, c4, bp, jI, c5, h, jJ, c6, aM, bq int32
	var C, jK, jL, jM, jN, jO, jP, jQ, Z, c7, br, jR, jS, c8, c9, jT int32
	var jU, aN, jV, bs, da, db, dc, jW, jX, bt, dd, de, df, dg, aO, bu int32
	var jY, aP, jZ, dh, aQ, bv, bw, di, dj, dk, j0, j1, dl, dm, dn, do int32
	var dp, j2, j3, dq, bx, dr, ds, by, j4, j5, j6, dt, du, dv, dw, j7 int32
	var j8, dx, dy, bz, dz, dA, dB, j9, ka, dC, bA, kb, dD, i, kc, dE int32
	var aR, bB, D, kd, ke, kf, kg, kh, ki, kj, aa, dF, bC, kk, kl, dG int32
	var dH, km, kn, j, ko, dI, dJ, dK, kp, dL, dM, dN, bD, kq, dO, k int32
	var kr, dP, aS, bE, E, ks, kt, ku, kv, kw, kx, ky, ab, dQ, bF, kz int32
	var kA, dR, dS, kB, kC, kD, dT, dU, dV, kE, dW, dX, dY, bG, kF, dZ int32
	var l, kG, d0, aT, bH, F, kH, kI, kJ, kK, kL, kM, kN, ac, d1, bI int32
	var kO, kP, d2, d3, kQ, kR, kS, d4, d5, d6, kT, d7, d8, d9, bJ, kU int32
	var ea, n, kV, eb, aU, bK, G, kW, kX, kY, kZ, k0, k1, k2, ad, ec int32
	var bL, k3, k4, ed, ee, k5, k6, k7, ef, eg, eh, k8, k9, ei, ej, ek int32
	var la, lb, el, bM, lc, em, o, ld, en, aV, bN, H, le, lf, lg, lh int32
	var li, lj, lk, ae, eo, bO, ll, lm, ep, eq, ln, lo, lp, er, es, et int32
	var lq, eu, ev, ew, bP, lr, ex, p, ls, ey, aW, bQ, I, lt, lu, lv int32
	var lw, lx, ly, lz, af, ez, bR, lA, lB, eA, eB, lC, lD, lE, eC, eD int32
	var eE, lF, lG, J, eF, lH, bS, bT, eG, K, bU, eH, lI, eI, ag, eJ int32
	var eK, eL, eM, eN, eO, eP, lJ, eQ, eR, bV, eS, eT, eU, eV, eW, bW int32
	var lK, aX, aY, eX, aZ, L, eY, bX, bY, eZ, e0, e1, lL, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, a0, fa, bZ, b0, b1, lM, lN, a1, b2, lO, fb int32
	var a2, b3, b4, fc, fd, fe, lP, lQ, ff, fg, fh, fi, fj, lR, lS, fk int32
	var a3, fl, fm, b5, a4, b6, lT, lU, lV, fn, fo, fp, fq, lW, lX, fr int32
	var fs, b7, ft, fu, fv, fw, lY, lZ, fx, b8, l1, fy, q, l2, fz, a5 int32
	var b9, N, l3, l4, l5, l6, l7, l8, l9, ah, fA, ca, ma, mb, fB, fC int32
	var mc, md, d, me, fD, fE, fF, mf, fG, fH, fI, cb, mg, fJ, r, mh int32
	var fK, a6, cc, O, mi, mj, mk, ml, mm, mn, mo, ai, fL, cd, mp, mq int32
	var fM, fN, mr, ms, mt, fO, fP, fQ, mu, fR, fS, fT, ce, mv, fU, s int32
	var mw, fV, a7, cf, P, mx, my, mz, mA, mB, mC, mD, aj, fW, cg, mE int32
	var mF, fX, fY, mG, mH, mI, fZ, f0, f1, mJ, f2, f3, f4, ch, mK, f5 int32
	var t, mL, f6, a8, ci, Q, mM, mN, mO, mP, mQ, mR, mS, ak, f7, cj int32
	var mT, mU, f8, f9, mV, mW, mX, ga, gb, gc, mY, gd, ge, gf, ck, mZ int32
	var gg, u, m0, gh, a9, cl, R, m1, m2, m3, m4, m5, m6, m7, al, gi int32
	var cm, m8, m9, gj, gk, na, nb, nc, gl, gm, gn, nd, gp, gq, gr, cn int32
	var ne, gs, v, nf, gt, ba, co, S, ng, nh, ni, nj, nk, nl, nm, am int32
	var gu, cp, nn, no, gv, gw, np, nq, nr, gx, gy, gz, ns, gA, gB, gC int32
	var cq, nt, gD, w, nu, gE, bb, cr, T, nv, nw, nx, ny, nz, nA, nB int32
	var an, gF, cs, nC, nD, gG, gH, nE, nF, nG, gI, gJ, gK, nH, gL, gM int32
	var gN, ct, nI, gO, x, nJ, gP, bc, cu, U, nK, nL, nM, nN, nO, nP int32
	var nQ, ao, gQ, cv, nR, nS, gR, gS, nT, nU, nV, gT, gU, gV, nW, gW int32
	var gX, gY, cw, nX, gZ, y, nY, g0, bd, cx, V, nZ, n0, n1, n2, n3 int32
	var n4, n5, ap, g1, cy, n6, n7, g2, g3, n8, n9, oa, g4, g5, g6, ob int32
	var g7, g8, g9, cz, oc, ha, z, od, hb, be, cA, W, oe, of, og, oh int32
	var oi, oj, ok, aq, hc, cB, ol, om, hd, he, on, oo, op, hf, hg, hh int32
	var oq, or, hi, os, cC, cD, hj, X, cE, hk, ot, hl, ar, hm, hn, ho int32
	var hp, hq, hr, hs, ou, ht, hu, cF, hv, hw, hx, hy, hz, cG, ov, bf int32
	var bg, hA, bh, Y, hB, cH, cI, hC, hD, hE, ow, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, as, hN, cJ, cK, ox, oy, bi, cL, oz, hO, bj, cM, cN int32
	var hP, hQ, hR, oA, oB, hS, hT, hU, hV, hW, oC, oD, hX, bk, hY, hZ int32
	var cO, bl, cP, oE, oF, oG, h0, h1, h2, h3, oH, oI, h4, h5, cQ, h6 int32
	var h7, h8, h9, oJ, oK, oL, at, oM, oN, oO, oP, oQ, oR, oS, oT, ia int32
	var ib, ic, oU, oV, au, oW, oX, oY, oZ, o0, o1, o2, o3, id, ie, ig int32
	var A, ih, B, o4, f, ii, ij, ik, il, cR, im, in, o5, o6, o7, g int32
	var o8, o9, bm, io, ip, bn, iq, pa, bo, cS, cT, ir, is, it, pb, pc int32
	var iu, iv, iw, ix, iy, pd, pe, iz, cU, iA, cV, iB, iC, pf, pg, iD int32
	var iE, iF, iG, iH, ph, pi, iI, iJ, iK, cW, iL, iM, iN, e, pj, pk int32
	var pl int32
	var av, iO, pm, pn, cX, iP, iQ, po, pp, aw, iR, pq, ax, iS, pr, ay float64
	var iT, ps, az, iU, pt, aA, iV, pu, aB, iW, pv, pw, px, py, cY, iX float64
	var iY, pz, pA, aC, iZ, pB, aD, i0, pC, aE, i1, pD, aF, i2, pE, aG float64
	var i3, pF, aH, i4, pG, aI, i5, pH, aJ, i6, pI, aK, i7, pJ, aL, i8 float64
	var pK, pL, pM, pN, cZ, i9, ja, pO, pP, pQ, pR, pS, pT, pU, pV, pW float64
	var pX, pY, pZ, p0, p1, p2, c0, jb, c1, p3 float64
	var jc, p4, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int64
	var jr, js, jt, ju, p5, p6, p7, p8, p9, qa, jv, jw, jx, jy, jz, jA int64
	var jB, jC, jD, jE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jG, jT, jU, jW, j0, j2, j4, j7, j9, km, kn, kp, kB, kC, kE, kQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kR, kT, k5, k6, la, ln, lo, lq, lC, lD, lF, lH, lK, lP, lR, lT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lW, lY, mc, md, mf, mr, ms, mu, mG, mH, mJ, mV, mW, mY, na, nb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nd, np, nq, ns, nE, nF, nH, nT, nU, nW, n8, n9, ob, on, oo, oq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = os, ov, oA, oC, oE, oH, oL, oO, oR, oV, oY, o1, pb, pd, pf, ph
	jF = m.G0
	b = jF - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[58]))
	if l0|32 != 100 {
		goto as
	}
	c2 = 1
	c3 = b + 144
	jG = 0
	jH = *(*int32)(unsafe.Add(a, _consts[58]))
	c4 = (jH + c2) << 3
	bp = *(*int32)(unsafe.Add(a, _consts[59]))
	if c4 <= bp {
		goto at
	}
	if bp != 0 {
		goto au
	}
	av = float64(4096)
av:
	if base.F64_gt(av, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(av, float64(2.147483648e+09)) == 0 {
		goto u
	}
	c5 = base.I32_trunc_sat_f64_s(av)
aw:
	h = c5
ax:
	if h < c4 {
		h = h << 1
		goto ax
	}
	if uint32(h) < 8193 {
		goto ay
	}
	jJ = Fn2566(m, h, 0)
	a = m.M
	Z = jJ
d:
	c7 = 2147483647
	if uint32(Z) < uint32(c7) {
		goto az
	}
	br = c7
aA:
	iO = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(iO, float64(0)) != 0 {
		goto v
	}
	jR = 0
	jS = *(*int32)(unsafe.Add(a, _consts[58]))
	c8 = jS << 3
	if c8 == jR {
		goto v
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, c9+br, c9+base.I32_trunc_sat_f64_u(iO), c8)
v:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	jT = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(br)
	*(*int32)(unsafe.Add(a, _consts[59])) = h
at:
	jc = 0
	*(*int64)(unsafe.Add(a, uint32(c3)+8)) = jc
	*(*int64)(unsafe.Add(a, uint32(c3))) = jc
	jU = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	jV = *(*int32)(unsafe.Add(a, _consts[58]))
	pm = *(*float64)(unsafe.Add(a, _consts[60]))
	bs = base.I32_trunc_sat_f64_u(pm)
	da = jV<<3 + bs
	db = 2147483647
	if uint32(da) < uint32(db) {
		goto aB
	}
	dc = db
aC:
	*(*int64)(unsafe.Add(a, uint32(aN+dc))) = 244813135920
	jW = 0
	jX = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = jX + 1
	if l0 != 68 {
		e = c2
		goto a
	}
	bt = c << 3
	dd = bt + bs
	de = 2147483647
	if uint32(dd) < uint32(de) {
		goto aD
	}
	df = de
aE:
	p4 = *(*int64)(unsafe.Add(a, uint32(aN+bs+bt)))
	*(*int64)(unsafe.Add(a, uint32(aN+df))) = p4
	dg = 1
	aO = c + dg
	*(*int32)(unsafe.Add(a, _consts[58])) = aO
	bu = 1114111
	jY = m.G0
	aP = jY - 16
	m.G0 = aP
	jZ = 0
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	pn = *(*float64)(unsafe.Add(a, _consts[60]))
	aQ = dh + c<<3
	bv = c + 1
	bw = jZ
	di = aO
	cX = pn
aF:
	dj = base.I32_trunc_sat_f64_u(cX)
	dk = *(*int32)(unsafe.Add(a, uint32(aQ+dj)))
	if dk <= bw {
		bx = di
		iQ = cX
		dr = dj
		goto aG
	}
	Fn1145(m, aP, 1)
	a = m.M
	j0 = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[58]))
	iP = *(*float64)(unsafe.Add(a, _consts[60]))
	dl = base.I32_trunc_sat_f64_u(iP)
	dm = j1<<3 + dl
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto aH
	}
	do = dn
aI:
	dp = dh + do
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dk + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = bw
	j2 = 0
	j3 = *(*int32)(unsafe.Add(a, _consts[58]))
	dq = j3 + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = dq
	bx = dq
	iQ = iP
	dr = dl
aG:
	ds = *(*int32)(unsafe.Add(a, uint32(aQ+dr+4)))
	by = ds + 1
	if bu <= ds {
		goto aJ
	}
	if bv < dg+c {
		aQ = aQ + 8
		bv = bv + 1
		bw = by
		di = bx
		cX = iQ
		goto aF
	}
aJ:
	if bu < by {
		dy = bx
		goto aK
	}
	Fn1145(m, aP, 1)
	a = m.M
	j4 = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[1]))
	j6 = *(*int32)(unsafe.Add(a, _consts[58]))
	po = *(*float64)(unsafe.Add(a, _consts[60]))
	dt = j6<<3 + base.I32_trunc_sat_f64_u(po)
	du = 2147483647
	if uint32(dt) < uint32(du) {
		goto aL
	}
	dv = du
aM:
	dw = j5 + dv
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(dw))) = by
	j7 = 0
	j8 = *(*int32)(unsafe.Add(a, _consts[58]))
	dx = j8 + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = dx
	dy = dx
aK:
	m.G0 = aP + 16
	bz = dy - aO
	dz = bz << 3
	if dz == 0 {
		goto aN
	}
	pp = *(*float64)(unsafe.Add(a, _consts[60]))
	dA = aN + base.I32_trunc_sat_f64_u(pp)
	base.MemoryCopy(m, dA+bt, dA+aO<<3, dz)
aN:
	*(*int32)(unsafe.Add(a, _consts[58])) = bz + c
	e = bz
a:
	m.G0 = b + 160
	return e
aO:
	jD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jD
	jE = 4672757292280578048
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jE
	*(*int64)(unsafe.Add(a, uint32(b))) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jD
	Fn1303(m, b, b)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jB
	jC = 4672746297164300288
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jB
	Fn1303(m, b, b+48)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jz
	jA = 4665553292095389696
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jz
	Fn1303(m, b, b+64)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	switch base.I32_rotl(l0+-83, int32(30)) {
	case 0, 8:
		goto aP
	case 1, 9:
		goto aQ
	default:
	}
	h9 = -1
	if l0|32 != 112 {
		e = h9
		goto a
	}
	oJ = 0
	oK = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if oK&144 == oJ {
		e = h9
		goto a
	}
	oL = 0
	at = *(*int32)(unsafe.Add(a, _consts[63]))
	oM = *(*int32)(unsafe.Add(a, _consts[64]))
	if oM <= at {
		goto x
	}
	oN = *(*int32)(unsafe.Add(a, _consts[64]))
	if oN <= at {
		ia = -1
		goto y
	}
	pQ = *(*float64)(unsafe.Add(a, _consts[65]))
	if base.F64_eq(pQ, float64(0)) != 0 {
		goto aR
	}
	oO = 0
	oP = *(*int32)(unsafe.Add(a, _consts[1]))
	pR = *(*float64)(unsafe.Add(a, _consts[66]))
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(oP+base.I32_trunc_sat_f64_u(pR)+at<<1)+4)))
	ib = oQ
aS:
	if ib != 123 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = at + 1
	ic = Fn1313(m)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto c
	}
	oV = 0
	au = *(*int32)(unsafe.Add(a, _consts[63]))
	oW = *(*int32)(unsafe.Add(a, _consts[64]))
	if oW <= au {
		goto w
	}
	oX = *(*int32)(unsafe.Add(a, _consts[64]))
	if oX <= au {
		id = -1
		goto z
	}
	pT = *(*float64)(unsafe.Add(a, _consts[65]))
	if base.F64_eq(pT, float64(0)) != 0 {
		goto aT
	}
	oY = 0
	oZ = *(*int32)(unsafe.Add(a, _consts[1]))
	pU = *(*float64)(unsafe.Add(a, _consts[66]))
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(oZ+base.I32_trunc_sat_f64_u(pU)+au<<1)+4)))
	ie = o0
aU:
	if ie != 125 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = au + 1
	if l0 != 80 {
		e = ic
		goto a
	}
	jt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jt
	ju = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jt
	p5 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p5
	p6 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p6
	ig = 32
	A = b + ig
	ih = 16
	B = b + ih
	o4 = m.G0
	f = o4 - ig
	m.G0 = f
	p7 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = qa
	ii = Fn2670(m, f+ih, f)
	a = m.M
	if ii != 2 {
		g = ii
		goto b
	}
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(A)+8)))
	if jv != 2 {
		jw = jv
		goto aV
	}
	pW = *(*float64)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(pW))
	jw = 1
aV:
	jx = int64(*(*uint32)(unsafe.Add(a, uint32(B)+8)))
	if jx != 2 {
		jy = jx
		goto aW
	}
	pX = *(*float64)(unsafe.Add(a, uint32(B)))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(pX))
	jy = 1
aW:
	ij = base.I32_wrap_i64(jy)
	ik = base.I32_wrap_i64(jw)
	if ik&-129 != 67 {
		goto A
	}
	if ij != 1 {
		goto A
	}
	pY = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_eq(pY, float64(0)) != 0 {
		goto aX
	}
	g = 0
b:
	m.G0 = f + 32
	if g == 0 {
		goto aO
	}
	o8 = 0
	o9 = m.G0
	bm = o9 - 16
	m.G0 = bm
	io = Fn1308(m, c, ic)
	a = m.M
	ip = io + c
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	iq = *(*int32)(unsafe.Add(a, _consts[58]))
	if io < 1 {
		iC = o8
		goto B
	}
	pa = 0
	p2 = *(*float64)(unsafe.Add(a, _consts[60]))
	bo = bn + c<<3
	cS = pa
	cT = c + 1
	c0 = p2
	ir = iq
aY:
	is = base.I32_trunc_sat_f64_u(c0)
	it = *(*int32)(unsafe.Add(a, uint32(bo+is)))
	if it <= cS {
		c1 = c0
		cU = ir
		iA = is
		goto aZ
	}
	Fn1145(m, bm, 1)
	a = m.M
	pb = 0
	pc = *(*int32)(unsafe.Add(a, _consts[58]))
	jb = *(*float64)(unsafe.Add(a, _consts[60]))
	iu = base.I32_trunc_sat_f64_u(jb)
	iv = pc<<3 + iu
	iw = 2147483647
	if uint32(iv) < uint32(iw) {
		goto a0
	}
	ix = iw
a1:
	iy = bn + ix
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = it + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = cS
	pd = 0
	pe = *(*int32)(unsafe.Add(a, _consts[58]))
	iz = pe + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = iz
	c1 = jb
	cU = iz
	iA = iu
aZ:
	cV = *(*int32)(unsafe.Add(a, uint32(bo+iA+4)))
	iB = cV + 1
	if 1114110 < cV {
		goto a2
	}
	if cT < ip {
		bo = bo + 8
		cS = iB
		cT = cT + 1
		c0 = c1
		ir = cU
		goto aY
	}
a2:
	if cV < 1114111 {
		iC = iB
		goto B
	}
	iJ = base.I32_trunc_sat_f64_u(c1)
	iK = cU
a3:
	cW = iK - iq
	iL = cW << 3
	if iL == 0 {
		goto a4
	}
	iM = bn + iJ
	iN = 3
	base.MemoryCopy(m, iM+c<<(uint(iN)%32), iM+ip<<(uint(iN)%32), iL)
a4:
	*(*int32)(unsafe.Add(a, _consts[58])) = cW + c
	m.G0 = bm + 16
	e = cW
	goto a
u:
	jI = Fn2553(m, av)
	a = m.M
	c5 = jI
	goto aw
au:
	av = base.F64_convert_i32_s(bp)
	goto av
ay:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[49]))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[3]))))
	bq = c6 * 12
	C = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[4])))
	jK = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[5])))
	if uint32(jK) <= uint32(C) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[4]))) = C + aM
	jL = 0
	jM = *(*int32)(unsafe.Add(a, _consts[6]))
	jN = 254
	*(*uint8)(unsafe.Add(a, uint32(jM+int32(uint32(C)>>4)))) = uint8(jN)
	if aM == jL {
		Z = C
		goto d
	}
	jO = 0
	jP = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, jP+C, jO, aM)
	Z = C
	goto d
a5:
	jQ = Fn2566(m, aM, 0)
	a = m.M
	Z = jQ
	goto d
az:
	br = Z
	goto aA
aB:
	dc = da
	goto aC
aD:
	df = dd
	goto aE
aH:
	do = dm
	goto aI
aL:
	dv = dt
	goto aM
aP:
	fw = b + 144
	lY = 0
	lZ = *(*int32)(unsafe.Add(a, _consts[58]))
	fx = (lZ + 1) << 3
	b8 = *(*int32)(unsafe.Add(a, _consts[59]))
	if fx <= b8 {
		goto a6
	}
	if b8 != 0 {
		goto a7
	}
	aC = float64(4096)
a8:
	if base.F64_gt(aC, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(aC, float64(2.147483648e+09)) == 0 {
		goto C
	}
	fy = base.I32_trunc_sat_f64_s(aC)
a9:
	q = fy
ba:
	if q < fx {
		q = q << 1
		goto ba
	}
	if uint32(q) < 8193 {
		goto bb
	}
	l2 = Fn2566(m, q, 0)
	a = m.M
	ah = l2
e:
	fA = 2147483647
	if uint32(ah) < uint32(fA) {
		goto bc
	}
	ca = fA
bd:
	iZ = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(iZ, float64(0)) != 0 {
		goto D
	}
	ma = 0
	mb = *(*int32)(unsafe.Add(a, _consts[58]))
	fB = mb << 3
	if fB == ma {
		goto D
	}
	fC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, fC+ca, fC+base.I32_trunc_sat_f64_u(iZ), fB)
D:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	mc = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(ca)
	*(*int32)(unsafe.Add(a, _consts[59])) = q
a6:
	jj = 0
	*(*int64)(unsafe.Add(a, uint32(fw)+8)) = jj
	*(*int64)(unsafe.Add(a, uint32(fw))) = jj
	md = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	me = *(*int32)(unsafe.Add(a, _consts[58]))
	pB = *(*float64)(unsafe.Add(a, _consts[60]))
	fD = me<<3 + base.I32_trunc_sat_f64_u(pB)
	fE = 2147483647
	if uint32(fD) < uint32(fE) {
		goto be
	}
	fF = fE
bf:
	*(*int64)(unsafe.Add(a, uint32(d+fF))) = 55834574857
	mf = 0
	fG = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = fG + 1
	fH = b + 144
	fI = (fG + 2) << 3
	cb = *(*int32)(unsafe.Add(a, _consts[59]))
	if fI <= cb {
		goto bg
	}
	if cb != 0 {
		goto bh
	}
	aD = float64(4096)
bi:
	if base.F64_gt(aD, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(aD, float64(2.147483648e+09)) == 0 {
		goto E
	}
	fJ = base.I32_trunc_sat_f64_s(aD)
bj:
	r = fJ
bk:
	if r < fI {
		r = r << 1
		goto bk
	}
	if uint32(r) < 8193 {
		goto bl
	}
	mh = Fn2566(m, r, 0)
	a = m.M
	ai = mh
f:
	fL = 2147483647
	if uint32(ai) < uint32(fL) {
		goto bm
	}
	cd = fL
bn:
	i0 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(i0, float64(0)) != 0 {
		goto F
	}
	mp = 0
	mq = *(*int32)(unsafe.Add(a, _consts[58]))
	fM = mq << 3
	if fM == mp {
		goto F
	}
	fN = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, fN+cd, fN+base.I32_trunc_sat_f64_u(i0), fM)
F:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	mr = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(cd)
	*(*int32)(unsafe.Add(a, _consts[59])) = r
bg:
	jk = 0
	*(*int64)(unsafe.Add(a, uint32(fH)+8)) = jk
	*(*int64)(unsafe.Add(a, uint32(fH))) = jk
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[58]))
	pC = *(*float64)(unsafe.Add(a, _consts[60]))
	fO = mt<<3 + base.I32_trunc_sat_f64_u(pC)
	fP = 2147483647
	if uint32(fO) < uint32(fP) {
		goto bo
	}
	fQ = fP
bp:
	*(*int64)(unsafe.Add(a, uint32(d+fQ))) = 137438953504
	mu = 0
	fR = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = fR + 1
	fS = b + 144
	fT = (fR + 2) << 3
	ce = *(*int32)(unsafe.Add(a, _consts[59]))
	if fT <= ce {
		goto bq
	}
	if ce != 0 {
		goto br
	}
	aE = float64(4096)
bs:
	if base.F64_gt(aE, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(aE, float64(2.147483648e+09)) == 0 {
		goto G
	}
	fU = base.I32_trunc_sat_f64_s(aE)
bt:
	s = fU
bu:
	if s < fT {
		s = s << 1
		goto bu
	}
	if uint32(s) < 8193 {
		goto bv
	}
	mw = Fn2566(m, s, 0)
	a = m.M
	aj = mw
g:
	fW = 2147483647
	if uint32(aj) < uint32(fW) {
		goto bw
	}
	cg = fW
bx:
	i1 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(i1, float64(0)) != 0 {
		goto H
	}
	mE = 0
	mF = *(*int32)(unsafe.Add(a, _consts[58]))
	fX = mF << 3
	if fX == mE {
		goto H
	}
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, fY+cg, fY+base.I32_trunc_sat_f64_u(i1), fX)
H:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	mG = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(cg)
	*(*int32)(unsafe.Add(a, _consts[59])) = s
bq:
	jl = 0
	*(*int64)(unsafe.Add(a, uint32(fS)+8)) = jl
	*(*int64)(unsafe.Add(a, uint32(fS))) = jl
	mH = 0
	mI = *(*int32)(unsafe.Add(a, _consts[58]))
	pD = *(*float64)(unsafe.Add(a, _consts[60]))
	fZ = mI<<3 + base.I32_trunc_sat_f64_u(pD)
	f0 = 2147483647
	if uint32(fZ) < uint32(f0) {
		goto by
	}
	f1 = f0
bz:
	*(*int64)(unsafe.Add(a, uint32(d+f1))) = 687194767520
	mJ = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = f2 + 1
	f3 = b + 144
	f4 = (f2 + 2) << 3
	ch = *(*int32)(unsafe.Add(a, _consts[59]))
	if f4 <= ch {
		goto bA
	}
	if ch != 0 {
		goto bB
	}
	aF = float64(4096)
bC:
	if base.F64_gt(aF, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(aF, float64(2.147483648e+09)) == 0 {
		goto I
	}
	f5 = base.I32_trunc_sat_f64_s(aF)
bD:
	t = f5
bE:
	if t < f4 {
		t = t << 1
		goto bE
	}
	if uint32(t) < 8193 {
		goto bF
	}
	mL = Fn2566(m, t, 0)
	a = m.M
	ak = mL
h:
	f7 = 2147483647
	if uint32(ak) < uint32(f7) {
		goto bG
	}
	cj = f7
bH:
	i2 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(i2, float64(0)) != 0 {
		goto J
	}
	mT = 0
	mU = *(*int32)(unsafe.Add(a, _consts[58]))
	f8 = mU << 3
	if f8 == mT {
		goto J
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, f9+cj, f9+base.I32_trunc_sat_f64_u(i2), f8)
J:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	mV = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(cj)
	*(*int32)(unsafe.Add(a, _consts[59])) = t
bA:
	jm = 0
	*(*int64)(unsafe.Add(a, uint32(f3)+8)) = jm
	*(*int64)(unsafe.Add(a, uint32(f3))) = jm
	mW = 0
	mX = *(*int32)(unsafe.Add(a, _consts[58]))
	pE = *(*float64)(unsafe.Add(a, _consts[60]))
	ga = mX<<3 + base.I32_trunc_sat_f64_u(pE)
	gb = 2147483647
	if uint32(ga) < uint32(gb) {
		goto bI
	}
	gc = gb
bJ:
	*(*int64)(unsafe.Add(a, uint32(d+gc))) = 24739011630720
	mY = 0
	gd = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = gd + 1
	ge = b + 144
	gf = (gd + 2) << 3
	ck = *(*int32)(unsafe.Add(a, _consts[59]))
	if gf <= ck {
		goto bK
	}
	if ck != 0 {
		goto bL
	}
	aG = float64(4096)
bM:
	if base.F64_gt(aG, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(aG, float64(2.147483648e+09)) == 0 {
		goto K
	}
	gg = base.I32_trunc_sat_f64_s(aG)
bN:
	u = gg
bO:
	if u < gf {
		u = u << 1
		goto bO
	}
	if uint32(u) < 8193 {
		goto bP
	}
	m0 = Fn2566(m, u, 0)
	a = m.M
	al = m0
i:
	gi = 2147483647
	if uint32(al) < uint32(gi) {
		goto bQ
	}
	cm = gi
bR:
	i3 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(i3, float64(0)) != 0 {
		goto L
	}
	m8 = 0
	m9 = *(*int32)(unsafe.Add(a, _consts[58]))
	gj = m9 << 3
	if gj == m8 {
		goto L
	}
	gk = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, gk+cm, gk+base.I32_trunc_sat_f64_u(i3), gj)
L:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	na = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(cm)
	*(*int32)(unsafe.Add(a, _consts[59])) = u
bK:
	jn = 0
	*(*int64)(unsafe.Add(a, uint32(ge)+8)) = jn
	*(*int64)(unsafe.Add(a, uint32(ge))) = jn
	nb = 0
	nc = *(*int32)(unsafe.Add(a, _consts[58]))
	pF = *(*float64)(unsafe.Add(a, _consts[60]))
	gl = nc<<3 + base.I32_trunc_sat_f64_u(pF)
	gm = 2147483647
	if uint32(gl) < uint32(gm) {
		goto bS
	}
	gn = gm
bT:
	*(*int64)(unsafe.Add(a, uint32(d+gn))) = 35227321769984
	nd = 0
	gp = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = gp + 1
	gq = b + 144
	gr = (gp + 2) << 3
	cn = *(*int32)(unsafe.Add(a, _consts[59]))
	if gr <= cn {
		goto bU
	}
	if cn != 0 {
		goto bV
	}
	aH = float64(4096)
bW:
	if base.F64_gt(aH, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(aH, float64(2.147483648e+09)) == 0 {
		goto M
	}
	gs = base.I32_trunc_sat_f64_s(aH)
bX:
	v = gs
bY:
	if v < gr {
		v = v << 1
		goto bY
	}
	if uint32(v) < 8193 {
		goto bZ
	}
	nf = Fn2566(m, v, 0)
	a = m.M
	am = nf
j:
	gu = 2147483647
	if uint32(am) < uint32(gu) {
		goto b0
	}
	cp = gu
b1:
	i4 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(i4, float64(0)) != 0 {
		goto N
	}
	nn = 0
	no = *(*int32)(unsafe.Add(a, _consts[58]))
	gv = no << 3
	if gv == nn {
		goto N
	}
	gw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, gw+cp, gw+base.I32_trunc_sat_f64_u(i4), gv)
N:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	np = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(cp)
	*(*int32)(unsafe.Add(a, _consts[59])) = v
bU:
	jo = 0
	*(*int64)(unsafe.Add(a, uint32(gq)+8)) = jo
	*(*int64)(unsafe.Add(a, uint32(gq))) = jo
	nq = 0
	nr = *(*int32)(unsafe.Add(a, _consts[58]))
	pG = *(*float64)(unsafe.Add(a, _consts[60]))
	gx = nr<<3 + base.I32_trunc_sat_f64_u(pG)
	gy = 2147483647
	if uint32(gx) < uint32(gy) {
		goto b2
	}
	gz = gy
b3:
	*(*int64)(unsafe.Add(a, uint32(d+gz))) = 35360465756200
	ns = 0
	gA = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = gA + 1
	gB = b + 144
	gC = (gA + 2) << 3
	cq = *(*int32)(unsafe.Add(a, _consts[59]))
	if gC <= cq {
		goto b4
	}
	if cq != 0 {
		goto b5
	}
	aI = float64(4096)
b6:
	if base.F64_gt(aI, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(aI, float64(2.147483648e+09)) == 0 {
		goto O
	}
	gD = base.I32_trunc_sat_f64_s(aI)
b7:
	w = gD
b8:
	if w < gC {
		w = w << 1
		goto b8
	}
	if uint32(w) < 8193 {
		goto b9
	}
	nu = Fn2566(m, w, 0)
	a = m.M
	an = nu
k:
	gF = 2147483647
	if uint32(an) < uint32(gF) {
		goto ca
	}
	cs = gF
cb:
	i5 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(i5, float64(0)) != 0 {
		goto P
	}
	nC = 0
	nD = *(*int32)(unsafe.Add(a, _consts[58]))
	gG = nD << 3
	if gG == nC {
		goto P
	}
	gH = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, gH+cs, gH+base.I32_trunc_sat_f64_u(i5), gG)
P:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	nE = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(cs)
	*(*int32)(unsafe.Add(a, _consts[59])) = w
b4:
	jp = 0
	*(*int64)(unsafe.Add(a, uint32(gB)+8)) = jp
	*(*int64)(unsafe.Add(a, uint32(gB))) = jp
	nF = 0
	nG = *(*int32)(unsafe.Add(a, _consts[58]))
	pH = *(*float64)(unsafe.Add(a, _consts[60]))
	gI = nG<<3 + base.I32_trunc_sat_f64_u(pH)
	gJ = 2147483647
	if uint32(gI) < uint32(gJ) {
		goto cc
	}
	gK = gJ
cd:
	*(*int64)(unsafe.Add(a, uint32(d+gK))) = 35386235559983
	nH = 0
	gL = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = gL + 1
	gM = b + 144
	gN = (gL + 2) << 3
	ct = *(*int32)(unsafe.Add(a, _consts[59]))
	if gN <= ct {
		goto ce
	}
	if ct != 0 {
		goto cf
	}
	aJ = float64(4096)
cg:
	if base.F64_gt(aJ, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(aJ, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	gO = base.I32_trunc_sat_f64_s(aJ)
ch:
	x = gO
ci:
	if x < gN {
		x = x << 1
		goto ci
	}
	if uint32(x) < 8193 {
		goto cj
	}
	nJ = Fn2566(m, x, 0)
	a = m.M
	ao = nJ
l:
	gQ = 2147483647
	if uint32(ao) < uint32(gQ) {
		goto ck
	}
	cv = gQ
cl:
	i6 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(i6, float64(0)) != 0 {
		goto R
	}
	nR = 0
	nS = *(*int32)(unsafe.Add(a, _consts[58]))
	gR = nS << 3
	if gR == nR {
		goto R
	}
	gS = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, gS+cv, gS+base.I32_trunc_sat_f64_u(i6), gR)
R:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	nT = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(cv)
	*(*int32)(unsafe.Add(a, _consts[59])) = x
ce:
	jq = 0
	*(*int64)(unsafe.Add(a, uint32(gM)+8)) = jq
	*(*int64)(unsafe.Add(a, uint32(gM))) = jq
	nU = 0
	nV = *(*int32)(unsafe.Add(a, _consts[58]))
	pI = *(*float64)(unsafe.Add(a, _consts[60]))
	gT = nV<<3 + base.I32_trunc_sat_f64_u(pI)
	gU = 2147483647
	if uint32(gT) < uint32(gU) {
		goto cm
	}
	gV = gU
cn:
	*(*int64)(unsafe.Add(a, uint32(d+gV))) = 35592393990239
	nW = 0
	gW = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = gW + 1
	gX = b + 144
	gY = (gW + 2) << 3
	cw = *(*int32)(unsafe.Add(a, _consts[59]))
	if gY <= cw {
		goto co
	}
	if cw != 0 {
		goto cp
	}
	aK = float64(4096)
cq:
	if base.F64_gt(aK, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(aK, float64(2.147483648e+09)) == 0 {
		goto S
	}
	gZ = base.I32_trunc_sat_f64_s(aK)
cr:
	y = gZ
cs:
	if y < gY {
		y = y << 1
		goto cs
	}
	if uint32(y) < 8193 {
		goto ct
	}
	nY = Fn2566(m, y, 0)
	a = m.M
	ap = nY
m:
	g1 = 2147483647
	if uint32(ap) < uint32(g1) {
		goto cu
	}
	cy = g1
cv:
	i7 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(i7, float64(0)) != 0 {
		goto T
	}
	n6 = 0
	n7 = *(*int32)(unsafe.Add(a, _consts[58]))
	g2 = n7 << 3
	if g2 == n6 {
		goto T
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, g3+cy, g3+base.I32_trunc_sat_f64_u(i7), g2)
T:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	n8 = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(cy)
	*(*int32)(unsafe.Add(a, _consts[59])) = y
co:
	jr = 0
	*(*int64)(unsafe.Add(a, uint32(gX)+8)) = jr
	*(*int64)(unsafe.Add(a, uint32(gX))) = jr
	n9 = 0
	oa = *(*int32)(unsafe.Add(a, _consts[58]))
	pJ = *(*float64)(unsafe.Add(a, _consts[60]))
	g4 = oa<<3 + base.I32_trunc_sat_f64_u(pJ)
	g5 = 2147483647
	if uint32(g4) < uint32(g5) {
		goto cw
	}
	g6 = g5
cx:
	*(*int64)(unsafe.Add(a, uint32(d+g6))) = 52776558145536
	ob = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = g7 + 1
	g8 = b + 144
	g9 = (g7 + 2) << 3
	cz = *(*int32)(unsafe.Add(a, _consts[59]))
	if g9 <= cz {
		goto cy
	}
	if cz != 0 {
		goto cz
	}
	aL = float64(4096)
cA:
	if base.F64_gt(aL, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(aL, float64(2.147483648e+09)) == 0 {
		goto U
	}
	ha = base.I32_trunc_sat_f64_s(aL)
cB:
	z = ha
cC:
	if z < g9 {
		z = z << 1
		goto cC
	}
	if uint32(z) < 8193 {
		goto cD
	}
	od = Fn2566(m, z, 0)
	a = m.M
	aq = od
n:
	hc = 2147483647
	if uint32(aq) < uint32(hc) {
		goto cE
	}
	cB = hc
cF:
	i8 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(i8, float64(0)) != 0 {
		goto V
	}
	ol = 0
	om = *(*int32)(unsafe.Add(a, _consts[58]))
	hd = om << 3
	if hd == ol {
		goto V
	}
	he = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, he+cB, he+base.I32_trunc_sat_f64_u(i8), hd)
V:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	on = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(cB)
	*(*int32)(unsafe.Add(a, _consts[59])) = z
cy:
	js = 0
	*(*int64)(unsafe.Add(a, uint32(g8)+8)) = js
	*(*int64)(unsafe.Add(a, uint32(g8))) = js
	oo = 0
	op = *(*int32)(unsafe.Add(a, _consts[58]))
	pK = *(*float64)(unsafe.Add(a, _consts[60]))
	hf = op<<3 + base.I32_trunc_sat_f64_u(pK)
	hg = 2147483647
	if uint32(hf) < uint32(hg) {
		goto cG
	}
	hh = hg
cH:
	*(*int64)(unsafe.Add(a, uint32(d+hh))) = 280371170180863
	oq = 0
	or = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = or + 1
	if l0 != 83 {
		e = 10
		goto a
	}
	hi = 10 + c
	os = 0
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	pL = *(*float64)(unsafe.Add(a, _consts[60]))
	cD = base.I32_trunc_sat_f64_u(pL)
	hj = cC + cD
	X = c + 1
cI:
	cE = X << 3
	hk = hj + cE
	ot = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	if X <= c {
		cF = cE
		goto W
	}
	ar = cE
	hm = X + -1
cJ:
	hn = hj + ar
	ho = *(*int32)(unsafe.Add(a, uint32(hn+-8)))
	if ho <= hl {
		cF = ar
		goto W
	}
	hp = cD + ar
	hq = 2147483647
	if uint32(hp) < uint32(hq) {
		goto cK
	}
	hr = hq
cL:
	hs = cC + hr
	ou = *(*int32)(unsafe.Add(a, uint32(hn+-4)))
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = ou
	*(*int32)(unsafe.Add(a, uint32(hs))) = ho
	ht = ar + -8
	hu = hm + -1
	if c <= hu {
		ar = ht
		hm = hu
		goto cJ
	}
	cF = ht
W:
	hv = cF + cD
	hw = 2147483647
	if uint32(hv) < uint32(hw) {
		goto cM
	}
	hx = hw
cN:
	hy = cC + hx
	*(*int32)(unsafe.Add(a, uint32(hy)+4)) = ot
	*(*int32)(unsafe.Add(a, uint32(hy))) = hl
	hz = X + 1
	if hz < X {
		goto cO
	}
	cG = hz
cP:
	if cG < hi {
		X = cG
		goto cI
	}
	ov = 0
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	pM = *(*float64)(unsafe.Add(a, _consts[60]))
	bg = base.I32_trunc_sat_f64_u(pM)
	hA = bf + bg
	bh = bf + (bg + c<<3)
	Y = c
	hB = c
cQ:
	cH = Y << 3
	cI = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	hC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if Y <= c {
		goto X
	}
	hD = *(*int32)(unsafe.Add(a, uint32(hA+cH+-4)))
	if hD+1 < hC {
		goto X
	}
	if cI <= hD {
		as = Y
		goto Y
	}
	hE = cH + -8
	ow = *(*int32)(unsafe.Add(a, uint32(hA+hE)))
	hF = hE + bg
	hG = 2147483647
	if uint32(hF) < uint32(hG) {
		goto cR
	}
	hH = hG
cS:
	hI = bf + hH
	*(*int32)(unsafe.Add(a, uint32(hI)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(hI))) = ow
	as = Y
Y:
	hN = hB + 1
	if hN < hi {
		bh = bh + 8
		Y = as
		hB = hN
		goto cQ
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = as
	cJ = as - c
	cK = 1114111
	ox = 0
	oy = m.G0
	bi = oy - 16
	m.G0 = bi
	cL = *(*int32)(unsafe.Add(a, _consts[58]))
	if cJ < 1 {
		bl = ox
		cP = cL
		goto Z
	}
	oz = 0
	hO = *(*int32)(unsafe.Add(a, _consts[1]))
	pN = *(*float64)(unsafe.Add(a, _consts[60]))
	bj = hO + c<<3
	cM = c + 1
	cN = oz
	hP = cL
	cZ = pN
cT:
	hQ = base.I32_trunc_sat_f64_u(cZ)
	hR = *(*int32)(unsafe.Add(a, uint32(bj+hQ)))
	if hR <= cN {
		bk = hP
		ja = cZ
		hY = hQ
		goto cU
	}
	Fn1145(m, bi, 1)
	a = m.M
	oA = 0
	oB = *(*int32)(unsafe.Add(a, _consts[58]))
	i9 = *(*float64)(unsafe.Add(a, _consts[60]))
	hS = base.I32_trunc_sat_f64_u(i9)
	hT = oB<<3 + hS
	hU = 2147483647
	if uint32(hT) < uint32(hU) {
		goto cV
	}
	hV = hU
cW:
	hW = hO + hV
	*(*int32)(unsafe.Add(a, uint32(hW)+4)) = hR + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = cN
	oC = 0
	oD = *(*int32)(unsafe.Add(a, _consts[58]))
	hX = oD + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = hX
	bk = hX
	ja = i9
	hY = hS
cU:
	hZ = *(*int32)(unsafe.Add(a, uint32(bj+hY+4)))
	cO = hZ + 1
	if cK <= hZ {
		bl = cO
		cP = bk
		goto Z
	}
	if cM < cJ+c {
		bj = bj + 8
		cM = cM + 1
		cN = cO
		hP = bk
		cZ = ja
		goto cT
	}
	bl = cO
	cP = bk
Z:
	if cK < bl {
		h5 = cP
		goto cX
	}
	Fn1145(m, bi, 1)
	a = m.M
	oE = 0
	oF = *(*int32)(unsafe.Add(a, _consts[1]))
	oG = *(*int32)(unsafe.Add(a, _consts[58]))
	pO = *(*float64)(unsafe.Add(a, _consts[60]))
	h0 = oG<<3 + base.I32_trunc_sat_f64_u(pO)
	h1 = 2147483647
	if uint32(h0) < uint32(h1) {
		goto cY
	}
	h2 = h1
cZ:
	h3 = oF + h2
	*(*int32)(unsafe.Add(a, uint32(h3)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(h3))) = bl
	oH = 0
	oI = *(*int32)(unsafe.Add(a, _consts[58]))
	h4 = oI + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = h4
	h5 = h4
cX:
	m.G0 = bi + 16
	cQ = h5 - cL
	h6 = cQ << 3
	if h6 == 0 {
		goto c0
	}
	pP = *(*float64)(unsafe.Add(a, _consts[60]))
	h7 = d + base.I32_trunc_sat_f64_u(pP)
	h8 = 3
	base.MemoryCopy(m, h7+c<<(uint(h8)%32), h7+(cJ+c)<<(uint(h8)%32), h6)
c0:
	*(*int32)(unsafe.Add(a, _consts[58])) = cQ + c
	e = cQ
	goto a
aQ:
	dB = b + 144
	j9 = 0
	ka = *(*int32)(unsafe.Add(a, _consts[58]))
	dC = (ka + 1) << 3
	bA = *(*int32)(unsafe.Add(a, _consts[59]))
	if dC <= bA {
		goto c1
	}
	if bA != 0 {
		goto c2
	}
	aw = float64(4096)
c3:
	if base.F64_gt(aw, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(aw, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	dD = base.I32_trunc_sat_f64_s(aw)
c4:
	i = dD
c5:
	if i < dC {
		i = i << 1
		goto c5
	}
	if uint32(i) < 8193 {
		goto c6
	}
	kc = Fn2566(m, i, 0)
	a = m.M
	aa = kc
o:
	dF = 2147483647
	if uint32(aa) < uint32(dF) {
		goto c7
	}
	bC = dF
c8:
	iR = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(iR, float64(0)) != 0 {
		goto ab
	}
	kk = 0
	kl = *(*int32)(unsafe.Add(a, _consts[58]))
	dG = kl << 3
	if dG == kk {
		goto ab
	}
	dH = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dH+bC, dH+base.I32_trunc_sat_f64_u(iR), dG)
ab:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	km = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(bC)
	*(*int32)(unsafe.Add(a, _consts[59])) = i
c1:
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = jd
	*(*int64)(unsafe.Add(a, uint32(dB))) = jd
	kn = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	ko = *(*int32)(unsafe.Add(a, _consts[58]))
	pq = *(*float64)(unsafe.Add(a, _consts[60]))
	dI = ko<<3 + base.I32_trunc_sat_f64_u(pq)
	dJ = 2147483647
	if uint32(dI) < uint32(dJ) {
		goto c9
	}
	dK = dJ
da:
	*(*int64)(unsafe.Add(a, uint32(j+dK))) = 244813135920
	kp = 0
	dL = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = dL + 1
	dM = b + 144
	dN = (dL + 2) << 3
	bD = *(*int32)(unsafe.Add(a, _consts[59]))
	if dN <= bD {
		goto db
	}
	if bD != 0 {
		goto dc
	}
	ax = float64(4096)
dd:
	if base.F64_gt(ax, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(ax, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	dO = base.I32_trunc_sat_f64_s(ax)
de:
	k = dO
df:
	if k < dN {
		k = k << 1
		goto df
	}
	if uint32(k) < 8193 {
		goto dg
	}
	kr = Fn2566(m, k, 0)
	a = m.M
	ab = kr
p:
	dQ = 2147483647
	if uint32(ab) < uint32(dQ) {
		goto dh
	}
	bF = dQ
di:
	iS = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(iS, float64(0)) != 0 {
		goto ad
	}
	kz = 0
	kA = *(*int32)(unsafe.Add(a, _consts[58]))
	dR = kA << 3
	if dR == kz {
		goto ad
	}
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dS+bF, dS+base.I32_trunc_sat_f64_u(iS), dR)
ad:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	kB = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(bF)
	*(*int32)(unsafe.Add(a, _consts[59])) = k
db:
	je = 0
	*(*int64)(unsafe.Add(a, uint32(dM)+8)) = je
	*(*int64)(unsafe.Add(a, uint32(dM))) = je
	kC = 0
	kD = *(*int32)(unsafe.Add(a, _consts[58]))
	pr = *(*float64)(unsafe.Add(a, _consts[60]))
	dT = kD<<3 + base.I32_trunc_sat_f64_u(pr)
	dU = 2147483647
	if uint32(dT) < uint32(dU) {
		goto dj
	}
	dV = dU
dk:
	*(*int64)(unsafe.Add(a, uint32(j+dV))) = 386547056705
	kE = 0
	dW = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = dW + 1
	dX = b + 144
	dY = (dW + 2) << 3
	bG = *(*int32)(unsafe.Add(a, _consts[59]))
	if dY <= bG {
		goto dl
	}
	if bG != 0 {
		goto dm
	}
	ay = float64(4096)
dn:
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	dZ = base.I32_trunc_sat_f64_s(ay)
do:
	l = dZ
dp:
	if l < dY {
		l = l << 1
		goto dp
	}
	if uint32(l) < 8193 {
		goto dq
	}
	kG = Fn2566(m, l, 0)
	a = m.M
	ac = kG
q:
	d1 = 2147483647
	if uint32(ac) < uint32(d1) {
		goto dr
	}
	bI = d1
ds:
	iT = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(iT, float64(0)) != 0 {
		goto af
	}
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[58]))
	d2 = kP << 3
	if d2 == kO {
		goto af
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, d3+bI, d3+base.I32_trunc_sat_f64_u(iT), d2)
af:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	kQ = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(bI)
	*(*int32)(unsafe.Add(a, _consts[59])) = l
dl:
	jf = 0
	*(*int64)(unsafe.Add(a, uint32(dX)+8)) = jf
	*(*int64)(unsafe.Add(a, uint32(dX))) = jf
	kR = 0
	kS = *(*int32)(unsafe.Add(a, _consts[58]))
	ps = *(*float64)(unsafe.Add(a, _consts[60]))
	d4 = kS<<3 + base.I32_trunc_sat_f64_u(ps)
	d5 = 2147483647
	if uint32(d4) < uint32(d5) {
		goto dt
	}
	d6 = d5
du:
	*(*int64)(unsafe.Add(a, uint32(j+d6))) = 408021893215
	kT = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = d7 + 1
	d8 = b + 144
	d9 = (d7 + 2) << 3
	bJ = *(*int32)(unsafe.Add(a, _consts[59]))
	if d9 <= bJ {
		goto dv
	}
	if bJ != 0 {
		goto dw
	}
	az = float64(4096)
dx:
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	ea = base.I32_trunc_sat_f64_s(az)
dy:
	n = ea
dz:
	if n < d9 {
		n = n << 1
		goto dz
	}
	if uint32(n) < 8193 {
		goto dA
	}
	kV = Fn2566(m, n, 0)
	a = m.M
	ad = kV
r:
	ec = 2147483647
	if uint32(ad) < uint32(ec) {
		goto dB
	}
	bL = ec
dC:
	iU = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(iU, float64(0)) != 0 {
		goto ah
	}
	k3 = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[58]))
	ed = k4 << 3
	if ed == k3 {
		goto ah
	}
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ee+bL, ee+base.I32_trunc_sat_f64_u(iU), ed)
ah:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	k5 = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(bL)
	*(*int32)(unsafe.Add(a, _consts[59])) = n
dv:
	jg = 0
	*(*int64)(unsafe.Add(a, uint32(d8)+8)) = jg
	*(*int64)(unsafe.Add(a, uint32(d8))) = jg
	k6 = 0
	k7 = *(*int32)(unsafe.Add(a, _consts[58]))
	pt = *(*float64)(unsafe.Add(a, _consts[60]))
	ef = k7<<3 + base.I32_trunc_sat_f64_u(pt)
	eg = 2147483647
	if uint32(ef) < uint32(eg) {
		goto dD
	}
	eh = eg
dE:
	*(*int64)(unsafe.Add(a, uint32(j+eh))) = 523986010209
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = k9 + 1
	ei = 4
	ej = *(*int32)(unsafe.Add(a, _consts[62]))
	if ej&144 == k8 {
		J = ei
		goto ai
	}
	if ej&2 == 0 {
		J = ei
		goto ai
	}
	ek = b + 144
	la = 0
	lb = *(*int32)(unsafe.Add(a, _consts[58]))
	el = (lb + 1) << 3
	bM = *(*int32)(unsafe.Add(a, _consts[59]))
	if el <= bM {
		goto dF
	}
	if bM != 0 {
		goto dG
	}
	aA = float64(4096)
dH:
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto aj
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto aj
	}
	em = base.I32_trunc_sat_f64_s(aA)
dI:
	o = em
dJ:
	if o < el {
		o = o << 1
		goto dJ
	}
	if uint32(o) < 8193 {
		goto dK
	}
	ld = Fn2566(m, o, 0)
	a = m.M
	ae = ld
s:
	eo = 2147483647
	if uint32(ae) < uint32(eo) {
		goto dL
	}
	bO = eo
dM:
	iV = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(iV, float64(0)) != 0 {
		goto ak
	}
	ll = 0
	lm = *(*int32)(unsafe.Add(a, _consts[58]))
	ep = lm << 3
	if ep == ll {
		goto ak
	}
	eq = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, eq+bO, eq+base.I32_trunc_sat_f64_u(iV), ep)
ak:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	ln = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(bO)
	*(*int32)(unsafe.Add(a, _consts[59])) = o
dF:
	jh = 0
	*(*int64)(unsafe.Add(a, uint32(ek)+8)) = jh
	*(*int64)(unsafe.Add(a, uint32(ek))) = jh
	lo = 0
	lp = *(*int32)(unsafe.Add(a, _consts[58]))
	pu = *(*float64)(unsafe.Add(a, _consts[60]))
	er = lp<<3 + base.I32_trunc_sat_f64_u(pu)
	es = 2147483647
	if uint32(er) < uint32(es) {
		goto dN
	}
	et = es
dO:
	*(*int64)(unsafe.Add(a, uint32(j+et))) = 1644972474751
	lq = 0
	eu = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = eu + 1
	ev = b + 144
	ew = (eu + 2) << 3
	bP = *(*int32)(unsafe.Add(a, _consts[59]))
	if ew <= bP {
		goto dP
	}
	if bP != 0 {
		goto dQ
	}
	aB = float64(4096)
dR:
	if base.F64_gt(aB, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(aB, float64(2.147483648e+09)) == 0 {
		goto al
	}
	ex = base.I32_trunc_sat_f64_s(aB)
dS:
	p = ex
dT:
	if p < ew {
		p = p << 1
		goto dT
	}
	if uint32(p) < 8193 {
		goto dU
	}
	ls = Fn2566(m, p, 0)
	a = m.M
	af = ls
t:
	ez = 2147483647
	if uint32(af) < uint32(ez) {
		goto dV
	}
	bR = ez
dW:
	iW = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(iW, float64(0)) != 0 {
		goto am
	}
	lA = 0
	lB = *(*int32)(unsafe.Add(a, _consts[58]))
	eA = lB << 3
	if eA == lA {
		goto am
	}
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, eB+bR, eB+base.I32_trunc_sat_f64_u(iW), eA)
am:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	lC = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(bR)
	*(*int32)(unsafe.Add(a, _consts[59])) = p
dP:
	ji = 0
	*(*int64)(unsafe.Add(a, uint32(ev)+8)) = ji
	*(*int64)(unsafe.Add(a, uint32(ev))) = ji
	lD = 0
	lE = *(*int32)(unsafe.Add(a, _consts[58]))
	pv = *(*float64)(unsafe.Add(a, _consts[60]))
	eC = lE<<3 + base.I32_trunc_sat_f64_u(pv)
	eD = 2147483647
	if uint32(eC) < uint32(eD) {
		goto dX
	}
	eE = eD
dY:
	*(*int64)(unsafe.Add(a, uint32(j+eE))) = 36464272351530
	lF = 0
	lG = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = lG + 1
	J = 6
ai:
	if l0 != 87 {
		e = J
		goto a
	}
	eF = J + c
	if J < 2 {
		goto dZ
	}
	lH = 0
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	pw = *(*float64)(unsafe.Add(a, _consts[60]))
	bT = base.I32_trunc_sat_f64_u(pw)
	eG = bS + bT
	K = c + 1
d0:
	bU = K << 3
	eH = eG + bU
	lI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if K <= c {
		bV = bU
		goto an
	}
	ag = bU
	eJ = K + -1
d1:
	eK = eG + ag
	eL = *(*int32)(unsafe.Add(a, uint32(eK+-8)))
	if eL <= eI {
		bV = ag
		goto an
	}
	eM = bT + ag
	eN = 2147483647
	if uint32(eM) < uint32(eN) {
		goto d2
	}
	eO = eN
d3:
	eP = bS + eO
	lJ = *(*int32)(unsafe.Add(a, uint32(eK+-4)))
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = lJ
	*(*int32)(unsafe.Add(a, uint32(eP))) = eL
	eQ = ag + -8
	eR = eJ + -1
	if c <= eR {
		ag = eQ
		eJ = eR
		goto d1
	}
	bV = eQ
an:
	eS = bV + bT
	eT = 2147483647
	if uint32(eS) < uint32(eT) {
		goto d4
	}
	eU = eT
d5:
	eV = bS + eU
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = lI
	*(*int32)(unsafe.Add(a, uint32(eV))) = eI
	eW = K + 1
	if eW < K {
		goto d6
	}
	bW = eW
d7:
	if bW < eF {
		K = bW
		goto d0
	}
dZ:
	if J < 1 {
		bZ = c
		goto d8
	}
	lK = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	px = *(*float64)(unsafe.Add(a, _consts[60]))
	aY = base.I32_trunc_sat_f64_u(px)
	eX = aX + aY
	aZ = aX + (aY + c<<3)
	L = c
	eY = c
d9:
	bX = L << 3
	bY = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if L <= c {
		goto ao
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(eX+bX+-4)))
	if e0+1 < eZ {
		goto ao
	}
	if bY <= e0 {
		a0 = L
		goto ap
	}
	e1 = bX + -8
	lL = *(*int32)(unsafe.Add(a, uint32(eX+e1)))
	e2 = e1 + aY
	e3 = 2147483647
	if uint32(e2) < uint32(e3) {
		goto ea
	}
	e4 = e3
eb:
	e5 = aX + e4
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(e5))) = lL
	a0 = L
ap:
	fa = eY + 1
	if fa < eF {
		aZ = aZ + 8
		L = a0
		eY = fa
		goto d9
	}
	bZ = a0
d8:
	*(*int32)(unsafe.Add(a, _consts[58])) = bZ
	b0 = bZ - c
	b1 = 1114111
	lM = 0
	lN = m.G0
	a1 = lN - 16
	m.G0 = a1
	b2 = *(*int32)(unsafe.Add(a, _consts[58]))
	if b0 < 1 {
		a4 = lM
		b6 = b2
		goto aq
	}
	lO = 0
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	py = *(*float64)(unsafe.Add(a, _consts[60]))
	a2 = fb + c<<3
	b3 = c + 1
	b4 = lO
	fc = b2
	cY = py
ec:
	fd = base.I32_trunc_sat_f64_u(cY)
	fe = *(*int32)(unsafe.Add(a, uint32(a2+fd)))
	if fe <= b4 {
		a3 = fc
		iY = cY
		fl = fd
		goto ed
	}
	Fn1145(m, a1, 1)
	a = m.M
	lP = 0
	lQ = *(*int32)(unsafe.Add(a, _consts[58]))
	iX = *(*float64)(unsafe.Add(a, _consts[60]))
	ff = base.I32_trunc_sat_f64_u(iX)
	fg = lQ<<3 + ff
	fh = 2147483647
	if uint32(fg) < uint32(fh) {
		goto ee
	}
	fi = fh
ef:
	fj = fb + fi
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = fe + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = b4
	lR = 0
	lS = *(*int32)(unsafe.Add(a, _consts[58]))
	fk = lS + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = fk
	a3 = fk
	iY = iX
	fl = ff
ed:
	fm = *(*int32)(unsafe.Add(a, uint32(a2+fl+4)))
	b5 = fm + 1
	if b1 <= fm {
		a4 = b5
		b6 = a3
		goto aq
	}
	if b3 < b0+c {
		a2 = a2 + 8
		b3 = b3 + 1
		b4 = b5
		fc = a3
		cY = iY
		goto ec
	}
	a4 = b5
	b6 = a3
aq:
	if b1 < a4 {
		fs = b6
		goto eg
	}
	Fn1145(m, a1, 1)
	a = m.M
	lT = 0
	lU = *(*int32)(unsafe.Add(a, _consts[1]))
	lV = *(*int32)(unsafe.Add(a, _consts[58]))
	pz = *(*float64)(unsafe.Add(a, _consts[60]))
	fn = lV<<3 + base.I32_trunc_sat_f64_u(pz)
	fo = 2147483647
	if uint32(fn) < uint32(fo) {
		goto eh
	}
	fp = fo
ei:
	fq = lU + fp
	*(*int32)(unsafe.Add(a, uint32(fq)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(fq))) = a4
	lW = 0
	lX = *(*int32)(unsafe.Add(a, _consts[58]))
	fr = lX + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = fr
	fs = fr
eg:
	m.G0 = a1 + 16
	b7 = fs - b2
	ft = b7 << 3
	if ft == 0 {
		goto ej
	}
	pA = *(*float64)(unsafe.Add(a, _consts[60]))
	fu = j + base.I32_trunc_sat_f64_u(pA)
	fv = 3
	base.MemoryCopy(m, fu+c<<(uint(fv)%32), fu+(b0+c)<<(uint(fv)%32), ft)
ej:
	*(*int32)(unsafe.Add(a, _consts[58])) = b7 + c
	e = b7
	goto a
aa:
	kb = Fn2553(m, aw)
	a = m.M
	dD = kb
	goto c4
c2:
	aw = base.F64_convert_i32_s(bA)
	goto c3
c6:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[49]))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1)+uint32(_consts[3]))))
	bB = dE * 12
	D = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[4])))
	kd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[5])))
	if uint32(kd) <= uint32(D) {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[4]))) = D + aR
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[6]))
	kg = 254
	*(*uint8)(unsafe.Add(a, uint32(kf+int32(uint32(D)>>4)))) = uint8(kg)
	if aR == ke {
		aa = D
		goto o
	}
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ki+D, kh, aR)
	aa = D
	goto o
ek:
	kj = Fn2566(m, aR, 0)
	a = m.M
	aa = kj
	goto o
c7:
	bC = aa
	goto c8
c9:
	dK = dI
	goto da
ac:
	kq = Fn2553(m, ax)
	a = m.M
	dO = kq
	goto de
dc:
	ax = base.F64_convert_i32_s(bD)
	goto dd
dg:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[49]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(dP<<1)+uint32(_consts[3]))))
	bE = dP * 12
	E = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[4])))
	ks = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[5])))
	if uint32(ks) <= uint32(E) {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[4]))) = E + aS
	kt = 0
	ku = *(*int32)(unsafe.Add(a, _consts[6]))
	kv = 254
	*(*uint8)(unsafe.Add(a, uint32(ku+int32(uint32(E)>>4)))) = uint8(kv)
	if aS == kt {
		ab = E
		goto p
	}
	kw = 0
	kx = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, kx+E, kw, aS)
	ab = E
	goto p
el:
	ky = Fn2566(m, aS, 0)
	a = m.M
	ab = ky
	goto p
dh:
	bF = ab
	goto di
dj:
	dV = dT
	goto dk
ae:
	kF = Fn2553(m, ay)
	a = m.M
	dZ = kF
	goto do
dm:
	ay = base.F64_convert_i32_s(bG)
	goto dn
dq:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[49]))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d0<<1)+uint32(_consts[3]))))
	bH = d0 * 12
	F = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
	kH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[5])))
	if uint32(kH) <= uint32(F) {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4]))) = F + aT
	kI = 0
	kJ = *(*int32)(unsafe.Add(a, _consts[6]))
	kK = 254
	*(*uint8)(unsafe.Add(a, uint32(kJ+int32(uint32(F)>>4)))) = uint8(kK)
	if aT == kI {
		ac = F
		goto q
	}
	kL = 0
	kM = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, kM+F, kL, aT)
	ac = F
	goto q
em:
	kN = Fn2566(m, aT, 0)
	a = m.M
	ac = kN
	goto q
dr:
	bI = ac
	goto ds
dt:
	d6 = d4
	goto du
ag:
	kU = Fn2553(m, az)
	a = m.M
	ea = kU
	goto dy
dw:
	az = base.F64_convert_i32_s(bJ)
	goto dx
dA:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[49]))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(eb<<1)+uint32(_consts[3]))))
	bK = eb * 12
	G = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	kW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[5])))
	if uint32(kW) <= uint32(G) {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4]))) = G + aU
	kX = 0
	kY = *(*int32)(unsafe.Add(a, _consts[6]))
	kZ = 254
	*(*uint8)(unsafe.Add(a, uint32(kY+int32(uint32(G)>>4)))) = uint8(kZ)
	if aU == kX {
		ad = G
		goto r
	}
	k0 = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, k1+G, k0, aU)
	ad = G
	goto r
en:
	k2 = Fn2566(m, aU, 0)
	a = m.M
	ad = k2
	goto r
dB:
	bL = ad
	goto dC
dD:
	eh = ef
	goto dE
aj:
	lc = Fn2553(m, aA)
	a = m.M
	em = lc
	goto dI
dG:
	aA = base.F64_convert_i32_s(bM)
	goto dH
dK:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[49]))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(en<<1)+uint32(_consts[3]))))
	bN = en * 12
	H = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[4])))
	le = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	if uint32(le) <= uint32(H) {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[4]))) = H + aV
	lf = 0
	lg = *(*int32)(unsafe.Add(a, _consts[6]))
	lh = 254
	*(*uint8)(unsafe.Add(a, uint32(lg+int32(uint32(H)>>4)))) = uint8(lh)
	if aV == lf {
		ae = H
		goto s
	}
	li = 0
	lj = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, lj+H, li, aV)
	ae = H
	goto s
eo:
	lk = Fn2566(m, aV, 0)
	a = m.M
	ae = lk
	goto s
dL:
	bO = ae
	goto dM
dN:
	et = er
	goto dO
al:
	lr = Fn2553(m, aB)
	a = m.M
	ex = lr
	goto dS
dQ:
	aB = base.F64_convert_i32_s(bP)
	goto dR
dU:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[49]))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ey<<1)+uint32(_consts[3]))))
	bQ = ey * 12
	I = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4])))
	lt = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[5])))
	if uint32(lt) <= uint32(I) {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4]))) = I + aW
	lu = 0
	lv = *(*int32)(unsafe.Add(a, _consts[6]))
	lw = 254
	*(*uint8)(unsafe.Add(a, uint32(lv+int32(uint32(I)>>4)))) = uint8(lw)
	if aW == lu {
		af = I
		goto t
	}
	lx = 0
	ly = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ly+I, lx, aW)
	af = I
	goto t
ep:
	lz = Fn2566(m, aW, 0)
	a = m.M
	af = lz
	goto t
dV:
	bR = af
	goto dW
dX:
	eE = eC
	goto dY
d2:
	eO = eM
	goto d3
d4:
	eU = eS
	goto d5
d6:
	bW = 2147483647
	goto d7
ao:
	e6 = bX + aY
	e7 = 2147483647
	if uint32(e6) < uint32(e7) {
		goto eq
	}
	e8 = e7
er:
	e9 = aX + e8
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(e9))) = eZ
	a0 = L + 1
	goto ap
ea:
	e4 = e2
	goto eb
eq:
	e8 = e6
	goto er
ee:
	fi = fg
	goto ef
eh:
	fp = fn
	goto ei
C:
	l1 = Fn2553(m, aC)
	a = m.M
	fy = l1
	goto a9
a7:
	aC = base.F64_convert_i32_s(b8)
	goto a8
bb:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[49]))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(fz<<1)+uint32(_consts[3]))))
	b9 = fz * 12
	N = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[4])))
	l3 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[5])))
	if uint32(l3) <= uint32(N) {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[4]))) = N + a5
	l4 = 0
	l5 = *(*int32)(unsafe.Add(a, _consts[6]))
	l6 = 254
	*(*uint8)(unsafe.Add(a, uint32(l5+int32(uint32(N)>>4)))) = uint8(l6)
	if a5 == l4 {
		ah = N
		goto e
	}
	l7 = 0
	l8 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, l8+N, l7, a5)
	ah = N
	goto e
es:
	l9 = Fn2566(m, a5, 0)
	a = m.M
	ah = l9
	goto e
bc:
	ca = ah
	goto bd
be:
	fF = fD
	goto bf
E:
	mg = Fn2553(m, aD)
	a = m.M
	fJ = mg
	goto bj
bh:
	aD = base.F64_convert_i32_s(cb)
	goto bi
bl:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[49]))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(fK<<1)+uint32(_consts[3]))))
	cc = fK * 12
	O = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[4])))
	mi = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[5])))
	if uint32(mi) <= uint32(O) {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[4]))) = O + a6
	mj = 0
	mk = *(*int32)(unsafe.Add(a, _consts[6]))
	ml = 254
	*(*uint8)(unsafe.Add(a, uint32(mk+int32(uint32(O)>>4)))) = uint8(ml)
	if a6 == mj {
		ai = O
		goto f
	}
	mm = 0
	mn = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, mn+O, mm, a6)
	ai = O
	goto f
et:
	mo = Fn2566(m, a6, 0)
	a = m.M
	ai = mo
	goto f
bm:
	cd = ai
	goto bn
bo:
	fQ = fO
	goto bp
G:
	mv = Fn2553(m, aE)
	a = m.M
	fU = mv
	goto bt
br:
	aE = base.F64_convert_i32_s(ce)
	goto bs
bv:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[49]))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(fV<<1)+uint32(_consts[3]))))
	cf = fV * 12
	P = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[4])))
	mx = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[5])))
	if uint32(mx) <= uint32(P) {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[4]))) = P + a7
	my = 0
	mz = *(*int32)(unsafe.Add(a, _consts[6]))
	mA = 254
	*(*uint8)(unsafe.Add(a, uint32(mz+int32(uint32(P)>>4)))) = uint8(mA)
	if a7 == my {
		aj = P
		goto g
	}
	mB = 0
	mC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, mC+P, mB, a7)
	aj = P
	goto g
eu:
	mD = Fn2566(m, a7, 0)
	a = m.M
	aj = mD
	goto g
bw:
	cg = aj
	goto bx
by:
	f1 = fZ
	goto bz
I:
	mK = Fn2553(m, aF)
	a = m.M
	f5 = mK
	goto bD
bB:
	aF = base.F64_convert_i32_s(ch)
	goto bC
bF:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[49]))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(f6<<1)+uint32(_consts[3]))))
	ci = f6 * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[4])))
	mM = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[5])))
	if uint32(mM) <= uint32(Q) {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[4]))) = Q + a8
	mN = 0
	mO = *(*int32)(unsafe.Add(a, _consts[6]))
	mP = 254
	*(*uint8)(unsafe.Add(a, uint32(mO+int32(uint32(Q)>>4)))) = uint8(mP)
	if a8 == mN {
		ak = Q
		goto h
	}
	mQ = 0
	mR = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, mR+Q, mQ, a8)
	ak = Q
	goto h
ev:
	mS = Fn2566(m, a8, 0)
	a = m.M
	ak = mS
	goto h
bG:
	cj = ak
	goto bH
bI:
	gc = ga
	goto bJ
K:
	mZ = Fn2553(m, aG)
	a = m.M
	gg = mZ
	goto bN
bL:
	aG = base.F64_convert_i32_s(ck)
	goto bM
bP:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[49]))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(gh<<1)+uint32(_consts[3]))))
	cl = gh * 12
	R = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[4])))
	m1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[5])))
	if uint32(m1) <= uint32(R) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[4]))) = R + a9
	m2 = 0
	m3 = *(*int32)(unsafe.Add(a, _consts[6]))
	m4 = 254
	*(*uint8)(unsafe.Add(a, uint32(m3+int32(uint32(R)>>4)))) = uint8(m4)
	if a9 == m2 {
		al = R
		goto i
	}
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, m6+R, m5, a9)
	al = R
	goto i
ew:
	m7 = Fn2566(m, a9, 0)
	a = m.M
	al = m7
	goto i
bQ:
	cm = al
	goto bR
bS:
	gn = gl
	goto bT
M:
	ne = Fn2553(m, aH)
	a = m.M
	gs = ne
	goto bX
bV:
	aH = base.F64_convert_i32_s(cn)
	goto bW
bZ:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[49]))))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(gt<<1)+uint32(_consts[3]))))
	co = gt * 12
	S = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[4])))
	ng = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[5])))
	if uint32(ng) <= uint32(S) {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[4]))) = S + ba
	nh = 0
	ni = *(*int32)(unsafe.Add(a, _consts[6]))
	nj = 254
	*(*uint8)(unsafe.Add(a, uint32(ni+int32(uint32(S)>>4)))) = uint8(nj)
	if ba == nh {
		am = S
		goto j
	}
	nk = 0
	nl = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, nl+S, nk, ba)
	am = S
	goto j
ex:
	nm = Fn2566(m, ba, 0)
	a = m.M
	am = nm
	goto j
b0:
	cp = am
	goto b1
b2:
	gz = gx
	goto b3
O:
	nt = Fn2553(m, aI)
	a = m.M
	gD = nt
	goto b7
b5:
	aI = base.F64_convert_i32_s(cq)
	goto b6
b9:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[49]))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(gE<<1)+uint32(_consts[3]))))
	cr = gE * 12
	T = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[4])))
	nv = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[5])))
	if uint32(nv) <= uint32(T) {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[4]))) = T + bb
	nw = 0
	nx = *(*int32)(unsafe.Add(a, _consts[6]))
	ny = 254
	*(*uint8)(unsafe.Add(a, uint32(nx+int32(uint32(T)>>4)))) = uint8(ny)
	if bb == nw {
		an = T
		goto k
	}
	nz = 0
	nA = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, nA+T, nz, bb)
	an = T
	goto k
ey:
	nB = Fn2566(m, bb, 0)
	a = m.M
	an = nB
	goto k
ca:
	cs = an
	goto cb
cc:
	gK = gI
	goto cd
Q:
	nI = Fn2553(m, aJ)
	a = m.M
	gO = nI
	goto ch
cf:
	aJ = base.F64_convert_i32_s(ct)
	goto cg
cj:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[49]))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(gP<<1)+uint32(_consts[3]))))
	cu = gP * 12
	U = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[4])))
	nK = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[5])))
	if uint32(nK) <= uint32(U) {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[4]))) = U + bc
	nL = 0
	nM = *(*int32)(unsafe.Add(a, _consts[6]))
	nN = 254
	*(*uint8)(unsafe.Add(a, uint32(nM+int32(uint32(U)>>4)))) = uint8(nN)
	if bc == nL {
		ao = U
		goto l
	}
	nO = 0
	nP = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, nP+U, nO, bc)
	ao = U
	goto l
ez:
	nQ = Fn2566(m, bc, 0)
	a = m.M
	ao = nQ
	goto l
ck:
	cv = ao
	goto cl
cm:
	gV = gT
	goto cn
S:
	nX = Fn2553(m, aK)
	a = m.M
	gZ = nX
	goto cr
cp:
	aK = base.F64_convert_i32_s(cw)
	goto cq
ct:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[49]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(g0<<1)+uint32(_consts[3]))))
	cx = g0 * 12
	V = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[4])))
	nZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[5])))
	if uint32(nZ) <= uint32(V) {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[4]))) = V + bd
	n0 = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[6]))
	n2 = 254
	*(*uint8)(unsafe.Add(a, uint32(n1+int32(uint32(V)>>4)))) = uint8(n2)
	if bd == n0 {
		ap = V
		goto m
	}
	n3 = 0
	n4 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, n4+V, n3, bd)
	ap = V
	goto m
eA:
	n5 = Fn2566(m, bd, 0)
	a = m.M
	ap = n5
	goto m
cu:
	cy = ap
	goto cv
cw:
	g6 = g4
	goto cx
U:
	oc = Fn2553(m, aL)
	a = m.M
	ha = oc
	goto cB
cz:
	aL = base.F64_convert_i32_s(cz)
	goto cA
cD:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[49]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(hb<<1)+uint32(_consts[3]))))
	cA = hb * 12
	W = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[4])))
	oe = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[5])))
	if uint32(oe) <= uint32(W) {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[4]))) = W + be
	of = 0
	og = *(*int32)(unsafe.Add(a, _consts[6]))
	oh = 254
	*(*uint8)(unsafe.Add(a, uint32(og+int32(uint32(W)>>4)))) = uint8(oh)
	if be == of {
		aq = W
		goto n
	}
	oi = 0
	oj = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, oj+W, oi, be)
	aq = W
	goto n
eB:
	ok = Fn2566(m, be, 0)
	a = m.M
	aq = ok
	goto n
cE:
	cB = aq
	goto cF
cG:
	hh = hf
	goto cH
cK:
	hr = hp
	goto cL
cM:
	hx = hv
	goto cN
cO:
	cG = 2147483647
	goto cP
X:
	hJ = cH + bg
	hK = 2147483647
	if uint32(hJ) < uint32(hK) {
		goto eC
	}
	hL = hK
eD:
	hM = bf + hL
	*(*int32)(unsafe.Add(a, uint32(hM)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(hM))) = hC
	as = Y + 1
	goto Y
cR:
	hH = hF
	goto cS
eC:
	hL = hJ
	goto eD
cV:
	hV = hT
	goto cW
cY:
	h2 = h0
	goto cZ
y:
	ib = ia
	goto aS
aR:
	oR = 0
	oS = *(*int32)(unsafe.Add(a, _consts[1]))
	pS = *(*float64)(unsafe.Add(a, _consts[66]))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(oS+base.I32_trunc_sat_f64_u(pS)+at)+4)))
	ia = oT
	goto y
c:
	return 0
z:
	ie = id
	goto aU
aT:
	o1 = 0
	o2 = *(*int32)(unsafe.Add(a, _consts[1]))
	pV = *(*float64)(unsafe.Add(a, _consts[66]))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(o2+base.I32_trunc_sat_f64_u(pV)+au)+4)))
	id = o3
	goto z
ar:
	o5 = 0
	o6 = *(*int32)(unsafe.Add(a, _consts[1]))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6+in)))
	g = base.B2i32(o7 == o5)
	goto b
A:
	cR = 0
	if ik != 1 {
		g = cR
		goto b
	}
	if ij&-129 != 67 {
		g = cR
		goto b
	}
	p0 = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_ne(p0, float64(0)) != 0 {
		g = cR
		goto b
	}
	p1 = *(*float64)(unsafe.Add(a, uint32(B)))
	im = base.I32_trunc_sat_f64_u(p1)
	if im != 0 {
		in = im
		goto ar
	}
	g = 1
	goto b
aX:
	pZ = *(*float64)(unsafe.Add(a, uint32(A)))
	il = base.I32_trunc_sat_f64_u(pZ)
	if il != 0 {
		in = il
		goto ar
	}
	g = 1
	goto b
B:
	Fn1145(m, bm, 1)
	a = m.M
	pf = 0
	pg = *(*int32)(unsafe.Add(a, _consts[58]))
	p3 = *(*float64)(unsafe.Add(a, _consts[60]))
	iD = base.I32_trunc_sat_f64_u(p3)
	iE = pg<<3 + iD
	iF = 2147483647
	if uint32(iE) < uint32(iF) {
		goto eE
	}
	iG = iF
eF:
	iH = bn + iG
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(iH))) = iC
	ph = 0
	pi = *(*int32)(unsafe.Add(a, _consts[58]))
	iI = pi + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = iI
	iJ = iD
	iK = iI
	goto a3
a0:
	ix = iv
	goto a1
eE:
	iG = iE
	goto eF
}
func Fn1326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, ah, bn, bo, f, bp, bq, S, T, br, q, U, bs, c, V, W float64
	var bt, r, ai, bu, X, bv, d, bw, bx, by, aj float64
	var w, ak, x, al, am, bz, bA, an, Y, i, ao, bB, bC, bD, bE, j int64
	var s, ap, bF, bG, bH, Z, k, aq, bI, bJ, bK, bL, l, bM, bN, n int64
	var ar, bO, bP, bQ, as, bR, bS, bT, bU, at, au, t, av, bV, aw, ax int64
	var bW, b, y, bX, ay, az, aA, aB, bY, bZ, b0, aC, b1, b2, aD, aE int32
	var aF, u, aG, aH, aa, z, b3, b4, b5, b6, A, b7, aI, B, aJ, b8 int32
	var b9, aK, aL, ab, C, ca, cb, cc, cd, D, ce, aM, E, aN, cf, aO int32
	var aP, ac, F, cg, ch, ci, cj, G, ck, aQ, H, aR, cl, aS, aT, ad int32
	var I, cm, cn, co, cp, J, cq, aU, K, aV, cr, cs, ct, cu, cv, cw int32
	var cx, aW, aX, e, o, aY, p, aZ, g, cy, cz, a0, cA, L, cB, cC int32
	var cD, a1, cE, a2, a3, ae, a4, a5, af, N, cF, cG, cH, cI, v, cJ int32
	var a6, O, a7, a8, h, P, a9, cK, cL, ba, cM, cN, ag, cO, cP, cQ int32
	var bb, cR, bc, bd, Q, cS, cT, be, bf, cU, cV, cW, bg, bh, bi, bj int32
	var cX, bk, cY, bl, bm, cZ int32
	_, _, _ = bX, cu, cX
	R = float64(0)
	w = 0
	bW = m.G0
	b = bW - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, _consts[69])) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bX = base.B2i32(y == 67)
	if y == 67 {
		goto q
	}
	ah = R
r:
	*(*float64)(unsafe.Add(a, _consts[65])) = ah
	if y == 67 {
		goto s
	}
	ay = 195
t:
	*(*int32)(unsafe.Add(a, _consts[70])) = ay
	if y == 67 {
		goto u
	}
	ak = 195
v:
	*(*int64)(unsafe.Add(a, _consts[71])) = ak
	bn = *(*float64)(unsafe.Add(a, uint32(l0)))
	az = base.I32_trunc_sat_f64_u(bn)
	*(*float64)(unsafe.Add(a, _consts[66])) = base.F64_convert_i32_u(az)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	bo = *(*float64)(unsafe.Add(a, uint32(l0)))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)))
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	aA = Fn2670(m, b+240, b+224)
	a = m.M
	if aA != 2 {
		aC = aA
		goto w
	}
	if am == 2 {
		goto h
	}
	if am&4294967167 != 67 {
		goto h
	}
	aB = base.I32_trunc_sat_f64_u(bo)
	if aB == 0 {
		f = R
		goto i
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+aB)))
	aC = base.B2i32(b0 == bY)
w:
	if aC != 0 {
		f = R
		goto i
	}
h:
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+az)))
	f = base.F64_convert_i32_s(b2)
i:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aF = base.I32_trunc_sat_f64_s(f)
x:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = aF
	*(*int32)(unsafe.Add(a, _consts[62])) = l1
	*(*int32)(unsafe.Add(a, _consts[63])) = u
	*(*int32)(unsafe.Add(a, _consts[72])) = u
	*(*int32)(unsafe.Add(a, _consts[73])) = u
	*(*int32)(unsafe.Add(a, _consts[74])) = u
	*(*int32)(unsafe.Add(a, _consts[58])) = u
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[3]))))
	aa = aG * 12
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	if uint32(b3) <= uint32(z) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4]))) = z + aH
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	b5 = 72
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(z)>>4)))) = uint8(b5)
	A = z
z:
	b7 = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	B = aI + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 8
	aJ = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(B))) = u
	base.MemoryFill(m, aI+aJ, int32(0), int32(64))
	b8 = 8
	*(*int64)(unsafe.Add(a, _consts[76])) = 72
	b9 = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = base.F64_convert_i32_u(A)
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[3]))))
	ab = aK * 12
	C = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	if uint32(ca) <= uint32(C) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4]))) = C + aL
	cb = *(*int32)(unsafe.Add(a, _consts[6]))
	cc = 72
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(C)>>4)))) = uint8(cc)
	D = C
B:
	ce = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aM + D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b8
	aN = D + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	base.MemoryFill(m, aM+aN, int32(0), int32(64))
	*(*int64)(unsafe.Add(a, _consts[78])) = 72
	cf = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(D)
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[3]))))
	ac = aO * 12
	F = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	cg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	if uint32(cg) <= uint32(F) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4]))) = F + aP
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	ci = 72
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(F)>>4)))) = uint8(ci)
	G = F
D:
	ck = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aQ + G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aR = G + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	base.MemoryFill(m, aQ+aR, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[80])) = 72
	cl = 0
	*(*float64)(unsafe.Add(a, _consts[81])) = base.F64_convert_i32_u(G)
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[3]))))
	ad = aS * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	if uint32(cm) <= uint32(I) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4]))) = I + aT
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	co = 72
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(I)>>4)))) = uint8(co)
	J = I
F:
	cq = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aU + J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	aV = J + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	base.MemoryFill(m, aU+aV, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[82])) = 72
	*(*float64)(unsafe.Add(a, _consts[83])) = base.F64_convert_i32_u(J)
	Fn1327(m, b+416)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn1144(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[63]))
	cw = *(*int32)(unsafe.Add(a, _consts[64]))
	if cv < cw {
		goto G
	}
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	cx = 0
	bp = *(*float64)(unsafe.Add(a, _consts[81]))
	aW = base.I32_trunc_sat_f64_u(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aW)
	bq = *(*float64)(unsafe.Add(a, _consts[77]))
	aX = base.I32_trunc_sat_f64_u(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aX)
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	o = e + aW
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if aY == cx {
		goto H
	}
	p = e + aX
	aZ = aY
	S = float64(0)
	g = 0
I:
	if base.F64_ne(S, base.F64_convert_i32_u(g)) != 0 {
		goto J
	}
	T = float64(0)
	Y = 0
	if uint32(aZ) <= uint32(g) {
		q = T
		j = Y
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cy) <= uint32(g) {
		q = T
		j = Y
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+cz+g<<3)))
	if i == 0 {
		q = T
		j = Y
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	q = base.F64_reinterpret_i64(i)
	j = 1
b:
	L = g | 1
	if g == 2147483646 {
		goto L
	}
	U = float64(0)
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(cB) <= uint32(L) {
		c = U
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cC) <= uint32(L) {
		c = U
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s = *(*int64)(unsafe.Add(a, uint32(e+cD+L<<3)))
	if s == 0 {
		c = U
		goto c
	}
	if 18444492273895866367 < uint64(s) {
		goto M
	}
	c = base.F64_reinterpret_i64(s)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	ae = base.I32_trunc_sat_f64_s(c)
N:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[3]))))
	af = a4 * 12
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	cF = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	if uint32(cF) <= uint32(N) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4]))) = N + a5
	cG = *(*int32)(unsafe.Add(a, _consts[6]))
	cH = 72
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(N)>>4)))) = uint8(cH)
	v = N
P:
	cJ = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	O = a6 + v
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	a7 = v + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, a6+a7, int32(0), int32(32))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a8 == 0 {
		goto Q
	}
	h = 0
	V = float64(0)
	P = e
	a9 = a8
R:
	if h == 2147483647 {
		goto l
	}
	if base.F64_ne(V, base.F64_convert_i32_u(h)) != 0 {
		goto l
	}
	W = float64(0)
	Z = 0
	if uint32(a9) <= uint32(h) {
		r = W
		l = Z
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cK) <= uint32(h) {
		r = W
		l = Z
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = *(*int64)(unsafe.Add(a, uint32(P+cL)))
	if k == 0 {
		r = W
		l = Z
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto S
	}
	r = base.F64_reinterpret_i64(k)
	l = 1
d:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	bM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	cN = Fn2657(m, b+112, b+96)
	a = m.M
	if cN == 0 {
		goto T
	}
	ag = h + 1
	if h == 2147483646 {
		goto U
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cO) <= uint32(ag) {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cP) <= uint32(ag) {
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n = *(*int64)(unsafe.Add(a, uint32(P+cQ+8)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
g:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
W:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	Fn2649(m, b+416, v, b+48)
	a = m.M
T:
	bc = h + 3
	ai = base.F64_convert_i32_u(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(ai, base.F64_convert_i32_u(bd)) != 0 {
		h = bc
		V = ai
		P = P + 24
		a9 = bd
		goto R
	}
Q:
	Q = e + v
	cS = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch cS {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	cX = 0
	bx = *(*float64)(unsafe.Add(a, _consts[84]))
	by = *(*float64)(unsafe.Add(a, _consts[83]))
	bk = base.I32_trunc_sat_f64_u(by)
	cY = *(*int32)(unsafe.Add(a, uint32(e+bk)))
	*(*int32)(unsafe.Add(a, uint32(e+ae*24+base.I32_trunc_sat_f64_u(bx))+4)) = cY
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(v)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	bV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	Fn2649(m, b+416, bk, b+16)
	a = m.M
Z:
	bl = g + 2
	aj = base.F64_convert_i32_u(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(aj, base.F64_convert_i32_u(bm)) != 0 {
		aZ = bm
		S = aj
		g = bl
		goto I
	}
H:
	m.G0 = b + 432
	return cs
q:
	ah = float64(1)
	goto r
s:
	ay = 67
	goto t
u:
	ak = 67
	goto v
j:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aa
	}
	aD = 2147483647
ab:
	if base.F64_ne(f, f) != 0 {
		goto ac
	}
	aE = aD
ad:
	aF = aE
	goto x
aa:
	aD = -2147483648
	goto ab
ac:
	aE = 0
	goto ad
y:
	b6 = Fn2566(m, aH, 72)
	a = m.M
	A = b6
	goto z
A:
	cd = Fn2566(m, aL, 72)
	a = m.M
	D = cd
	goto B
C:
	cj = Fn2566(m, aP, 72)
	a = m.M
	G = cj
	goto D
E:
	cp = Fn2566(m, aT, 72)
	a = m.M
	J = cp
	goto F
a:
	return 0
G:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = 4673898585350209536
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn1303(m, b, b)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	br = *(*float64)(unsafe.Add(a, uint32(b)+416))
	q = br
	j = bE
	goto b
J:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = S
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	bB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	bD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	Fn1249(m, b+416, b+208, b+192)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto m
K:
	if i&4398046511104 != 0 {
		a0 = b + 416
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto m
	}
	q = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	j = int64(uint64(i)>>43) & 255
	goto b
n:
	bs = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = bs
	goto c
L:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	bF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	bH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	Fn1249(m, b+416, b+176, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto n
M:
	if s&4398046511104 != 0 {
		a1 = b + 416
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto n
	}
	c = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto c
k:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ae
	}
	a2 = 2147483647
af:
	if base.F64_ne(c, c) != 0 {
		goto ag
	}
	a3 = a2
ah:
	ae = a3
	goto N
ae:
	a2 = -2147483648
	goto af
ag:
	a3 = 0
	goto ah
O:
	cI = Fn2566(m, a5, 72)
	a = m.M
	v = cI
	goto P
o:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+416))
	r = bt
	l = bL
	goto d
l:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = V
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	bI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	bK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	Fn1249(m, b+416, b+144, b+128)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto o
S:
	if k&4398046511104 != 0 {
		ba = b + 416
		*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	r = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	l = int64(uint64(k)>>43) & 255
	goto d
f:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	goto g
U:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(ag)
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	bO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	Fn1249(m, b+352, b+80, b+64)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto W
V:
	if n&4398046511104 != 0 {
		bb = b + 416
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
Y:
	be = e + ae*24
	bf = 0
	bu = *(*float64)(unsafe.Add(a, _consts[84]))
	*(*uint8)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(bu))+1)) = uint8(bf)
	X = float64(0)
	cU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cU == bf {
		d = X
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if cV == 0 {
		d = X
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+cW)))
	if t == 0 {
		d = X
		goto e
	}
	if 18444492273895866367 < uint64(t) {
		goto ai
	}
	d = base.F64_reinterpret_i64(t)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	bj = base.I32_trunc_sat_f64_s(d)
aj:
	bw = *(*float64)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(bw))+4)) = bj + 1
	goto Z
X:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = 4673907381443231744
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn1303(m, b, b+32)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if t&4398046511104 != 0 {
		bg = b + 416
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		bv = *(*float64)(unsafe.Add(a, uint32(b)+416))
		d = bv
		goto e
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto e
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ak
	}
	bh = 2147483647
al:
	if base.F64_ne(d, d) != 0 {
		goto am
	}
	bi = bh
an:
	bj = bi
	goto aj
ak:
	bh = -2147483648
	goto al
am:
	bi = 0
	goto an
}
func Fn1384(m *base.Module) int32 {
	b := m.M
	var S, a, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE int32
	var c, d, e, f, g, aF, aG, aH, aI, h, i, aJ, aK, aL, aM, j int64
	var k, aN, aO, aP, aQ, l, n, aR, aS, aT, aU, o, p, aV, aW, aX int64
	var aY, q, r, aZ, a0, a1, a2, s, t, a3, a4, a5, a6, u, v, a7 int64
	var a8, a9, ba, w, x, bb, bc, bd, be, y, z, bf, bg, bh, bi, A int64
	var B, bj, bk, bl, bm, C, D, bn, bo, bp, bq, E, F, br, bs, bt int64
	var bu, G, H, bv, bw, bx, by, I, J, bz, bA, bB, bC, K, L, bD int64
	var bE, bF, bG, N, O, P, Q, bH, bI, R, bJ, bK, bL, bM, bN int64
	S = m.G0
	a = S - 1248
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	T = *(*int32)(unsafe.Add(b, _consts[85]))
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[85])) = 1
	d = 4678167989000863744
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = e
	Fn1257(m, a+1232, a+864)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = f
	g = 4676395576256888832
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = f
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aG
	V = 0
	aH = *(*int64)(unsafe.Add(b, _consts[86]))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aH
	aI = *(*int64)(unsafe.Add(b, _consts[87]))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aI
	Fn1564(m, a+1184, a+848, a+832, a+816, V)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 4676398874791772160
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = i
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aK
	X = 0
	aL = *(*int64)(unsafe.Add(b, _consts[88]))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aL
	aM = *(*int64)(unsafe.Add(b, _consts[89]))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aM
	Fn1564(m, a+1184, a+800, a+784, a+768, X)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = 4676401073815027712
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = k
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aO
	Z = 0
	aP = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aP
	aQ = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aQ
	Fn1564(m, a+1184, a+752, a+736, a+720, Z)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = 4676404372349911040
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = n
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aS
	ab = 0
	aT = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aT
	aU = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aU
	Fn1564(m, a+1184, a+704, a+688, a+672, ab)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = 4676236147070861312
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = p
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aW
	ad = 0
	aX = *(*int64)(unsafe.Add(b, _consts[94]))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aX
	aY = *(*int64)(unsafe.Add(b, _consts[95]))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aY
	Fn1564(m, a+1184, a+656, a+640, a+624, ad)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = 4676409869908049920
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = r
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a0
	af = 0
	a1 = *(*int64)(unsafe.Add(b, _consts[96]))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a1
	a2 = *(*int64)(unsafe.Add(b, _consts[97]))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a2
	Fn1564(m, a+1184, a+608, a+592, a+576, af)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = 4676250440722022400
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a4
	ah = 0
	a5 = *(*int64)(unsafe.Add(b, _consts[98]))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a5
	a6 = *(*int64)(unsafe.Add(b, _consts[99]))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a6
	Fn1564(m, a+1184, a+560, a+544, a+528, ah)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = 4676415367466188800
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = v
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a8
	aj = 0
	a9 = *(*int64)(unsafe.Add(b, _consts[100]))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a9
	ba = *(*int64)(unsafe.Add(b, _consts[101]))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ba
	Fn1564(m, a+1184, a+512, a+496, a+480, aj)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = 4676417566489444352
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bc
	al = 0
	bd = *(*int64)(unsafe.Add(b, _consts[102]))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bd
	be = *(*int64)(unsafe.Add(b, _consts[103]))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = be
	Fn1564(m, a+1184, a+464, a+448, a+432, al)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = 4676252639745277952
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = z
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bg
	an = 0
	bh = *(*int64)(unsafe.Add(b, _consts[104]))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bh
	bi = *(*int64)(unsafe.Add(b, _consts[105]))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bi
	Fn1564(m, a+1184, a+416, a+400, a+384, an)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = 4676419765512699904
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = B
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bk
	ap = 0
	bl = *(*int64)(unsafe.Add(b, _consts[106]))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bl
	bm = *(*int64)(unsafe.Add(b, _consts[107]))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bm
	Fn1564(m, a+1184, a+368, a+352, a+336, ap)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 4676421964535955456
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = D
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bo
	ar = 0
	bp = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bp
	bq = *(*int64)(unsafe.Add(b, _consts[109]))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bq
	Fn1564(m, a+1184, a+320, a+304, a+288, ar)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 4676424163559211008
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = F
	br = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bs
	at = 0
	bt = *(*int64)(unsafe.Add(b, _consts[110]))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bt
	bu = *(*int64)(unsafe.Add(b, _consts[111]))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bu
	Fn1564(m, a+1184, a+272, a+256, a+240, at)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = 4676429661117349888
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = H
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bw
	av = 0
	bx = *(*int64)(unsafe.Add(b, _consts[112]))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bx
	by = *(*int64)(unsafe.Add(b, _consts[113]))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = by
	Fn1564(m, a+1184, a+224, a+208, a+192, av)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 4676435158675488768
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bA
	ax = 0
	bB = *(*int64)(unsafe.Add(b, _consts[114]))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bB
	bC = *(*int64)(unsafe.Add(b, _consts[115]))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bC
	Fn1564(m, a+1184, a+176, a+160, a+144, ax)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	K = 4676440656233627648
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bE
	az = 0
	bF = *(*int64)(unsafe.Add(b, _consts[116]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bF
	bG = *(*int64)(unsafe.Add(b, _consts[117]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bG
	Fn1564(m, a+1184, a+128, a+112, a+96, az)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = 4676442855256883200
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = O
	P = 4678931050070540288
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bI
	Fn1564(m, a+1184, a+80, a+64, a+48, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = 4644477853214179328
	aC = Fn1385(m)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(aC)
	R = 7
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a))) = bN
	Fn1564(m, a+1184, a+32, a+16, a, 0)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	m.G0 = a + 1248
	return 57736
a:
	return 0
}
func Fn1411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, ar, g, C, D, d, h, as, at, E, F, au, av, G, aw, ax float64
	var ay, az, aA, H, I, J, aB float64
	var i, aC, aD, aE, aF, j, aG, aH, v, K, L, aI, aJ, N, aK, aL int64
	var O, P, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, Q int64
	var R, S, aZ, a0, T, U, a1, a2, V, a3, a4, a5, a6, a7, a8, a9 int64
	var W, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, X, bl, bm, Y int64
	var Z, bn, bo, bp, bq, br, bs int64
	var bt, b, k, bu, bv, aa, l, bw, bx, by, bz, bA, w, ab, bB, f int32
	var bC, ac, x, ad, bD, ae, af, ag, y, n, bE, bF, bG, z, c, ah int32
	var e, ai, bH, o, aj, bI, p, ak, bJ, q, al, bK, r, am, bL, s int32
	var an, bM, t, ao, bN, A, bO, bP, bQ, bR, bS, bT, bU, ap, bV, bW int32
	var bX, bY, B, aq, bZ int32
	u = float64(0)
	i = 0
	bt = m.G0
	b = bt - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k&-129 == 67 {
		d = u
		goto c
	}
	if k < 6 {
		d = u
		goto c
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ar) == 0) != 0 {
		d = u
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	Fn1292(m, b+512, b+352, b+336)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+512))
	j = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if base.I32_wrap_i64(j) != 0 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto p
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	if 1 < uint64(j+-1) {
		goto q
	}
	C = float64(0)
	d = base.F64_convert_i32_s(base.F64_gt(g, C) | base.F64_lt(g, C))
c:
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if v == 0 {
		goto r
	}
	f = base.F64_ne(d, float64(0))
d:
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aX
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC != 9 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*float64)(unsafe.Add(a, uint32(l3)))
	x = ac + base.I32_trunc_sat_f64_u(av)
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if ad != 0 {
		goto t
	}
	G = float64(0)
	Q = 195
u:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = G
	bD = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bD != 0 {
		goto e
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aw) != 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	af = 195
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[3]))))
	y = ae * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if uint32(bE) <= uint32(n) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = n + ag
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(n)>>4)))) = uint8(af)
	z = n
w:
	c = ac + z
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	e = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if e&64 == ah {
		o = 0
		goto x
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	bH = 100
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bH)
	o = ai
x:
	if e&1 != 0 {
		goto y
	}
	p = o
z:
	if e&2 != 0 {
		goto A
	}
	q = p
B:
	if e&4 != 0 {
		goto C
	}
	r = q
D:
	if e&8 != 0 {
		goto E
	}
	s = r
F:
	if e&16 != 0 {
		goto G
	}
	t = s
H:
	if e&128 != 0 {
		goto I
	}
	A = t
J:
	if e&32 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	bO = 121
	*(*uint8)(unsafe.Add(a, uint32(c+A)+4)) = uint8(bO)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(z)
e:
	V = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	if V != 0 {
		goto i
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(ay) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
j:
	W = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if W != 0 {
		goto k
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(az) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 0
l:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	Fn1291(m, b+512, b+176, b+160)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ap = base.I32_trunc_sat_f64_u(aA)
	if v != 0 {
		goto L
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto g
	}
m:
	H = base.F64_convert_i32_u(ap)
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(X+-1) {
		goto M
	}
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto h
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
N:
	m.G0 = b + 528
	return
a:
	return
p:
	if k == 9 {
		goto O
	}
	D = float64(0)
P:
	d = D
	goto c
q:
	if base.B2i32(j == 0) != 0 {
		d = base.F64_convert_i32_s(int32(0))
		goto c
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	bv = Fn2550(m, b+320)
	a = m.M
	d = base.F64_convert_i32_s(bv)
	goto c
O:
	D = float64(1)
	goto P
r:
	aa = base.F64_ne(d, float64(0))
	if base.I32_trunc_sat_f64_u(h) != 0 {
		f = aa
		goto d
	}
	if base.F64_eq(d, float64(0)) != 0 {
		f = aa
		goto d
	}
	l = 1
	bw = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bw != 0 {
		f = l
		goto d
	}
	as = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(as) != 0 {
		f = l
		goto d
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	L = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	Fn1292(m, b+416, b+304, b+288)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if by != 6 {
		f = l
		goto d
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(at) != 57712 {
		f = l
		goto d
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(N+-1) {
		goto Q
	}
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto n
	}
f:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto N
n:
	O = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = P
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn1267(m, b+512, b+48, b+32, 132808088)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if w&-129 == 67 {
		goto f
	}
	if w < 6 {
		goto f
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ab = 0
	if base.B2i32(w != 7)|base.B2i32(base.I32_trunc_sat_f64_u(au) != ab) == ab {
		goto f
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn1276(m, b+480, b+16, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto f
Q:
	if N == 0 {
		goto f
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	bz = Fn2550(m, b+64)
	a = m.M
	if bz == 0 {
		goto f
	}
	goto n
s:
	if f == 0 {
		goto e
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	S = 4674750706861735936
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	Fn1292(m, b+448, b+272, b+256)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bQ != 0 {
		goto e
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ax) != 0 {
		goto e
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	U = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	Fn1292(m, b+432, b+240, b+224)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto e
t:
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(x)+22)))
	G = base.F64_convert_i32_s(ad)
	Q = aY
	goto u
v:
	bG = Fn2566(m, ag, af)
	a = m.M
	z = bG
	goto w
y:
	aj = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	bI = 103
	*(*uint8)(unsafe.Add(a, uint32(c+o)+4)) = uint8(bI)
	p = aj
	goto z
A:
	ak = p + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	bJ = 105
	*(*uint8)(unsafe.Add(a, uint32(c+p)+4)) = uint8(bJ)
	q = ak
	goto B
C:
	al = q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	bK = 109
	*(*uint8)(unsafe.Add(a, uint32(c+q)+4)) = uint8(bK)
	r = al
	goto D
E:
	am = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	bL = 115
	*(*uint8)(unsafe.Add(a, uint32(c+r)+4)) = uint8(bL)
	s = am
	goto F
G:
	an = s + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	bM = 117
	*(*uint8)(unsafe.Add(a, uint32(c+s)+4)) = uint8(bM)
	t = an
	goto H
I:
	ao = t + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	bN = 118
	*(*uint8)(unsafe.Add(a, uint32(c+t)+4)) = uint8(bN)
	A = ao
	goto J
i:
	if V&4294967167 == 67 {
		goto j
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if a3&4294967167 != 67 {
		goto R
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a5
S:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a9
	goto j
R:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	Fn1107(m, b+512, b+208)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto S
k:
	if W&4294967167 == 67 {
		goto l
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if ba&4294967167 != 67 {
		goto T
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bc
U:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	goto l
T:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	Fn1107(m, b+512, b+192)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto U
g:
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(bV+ap)+23)) = uint8(bW)
	goto m
L:
	if v != 6 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(h) == 57712 {
		goto m
	}
	goto g
h:
	if base.I32_trunc_sat_f64_u(h) == 57712 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 9
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = H
	Y = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	Fn1267(m, b+512, b+128, b+112, 132808088)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if B&-129 == 67 {
		goto b
	}
	if B < 6 {
		goto b
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aq = 0
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != aq) == aq {
		goto b
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	Fn1276(m, b+480, b+96, b+80)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
M:
	if X == 0 {
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bX = Fn2550(m, b+144)
	a = m.M
	if bX == 0 {
		goto b
	}
	goto h
	goto h
}
func Fn1417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, P, a3, a4, Q, R, a5, S, T, a6, a7, a8, a9, ba, bb, U int64
	var bc, bd, be, i, bf, bg, j, V, W, bh, bi, bj, X, k, Y, bk int64
	var bl, bm, bn, Z, bo, bp, bq, aa, l, ab, ac, br, bs, bt, bu, ad int64
	var ae, bv, bw, bx, by, bz, bA, af, ag, bB, bC, bD, bE, ah, bF, bG int64
	var ai, aj, ak, al, n, am, an, ao, bH, bI, bJ, bK, bL, bM, ap, bN int64
	var bO, aq, ar, bP, bQ, bR, bS, bT, bU int64
	var bV, b, bW, as, at, z, s, bX, bY, bZ, b0, o, b1, au, t, av int32
	var aw, ax, A, u, b2, b3, b4, b5, p, b6, ay, v, az, aA, w, B int32
	var q, b7, b8, b9, ca, cb, cc, aB, e, aC, aD, aE, g, x, aF, aG int32
	var aH, cd, aI, aJ, ce, aK, aL, cf, cg, ch, aM, ci, cj, C, ck, cl int32
	var cm, D, cn, co, aN, cp, cq, cr, cs, E, ct, cu, aO, f, aP, cv int32
	var cw, F, h, aQ, cx, cy, aR, cz, G, cA, cB, cC, aS, cD, cE, cF int32
	var d, aT, H, cG, cH, cI, cJ, cK, y, r, I, aU, J, cL, cM, cN int32
	var aV, cO, cP, cQ, cR, cS, K, cT, cU, cV, aW, cW, cX, cY, cZ, L int32
	var aX, c0 int32
	var N, O, aY, c1, c2, c3, c4, aZ, a0, c5, c6, c7, a1, a2, c8, c9 float64
	_, _, _ = ct, cE, cJ
	c = 0
	bV = m.G0
	b = bV - 576
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bW == 0 {
		goto x
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[3]))))
	z = as * 12
	s = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(bX) <= uint32(s) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = s + at
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	bZ = 72
	*(*uint8)(unsafe.Add(a, uint32(bY+int32(uint32(s)>>4)))) = uint8(bZ)
	o = s
z:
	b1 = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	t = au + o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
	av = o + 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	base.MemoryFill(m, au+av, int32(0), int32(32))
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[3]))))
	A = aw * 12
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(b2) <= uint32(u) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = u + ax
	b3 = *(*int32)(unsafe.Add(a, _consts[6]))
	b4 = 72
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(u)>>4)))) = uint8(b4)
	p = u
B:
	b6 = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	v = ay + p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	az = p + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	base.MemoryFill(m, ay+az, int32(0), int32(32))
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[3]))))
	B = aA * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if uint32(b7) <= uint32(q) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4]))) = q + w
	b8 = *(*int32)(unsafe.Add(a, _consts[6]))
	b9 = -2
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(q)>>4)))) = uint8(b9)
	if w == 0 {
		aB = q
		goto r
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cb+q, ca, w)
	e = q
D:
	if -1 < o {
		aE = o
		goto E
	}
	N = base.F64_convert_i32_u(o)
	if base.F64_lt(N, float64(0)) != 0 {
		goto F
	}
	aC = 2147483647
G:
	if base.F64_ne(N, N) != 0 {
		goto H
	}
	aD = aC
I:
	aE = aD
E:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	x = g + e
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if -1 < p {
		aH = p
		goto J
	}
	O = base.F64_convert_i32_u(p)
	if base.F64_lt(O, float64(0)) != 0 {
		goto K
	}
	aF = 2147483647
L:
	if base.F64_ne(O, O) != 0 {
		goto M
	}
	aG = aF
N:
	aH = aG
J:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aH
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 31
	aY = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aY
	if e == 0 {
		goto b
	}
	cd = 0
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	if aI == cd {
		goto b
	}
	aJ = int32(uint32(e) >> 4)
	if uint32(e) < uint32(aI) {
		goto O
	}
	ce = *(*int32)(unsafe.Add(a, _consts[14]))
	aK = int32(uint32(e) >> 5)
	aL = ce + aK&134217472 + aK&224
	a3 = *(*int64)(unsafe.Add(a, uint32(aL)))
	a4 = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	if a3&(int64(1)<<(uint(base.I64_extend_i32_u(aJ))%64))&(a4^-1) == 0 {
		goto P
	}
O:
	cf = *(*int32)(unsafe.Add(a, _consts[13]))
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(e)>>9)))) = uint8(cg)
P:
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ch+aJ))))
	if aM == 31 {
		goto b
	}
	if aM == 246 {
		goto b
	}
	ci = 31
	cj = *(*int32)(unsafe.Add(a, _consts[120]))
	C = int32(uint32(e) >> 13)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj+C))))
	switch ck + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
b:
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Q == 0 {
		goto d
	}
	if Q != 7 {
		goto S
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(c1) == 0 {
		goto d
	}
S:
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	T = R & 4294967295
	if T == 72 {
		goto T
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	Fn1560(m, b+496, b+320)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	E = b + 304
	ct = 0
	cu = m.G0
	aO = 48
	f = cu - aO
	m.G0 = f
	c2 = *(*float64)(unsafe.Add(a, uint32(E)))
	ba = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bb
	aP = base.I32_trunc_sat_f64_u(c2)
	Fn2641(m, aP, 4, f+16)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[28]))
	cw = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(cv - cw)
	U = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = U
	bc = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = bc
	Fn2641(m, aP, 5, f)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, _consts[121])) = bd
	be = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, _consts[122])) = be
	m.G0 = f + aO
T:
	c3 = *(*float64)(unsafe.Add(a, uint32(l0)))
	F = g + base.I32_trunc_sat_f64_u(c3)
	h = 0
U:
	if T != 72 {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if aQ <= h {
		goto g
	}
	if uint32(aQ) <= uint32(h) {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(cx) <= uint32(h) {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+cy+h<<3)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
i:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	y = h + 1
j:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	aa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	r = base.I32_wrap_i64(aa)
	if r&-129 == 67 {
		goto k
	}
	if r < 6 {
		goto k
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	I = base.I32_trunc_sat_f64_u(c7)
	if base.B2i32(r == 7)&base.B2i32(I == 0) != 0 {
		goto k
	}
	aU = r + -67
	switch aU {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	default:
	}
	if r == 195 {
		goto s
	}
X:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	br = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn1249(m, b+560, b+208, b+192)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bu
Z:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bA
	switch aU {
	case 0:
		goto t
	case 1, 2, 3, 4:
		goto aa
	case 5:
		goto u
	default:
	}
	if r == 195 {
		goto t
	}
aa:
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	bB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn1249(m, b+560, b+144, b+128)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bE
v:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	Fn1418(m, b+560, b+112, b+96, b+80)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	h = y
	goto U
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 31
	*(*float64)(unsafe.Add(a, uint32(l0))) = aY
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ap+-1) {
		goto ab
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto l
	}
c:
	m.G0 = b + 576
	return
x:
	Fn2564(m, 42, 4032)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b0 = Fn2566(m, at, 72)
	a = m.M
	o = b0
	goto z
A:
	b5 = Fn2566(m, ax, 72)
	a = m.M
	p = b5
	goto B
r:
	e = aB
	goto D
C:
	cc = Fn2566(m, w, 0)
	a = m.M
	aB = cc
	goto r
F:
	aC = -2147483648
	goto G
H:
	aD = 0
	goto I
K:
	aF = -2147483648
	goto L
M:
	aG = 0
	goto N
w:
	cr = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cr+int32(uint32(e)>>4)))) = uint8(ci)
	goto b
R:
	if e&8191 != 0 {
		goto b
	}
	goto w
Q:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[124]))
	D = cm + C*12
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if cn&8 == cl {
		aN = C
		goto ac
	}
	co = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aN = co
ac:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	cq = base.I32_rem_u_s(e-aN<<13, cp)
	if cq == 0 {
		goto w
	}
	goto b
a:
	return
h:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Z
	goto i
g:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if bj != 0 {
		goto ad
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(c5) == 0 {
		goto d
	}
ad:
	cE = 0
	cF = m.G0
	d = cF - 16
	m.G0 = d
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = *(*float64)(unsafe.Add(a, _consts[122]))
	H = aT + base.I32_trunc_sat_f64_u(c6)
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(cG) < 5 {
		goto ae
	}
	cH = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 4 < uint32(cH) {
		goto af
	}
ae:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(d))) = X
e:
	cJ = 0
	bk = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[121])) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[122])) = bl
	m.G0 = d + 16
	bm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	Fn1108(m, b+560, b+256)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto d
V:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	Fn1073(m, b+464, b+288)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	G = g + base.I32_trunc_sat_f64_u(c4)
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(cA) < 3 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(cB) <= 2 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+cC)+16))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
n:
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(W+-1) {
		goto ah
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) != 1 {
		y = h
		goto j
	}
	goto g
W:
	if i&4398046511104 != 0 {
		aR = b + 560
		*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
m:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	goto n
ag:
	if j&4398046511104 != 0 {
		aS = b + 400
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto n
ah:
	if W == 0 {
		y = h
		goto j
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	cD = Fn2550(m, b+272)
	a = m.M
	if cD == 0 {
		y = h
		goto j
	}
	goto g
af:
	cI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int64)(unsafe.Add(a, uint32(aT+cI)+32))
	if k == 0 {
		Y = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
		*(*int64)(unsafe.Add(a, uint32(d))) = Y
		goto e
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = k
		goto e
	}
	if k&4398046511104 != 0 {
		Fn2545(m, d, k)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
u:
	K = g + I
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(cT) < 2 {
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cU) <= 1 {
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = *(*int64)(unsafe.Add(a, uint32(g+cV)+8))
	if n == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(n) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
p:
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	goto v
f:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	goto u
q:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aj
	goto f
s:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	bv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	Fn1071(m, b+560, b+240, b+224)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	goto Z
k:
	Fn2564(m, 42, 4456)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	J = g + I
	cL = *(*int32)(unsafe.Add(a, uint32(J)))
	if cL == 0 {
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cM == 0 {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	l = *(*int64)(unsafe.Add(a, uint32(g+cN)))
	if l == 0 {
		goto q
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
		goto f
	}
	if l&4398046511104 != 0 {
		aV = b + 560
		*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
t:
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	Fn1071(m, b+432, b+176, b+160)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto v
o:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = am
	goto p
ai:
	if n&4398046511104 != 0 {
		aW = b + 560
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto p
l:
	c8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(c8) == 57768 {
		goto c
	}
	aq = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ar
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	Fn1267(m, b+560, b+48, b+32, 132808088)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if L&-129 == 67 {
		goto c
	}
	if L < 6 {
		goto c
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aX = 0
	if base.B2i32(L != 7)|base.B2i32(base.I32_trunc_sat_f64_u(c9) != aX) == aX {
		goto c
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	Fn1276(m, b+528, b+16, b)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
ab:
	if ap == 0 {
		goto c
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	cY = Fn2550(m, b+64)
	a = m.M
	if cY == 0 {
		goto c
	}
	goto l
	goto l
}
func Fn1537(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, g, T, aS, aT, aU, F, y, U, V, aV, aW, aX, aY, G int64
	var j, W, X, aZ, a0, Y, Z, a1, a2, a3, h, a4, a5, a6, a7, B int64
	var t, aa, ab, ac, ad, a8, H, k, ae, a9, ba, bb, bc, l, n, af int64
	var bd, be, bf, ag, bg, bh, bi, bj, bk, bl, ah, ai, aj, bm, bn, ak int64
	var bo, bp, bq, br, al, bs, bt, bu, bv, am, I, an, bw, ao, bx int64
	var by, b, e, z, f, bz, bA, bB, ap, aq, o, bC, bD, bE, bF, ar int32
	var bG, as, J, bH, bI, bJ, at, bK, bL, bM, bN, bO, bP, au, av, aw int32
	var p, bQ, ax, u, bR, bS, bT, ay, bU, az, aA, v, bV, bW, bX, aB int32
	var bY, bZ, b0, K, b1, aC, aD, L, aE, C, aF, aG, b2, c, A, b3 int32
	var b4, aH, b5 int32
	var b6, b7, w, b8, D, N, aI, O, b9, i, aJ, P, ca, d, E, Q float64
	var cb, x, R, aK, S, aL, aM, aN, aO, aP, aQ, q, aR, cc float64
	r = 0
	by = m.G0
	b = by - 592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	b6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = base.I32_trunc_sat_f64_u(b6)
	f = e + z
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bz) < 4 {
		w = float64(0)
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bA) < 4 {
		w = float64(0)
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int64)(unsafe.Add(a, uint32(e+bB)+24))
	if s == 0 {
		w = float64(0)
		goto b
	}
	if 18444492273895866367 < uint64(s) {
		goto w
	}
	w = base.F64_reinterpret_i64(s)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 72
	aq = base.I32_trunc_sat_f64_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aq)
	o = e + aq
x:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bC) < 6 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bD) < 6 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+bE)+40))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto y
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	Fn1073(m, b+576, b+320)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aT
l:
	W = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Fn1249(m, b+576, b+256, b+240)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = a3
	i = b9
c:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	if 1 < uint64(h+-1) {
		goto z
	}
	aJ = float64(0)
	if base.F64_gt(i, aJ)|base.F64_lt(i, aJ) != 1 {
		goto g
	}
A:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	Fn2641(m, z, 5, b+208)
	a = m.M
B:
	P = float64(0)
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bN) < 5 {
		d = P
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bO) < 5 {
		d = P
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+bP)+32))
	if t == 0 {
		d = P
		goto d
	}
	if 18444492273895866367 < uint64(t) {
		goto C
	}
	d = base.F64_reinterpret_i64(t)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto n
	}
	p = base.I32_trunc_sat_f64_s(d)
D:
	E = base.F64_convert_i32_s(p)
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.F64_ge(E, base.F64_convert_i32_u(bQ)) == 0 {
		goto E
	}
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	ab = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	Fn2641(m, z, 0, b+192)
	a = m.M
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
F:
	m.G0 = b + 592
	return
w:
	if s&4398046511104 != 0 {
		ap = b + 576
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		b7 = *(*float64)(unsafe.Add(a, uint32(b)+576))
		w = b7
		goto b
	}
	w = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto b
G:
	Fn2564(m, 42, 41048)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Y = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	Fn1071(m, b+576, b+288, b+272)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto m
p:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	Fn1073(m, b+576, b+304)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	as = base.I32_wrap_i64(V)
	switch as + -67 {
	case 0:
		goto o
	case 1, 2, 3, 4:
		goto l
	case 5:
		goto H
	default:
	}
	if as == 195 {
		goto o
	}
	goto l
q:
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto B
	}
	aI = N
	V = U
	goto p
r:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	if base.I32_wrap_i64(y) != 0 {
		aI = D
		V = y
		goto p
	}
	N = D
	U = y
	goto q
I:
	D = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	y = int64(uint64(g)>>43) & 255
	goto r
f:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	N = float64(0)
	U = F
	goto q
y:
	if g&4398046511104 == 0 {
		goto I
	}
	ar = b + 576
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	D = b8
	y = aU
	goto r
a:
	return
H:
	O = float64(0)
	G = 0
	J = e + base.I32_trunc_sat_f64_u(aI)
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(bH) < 3 {
		h = G
		i = O
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(bI) < 3 {
		h = G
		i = O
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+bJ)+16))
	if j == 0 {
		h = G
		i = O
		goto c
	}
	if !(18444492273895866367 < uint64(j)) {
		h = 1
		i = base.F64_reinterpret_i64(j)
		goto c
	}
	if j&4398046511104 != 0 {
		at = b + 576
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto m
	}
	h = int64(uint64(j)>>43) & 255
	i = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
g:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto F
z:
	if h == 0 {
		goto g
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	bM = Fn2550(m, b+224)
	a = m.M
	if bM != 0 {
		goto A
	}
	goto g
C:
	if t&4398046511104 != 0 {
		au = b + 576
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		ca = *(*float64)(unsafe.Add(a, uint32(b)+576))
		d = ca
		goto d
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto d
n:
	if base.F64_lt(d, float64(0)) != 0 {
		goto J
	}
	av = 2147483647
K:
	if base.F64_ne(d, d) != 0 {
		goto L
	}
	aw = av
M:
	p = aw
	goto D
J:
	av = -2147483648
	goto K
L:
	aw = 0
	goto M
E:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_s(p + 2)
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	Fn2641(m, z, 4, b+176)
	a = m.M
	if -1 < p {
		u = p
		goto N
	}
	if base.F64_gt(E, float64(0)) != 0 {
		goto O
	}
	ax = 0
P:
	u = ax
N:
	if 2147483646 < uint32(u) {
		goto s
	}
	if base.F64_ne(E, base.F64_convert_i32_u(u)) != 0 {
		goto s
	}
	Q = float64(0)
	H = 0
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bR) <= uint32(u) {
		x = Q
		l = H
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(bS) <= uint32(u) {
		x = Q
		l = H
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bT+u<<3)))
	if k == 0 {
		x = Q
		l = H
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto Q
	}
	x = base.F64_reinterpret_i64(k)
	l = 1
e:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	if base.I32_wrap_i64(l) != 6 {
		goto R
	}
	az = p + 1
	R = base.F64_convert_i32_s(az)
	if -2 < p {
		v = az
		goto S
	}
	if base.F64_gt(R, float64(0)) != 0 {
		goto T
	}
	aA = 0
U:
	v = aA
S:
	if 2147483646 < uint32(v) {
		goto t
	}
	if base.F64_ne(R, base.F64_convert_i32_u(v)) != 0 {
		goto t
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bV) <= uint32(v) {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(bW) <= uint32(v) {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+bX+v<<3)))
	if n == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(n) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
i:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bh
W:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bl
	Fn1740(m, b+576, b+96, b+80)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aK
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	K = base.I32_wrap_i64(ah)
	if K&-129 == 67 {
		goto j
	}
	if K < 6 {
		goto j
	}
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aK) == 0) != 0 {
		goto j
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	ak = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	Fn1267(m, b+576, b+64, b+48, 1083501751)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	aC = b + 544
	aD = 32
	L = b + aD
	aE = 16
	C = b + aE
	aF = 1
	aG = 0
	al = 0
	b2 = m.G0
	c = b2 - 96
	m.G0 = c
	A = Fn2635(m, aG, 6)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bt
	Fn2641(m, A, aG, c+48)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bv
	Fn2641(m, A, aF, c+aD)
	a = m.M
	am = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	Fn2641(m, A, 2, c+aE)
	a = m.M
	I = int64(*(*uint32)(unsafe.Add(a, uint32(C)+8)))
	S = *(*float64)(unsafe.Add(a, uint32(C)))
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	switch b3 + -53 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
		q = float64(0)
	}
k:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aH = base.I32_trunc_sat_f64_s(q)
aa:
	if aH&1 != 0 {
		goto ab
	}
	aR = base.F64_convert_i32_s(aF)
ac:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aR
	an = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	bw = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = bw
	Fn2641(m, A, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_convert_i32_u(A)
	m.G0 = c + 96
	cc = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cc))
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	bx = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	Fn2641(m, z, 5, b)
	a = m.M
	goto x
O:
	ax = -1
	goto P
v:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	cb = *(*float64)(unsafe.Add(a, uint32(b)+576))
	x = cb
	l = bc
	goto e
s:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = E
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	bb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	Fn1249(m, b+576, b+160, b+144)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto v
Q:
	if k&4398046511104 != 0 {
		ay = b + 576
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto v
	}
	x = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	l = int64(uint64(k)>>43) & 255
	goto e
h:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	goto i
R:
	Fn2564(m, 42, 45440)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aA = -1
	goto U
t:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = R
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	bf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	Fn1249(m, b+448, b+128, b+112)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto W
V:
	if n&4398046511104 != 0 {
		aB = b + 576
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto i
j:
	goto G
X:
	if base.I32_trunc_sat_f64_u(S) == 58944 {
		goto ad
	}
	aP = float64(0)
ae:
	if I == 6 {
		goto af
	}
	aQ = float64(0)
ag:
	q = aQ
	goto k
Z:
	if base.I32_trunc_sat_f64_u(S) == 59048 {
		goto ah
	}
	aN = float64(0)
ai:
	if I == 6 {
		goto aj
	}
	aO = float64(0)
ak:
	q = aO
	goto k
Y:
	if base.I32_trunc_sat_f64_u(S) == 59032 {
		goto al
	}
	aL = float64(0)
am:
	if I == 6 {
		goto an
	}
	aM = float64(0)
ao:
	q = aM
	goto k
al:
	aL = float64(1)
	goto am
an:
	aM = aL
	goto ao
ah:
	aN = float64(1)
	goto ai
aj:
	aO = aN
	goto ak
ad:
	aP = float64(1)
	goto ae
af:
	aQ = aP
	goto ag
u:
	b4 = Fn2553(m, q)
	a = m.M
	aH = b4
	goto aa
ab:
	aR = float64(4)
	goto ac
}
func Fn1651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, am, b, d, A, B, g, c, C, an, i, D, ao, ap, E, aq int32
	var ar, as, h, F, G, at, o, H, au, I, J, av, aw, ax, K, L int32
	var ay, az, N, s, t, j, O, aA, aB, P, aC, Q, aD, R, S, e int32
	var f, T, aE, U, aF, u, p, v, aG, aH, aI, aJ, aK, V, W, w int32
	var X, Y, aL, x, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var q, aU, aV, y, Z, aa, aW, aX, aY, k, aZ, a0, a1, a2, ab, ac int64
	var a3, a4, a5, a6, a7, a8, ad, ae, a9, ba, bb, bc, bd, be, bf, bg int64
	var af, ag, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ah, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, z, bT, r, ai, aj, bU, ak, al, bV, l float64
	_, _, _, _, _ = ax, az, aA, aQ, aS
	n = 0
	am = m.G0
	b = am - 576
	m.G0 = b
	d = l1 + 8
	A = -1
	B = n
	g = n
	c = n
	C = n
q:
	if A == 1 {
		e = B
		f = g
		T = C
		goto g
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	an = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if an != 0 {
		goto r
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aV
r:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i&-129 == 67 {
		goto h
	}
	if i < 6 {
		goto h
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = 0
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bS) == D) == D {
		goto s
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	Fn2564(m, 42, 37568)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 576
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aT + -1
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aR + -1
	goto b
a:
	aK = int32(m.ExcTag)
	bR = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aK == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
g:
	if T != 0 {
		goto t
	}
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE != 1 {
		goto w
	}
	U = base.I32_wrap_i64(ah)
	if U == 72 {
		goto x
	}
	if U != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	Fn2564(m, 42, 42952)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto i
s:
	if i != 33 {
		goto z
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(y) != 7 {
		r = z
		k = y
		goto j
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		r = z
		k = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Z
	aa = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aa
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	Fn1255(m, b+512, b+264, b+248)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	r = bT
	k = aY
j:
	E = base.I32_wrap_i64(k)
	if E != 5 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = r
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	Fn1260(m, l0, b+216, b+200, b+184, b+168)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
z:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = l2 + 8
	ai = *(*float64)(unsafe.Add(a, uint32(l4)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ae != 1 {
		goto B
	}
	o = base.B2i32(ad != 1) | base.F64_ne(ai, aj)
e:
	H = 1
	if base.B2i32(uint32(i+-80) < 12)&base.B2i32(as == H)&o != H {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	Fn1080(m, b+448, b+392, b+376)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(bU, float64(0)) != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = r
	if E&-129 == 67 {
		aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = aZ
		a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = a0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	Fn1107(m, b+464, b+232)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto k
B:
	F = base.I32_wrap_i64(ad)
	G = base.I32_wrap_i64(ae)
	if G&-129 != 67 {
		goto C
	}
	if F&-129 == 67 {
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
		a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
		ba = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
		bb = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
		bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
		at = Fn2657(m, b+424, b+408)
		a = m.M
		o = base.B2i32(at == 0)
		goto e
	}
C:
	if G != F {
		o = 1
		goto e
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(ai) != base.I32_trunc_sat_f64_u(aj))
	goto e
l:
	ak = *(*float64)(unsafe.Add(a, uint32(l4)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ag != 1 {
		goto D
	}
	if af != 1 {
		goto c
	}
	if base.F64_eq(ak, al) != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bs
	Fn1226(m, l0, b+328, b+312, b+296, b+280)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
f:
	ax = 0
	K = *(*int32)(unsafe.Add(a, _consts[28]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = L
	ay = *(*int32)(unsafe.Add(a, _consts[29]))
	if K < ay {
		Q = L
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	az = 0
	N = *(*int32)(unsafe.Add(a, _consts[28]))
	s = *(*int32)(unsafe.Add(a, _consts[29]))
	if N <= s {
		O = s
		goto E
	}
	t = s
F:
	if t != 0 {
		goto G
	}
	j = 8
H:
	if j < N {
		t = j
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = j
	O = j
E:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[30]))
	P = Fn943(m, aB, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[30])) = P
	if P != 0 {
		goto I
	}
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	I = base.I32_wrap_i64(af)
	J = base.I32_wrap_i64(ag)
	if J&-129 != 67 {
		goto J
	}
	if I&-129 == 67 {
		goto K
	}
J:
	if J != I {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ak) != base.I32_trunc_sat_f64_u(al) {
		goto c
	}
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	av = Fn2657(m, b+360, b+344)
	a = m.M
	if av != 0 {
		goto f
	}
	goto c
m:
	aD = *(*int32)(unsafe.Add(a, _consts[30]))
	R = aD + Q*164 + -164
	S = b + 444
	if S == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	e = d
	f = h
	T = 0
	goto g
I:
	aC = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = aC
	goto m
G:
	j = t << 1
	goto H
L:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if ah != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	Fn2564(m, 42, 42952)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	Fn1254(m, b+496, b+40, b+24, b+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
x:
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto n
	}
	p = base.I32_trunc_sat_f64_u(l)
	v = c
N:
	if 2147483646 < uint32(p) {
		goto o
	}
	if base.F64_ne(l, base.F64_convert_i32_u(p)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	Fn2641(m, base.I32_trunc_sat_f64_u(bV), p, b+56)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bw
O:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bE
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	if base.F64_gt(l, float64(0)) != 0 {
		goto P
	}
	u = 0
Q:
	p = u
	v = u
	goto N
P:
	u = -1
	goto Q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	Fn1254(m, b+480, b+104, b+88, b+72)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto O
M:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bQ
	Fn1254(m, b+496, b+152, b+136, b+120)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
u:
	V = int32(bR)
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b + 444
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Y == 0 {
		goto p
	}
	if X == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if aL == X {
		goto R
	}
	x = 0
S:
	if x != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(b)+572))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+568))
		aO = *(*int32)(unsafe.Add(a, uint32(b)+564))
		A = x
		B = aM
		g = aN
		c = aO
		C = W
		goto q
	}
	Fn21(m, w, W)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	x = Y
	goto S
}
func Fn2665(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fg, b, W, fh, fi, b6, b7, b8, b9, X, fj, fk, fl, aL, fm, fn int32
	var p, fo, ca, cb, Y, fp, fq, fr, h, fs, ft, cc, fu, Z, cd, i int32
	var D, E, ce, cf, fv, q, F, fw, fx, fy, aM, fz, cg, aN, aa, fA int32
	var fB, ch, fC, fD, fE, fF, ci, cj, aO, ab, fG, fH, fI, ck, fJ, r int32
	var G, fK, fL, fM, aP, fN, cl, aQ, ac, fO, fP, cm, fQ, fR, fS, fT int32
	var H, fU, cn, co, cp, cq, cr, cs, ct, cu, fV, s, I, fW, fX, fY int32
	var aR, fZ, cv, aS, ad, f0, f1, cw, f2, f3, f4, f5, cx, cy, aT, ae int32
	var f6, f7, f8, cz, f9, t, J, ga, gb, gc, aU, gd, cA, aV, af, ge int32
	var gf, cB, gg, gh, gi, gj, f, gk, ag, cC, ah, cD, cE, gl, cF, aW int32
	var aX, ai, aY, aj, gm, cG, gn, cH, gp, gq, aZ, a0, cI, a1, a2, cJ int32
	var gr, cK, ak, cL, a3, gs, gt, gu, cM, u, v, cN, g, d, K, gv int32
	var cO, cP, gw, w, L, gx, gy, gz, a4, gA, cQ, a5, al, gB, gC, cR int32
	var gD, gE, gF, gG, cS, cT, a6, am, gH, gI, gJ, cU, gK, x, N, gL int32
	var gM, gN, a7, gO, cV, a8, an, gP, gQ, cW, gR, gS, gT, gU, O, gV int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, gW, y, P, gX, gY, gZ, a9, g0 int32
	var c5, ba, ao, g1, g2, c6, g3, g4, g5, g6, c7, c8, bb, ap, g7, g8 int32
	var g9, c9, ha, z, Q, hb, hc, hd, bc, he, da, bd, aq, hf, hg, db int32
	var hh, hi, hj, hk, c, j, dc, dd, de, be, bf, df, ar, as, at, hl int32
	var dg, hm, dh, hn, ho, bg, bh, di, bi, bj, dj, hp, dk, dl, bk, dm int32
	var hq, dn, bl, bm, au, bn, av, hr, do, hs, dp, ht, hu, bo, bp, dq int32
	var bq, br, dr, hv, ds, dt, hw, R, du, dv, dw, S, A, hx, bs, dx int32
	var dy, hy, B, T, hz, hA, hB, bt, hC, dz, bu, aw, hD, hE, dA, hF int32
	var hG, hH, hI, dB, dC, bv, ax, hJ, hK, hL, dD, hM, C, U, hN, hO int32
	var hP, bw, hQ, dE, bx, ay, hR, hS, dF, hT, hU, hV, hW, az, hX, hY int32
	var dG int32
	var dH, hZ, h0, by, h1, h2, dI, bz, h3, h4, dJ, dK, bA, dL, bB, dM int64
	var dN, aA, dO, dP, dQ, h5, h6, h7, dR, bC, h8, h9, dS, dT, bD, dU int64
	var bE, dV, dW, aB, dX, dY, dZ, ia, ib, ic, d0, bF, id, ie, d1, d2 int64
	var bG, d3, bH, d4, d5, aC, d6, d7, d8, ig, ih, ii, d9, bI, ij, ik int64
	var ea, eb, bJ, ec, bK, ed, ee, aD, ef, eg, eh, il, bL, aE, e, k int64
	var im, ei, ej, in, io, ek, ip, iq, el, bM, ir, is, em, en, bN, eo int64
	var bO, ep, eq, aF, er, es, et, it, iu, iv, eu, bP, iw, ix, ev, ew int64
	var bQ, ex, bR, ey, ez, aG, eA, eB, eC, iy, iz, iA, eD, bS, iB, iC int64
	var eE, eF, bT, eG, bU, eH, eI, aH, eJ, eK, eL, iD, iE, iF, eM, bV int64
	var iG, iH, eN, eO, bW, eP, bX, eQ, eR, aI, eS, eT, eU, iI, bY, V int64
	var l, eV, iJ, iK, eW, bZ, iL, iM, eX, eY, b0, eZ, b1, e0, e1, aJ int64
	var e2, e3, e4, iN, iO, iP, e5, b2, iQ, iR, e6, e7, b3, e8, b4, e9 int64
	var fa, aK, fb, fc, fd, iS int64
	var iT, iU, fe, b5, n, iV, iW, o, ff, iX, iY float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fh, fo, fs, fx, fC, fF, fL, fQ, fT, fX, f2, f5, gb, gg, gj, gv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, gD, gG, gM, gR, gU, gY, g3, g6, hc, hh, hk, hA, hF, hI, hO
	_, _ = hT, hW
	fg = m.G0
	b = fg - 64
	m.G0 = b
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dH != 1 {
		goto K
	}
	iT = *(*float64)(unsafe.Add(a, uint32(l1)))
	Fn2662(m, l0, iT)
	a = m.M
f:
	m.G0 = b + 64
	return
K:
	W = base.I32_wrap_i64(dH)
	if W&-129 == 67 {
		hZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hZ
		h0 = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = h0
		goto f
	}
	switch W {
	case 0:
		S = 33561704
		goto c
	case 1, 3, 4, 5, 6:
		goto g
	case 2:
		goto L
	case 7:
		goto M
	default:
	}
	if W != 72 {
		goto g
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[1]))
	iU = *(*float64)(unsafe.Add(a, uint32(l1)))
	b6 = base.I32_trunc_sat_f64_u(iU)
	b7 = *(*int32)(unsafe.Add(a, uint32(fi+b6)))
	b8 = 195
	b9 = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	fj = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(fj) <= uint32(X) {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = X + b9
	fk = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fk+int32(uint32(X)>>4)))) = uint8(b8)
	aL = X
O:
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aL+fn))) = fm
	fe = base.F64_convert_i32_u(aL)
	if 1 <= b7 {
		goto P
	}
	eV = 195
	ff = fe
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	*(*float64)(unsafe.Add(a, uint32(l0))) = ff
	goto f
c:
	A = 0
R:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(S+A))))
	if hx != 0 {
		A = A + 1
		goto R
	}
	bs = A + 0
	dx = A + 4
	if uint32(dx) < 8193 {
		goto S
	}
	dy = 195
	hy = m.G0
	B = hy - 32
	m.G0 = B
	T = dx
m:
	hz = *(*int32)(unsafe.Add(a, _consts[12]))
	if hz != 0 {
		goto T
	}
	Fn2568(m)
	a = m.M
	goto m
g:
	if W == 6 {
		goto U
	}
	dw = 33561726
V:
	S = dw
	goto c
M:
	iY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iY) != 0 {
		goto g
	}
	S = 33561588
	goto c
L:
	iX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iX) != 0 {
		goto W
	}
	dv = 33561602
X:
	S = dv
	goto c
N:
	fl = Fn2566(m, b9, b8)
	a = m.M
	aL = fl
	goto O
P:
	by = 195
	b5 = fe
	p = 0
Y:
	if p == 0 {
		e = by
		n = b5
		goto n
	}
	fo = 0
	ca = 195
	cb = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	fp = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(fp) <= uint32(Y) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = Y + cb
	fq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fq+int32(uint32(Y)>>4)))) = uint8(ca)
	h = Y
aa:
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = h + ft
	*(*int32)(unsafe.Add(a, uint32(cc))) = 1
	fu = 44
	*(*uint8)(unsafe.Add(a, uint32(cc+4))) = uint8(fu)
	Z = base.I32_trunc_sat_f64_u(b5)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(cd+h)))
	D = *(*int32)(unsafe.Add(a, uint32(cd+Z)))
	E = i + D
	if by != 195 {
		goto ab
	}
	ce = E + 4
	if uint32(ce) < 8193 {
		goto ac
	}
	cf = 195
	fv = m.G0
	q = fv - 32
	m.G0 = q
	F = ce
o:
	fw = *(*int32)(unsafe.Add(a, _consts[12]))
	if fw != 0 {
		goto ad
	}
	Fn2568(m)
	a = m.M
	goto o
ae:
	eV = l
	ff = o
	goto Q
n:
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = cL + b6
	gs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(gs) <= uint32(p) {
		l = e
		o = n
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if uint32(gt) <= uint32(p) {
		l = e
		o = n
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	k = *(*int64)(unsafe.Add(a, uint32(cL+gu+p<<3)))
	if k == 0 {
		l = e
		o = n
		goto a
	}
	if 18444492273895866367 < uint64(k) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
p:
	in = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = io
	Fn2665(m, b+24, b+8)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(b)+32))
	iW = *(*float64)(unsafe.Add(a, uint32(b)+24))
	u = base.I32_trunc_sat_f64_u(n)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = base.I32_trunc_sat_f64_u(iW)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(cN+v)))
	d = *(*int32)(unsafe.Add(a, uint32(cN+u)))
	K = g + d
	gv = base.B2i32(e != 195)
	if e != 195 {
		goto q
	}
	if ek != 195 {
		goto q
	}
	cO = K + 4
	if uint32(cO) < 8193 {
		goto ag
	}
	cP = 195
	gw = m.G0
	w = gw - 32
	m.G0 = w
	L = cO
r:
	gx = *(*int32)(unsafe.Add(a, _consts[12]))
	if gx != 0 {
		goto ah
	}
	Fn2568(m)
	a = m.M
	goto r
Z:
	fr = Fn2566(m, cb, ca)
	a = m.M
	h = fr
	goto aa
d:
	e = aE
	n = base.F64_convert_i32_u(ak)
	goto n
ab:
	cs = E << 1
	ct = cs + 4
	if uint32(ct) < 8193 {
		goto ai
	}
	cu = 67
	fV = m.G0
	s = fV - 32
	m.G0 = s
	I = ct
s:
	fW = *(*int32)(unsafe.Add(a, _consts[12]))
	if fW != 0 {
		goto aj
	}
	Fn2568(m)
	a = m.M
	goto s
h:
	fU = 0
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	co = cn + H
	*(*int32)(unsafe.Add(a, uint32(co))) = E
	if D == fU {
		goto ak
	}
	cp = 4
	base.MemoryCopy(m, co+cp, cn+Z+cp, D)
ak:
	if i == 0 {
		goto al
	}
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = 4
	base.MemoryCopy(m, cq+H+D+cr, cq+h+cr, i)
al:
	aE = 195
	ak = H
	goto d
ac:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+11)>>3))+uint32(_consts[49]))))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[3]))))
	aO = ci * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[4])))
	fG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[5])))
	if uint32(fG) <= uint32(ab) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[4]))) = ab + cj
	fH = *(*int32)(unsafe.Add(a, _consts[6]))
	fI = 195
	*(*uint8)(unsafe.Add(a, uint32(fH+int32(uint32(ab)>>4)))) = uint8(fI)
	H = ab
	goto h
an:
	H = ch
	goto h
ao:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = fD
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	h5 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(h5) >> 20)
	fE = *(*int32)(unsafe.Add(a, _consts[52]))
	fF = Fn2538(m, fE, 33561962, q)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = q + 32
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4]))) = aa + cg
	fB = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fB+int32(uint32(aa)>>4)))) = uint8(cf)
	ch = aa
	goto t
ad:
	fx = 0
	h1 = *(*int64)(unsafe.Add(a, _consts[53]))
	h2 = *(*int64)(unsafe.Add(a, _consts[54]))
	dI = h1 + h2
	bz = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	h3 = *(*int64)(unsafe.Add(a, _consts[56]))
	if h3 < 51 {
		bB = bz
		goto aq
	}
	h4 = *(*int64)(unsafe.Add(a, _consts[57]))
	dJ = h4 << 1
	dK = 134217728
	if dJ < dK {
		goto ar
	}
	bA = dK
as:
	if bz < bA {
		goto at
	}
	dL = bz
au:
	bB = dL
aq:
	dM = 134217728
	dN = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(dN) < uint64(dM) {
		goto av
	}
	aA = 0
aw:
	dO = 1048576
	if uint64(dO) < uint64(aA) {
		goto ax
	}
	dP = dO
ay:
	if uint64(aA) < uint64(bB) {
		goto az
	}
	dQ = bB
aA:
	if dI < dQ {
		goto aB
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn2587(m, dI)
	a = m.M
aB:
	if uint32(F) < 8193 {
		goto aC
	}
	fy = Fn2588(m, F, cf)
	a = m.M
	ch = fy
	goto t
ar:
	bA = dJ
	goto as
at:
	dL = bA
	goto au
av:
	aA = int64(uint64(dM-dN) >> 2)
	goto aw
ax:
	dP = aA
	goto ay
az:
	dQ = dP
	goto aA
aC:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[49]))))
	fz = Fn2586(m, aM)
	a = m.M
	if fz == 0 {
		goto ao
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[3]))))
	aN = aM * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	fA = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[5])))
	if uint32(fA) <= uint32(aa) {
		F = cg
		goto o
	}
	goto ap
am:
	ck = 195
	fJ = m.G0
	r = fJ - 32
	m.G0 = r
	G = cj
u:
	fK = *(*int32)(unsafe.Add(a, _consts[12]))
	if fK != 0 {
		goto aD
	}
	Fn2568(m)
	a = m.M
	goto u
aE:
	H = cm
	goto h
aF:
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = fR
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	ia = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(ia) >> 20)
	fS = *(*int32)(unsafe.Add(a, _consts[52]))
	fT = Fn2538(m, fS, 33561962, r)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = r + 32
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4]))) = ac + cl
	fP = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fP+int32(uint32(ac)>>4)))) = uint8(ck)
	cm = ac
	goto v
aD:
	fL = 0
	h6 = *(*int64)(unsafe.Add(a, _consts[53]))
	h7 = *(*int64)(unsafe.Add(a, _consts[54]))
	dR = h6 + h7
	bC = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	h8 = *(*int64)(unsafe.Add(a, _consts[56]))
	if h8 < 51 {
		bE = bC
		goto aH
	}
	h9 = *(*int64)(unsafe.Add(a, _consts[57]))
	dS = h9 << 1
	dT = 134217728
	if dS < dT {
		goto aI
	}
	bD = dT
aJ:
	if bC < bD {
		goto aK
	}
	dU = bC
aL:
	bE = dU
aH:
	dV = 134217728
	dW = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(dW) < uint64(dV) {
		goto aM
	}
	aB = 0
aN:
	dX = 1048576
	if uint64(dX) < uint64(aB) {
		goto aO
	}
	dY = dX
aP:
	if uint64(aB) < uint64(bE) {
		goto aQ
	}
	dZ = bE
aR:
	if dR < dZ {
		goto aS
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn2587(m, dR)
	a = m.M
aS:
	if uint32(G) < 8193 {
		goto aT
	}
	fM = Fn2588(m, G, ck)
	a = m.M
	cm = fM
	goto v
aI:
	bD = dS
	goto aJ
aK:
	dU = bD
	goto aL
aM:
	aB = int64(uint64(dV-dW) >> 2)
	goto aN
aO:
	dY = aB
	goto aP
aQ:
	dZ = dY
	goto aR
aT:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[49]))))
	fN = Fn2586(m, aP)
	a = m.M
	if fN == 0 {
		goto aF
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[3]))))
	aQ = aP * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	fO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[5])))
	if uint32(fO) <= uint32(ac) {
		G = cl
		goto u
	}
	goto aG
i:
	gk = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = ag + f
	*(*int32)(unsafe.Add(a, uint32(cC))) = E
	ah = D << 1
	if ah == gk {
		goto aU
	}
	cD = 4
	base.MemoryCopy(m, cC+cD, ag+Z+cD, ah)
aU:
	bL = 67
	if i == 0 {
		aE = bL
		ak = f
		goto d
	}
	cE = i & 3
	gl = 0
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i) < 4 {
		a0 = gl
		goto aV
	}
	aW = 0
	aX = ag + ah
aW:
	ai = aX + f
	aY = 4
	aj = cF + h + aW
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aj+aY))))
	*(*uint16)(unsafe.Add(a, uint32(ai+aY))) = uint16(gm)
	cG = 6
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aj+5))))
	*(*uint16)(unsafe.Add(a, uint32(ai+cG))) = uint16(gn)
	cH = 8
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(aj+cG))))
	*(*uint16)(unsafe.Add(a, uint32(ai+cH))) = uint16(gp)
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(aj+7))))
	*(*uint16)(unsafe.Add(a, uint32(ai+10))) = uint16(gq)
	aZ = aW + aY
	if i&-4 != aZ {
		aW = aZ
		aX = aX + cH
		goto aW
	}
	if cE == 0 {
		aE = bL
		ak = f
		goto d
	}
	a0 = aZ
aV:
	cI = 4
	a1 = ag + (f + a0<<1 + ah) + cI
	a2 = cF + (a0 + h) + cI
	cJ = cE
aX:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(gr)
	cK = cJ + -1
	if cK != 0 {
		a1 = a1 + 2
		a2 = a2 + 1
		cJ = cK
		goto aX
	}
	aE = bL
	ak = f
	goto d
ai:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cs+11)>>3))+uint32(_consts[49]))))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx<<1)+uint32(_consts[3]))))
	aT = cx * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[5])))
	if uint32(f6) <= uint32(ae) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4]))) = ae + cy
	f7 = *(*int32)(unsafe.Add(a, _consts[6]))
	f8 = 67
	*(*uint8)(unsafe.Add(a, uint32(f7+int32(uint32(ae)>>4)))) = uint8(f8)
	f = ae
	goto i
aZ:
	f = cw
	goto i
a0:
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = f3
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	ig = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(ig) >> 20)
	f4 = *(*int32)(unsafe.Add(a, _consts[52]))
	f5 = Fn2538(m, f4, 33561962, s)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = s + 32
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[4]))) = ad + cv
	f1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(f1+int32(uint32(ad)>>4)))) = uint8(cu)
	cw = ad
	goto w
aj:
	fX = 0
	ib = *(*int64)(unsafe.Add(a, _consts[53]))
	ic = *(*int64)(unsafe.Add(a, _consts[54]))
	d0 = ib + ic
	bF = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	id = *(*int64)(unsafe.Add(a, _consts[56]))
	if id < 51 {
		bH = bF
		goto a2
	}
	ie = *(*int64)(unsafe.Add(a, _consts[57]))
	d1 = ie << 1
	d2 = 134217728
	if d1 < d2 {
		goto a3
	}
	bG = d2
a4:
	if bF < bG {
		goto a5
	}
	d3 = bF
a6:
	bH = d3
a2:
	d4 = 134217728
	d5 = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(d5) < uint64(d4) {
		goto a7
	}
	aC = 0
a8:
	d6 = 1048576
	if uint64(d6) < uint64(aC) {
		goto a9
	}
	d7 = d6
ba:
	if uint64(aC) < uint64(bH) {
		goto bb
	}
	d8 = bH
bc:
	if d0 < d8 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn2587(m, d0)
	a = m.M
bd:
	if uint32(I) < 8193 {
		goto be
	}
	fY = Fn2588(m, I, cu)
	a = m.M
	cw = fY
	goto w
a3:
	bG = d1
	goto a4
a5:
	d3 = bG
	goto a6
a7:
	aC = int64(uint64(d4-d5) >> 2)
	goto a8
a9:
	d7 = aC
	goto ba
bb:
	d8 = d7
	goto bc
be:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[49]))))
	fZ = Fn2586(m, aR)
	a = m.M
	if fZ == 0 {
		goto a0
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[3]))))
	aS = aR * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[4])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[5])))
	if uint32(f0) <= uint32(ad) {
		I = cv
		goto s
	}
	goto a1
aY:
	cz = 67
	f9 = m.G0
	t = f9 - 32
	m.G0 = t
	J = cy
x:
	ga = *(*int32)(unsafe.Add(a, _consts[12]))
	if ga != 0 {
		goto bf
	}
	Fn2568(m)
	a = m.M
	goto x
bg:
	f = cB
	goto i
bh:
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = gh
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	il = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(il) >> 20)
	gi = *(*int32)(unsafe.Add(a, _consts[52]))
	gj = Fn2538(m, gi, 33561962, t)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = t + 32
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4]))) = af + cA
	gf = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(gf+int32(uint32(af)>>4)))) = uint8(cz)
	cB = af
	goto y
bf:
	gb = 0
	ih = *(*int64)(unsafe.Add(a, _consts[53]))
	ii = *(*int64)(unsafe.Add(a, _consts[54]))
	d9 = ih + ii
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	ij = *(*int64)(unsafe.Add(a, _consts[56]))
	if ij < 51 {
		bK = bI
		goto bj
	}
	ik = *(*int64)(unsafe.Add(a, _consts[57]))
	ea = ik << 1
	eb = 134217728
	if ea < eb {
		goto bk
	}
	bJ = eb
bl:
	if bI < bJ {
		goto bm
	}
	ec = bI
bn:
	bK = ec
bj:
	ed = 134217728
	ee = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(ee) < uint64(ed) {
		goto bo
	}
	aD = 0
bp:
	ef = 1048576
	if uint64(ef) < uint64(aD) {
		goto bq
	}
	eg = ef
br:
	if uint64(aD) < uint64(bK) {
		goto bs
	}
	eh = bK
bt:
	if d9 < eh {
		goto bu
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn2587(m, d9)
	a = m.M
bu:
	if uint32(J) < 8193 {
		goto bv
	}
	gc = Fn2588(m, J, cz)
	a = m.M
	cB = gc
	goto y
bk:
	bJ = ea
	goto bl
bm:
	ec = bJ
	goto bn
bo:
	aD = int64(uint64(ed-ee) >> 2)
	goto bp
bq:
	eg = aD
	goto br
bs:
	eh = eg
	goto bt
bv:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[49]))))
	gd = Fn2586(m, aU)
	a = m.M
	if gd == 0 {
		goto bh
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[3]))))
	aV = aU * 12
	af = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	ge = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[5])))
	if uint32(ge) <= uint32(af) {
		J = cA
		goto x
	}
	goto bi
a:
	du = p + 1
	if du != b7 {
		by = l
		b5 = o
		p = du
		goto Y
	}
	goto ae
af:
	if k&4398046511104 == 0 {
		goto bw
	}
	cM = b + 40
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	im = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ej = im
bx:
	switch base.I32_wrap_i64(ej) {
	case 0:
		l = e
		o = n
		goto a
	default:
		goto p
	case 7:
		goto by
	}
bw:
	ei = int64(uint64(k)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	ej = ei
	goto bx
by:
	iV = *(*float64)(unsafe.Add(a, uint32(b)+40))
	if base.I32_trunc_sat_f64_u(iV) == 0 {
		l = e
		o = n
		goto a
	}
	goto p
b:
	l = V
	o = base.F64_convert_i32_u(R)
	goto a
q:
	c2 = K << 1
	c3 = c2 + 4
	if uint32(c3) < 8193 {
		goto bz
	}
	c4 = 67
	gW = m.G0
	y = gW - 32
	m.G0 = y
	P = c3
z:
	gX = *(*int32)(unsafe.Add(a, _consts[12]))
	if gX != 0 {
		goto bA
	}
	Fn2568(m)
	a = m.M
	goto z
j:
	gV = 0
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = cX + O
	*(*int32)(unsafe.Add(a, uint32(cY))) = K
	if d == gV {
		goto bB
	}
	cZ = 4
	base.MemoryCopy(m, cY+cZ, cX+u+cZ, d)
bB:
	if g == 0 {
		goto bC
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = 4
	base.MemoryCopy(m, c0+O+d+c1, c0+v+c1, g)
bC:
	V = 195
	R = O
	goto b
ag:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+11)>>3))+uint32(_consts[49]))))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[3]))))
	a6 = cS * 12
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	gH = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[5])))
	if uint32(gH) <= uint32(am) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4]))) = am + cT
	gI = *(*int32)(unsafe.Add(a, _consts[6]))
	gJ = 195
	*(*uint8)(unsafe.Add(a, uint32(gI+int32(uint32(am)>>4)))) = uint8(gJ)
	O = am
	goto j
bE:
	O = cR
	goto j
bF:
	gD = 0
	gE = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = gE
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	it = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(it) >> 20)
	gF = *(*int32)(unsafe.Add(a, _consts[52]))
	gG = Fn2538(m, gF, 33561962, w)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = w + 32
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[4]))) = al + cQ
	gC = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(gC+int32(uint32(al)>>4)))) = uint8(cP)
	cR = al
	goto A
ah:
	gy = 0
	ip = *(*int64)(unsafe.Add(a, _consts[53]))
	iq = *(*int64)(unsafe.Add(a, _consts[54]))
	el = ip + iq
	bM = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	ir = *(*int64)(unsafe.Add(a, _consts[56]))
	if ir < 51 {
		bO = bM
		goto bH
	}
	is = *(*int64)(unsafe.Add(a, _consts[57]))
	em = is << 1
	en = 134217728
	if em < en {
		goto bI
	}
	bN = en
bJ:
	if bM < bN {
		goto bK
	}
	eo = bM
bL:
	bO = eo
bH:
	ep = 134217728
	eq = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(eq) < uint64(ep) {
		goto bM
	}
	aF = 0
bN:
	er = 1048576
	if uint64(er) < uint64(aF) {
		goto bO
	}
	es = er
bP:
	if uint64(aF) < uint64(bO) {
		goto bQ
	}
	et = bO
bR:
	if el < et {
		goto bS
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn2587(m, el)
	a = m.M
bS:
	if uint32(L) < 8193 {
		goto bT
	}
	gz = Fn2588(m, L, cP)
	a = m.M
	cR = gz
	goto A
bI:
	bN = em
	goto bJ
bK:
	eo = bN
	goto bL
bM:
	aF = int64(uint64(ep-eq) >> 2)
	goto bN
bO:
	es = aF
	goto bP
bQ:
	et = es
	goto bR
bT:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[49]))))
	gA = Fn2586(m, a4)
	a = m.M
	if gA == 0 {
		goto bF
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[3]))))
	a5 = a4 * 12
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[4])))
	gB = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[5])))
	if uint32(gB) <= uint32(al) {
		L = cQ
		goto r
	}
	goto bG
bD:
	cU = 195
	gK = m.G0
	x = gK - 32
	m.G0 = x
	N = cT
B:
	gL = *(*int32)(unsafe.Add(a, _consts[12]))
	if gL != 0 {
		goto bU
	}
	Fn2568(m)
	a = m.M
	goto B
bV:
	O = cW
	goto j
bW:
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = gS
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	iy = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(iy) >> 20)
	gT = *(*int32)(unsafe.Add(a, _consts[52]))
	gU = Fn2538(m, gT, 33561962, x)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = x + 32
	goto bV
bX:
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4]))) = an + cV
	gQ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(gQ+int32(uint32(an)>>4)))) = uint8(cU)
	cW = an
	goto C
bU:
	gM = 0
	iu = *(*int64)(unsafe.Add(a, _consts[53]))
	iv = *(*int64)(unsafe.Add(a, _consts[54]))
	eu = iu + iv
	bP = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	iw = *(*int64)(unsafe.Add(a, _consts[56]))
	if iw < 51 {
		bR = bP
		goto bY
	}
	ix = *(*int64)(unsafe.Add(a, _consts[57]))
	ev = ix << 1
	ew = 134217728
	if ev < ew {
		goto bZ
	}
	bQ = ew
b0:
	if bP < bQ {
		goto b1
	}
	ex = bP
b2:
	bR = ex
bY:
	ey = 134217728
	ez = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(ez) < uint64(ey) {
		goto b3
	}
	aG = 0
b4:
	eA = 1048576
	if uint64(eA) < uint64(aG) {
		goto b5
	}
	eB = eA
b6:
	if uint64(aG) < uint64(bR) {
		goto b7
	}
	eC = bR
b8:
	if eu < eC {
		goto b9
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn2587(m, eu)
	a = m.M
b9:
	if uint32(N) < 8193 {
		goto ca
	}
	gN = Fn2588(m, N, cU)
	a = m.M
	cW = gN
	goto C
bZ:
	bQ = ev
	goto b0
b1:
	ex = bQ
	goto b2
b3:
	aG = int64(uint64(ey-ez) >> 2)
	goto b4
b5:
	eB = aG
	goto b6
b7:
	eC = eB
	goto b8
ca:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[49]))))
	gO = Fn2586(m, a7)
	a = m.M
	if gO == 0 {
		goto bW
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[3]))))
	a8 = a7 * 12
	an = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4])))
	gP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[5])))
	if uint32(gP) <= uint32(an) {
		N = cV
		goto B
	}
	goto bX
k:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	dc = j + c
	*(*int32)(unsafe.Add(a, uint32(dc))) = K
	dd = dc + 4
	if e != 195 {
		goto cb
	}
	if d == 0 {
		goto e
	}
	de = d & 3
	if uint32(d) < 4 {
		bh = 0
		goto cc
	}
	be = c
	bf = u
	df = 0
cd:
	ar = j + be
	as = 4
	at = j + bf
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(at+as))))
	*(*uint16)(unsafe.Add(a, uint32(ar+as))) = uint16(hl)
	dg = 6
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(at+5))))
	*(*uint16)(unsafe.Add(a, uint32(ar+dg))) = uint16(hm)
	dh = 8
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(at+dg))))
	*(*uint16)(unsafe.Add(a, uint32(ar+dh))) = uint16(hn)
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(at+7))))
	*(*uint16)(unsafe.Add(a, uint32(ar+10))) = uint16(ho)
	bg = df + as
	if d&-4 != bg {
		be = be + dh
		bf = bf + as
		df = bg
		goto cd
	}
	if de == 0 {
		goto e
	}
	bh = bg
cc:
	di = j + 4
	bi = di + (bh + u)
	bj = di + (c + bh<<1)
	dj = de
ce:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(hp)
	dk = dj + -1
	if dk != 0 {
		bi = bi + 1
		bj = bj + 2
		dj = dk
		goto ce
	}
e:
	bk = d << 1
	if ek != 195 {
		goto cf
	}
	bY = 67
	if g == 0 {
		V = bY
		R = c
		goto b
	}
	dm = g & 3
	hq = 0
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g) < 4 {
		bp = hq
		goto cg
	}
	bl = 0
	bm = j + bk
ch:
	au = bm + c
	bn = 4
	av = dn + v + bl
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(av+bn))))
	*(*uint16)(unsafe.Add(a, uint32(au+bn))) = uint16(hr)
	do = 6
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(av+5))))
	*(*uint16)(unsafe.Add(a, uint32(au+do))) = uint16(hs)
	dp = 8
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(av+do))))
	*(*uint16)(unsafe.Add(a, uint32(au+dp))) = uint16(ht)
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(av+7))))
	*(*uint16)(unsafe.Add(a, uint32(au+10))) = uint16(hu)
	bo = bl + bn
	if g&-4 != bo {
		bl = bo
		bm = bm + dp
		goto ch
	}
	if dm == 0 {
		V = bY
		R = c
		goto b
	}
	bp = bo
cg:
	dq = 4
	bq = j + (c + bp<<1 + bk) + dq
	br = dn + (bp + v) + dq
	dr = dm
ci:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(hv)
	ds = dr + -1
	if ds != 0 {
		bq = bq + 2
		br = br + 1
		dr = ds
		goto ci
	}
	V = bY
	R = c
	goto b
bz:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c2+11)>>3))+uint32(_consts[49]))))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[3]))))
	bb = c7 * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[5])))
	if uint32(g7) <= uint32(ap) {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4]))) = ap + c8
	g8 = *(*int32)(unsafe.Add(a, _consts[6]))
	g9 = 67
	*(*uint8)(unsafe.Add(a, uint32(g8+int32(uint32(ap)>>4)))) = uint8(g9)
	c = ap
	goto k
ck:
	c = c6
	goto k
cl:
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = g4
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	iD = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(iD) >> 20)
	g5 = *(*int32)(unsafe.Add(a, _consts[52]))
	g6 = Fn2538(m, g5, 33561962, y)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = y + 32
	goto ck
cm:
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[4]))) = ao + c5
	g2 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(ao)>>4)))) = uint8(c4)
	c6 = ao
	goto D
bA:
	gY = 0
	iz = *(*int64)(unsafe.Add(a, _consts[53]))
	iA = *(*int64)(unsafe.Add(a, _consts[54]))
	eD = iz + iA
	bS = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	iB = *(*int64)(unsafe.Add(a, _consts[56]))
	if iB < 51 {
		bU = bS
		goto cn
	}
	iC = *(*int64)(unsafe.Add(a, _consts[57]))
	eE = iC << 1
	eF = 134217728
	if eE < eF {
		goto co
	}
	bT = eF
cp:
	if bS < bT {
		goto cq
	}
	eG = bS
cr:
	bU = eG
cn:
	eH = 134217728
	eI = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(eI) < uint64(eH) {
		goto cs
	}
	aH = 0
ct:
	eJ = 1048576
	if uint64(eJ) < uint64(aH) {
		goto cu
	}
	eK = eJ
cv:
	if uint64(aH) < uint64(bU) {
		goto cw
	}
	eL = bU
cx:
	if eD < eL {
		goto cy
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn2587(m, eD)
	a = m.M
cy:
	if uint32(P) < 8193 {
		goto cz
	}
	gZ = Fn2588(m, P, c4)
	a = m.M
	c6 = gZ
	goto D
co:
	bT = eE
	goto cp
cq:
	eG = bT
	goto cr
cs:
	aH = int64(uint64(eH-eI) >> 2)
	goto ct
cu:
	eK = aH
	goto cv
cw:
	eL = eK
	goto cx
cz:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[49]))))
	g0 = Fn2586(m, a9)
	a = m.M
	if g0 == 0 {
		goto cl
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[3]))))
	ba = a9 * 12
	ao = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[4])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[5])))
	if uint32(g1) <= uint32(ao) {
		P = c5
		goto z
	}
	goto cm
cj:
	c9 = 67
	ha = m.G0
	z = ha - 32
	m.G0 = z
	Q = c8
E:
	hb = *(*int32)(unsafe.Add(a, _consts[12]))
	if hb != 0 {
		goto cA
	}
	Fn2568(m)
	a = m.M
	goto E
cB:
	c = db
	goto k
cC:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = hi
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	iI = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(iI) >> 20)
	hj = *(*int32)(unsafe.Add(a, _consts[52]))
	hk = Fn2538(m, hj, 33561962, z)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = z + 32
	goto cB
cD:
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4]))) = aq + da
	hg = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hg+int32(uint32(aq)>>4)))) = uint8(c9)
	db = aq
	goto F
cA:
	hc = 0
	iE = *(*int64)(unsafe.Add(a, _consts[53]))
	iF = *(*int64)(unsafe.Add(a, _consts[54]))
	eM = iE + iF
	bV = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	iG = *(*int64)(unsafe.Add(a, _consts[56]))
	if iG < 51 {
		bX = bV
		goto cE
	}
	iH = *(*int64)(unsafe.Add(a, _consts[57]))
	eN = iH << 1
	eO = 134217728
	if eN < eO {
		goto cF
	}
	bW = eO
cG:
	if bV < bW {
		goto cH
	}
	eP = bV
cI:
	bX = eP
cE:
	eQ = 134217728
	eR = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(eR) < uint64(eQ) {
		goto cJ
	}
	aI = 0
cK:
	eS = 1048576
	if uint64(eS) < uint64(aI) {
		goto cL
	}
	eT = eS
cM:
	if uint64(aI) < uint64(bX) {
		goto cN
	}
	eU = bX
cO:
	if eM < eU {
		goto cP
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn2587(m, eM)
	a = m.M
cP:
	if uint32(Q) < 8193 {
		goto cQ
	}
	hd = Fn2588(m, Q, c9)
	a = m.M
	db = hd
	goto F
cF:
	bW = eN
	goto cG
cH:
	eP = bW
	goto cI
cJ:
	aI = int64(uint64(eQ-eR) >> 2)
	goto cK
cL:
	eT = aI
	goto cM
cN:
	eU = eT
	goto cO
cQ:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[49]))))
	he = Fn2586(m, bc)
	a = m.M
	if he == 0 {
		goto cC
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[3]))))
	bd = bc * 12
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4])))
	hf = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[5])))
	if uint32(hf) <= uint32(aq) {
		Q = da
		goto E
	}
	goto cD
cb:
	dl = d << 1
	if dl == 0 {
		goto e
	}
	base.MemoryCopy(m, dd, j+u+4, dl)
	goto e
cf:
	dt = g << 1
	if dt == 0 {
		goto cR
	}
	hw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dd+bk, hw+v+4, dt)
cR:
	V = 67
	R = c
	goto b
W:
	dv = 33561597
	goto X
U:
	dw = 33561548
	goto V
l:
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[1]))
	dG = hY + az
	*(*int32)(unsafe.Add(a, uint32(dG))) = bs
	if bs == hX {
		goto cS
	}
	base.MemoryCopy(m, dG+4, S, bs)
cS:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(az)
	goto f
S:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+11)>>3))+uint32(_consts[49]))))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(dB<<1)+uint32(_consts[3]))))
	bv = dB * 12
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[5])))
	if uint32(hJ) <= uint32(ax) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4]))) = ax + dC
	hK = *(*int32)(unsafe.Add(a, _consts[6]))
	hL = 195
	*(*uint8)(unsafe.Add(a, uint32(hK+int32(uint32(ax)>>4)))) = uint8(hL)
	az = ax
	goto l
cU:
	az = dA
	goto l
cV:
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = hG
	*(*int32)(unsafe.Add(a, uint32(B))) = T
	iN = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(iN) >> 20)
	hH = *(*int32)(unsafe.Add(a, _consts[52]))
	hI = Fn2538(m, hH, 33561962, B)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.G0 = B + 32
	goto cU
cW:
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4]))) = aw + dz
	hE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(aw)>>4)))) = uint8(dy)
	dA = aw
	goto G
T:
	hA = 0
	iJ = *(*int64)(unsafe.Add(a, _consts[53]))
	iK = *(*int64)(unsafe.Add(a, _consts[54]))
	eW = iJ + iK
	bZ = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	iL = *(*int64)(unsafe.Add(a, _consts[56]))
	if iL < 51 {
		b1 = bZ
		goto cX
	}
	iM = *(*int64)(unsafe.Add(a, _consts[57]))
	eX = iM << 1
	eY = 134217728
	if eX < eY {
		goto cY
	}
	b0 = eY
cZ:
	if bZ < b0 {
		goto c0
	}
	eZ = bZ
c1:
	b1 = eZ
cX:
	e0 = 134217728
	e1 = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(e1) < uint64(e0) {
		goto c2
	}
	aJ = 0
c3:
	e2 = 1048576
	if uint64(e2) < uint64(aJ) {
		goto c4
	}
	e3 = e2
c5:
	if uint64(aJ) < uint64(b1) {
		goto c6
	}
	e4 = b1
c7:
	if eW < e4 {
		goto c8
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn2587(m, eW)
	a = m.M
c8:
	if uint32(T) < 8193 {
		goto c9
	}
	hB = Fn2588(m, T, dy)
	a = m.M
	dA = hB
	goto G
cY:
	b0 = eX
	goto cZ
c0:
	eZ = b0
	goto c1
c2:
	aJ = int64(uint64(e0-e1) >> 2)
	goto c3
c4:
	e3 = aJ
	goto c5
c6:
	e4 = e3
	goto c7
c9:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[49]))))
	hC = Fn2586(m, bt)
	a = m.M
	if hC == 0 {
		goto cV
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[3]))))
	bu = bt * 12
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4])))
	hD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[5])))
	if uint32(hD) <= uint32(aw) {
		T = dz
		goto m
	}
	goto cW
cT:
	dD = 195
	hM = m.G0
	C = hM - 32
	m.G0 = C
	U = dC
H:
	hN = *(*int32)(unsafe.Add(a, _consts[12]))
	if hN != 0 {
		goto da
	}
	Fn2568(m)
	a = m.M
	goto H
db:
	az = dF
	goto l
dc:
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = hU
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	iS = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(iS) >> 20)
	hV = *(*int32)(unsafe.Add(a, _consts[52]))
	hW = Fn2538(m, hV, 33561962, C)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = C + 32
	goto db
J:
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[4]))) = ay + dE
	hS = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hS+int32(uint32(ay)>>4)))) = uint8(dD)
	dF = ay
	goto I
da:
	hO = 0
	iO = *(*int64)(unsafe.Add(a, _consts[53]))
	iP = *(*int64)(unsafe.Add(a, _consts[54]))
	e5 = iO + iP
	b2 = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	iQ = *(*int64)(unsafe.Add(a, _consts[56]))
	if iQ < 51 {
		b4 = b2
		goto dd
	}
	iR = *(*int64)(unsafe.Add(a, _consts[57]))
	e6 = iR << 1
	e7 = 134217728
	if e6 < e7 {
		goto de
	}
	b3 = e7
df:
	if b2 < b3 {
		goto dg
	}
	e8 = b2
dh:
	b4 = e8
dd:
	e9 = 134217728
	fa = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(fa) < uint64(e9) {
		goto di
	}
	aK = 0
dj:
	fb = 1048576
	if uint64(fb) < uint64(aK) {
		goto dk
	}
	fc = fb
dl:
	if uint64(aK) < uint64(b4) {
		goto dm
	}
	fd = b4
dn:
	if e5 < fd {
		goto do
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn2587(m, e5)
	a = m.M
do:
	if uint32(U) < 8193 {
		goto dp
	}
	hP = Fn2588(m, U, dD)
	a = m.M
	dF = hP
	goto I
de:
	b3 = e6
	goto df
dg:
	e8 = b3
	goto dh
di:
	aK = int64(uint64(e9-fa) >> 2)
	goto dj
dk:
	fc = aK
	goto dl
dm:
	fd = fc
	goto dn
dp:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[49]))))
	hQ = Fn2586(m, bw)
	a = m.M
	if hQ == 0 {
		goto dc
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[3]))))
	bx = bw * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[4])))
	hR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[5])))
	if uint32(hR) <= uint32(ay) {
		U = dE
		goto H
	}
	goto J
	goto J
}
func Fn2704(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var bx, c, aq, d, A, B, C, D, ar, as, at, E, F, G, H, au int32
	var I, av, b int32
	var e int64
	var f, aw, ax, ay, J, K, az, aA, aB, aC, aD, aE, aF, aG, aH, g float64
	var aI, aJ, aK, L, h, aL, aM, aN, N, aO, aP, aQ, aR, aS, aT, O float64
	var aU, aV, aW, aX, aY, aZ, P, a0, a1, a2, a3, a4, a5, by, a6, bz float64
	var bA, i, a7, a8, a9, Q, R, j, k, w, S, ba, s, bb, T, bc float64
	var U, bd, be, V, W, X, l, n, x, Y, bf, t, bg, Z, bh, aa float64
	var bi, bj, ab, ac, ad, o, p, y, ae, bk, u, bl, af, bm, ag, bn float64
	var bo, ah, ai, aj, bp, bq, br, q, r, z, ak, bs, v, bt, al, bu float64
	var am, bv, bw, an, ao, ap float64
	bx = m.G0
	c = bx - 48
	m.G0 = c
	e = base.I64_reinterpret_f64(l0)
	aq = base.I32_wrap_i64(int64(uint64(e) >> 32))
	d = aq & 2147483647
	if 1074752122 < uint32(d) {
		if uint32(d) < 1075594812 {
			if uint32(d) < 1075183037 {
				if d == 1074977148 {
					i = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
					E = base.I32_trunc_sat_f64_s(i)
					a7 = base.F64_add(l0, base.F64_mul(i, float64(-1.5707963267341256)))
					a8 = base.F64_mul(i, float64(6.077100506506192e-11))
					a9 = base.F64_sub(a7, a8)
					if base.F64_lt(a9, float64(-0.7853981633974483)) != 0 {
						R = base.F64_add(i, float64(-1))
						F = E + -1
						j = R
						k = base.F64_add(l0, base.F64_mul(R, float64(-1.5707963267341256)))
						w = base.F64_mul(R, float64(6.077100506506192e-11))
					} else {
						if base.F64_gt(a9, float64(0.7853981633974483)) == 0 {
							F = E
							j = i
							k = a7
							w = a8
						} else {
							Q = base.F64_add(i, float64(1))
							F = E + 1
							j = Q
							k = base.F64_add(l0, base.F64_mul(Q, float64(-1.5707963267341256)))
							w = base.F64_mul(Q, float64(6.077100506506192e-11))
						}
					}
					S = base.F64_sub(k, w)
					*(*float64)(unsafe.Add(a, uint32(l1))) = S
					if 4544132024016830464 <= uint64(base.I64_reinterpret_f64(S)&9218868437227405312) {
						V = S
						W = k
						X = w
					} else {
						ba = base.F64_mul(j, float64(6.077100506303966e-11))
						s = base.F64_sub(k, ba)
						bb = base.F64_sub(base.F64_mul(j, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(k, s), ba))
						T = base.F64_sub(s, bb)
						*(*float64)(unsafe.Add(a, uint32(l1))) = T
						if uint64(base.I64_reinterpret_f64(T)&9151314442816847872) <= 4395513236313604095 {
							bc = base.F64_mul(j, float64(2.0222662487111665e-21))
							U = base.F64_sub(s, bc)
							bd = base.F64_sub(base.F64_mul(j, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(s, U), bc))
							be = base.F64_sub(U, bd)
							*(*float64)(unsafe.Add(a, uint32(l1))) = be
							V = be
							W = U
							X = bd
						} else {
							V = T
							W = s
							X = bb
						}
					}
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(W, V), X)
					b = F
				} else {
					if e < 0 {
						aR = base.F64_add(l0, float64(4.712388980202377))
						aS = float64(1.8231301519518578e-10)
						aT = base.F64_add(aR, aS)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aT
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aR, aT), aS)
						b = -3
					} else {
						aO = base.F64_add(l0, float64(-4.712388980202377))
						aP = float64(-1.8231301519518578e-10)
						aQ = base.F64_add(aO, aP)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aQ
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aO, aQ), aP)
						b = 3
					}
				}
			} else {
				if d != 1075388923 {
					if e < 0 {
						aX = base.F64_add(l0, float64(6.2831853069365025))
						aY = float64(2.430840202602477e-10)
						aZ = base.F64_add(aX, aY)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aZ
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aX, aZ), aY)
						b = -4
					} else {
						aU = base.F64_add(l0, float64(-6.2831853069365025))
						aV = float64(-2.430840202602477e-10)
						aW = base.F64_add(aU, aV)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aW
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aU, aW), aV)
						b = 4
					}
				} else {
					h = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
					C = base.I32_trunc_sat_f64_s(h)
					aL = base.F64_add(l0, base.F64_mul(h, float64(-1.5707963267341256)))
					aM = base.F64_mul(h, float64(6.077100506506192e-11))
					aN = base.F64_sub(aL, aM)
					if base.F64_lt(aN, float64(-0.7853981633974483)) == 0 {
						if base.F64_gt(aN, float64(0.7853981633974483)) == 0 {
							G = C
							l = h
							n = aL
							x = aM
						} else {
							O = base.F64_add(h, float64(1))
							G = C + 1
							l = O
							n = base.F64_add(l0, base.F64_mul(O, float64(-1.5707963267341256)))
							x = base.F64_mul(O, float64(6.077100506506192e-11))
						}
					} else {
						N = base.F64_add(h, float64(-1))
						G = C + -1
						l = N
						n = base.F64_add(l0, base.F64_mul(N, float64(-1.5707963267341256)))
						x = base.F64_mul(N, float64(6.077100506506192e-11))
					}
					Y = base.F64_sub(n, x)
					*(*float64)(unsafe.Add(a, uint32(l1))) = Y
					if 4544132024016830464 <= uint64(base.I64_reinterpret_f64(Y)&9218868437227405312) {
						ab = Y
						ac = n
						ad = x
					} else {
						bf = base.F64_mul(l, float64(6.077100506303966e-11))
						t = base.F64_sub(n, bf)
						bg = base.F64_sub(base.F64_mul(l, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(n, t), bf))
						Z = base.F64_sub(t, bg)
						*(*float64)(unsafe.Add(a, uint32(l1))) = Z
						if uint64(base.I64_reinterpret_f64(Z)&9151314442816847872) <= 4395513236313604095 {
							bh = base.F64_mul(l, float64(2.0222662487111665e-21))
							aa = base.F64_sub(t, bh)
							bi = base.F64_sub(base.F64_mul(l, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(t, aa), bh))
							bj = base.F64_sub(aa, bi)
							*(*float64)(unsafe.Add(a, uint32(l1))) = bj
							ab = bj
							ac = aa
							ad = bi
						} else {
							ab = Z
							ac = t
							ad = bg
						}
					}
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ac, ab), ad)
					b = G
				}
			}
		} else {
			if 1094263291 <= uint32(d) {
				if uint32(d) < 2146435072 {
					a1 = base.F64_reinterpret_i64(e&4503599627370495 | 4710765210229538816)
					a2 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(a1))
					*(*float64)(unsafe.Add(a, uint32(c)+8)) = a2
					a3 = float64(1.6777216e+07)
					a4 = base.F64_mul(base.F64_sub(a1, a2), a3)
					a5 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(a4))
					*(*float64)(unsafe.Add(a, uint32(c)+16)) = a5
					*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_mul(base.F64_sub(a4, a5), a3)
					D = c + 24
					ar = 4
					for {
						as = ar + -1
						by = *(*float64)(unsafe.Add(a, uint32(D)))
						if base.F64_eq(by, float64(0)) != 0 {
							D = D + -8
							ar = as
							continue
						}
						break
						break
					}
					at = Fn2701(m, c+8, c+32, int32(uint32(d)>>20)+-1046, as, 1)
					a = m.M
					a6 = *(*float64)(unsafe.Add(a, uint32(c)+32))
					if -1 < e {
						*(*float64)(unsafe.Add(a, uint32(l1))) = a6
						bA = *(*float64)(unsafe.Add(a, uint32(c)+40))
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = bA
						b = at
					} else {
						*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(a6)
						bz = *(*float64)(unsafe.Add(a, uint32(c)+40))
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(bz)
						b = 0 - at
					}
				} else {
					a0 = base.F64_sub(l0, l0)
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = a0
					*(*float64)(unsafe.Add(a, uint32(l1))) = a0
					b = 0
				}
			} else {
				g = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
				B = base.I32_trunc_sat_f64_s(g)
				aI = base.F64_add(l0, base.F64_mul(g, float64(-1.5707963267341256)))
				aJ = base.F64_mul(g, float64(6.077100506506192e-11))
				aK = base.F64_sub(aI, aJ)
				if base.F64_lt(aK, float64(-0.7853981633974483)) == 0 {
					if base.F64_gt(aK, float64(0.7853981633974483)) == 0 {
						H = B
						o = g
						p = aI
						y = aJ
					} else {
						P = base.F64_add(g, float64(1))
						H = B + 1
						o = P
						p = base.F64_add(l0, base.F64_mul(P, float64(-1.5707963267341256)))
						y = base.F64_mul(P, float64(6.077100506506192e-11))
					}
				} else {
					L = base.F64_add(g, float64(-1))
					H = B + -1
					o = L
					p = base.F64_add(l0, base.F64_mul(L, float64(-1.5707963267341256)))
					y = base.F64_mul(L, float64(6.077100506506192e-11))
				}
				ae = base.F64_sub(p, y)
				*(*float64)(unsafe.Add(a, uint32(l1))) = ae
				au = int32(uint32(d) >> 20)
				if au-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ae))>>52))&2047 <= 16 {
					ah = ae
					ai = p
					aj = y
				} else {
					bk = base.F64_mul(o, float64(6.077100506303966e-11))
					u = base.F64_sub(p, bk)
					bl = base.F64_sub(base.F64_mul(o, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(p, u), bk))
					af = base.F64_sub(u, bl)
					*(*float64)(unsafe.Add(a, uint32(l1))) = af
					if 50 <= au-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(af))>>52))&2047 {
						bm = base.F64_mul(o, float64(2.0222662487111665e-21))
						ag = base.F64_sub(u, bm)
						bn = base.F64_sub(base.F64_mul(o, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(u, ag), bm))
						bo = base.F64_sub(ag, bn)
						*(*float64)(unsafe.Add(a, uint32(l1))) = bo
						ah = bo
						ai = ag
						aj = bn
					} else {
						ah = af
						ai = u
						aj = bl
					}
				}
				*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ai, ah), aj)
				b = H
			}
		}
	} else {
		if aq&1048575 != 598523 {
			if 1073928572 < uint32(d) {
				if -1 < e {
					bp = base.F64_add(l0, float64(-3.1415926534682512))
					bq = float64(-1.2154201013012384e-10)
					br = base.F64_add(bp, bq)
					*(*float64)(unsafe.Add(a, uint32(l1))) = br
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(bp, br), bq)
					b = 2
				} else {
					aF = base.F64_add(l0, float64(3.1415926534682512))
					aG = float64(1.2154201013012384e-10)
					aH = base.F64_add(aF, aG)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aH
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aF, aH), aG)
					b = -2
				}
			} else {
				if e <= -1 {
					aC = base.F64_add(l0, float64(1.5707963267341256))
					aD = float64(6.077100506506192e-11)
					aE = base.F64_add(aC, aD)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aE
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aC, aE), aD)
					b = -1
				} else {
					az = base.F64_add(l0, float64(-1.5707963267341256))
					aA = float64(-6.077100506506192e-11)
					aB = base.F64_add(az, aA)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aB
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(az, aB), aA)
					b = 1
				}
			}
		} else {
			f = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
			A = base.I32_trunc_sat_f64_s(f)
			aw = base.F64_add(l0, base.F64_mul(f, float64(-1.5707963267341256)))
			ax = base.F64_mul(f, float64(6.077100506506192e-11))
			ay = base.F64_sub(aw, ax)
			if base.F64_lt(ay, float64(-0.7853981633974483)) == 0 {
				if base.F64_gt(ay, float64(0.7853981633974483)) == 0 {
					I = A
					q = f
					r = aw
					z = ax
				} else {
					K = base.F64_add(f, float64(1))
					I = A + 1
					q = K
					r = base.F64_add(l0, base.F64_mul(K, float64(-1.5707963267341256)))
					z = base.F64_mul(K, float64(6.077100506506192e-11))
				}
			} else {
				J = base.F64_add(f, float64(-1))
				I = A + -1
				q = J
				r = base.F64_add(l0, base.F64_mul(J, float64(-1.5707963267341256)))
				z = base.F64_mul(J, float64(6.077100506506192e-11))
			}
			ak = base.F64_sub(r, z)
			*(*float64)(unsafe.Add(a, uint32(l1))) = ak
			av = int32(uint32(d) >> 20)
			if av-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ak))>>52))&2047 <= 16 {
				an = ak
				ao = r
				ap = z
			} else {
				bs = base.F64_mul(q, float64(6.077100506303966e-11))
				v = base.F64_sub(r, bs)
				bt = base.F64_sub(base.F64_mul(q, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(r, v), bs))
				al = base.F64_sub(v, bt)
				*(*float64)(unsafe.Add(a, uint32(l1))) = al
				if 50 <= av-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(al))>>52))&2047 {
					bu = base.F64_mul(q, float64(2.0222662487111665e-21))
					am = base.F64_sub(v, bu)
					bv = base.F64_sub(base.F64_mul(q, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(v, am), bu))
					bw = base.F64_sub(am, bv)
					*(*float64)(unsafe.Add(a, uint32(l1))) = bw
					an = bw
					ao = am
					ap = bv
				} else {
					an = al
					ao = v
					ap = bt
				}
			}
			*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ao, an), ap)
			b = I
		}
	}
	m.G0 = c + 48
	return b
}
