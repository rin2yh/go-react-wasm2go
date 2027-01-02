package p187

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p186"
	"math"
	"unsafe"
)

func Fn66(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, b int32
	a = 1
	if uint32(a) < uint32(l1) {
		b = l1
	} else {
		b = a
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = l0
	{
		m.ExcTag = uint32(int32(0))
		m.ExcVals[0] = uint64(uint32(l0 + 8))
		m.ExcPending = 1
	}
	return
}
func Fn83(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var be, b, bf, bg, S, c, g, bh, h, A, bi, T, U, V, bj, bk int32
	var bl, bm, bn, W, bo, bp, bq, br, X, bs, bt, bu, bv, bw, bx, by int32
	var Y, i, bz, j, B, bA, Z, aa, ab, bB, bC, ac, k, bD, l, C int32
	var bE, ad, ae, af, bF, bG, ag, n, bH, o, D, bI, ah, ai, aj, bJ int32
	var bK, bL, ak, p, bM, q, E, bN, al, am, an, bO, bP, bQ, ao, f int32
	var bR, r, F, bS, ap, aq, ar, as, bT, bU, at, s, bV, t, G, bW int32
	var au, av, aw, bX, bY, ax, u, bZ, v, H, b0, ay, az, aA, b1, b2 int32
	var b3, b4, b5, b6 int32
	var d, b7, b8, b9, ca, cb, cc, aB, aC, cd, ce, cf, cg, ch, ci, cj int64
	var ck, cl, cm, aD, cn, co, cp, cq, cr, aE, aF, w, cs, ct, aG, cu int64
	var cv, cw, cx, x, cy, cz, cA, cB, y, cC, cD, cE, cF, aH, cG, cH int64
	var cI, cJ, aI, aJ, cK, cL, cM, cN, cO, cP, aK, aL, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, I, J, aM, aN, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var aO, aP, c6, c7, K, L, z, aQ, aR, c8, c9, da, db, dc, dd, de int64
	var df, dg, dh, N, O, aS, aT, di, dj, dk, aU, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, P, Q, aV, aW, dv, dw, dx, dy, dz, dA, dB int64
	var dC, aX, aY, dD, dE, aZ, a0, dF, dG, dH, dI, dJ, dK, a1, a2, e int64
	var a3, a4, a5, a6, dL, dM int64
	var dN, dO, a7, a8, dP, a9, ba, R, dQ, bb, bc, bd, dR, dS, dT, dU float64
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 float64
	be = m.G0
	b = be - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bf-(b+1200)) < 131073 {
		goto g
	}
	Fn8678(m, b+1200)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b8
	S = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dN = *(*float64)(unsafe.Add(a, uint32(l3)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b9 == 7 {
		goto s
	}
	g = S
t:
	if g == 0 {
		h = S
		goto u
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bh
u:
	if h == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[2])))
	if int32(uint32(A)>>16) != h {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	T = c + bi
	U = A & 65535
	V = U << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ca
	dO = *(*float64)(unsafe.Add(a, uint32(T+V+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = dO
v:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aB
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ce
	Fn10157(m, b+1136, b+848, 111656, 3805512)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ch
	Fn9870(m, b+3248, b+832, b+816, b+800)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cm
	Fn10157(m, b+1184, b+784, 130528, 3805584)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(aD+-1) {
		goto w
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		goto c
	}
b:
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cx
	Fn10157(m, b+3248, b+592, 130528, 3805728)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = x
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	R = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(l1)
	X = c + l1
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(X)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cz
	dQ = *(*float64)(unsafe.Add(a, uint32(X)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dQ
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cB
	Fn10157(m, b+1152, b+576, 111688, 3805800)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cF
	Fn9870(m, b+976, b+560, b+544, b+528)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(aH+-1) {
		goto x
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto i
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = x
	if 1 < uint64(x+-1) {
		goto y
	}
	bd = float64(0)
	if base.F64_gt(R, bd)|base.F64_lt(R, bd) == 1 {
		goto e
	}
j:
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dq
	at = 0
	d1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dr == 7 {
		goto z
	}
	s = at
A:
	if s == 0 {
		t = at
		goto B
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bV
B:
	if t == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[3])))
	if int32(uint32(G)>>16) != t {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	au = c + bW
	av = G & 65535
	aw = av << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ds
	d2 = *(*float64)(unsafe.Add(a, uint32(au+aw+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = d2
C:
	P = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = P
	aV = 4631670741773844480
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	Fn9870(m, b+3248, b+112, b+96, b+80)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dy
	ax = 0
	d3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dz == 7 {
		goto D
	}
	u = ax
E:
	if u == 0 {
		v = ax
		goto F
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bZ
F:
	if v == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[4])))
	if int32(uint32(H)>>16) != v {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ay = c + b0
	az = H & 65535
	aA = az << 3
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dA
	d4 = *(*float64)(unsafe.Add(a, uint32(ay+aA+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = d4
G:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aX
	dD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dE
	Fn10157(m, b+3248, b+48, 111688, 3806592)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a0
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dH
	Fn9870(m, b+3248, b+32, b+16, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
f:
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b4 == 0 {
		goto H
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
I:
	m.G0 = b + 3264
	return
a:
	return
s:
	g = base.I32_trunc_sat_f64_u(dN)
	goto t
h:
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cc
	Fn9162(m, b+3248, b+864, 443768, 3805440)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto v
m:
	a2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a2
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
	a3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a3
	a4 = 4691375734990569472
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e
	a6 = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	Fn9125(m, b+1056, b+672, b+656, b+640, b+624)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dM
	Fn10015(m, b+608)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = c + l1
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(W)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cp
	dP = *(*float64)(unsafe.Add(a, uint32(W)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dP
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cr
	Fn10157(m, b+3248, b+752, 111688, 3805656)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aF
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aE
	Fn9870(m, b+1088, b+736, b+720, b+704)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(aG+-1) {
		goto J
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) != 1 {
		goto b
	}
	goto m
w:
	if aD == 0 {
		goto c
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = co
	bn = Fn10003(m, b+768)
	a = m.M
	if bn != 0 {
		goto b
	}
	goto c
J:
	if aG == 0 {
		goto b
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cv
	bq = Fn10003(m, b+688)
	a = m.M
	if bq != 0 {
		goto m
	}
	goto b
e:
	Y = 0
	dR = *(*float64)(unsafe.Add(a, uint32(l3)))
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cM == 7 {
		goto K
	}
	i = Y
L:
	if i == 0 {
		j = Y
		goto M
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bz
M:
	if j == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[5])))
	if int32(uint32(B)>>16) != j {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Z = c + bA
	aa = B & 65535
	ab = aa << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cN
	dS = *(*float64)(unsafe.Add(a, uint32(Z+ab+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = dS
N:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cR
	Fn9881(m, b+1104, b+432, b+416)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cT
	ac = 0
	dT = *(*float64)(unsafe.Add(a, uint32(l3)))
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cU == 7 {
		goto O
	}
	k = ac
P:
	if k == 0 {
		l = ac
		goto Q
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bD
Q:
	if l == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[6])))
	if int32(uint32(C)>>16) != l {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ad = c + bE
	ae = C & 65535
	af = ae << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cV
	dU = *(*float64)(unsafe.Add(a, uint32(ad+af+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = dU
R:
	I = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = I
	aM = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aM
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = J
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	Fn9870(m, b+3248, b+384, b+368, b+352)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c1
	ag = 0
	dV = *(*float64)(unsafe.Add(a, uint32(l3)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c2 == 7 {
		goto S
	}
	n = ag
T:
	if n == 0 {
		o = ag
		goto U
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bH
U:
	if o == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[7])))
	if int32(uint32(D)>>16) != o {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ah = c + bI
	ai = D & 65535
	aj = ai << 3
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c3
	dW = *(*float64)(unsafe.Add(a, uint32(ah+aj+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = dW
V:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aO
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c7
	Fn10157(m, b+3248, b+320, 111688, 3806232)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = L
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = z
	aQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aQ
	aR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = K
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	Fn9933(m, b+3248, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dd
	ak = 0
	dX = *(*float64)(unsafe.Add(a, uint32(l3)))
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if de == 7 {
		goto W
	}
	p = ak
X:
	if p == 0 {
		q = ak
		goto Y
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bM
Y:
	if q == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[8])))
	if int32(uint32(E)>>16) != q {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	al = c + bN
	am = E & 65535
	an = am << 3
	df = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = df
	dY = *(*float64)(unsafe.Add(a, uint32(al+an+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = dY
Z:
	N = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = N
	aS = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	Fn9870(m, b+3248, b+208, b+192, b+176)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bQ == 0 {
		goto aa
	}
	ao = 0
	dZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dk == 7 {
		goto ab
	}
	f = ao
ac:
	if f == 0 {
		r = ao
		goto ad
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	r = bR
ad:
	if r == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[9])))
	if int32(uint32(F)>>16) != r {
		goto r
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	bS = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	ap = c + bS
	aq = F & 65535
	ar = 3
	as = aq << (uint(ar) % 32)
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(ap+as+F&65528)+8)) = d0
	*(*uint8)(unsafe.Add(a, uint32(ap+aq+as&524224))) = uint8(aU)
	if uint32(base.I32_wrap_i64(aU)) < uint32(ar) {
		goto f
	}
	Fn10056(m, f)
	a = m.M
	goto f
i:
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cJ
	Fn10157(m, b+3248, b+496, 111688, 3805872)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	Fn10157(m, b+1120, b+480, 3152, 3805944)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if bx == 1 {
		goto e
	}
	goto d
x:
	if aH == 0 {
		goto d
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	bu = Fn10003(m, b+512)
	a = m.M
	if bu == 0 {
		goto d
	}
	goto i
y:
	if x == 0 {
		goto j
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cL
	by = Fn10003(m, b+464)
	a = m.M
	if by == 0 {
		goto j
	}
	goto e
K:
	i = base.I32_trunc_sat_f64_u(dR)
	goto L
n:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cP
	Fn9162(m, b+3248, b+448, 444096, 3806016)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto N
O:
	k = base.I32_trunc_sat_f64_u(dT)
	goto P
o:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cX
	Fn9162(m, b+3248, b+400, 444056, 3806088)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto R
S:
	n = base.I32_trunc_sat_f64_u(dV)
	goto T
p:
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c5
	Fn9162(m, b+3248, b+336, 443768, 3806160)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto V
W:
	p = base.I32_trunc_sat_f64_u(dX)
	goto X
q:
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dh
	Fn9162(m, b+3248, b+224, 444056, 3806304)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto Z
aa:
	Fn10017(m, 42, 96824)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	f = base.I32_trunc_sat_f64_u(dZ)
	goto ac
r:
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = do
	Fn9166(m, b+3248, b+160, 444168, b+144, 3806376, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto f
z:
	s = base.I32_trunc_sat_f64_u(d1)
	goto A
k:
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = du
	Fn9162(m, b+3248, b+128, 444056, 3806448)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto C
D:
	u = base.I32_trunc_sat_f64_u(d3)
	goto E
l:
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dC
	Fn9162(m, b+3248, b+64, 443768, 3806520)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto G
H:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto I
}
func Fn1963(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var da, b, db, dc, d, n, aS, aT, dd, de, df, dg, g, dh, di, dj int32
	var h, dk, aU, dl, aV, i, aW, aa, dm, dn, do, aX, dp, dq, aY, dr int32
	var ds, dt, aZ, a0, ab, a1, o, E, ac, a2, a3, a4, a5, ad, a6, r int32
	var ae, a7, a8, a9, ba, F, af, s, bb, bc, bd, ag, ah, be, bf, bg int32
	var bh, bi, ai, G, bj, bk, du, bl, H, aj, dv, bm, ak, bn, bo, bp int32
	var t, bq, br, bs, al, dw, dx, dy, am, dz, dA, dB, dC, dD, bt, bu int32
	var I, J, bv, bw, bx, dE, by, K, dF, L, N, bz, u, bA, bB, v int32
	var an, dG, ao, ap, dH, bC, bD, dI, dJ, aq, dK, dL, bE, dM, dN, dO int32
	var bF, O, bG, ar, dP, dQ, w, bH, bI, dR, dS, dT, bJ, bK, bL, bM int32
	var bN, dU, bO, bP, dV, dW, bQ, bR, as, bS, p, P, at, bT, bU, bV int32
	var bW, au, bX, x, av, bY, bZ, b0, b1, Q, aw, y, b2, b3, b4, ax int32
	var ay, b5, b6, b7, b8, b9, az, R, ca, cb, dX, cc, S, aA, dY, cd int32
	var aB, ce, cf, cg, z, ch, ci, cj, aC, dZ, d0, d1, aD, d2, d3, d4 int32
	var d5, d6, d7, d8, ck, cl, aE, cm, q, T, aF, cn, co, cp, cq, aG int32
	var cr, A, aH, cs, ct, cu, cv, U, aI, B, cw, cx, cy, aJ, aK, cz int32
	var cA, cB, cC, cD, aL, V, cE, cF, d9, cG, W, aM, ea, cH, aN, cI int32
	var cJ, cK, C, cL, cM, cN, aO, eb, ec, ed, aP, ee, ef, eg, eh, ei int32
	var ej, ek, el int32
	var e, cO, cP, cQ, cR, em, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	var ex, ey, ez, eA, eB, eC, eD, eE, cS, cT, cU, eF, eG, eH, cV, cW int64
	var j, cX, eI, eJ, eK, eL, cY, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, cZ int64
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int64
	var fq, fr, fs, ft, fu, c0, fv, fw, fx, aQ, fy, fz, c1, fA, fB, fC int64
	var fD, fE, c2, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, c3, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int64
	var gn, gp, gq, gr, gs, gt, c4, gu, gv, gw, gx, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, c5 int64
	var k, c6, gP, gQ, gR, D, c, gS, gT, gU, gV, gW, c7, X, gX, Y float64
	var f, Z, gY, gZ, g0, l, g1, c8, aR, c9, g2, g3, g4, g5, g6, g7 float64
	da = m.G0
	b = da - 3424
	m.G0 = b
	if 33030144 <= uint32(b+1376) {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(db-(b+1376)) < 131073 {
		goto i
	}
	Fn8678(m, b+1376)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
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
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cP = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cP
	c6 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = c6
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	n = d + l1
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	gP = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cQ
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cP
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(aS)
	aT = d + aS
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+48)))
	gQ = *(*float64)(unsafe.Add(a, uint32(aT)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = gQ
	em = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cR
	en = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = en
	Fn9878(m, b+1296, b+1072, b+1056)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ep
	Fn10157(m, b+1264, b+1040, 3152, 4366104)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eq
	gR = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = gR
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = es
	Fn10157(m, b+1264, b+1024, 130592, 4366176)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eA
	Fn9876(m, b+1248, b+1008, b+992, b+976, b+960)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cO
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = k
	g = base.I32_wrap_i64(cO)
	if g == 72 {
		goto z
	}
	if g == 0 {
		goto A
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eE
	Fn9166(m, b+1088, b+896, 352, b+880, 4366248, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = c6
	D = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = D
	h = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = base.I64_extend_i32_u(h)
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = d + dk
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cV
	c = *(*float64)(unsafe.Add(a, uint32(aU)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = c
	if cV != 1 {
		goto C
	}
	if h == 72 {
		goto D
	}
	if h == 81 {
		goto E
	}
	if h != 0 {
		goto F
	}
	Fn10017(m, 42, 96824)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
A:
	Fn10017(m, 42, 96824)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(k))
	cS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cS
	cT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cT
	cU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cS
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cU
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eH
	Fn9083(m, b+1088, b+944, b+928, b+912)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto B
G:
	Fn10017(m, 42, 440040)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 440040)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	m.G0 = b + 3424
	return
C:
	if h == 0 {
		goto H
	}
	if h != 7 {
		goto J
	}
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto G
	}
J:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gk
	Fn9074(m, b+1200, b+864)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if d8 == 5 {
		aO = 0
		goto K
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gm
	ck = b + 848
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if cl == 5 {
		cK = 0
		goto j
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(ck)))
	aE = base.I32_trunc_sat_f64_u(g5)
	cm = 2147483647
	if uint32(aE) < uint32(cm) {
		goto L
	}
	q = cm
M:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, uint32(T+aE)))
	if cl != 67 {
		goto N
	}
	cn = 1
	co = aF << (uint(cn) % 32)
	if cn <= co {
		goto O
	}
	C = 374761393
e:
	cL = (int32(uint32(C)>>15) ^ C) * -2048144777
	cM = (int32(uint32(cL)>>13) ^ cL) * -1028477379
	cN = int32(uint32(cM)>>16) ^ cM
P:
	aO = cN
K:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gr
	Fn8916(m, b+1184, b+832, b+816, aO, 0)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if g != 72 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	ec = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(k))))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(ec)
R:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	aP = base.I32_wrap_i64(c4)
	if aP == 58 {
		goto k
	}
	if aP == 195 {
		goto k
	}
	if aP != 67 {
		goto S
	}
k:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gx
	Fn9281(m, b+1152, b+784, b+768)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
l:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if eg != 58 {
		goto T
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gI
	Fn9241(m, b+1136, b+672, b+656, aO, b+640, 1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto b
F:
	if h != 7 {
		goto U
	}
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto I
	}
U:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fP
	Fn9074(m, b+1216, b+224)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if dW == 5 {
		aC = 0
		goto V
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fR
	bQ = b + 208
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if bR == 5 {
		cg = 0
		goto m
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(bQ)))
	as = base.I32_trunc_sat_f64_u(g2)
	bS = 2147483647
	if uint32(as) < uint32(bS) {
		goto W
	}
	p = bS
X:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(P+as)))
	if bR != 67 {
		goto Y
	}
	bT = 1
	bU = at << (uint(bT) % 32)
	if bT <= bU {
		goto Z
	}
	z = 374761393
f:
	ch = (int32(uint32(z)>>15) ^ z) * -2048144777
	ci = (int32(uint32(ch)>>13) ^ ch) * -1028477379
	cj = int32(uint32(ci)>>16) ^ ci
aa:
	aC = cj
V:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fV
	Fn8916(m, b+1200, b+192, b+176, aC, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if g != 72 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	d0 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(k))))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(d0)
ac:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	aD = base.I32_wrap_i64(c3)
	if aD == 58 {
		goto n
	}
	if aD == 195 {
		goto n
	}
	if aD != 67 {
		goto ad
	}
n:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f1
	Fn9281(m, b+1168, b+144, b+128)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
o:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if d4 != 58 {
		goto ae
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gc
	Fn9241(m, b+1152, b+32, b+16, aC, b, 1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto b
E:
	bt = base.F64_gt(c, float64(-1)) & base.F64_lt(c, float64(4.294967296e+09))
	if bt != 1 {
		goto af
	}
	I = base.I32_trunc_sat_f64_u(c)
ag:
	J = d + base.I32_trunc_sat_f64_u(D)
	c7 = float64(0)
	c0 = 0
	bv = 0
	if base.F64_ne(c, base.F64_convert_i32_u(I)) != 0 {
		aQ = c0
		Z = c7
		aq = bv
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if bw != -1 {
		bD = bw
		goto ah
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fw
	bx = b + 624
	X = float64(0)
	dE = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	gX = *(*float64)(unsafe.Add(a, uint32(bx)))
	K = by + base.I32_trunc_sat_f64_u(gX)
	dF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	N = *(*int32)(unsafe.Add(a, uint32(by+(dF-L)+-4)))
	if N < dE {
		f = X
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if -1 < bz {
		ap = bz
		goto q
	}
	fx = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	u = base.I32_wrap_i64(fx)
	if 83 <= u {
		goto ai
	}
	v = 1
g:
	an = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if -1 < an {
		goto aj
	}
	if N < L {
		f = X
		goto c
	}
	Y = base.F64_floor(base.F64_div(base.F64_convert_i32_s(N-L), base.F64_convert_i32_u(v)))
	if base.F64_gt(Y, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(Y, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ao = base.I32_trunc_sat_f64_s(Y)
ak:
	if ao < 0 {
		f = X
		goto c
	}
	ap = ao
q:
	f = base.F64_convert_i32_u(ap)
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto s
	}
	bC = base.I32_trunc_sat_f64_s(f)
al:
	bD = bC
ah:
	if uint32(bD) <= uint32(I) {
		aQ = c0
		Z = c7
		aq = bv
		goto p
	}
	dI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+dI+I)+4)))
	aQ = 1
	Z = base.F64_convert_i32_u(dJ)
	aq = 1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = Z
	if g != 72 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
	dK = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(k))))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(dK)
	bE = 1
an:
	if aq&bE != 1 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	gY = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_add(Z, gY)
ap:
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	l = gZ
aq:
	if bt == 0 {
		goto ar
	}
	O = base.I32_trunc_sat_f64_u(c)
as:
	if base.F64_ne(c, base.F64_convert_i32_u(O)) != 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if bG != -1 {
		bN = bG
		goto at
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fL
	ar = b + 544
	dP = 0
	dQ = m.G0
	w = dQ - 16
	m.G0 = w
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	g1 = *(*float64)(unsafe.Add(a, uint32(ar)))
	bI = bH + base.I32_trunc_sat_f64_u(g1)
	dR = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(dR-dS+bH)))
	if dT&2147483647 == 2147483646 {
		bM = dP
		goto au
	}
	fM = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(w))) = fN
	bJ = Fn9061(m, w)
	a = m.M
	bK = 0
	if bK < bJ {
		goto av
	}
	bL = bK
aw:
	bM = bL
au:
	m.G0 = w + 16
	bN = bM
at:
	if uint32(bN) <= uint32(O) {
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	bP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ay:
	*(*uint8)(unsafe.Add(a, uint32(d+dU+O)+4)) = uint8(bP)
	goto b
D:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto t
	}
	i = base.I32_trunc_sat_f64_u(c)
az:
	if 2147483646 < uint32(i) {
		goto u
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto u
	}
	aW = base.I32_trunc_sat_f64_u(D)
	aa = d + aW
	dm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(dm) <= uint32(i) {
		goto aA
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(i) < uint32(dn) {
		goto aB
	}
aA:
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cW
d:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eJ
	if g != 72 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
	dp = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(k))))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(dp)
	aY = 1
aD:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if eN != 1 {
		goto v
	}
	if aY == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	gS = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	gT = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_add(gS, gT)
aE:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eV
	Fn10112(m, aW, i, b+240)
	a = m.M
	goto b
t:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aF
	}
	aV = 0
aG:
	i = aV
	goto az
aF:
	aV = -1
	goto aG
u:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eX
	Fn9074(m, b+1280, b+528)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if dt == 5 {
		al = 0
		goto aH
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eZ
	aZ = b + 512
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if a0 == 5 {
		bp = 0
		goto w
	}
	gU = *(*float64)(unsafe.Add(a, uint32(aZ)))
	ab = base.I32_trunc_sat_f64_u(gU)
	a1 = 2147483647
	if uint32(ab) < uint32(a1) {
		goto aI
	}
	o = a1
aJ:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(E+ab)))
	if a0 != 67 {
		goto aK
	}
	a2 = 1
	a3 = ac << (uint(a2) % 32)
	if a2 <= a3 {
		goto aL
	}
	t = 374761393
h:
	bq = (int32(uint32(t)>>15) ^ t) * -2048144777
	br = (int32(uint32(bq)>>13) ^ bq) * -1028477379
	bs = int32(uint32(br)>>16) ^ br
aM:
	al = bs
aH:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e3
	Fn8916(m, b+1088, b+496, b+480, al, 0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e5
	if g != 72 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	dx = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(k))))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(dx)
aO:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	am = base.I32_wrap_i64(cZ)
	if am == 58 {
		goto x
	}
	if am == 195 {
		goto x
	}
	if am != 67 {
		goto aP
	}
x:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fd
	Fn9281(m, b+1232, b+448, b+432)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
y:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if dB != 58 {
		goto aQ
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fo
	Fn9241(m, b+1088, b+336, b+320, al, b+304, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
aB:
	do = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+do+i<<3)))
	if j == 0 {
		cX = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cX
		*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cX
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1088)) = j
		goto d
	}
	if j&4398046511104 != 0 {
		aX = b + 1088
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
aC:
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eL
	Fn9872(m, b+1088, b+288)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cY
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eM
	aY = base.B2i32(cY == 1)
	goto aD
v:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eR
	Fn9558(m, b+1088, b+272, b+256)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eT
	goto aE
w:
	bs = bp
	goto aM
aI:
	o = ab
	goto aJ
aK:
	ai = o + ac
	if ac < 4 {
		H = o
		aj = 374761393
		goto aR
	}
	G = o
	bj = 374761393
aS:
	bk = G + 4
	du = *(*int32)(unsafe.Add(a, uint32(E+4+G)))
	bl = base.I32_rotl(du*-1028477379+bj, int32(17)) * 668265263
	if G+8 <= ai {
		G = bk
		bj = bl
		goto aS
	}
	H = bk
	aj = bl
aR:
	if ai == H {
		ak = aj
		goto aT
	}
	dv = *(*int32)(unsafe.Add(a, uint32(E+H)+4))
	bm = -1
	ak = base.I32_rotl(dv&int32(int64(bm<<(uint((ai-H)<<3)%32))^int64(bm))*-1028477379+aj, int32(17)) * 668265263
aT:
	bn = (int32(uint32(ak)>>15) ^ ak) * -2048144777
	bo = (int32(uint32(bn)>>13) ^ bn) * -1028477379
	bp = int32(uint32(bo)>>16) ^ bo
	goto w
aL:
	a4 = a3 + o
	a5 = 0
	ad = a5
	a6 = a5
	r = o + 2
	ae = 374761393
aU:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(E+r+2))))
	a8 = int32(int64(a7&255<<(uint(ad)%32)) | int64(a6))
	a9 = ad + 8
	if a9 != 32 {
		F = a9
		af = a8
		s = ae
		goto aV
	}
	ba = 0
	F = ba
	af = ba
	s = base.I32_rotl(a8*-1028477379+ae, int32(17)) * 668265263
aV:
	bb = int32(uint32(a7) >> 8)
	if bb == 0 {
		ag = F
		ah = af
		goto aW
	}
	bc = int32(int64(bb<<(uint(F)%32)) | int64(af))
	bd = F + 8
	if bd == 32 {
		goto aX
	}
	ag = bd
	ah = bc
aW:
	if a4 <= r {
		goto aY
	}
	bg = ag
	bh = ah
	bi = s
aZ:
	ad = bg
	a6 = bh
	r = r + 2
	ae = bi
	goto aU
aY:
	if ag == 0 {
		t = s
		goto h
	}
	t = base.I32_rotl(ah*-1028477379+s, int32(17)) * 668265263
	goto h
aX:
	be = base.I32_rotl(bc*-1028477379+s, int32(17)) * 668265263
	bf = 0
	if r < a4 {
		bg = bf
		bh = bf
		bi = be
		goto aZ
	}
	t = be
	goto h
aN:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e7
	Fn9872(m, b+1088, b+464)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e9
	goto aO
aP:
	if cZ != 1 {
		goto a0
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if fe == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
		gV = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		gW = *(*float64)(unsafe.Add(a, uint32(b)+1248))
		*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_add(gV, gW)
		goto y
	}
a0:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fi
	Fn9558(m, b+1232, b+416, b+400)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto y
aQ:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fu
	Fn9292(m, b+1088, b+384, b+368, b+352)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto b
af:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a1
	}
	bu = 0
a2:
	I = bu
	goto ag
a1:
	bu = -1
	goto a2
ai:
	if !(85 <= uint32(u)) {
		v = 2
		goto g
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto g
	}
	if u == 90 {
		goto a3
	}
	bA = 8
a4:
	if u == 89 {
		goto a5
	}
	bB = bA
a6:
	v = bB
	goto g
a3:
	bA = 4
	goto a4
a5:
	bB = 2
	goto a6
r:
	dG = Fn10005(m, Y)
	a = m.M
	ao = dG
	goto ak
aj:
	if an*v+L <= N {
		ap = an
		goto q
	}
	f = X
	goto c
s:
	dH = Fn10005(m, f)
	a = m.M
	bC = dH
	goto al
am:
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fz
	Fn9872(m, b+1088, b+608)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c1
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fA
	bE = base.B2i32(c1 == 1)
	goto an
a7:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if dN != 1 {
		goto a8
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fH
a9:
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	l = g0
	goto aq
ao:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fE
	Fn9558(m, b+1088, b+592, b+576)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c2
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fF
	if c2 != 1 {
		goto a7
	}
	goto ap
a8:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fJ
	Fn9062(m, b+1088, b+560)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto a9
ar:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ba
	}
	bF = 0
bb:
	O = bF
	goto as
ba:
	bF = -1
	goto bb
av:
	bL = bJ
	goto aw
ax:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bO = 0
		goto bc
	}
	c8 = float64(4.294967296e+09)
	aR = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), c8)), l)
	if base.F64_lt(aR, float64(0)) != 0 {
		goto bd
	}
	c9 = aR
be:
	bO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c9))
bc:
	bP = bO
	goto ay
bd:
	c9 = base.F64_add(aR, c8)
	goto be
m:
	cj = cg
	goto aa
W:
	p = as
	goto X
Y:
	az = p + at
	if at < 4 {
		S = p
		aA = 374761393
		goto bf
	}
	R = p
	ca = 374761393
bg:
	cb = R + 4
	dX = *(*int32)(unsafe.Add(a, uint32(P+4+R)))
	cc = base.I32_rotl(dX*-1028477379+ca, int32(17)) * 668265263
	if R+8 <= az {
		R = cb
		ca = cc
		goto bg
	}
	S = cb
	aA = cc
bf:
	if az == S {
		aB = aA
		goto bh
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P+S)+4))
	cd = -1
	aB = base.I32_rotl(dY&int32(int64(cd<<(uint((az-S)<<3)%32))^int64(cd))*-1028477379+aA, int32(17)) * 668265263
bh:
	ce = (int32(uint32(aB)>>15) ^ aB) * -2048144777
	cf = (int32(uint32(ce)>>13) ^ ce) * -1028477379
	cg = int32(uint32(cf)>>16) ^ cf
	goto m
Z:
	bV = bU + p
	bW = 0
	au = bW
	bX = bW
	x = p + 2
	av = 374761393
bi:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(P+x+2))))
	bZ = int32(int64(bY&255<<(uint(au)%32)) | int64(bX))
	b0 = au + 8
	if b0 != 32 {
		Q = b0
		aw = bZ
		y = av
		goto bj
	}
	b1 = 0
	Q = b1
	aw = b1
	y = base.I32_rotl(bZ*-1028477379+av, int32(17)) * 668265263
bj:
	b2 = int32(uint32(bY) >> 8)
	if b2 == 0 {
		ax = Q
		ay = aw
		goto bk
	}
	b3 = int32(int64(b2<<(uint(Q)%32)) | int64(aw))
	b4 = Q + 8
	if b4 == 32 {
		goto bl
	}
	ax = b4
	ay = b3
bk:
	if bV <= x {
		goto bm
	}
	b7 = ax
	b8 = ay
	b9 = y
bn:
	au = b7
	bX = b8
	x = x + 2
	av = b9
	goto bi
bm:
	if ax == 0 {
		z = y
		goto f
	}
	z = base.I32_rotl(ay*-1028477379+y, int32(17)) * 668265263
	goto f
bl:
	b5 = base.I32_rotl(b3*-1028477379+y, int32(17)) * 668265263
	b6 = 0
	if x < bV {
		b7 = b6
		b8 = b6
		b9 = b5
		goto bn
	}
	z = b5
	goto f
ab:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fX
	Fn9872(m, b+1184, b+160)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto ac
ad:
	if c3 != 1 {
		goto bo
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if f2 == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
		g3 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
		g4 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
		*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_add(g3, g4)
		goto o
	}
bo:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f6
	Fn9558(m, b+1168, b+112, b+96)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto o
ae:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gi
	Fn9292(m, b+1152, b+80, b+64, b+48)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto b
j:
	cN = cK
	goto P
L:
	q = aE
	goto M
N:
	aL = q + aF
	if aF < 4 {
		W = q
		aM = 374761393
		goto bp
	}
	V = q
	cE = 374761393
bq:
	cF = V + 4
	d9 = *(*int32)(unsafe.Add(a, uint32(T+4+V)))
	cG = base.I32_rotl(d9*-1028477379+cE, int32(17)) * 668265263
	if V+8 <= aL {
		V = cF
		cE = cG
		goto bq
	}
	W = cF
	aM = cG
bp:
	if aL == W {
		aN = aM
		goto br
	}
	ea = *(*int32)(unsafe.Add(a, uint32(T+W)+4))
	cH = -1
	aN = base.I32_rotl(ea&int32(int64(cH<<(uint((aL-W)<<3)%32))^int64(cH))*-1028477379+aM, int32(17)) * 668265263
br:
	cI = (int32(uint32(aN)>>15) ^ aN) * -2048144777
	cJ = (int32(uint32(cI)>>13) ^ cI) * -1028477379
	cK = int32(uint32(cJ)>>16) ^ cJ
	goto j
O:
	cp = co + q
	cq = 0
	aG = cq
	cr = cq
	A = q + 2
	aH = 374761393
bs:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(T+A+2))))
	ct = int32(int64(cs&255<<(uint(aG)%32)) | int64(cr))
	cu = aG + 8
	if cu != 32 {
		U = cu
		aI = ct
		B = aH
		goto bt
	}
	cv = 0
	U = cv
	aI = cv
	B = base.I32_rotl(ct*-1028477379+aH, int32(17)) * 668265263
bt:
	cw = int32(uint32(cs) >> 8)
	if cw == 0 {
		aJ = U
		aK = aI
		goto bu
	}
	cx = int32(int64(cw<<(uint(U)%32)) | int64(aI))
	cy = U + 8
	if cy == 32 {
		goto bv
	}
	aJ = cy
	aK = cx
bu:
	if cp <= A {
		goto bw
	}
	cB = aJ
	cC = aK
	cD = B
bx:
	aG = cB
	cr = cC
	A = A + 2
	aH = cD
	goto bs
bw:
	if aJ == 0 {
		C = B
		goto e
	}
	C = base.I32_rotl(aK*-1028477379+B, int32(17)) * 668265263
	goto e
bv:
	cz = base.I32_rotl(cx*-1028477379+B, int32(17)) * 668265263
	cA = 0
	if A < cp {
		cB = cA
		cC = cA
		cD = cz
		goto bx
	}
	C = cz
	goto e
Q:
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gt
	Fn9872(m, b+1168, b+800)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto R
S:
	if c4 != 1 {
		goto by
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if gy == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
		g6 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
		g7 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
		*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_add(g6, g7)
		goto l
	}
by:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gC
	Fn9558(m, b+1152, b+752, b+736)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto l
T:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gO
	Fn9292(m, b+1136, b+720, b+704, b+688)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bd, b, be, bf, K, c, f, bg, g, y, bh, L, N, O, bi, bj int32
	var P, h, bk, i, z, bl, Q, R, S, bm, bn, bo, T, j, bp, k int32
	var A, bq, U, V, W, br, bs, X, l, bt, n, B, bu, Y, Z, aa int32
	var bv, ab, ac, C, D, ad, E, o, e, bw, bx, ae, p, by, q, F int32
	var bz, af, ag, ah, bA, bB, ai, bC, bD, bE, aj, r, bF, s, G, bG int32
	var ak, al, am, bH, bI, bJ, an, t, bK, u, H, bL, ao, ap, aq, bM int32
	var bN, ar, bO, bP, bQ, bR, bS, bT, bU, bV, as, v, bW, w, I, bX int32
	var at, au, av, bY, bZ, b0 int32
	var d, b1, b2, b3, b4, aw, ax, b5, b6, b7, b8, ay, b9, az, aA, ca int64
	var cb, cc, cd, aB, aC, aD, aE, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, aF, co, cp, J, x, aG, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, cA, cB, cC, cD, aH, aI, aJ, aK, cE, cF, cG, cH, aL, cI, aM int64
	var cJ, cK, cL, aN, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aO, aP int64
	var cW, cX, aQ, aR, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aS, aT int64
	var c8, c9, da, aU, aV, db, dc, dd, aW, de, df, dg, aX, dh, di, dj int64
	var dk, aY, aZ, dl, dm, dn, do, dp, dq, dr, ds, a0, a1, dt, du, dv int64
	var dw, dx, dy, a2, a3, dz, dA, dB, dC, dD, dE, dF, dG, a4, a5, a6 int64
	var a7, dH, dI, dJ, dK, dL, dM, a8 int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, a9, ba, d0 float64
	var d1, d2, d3, d4, bb, bc, d5, d6 float64
	bd = m.G0
	b = bd - 3424
	m.G0 = b
	if 33030144 <= uint32(b+1376) {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(be-(b+1376)) < 131073 {
		goto c
	}
	Fn8678(m, b+1376)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	K = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dN = *(*float64)(unsafe.Add(a, uint32(l3)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b1 == 7 {
		goto q
	}
	f = K
r:
	if f == 0 {
		g = K
		goto s
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = bg
s:
	if g == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[10])))
	if int32(uint32(y)>>16) != g {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	L = c + bh
	N = y & 65535
	O = N << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b2
	dO = *(*float64)(unsafe.Add(a, uint32(L+O+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dO
t:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aw
	Fn8719(m, b+1168, b+928)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.F64_eq(dP, float64(0)) != 0 {
		goto u
	}
	P = 0
	dQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b5 == 7 {
		goto v
	}
	h = P
w:
	if h == 0 {
		i = P
		goto x
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bk
x:
	if i == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[11])))
	if int32(uint32(z)>>16) != i {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	Q = c + bl
	R = z & 65535
	S = R << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b6
	dR = *(*float64)(unsafe.Add(a, uint32(Q+S+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dR
y:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ay
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b9
	if base.I32_wrap_i64(ay) != 72 {
		goto z
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bn = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dS))+12))
	if bn == 0 {
		goto A
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = az
	Fn10157(m, b+1280, b+544, 262536, 4055784)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	T = 0
	dT = *(*float64)(unsafe.Add(a, uint32(l3)))
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ca == 7 {
		goto B
	}
	j = T
C:
	if j == 0 {
		k = T
		goto D
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bp
D:
	if k == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[12])))
	if int32(uint32(A)>>16) != k {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	U = c + bq
	V = A & 65535
	W = V << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cb
	dU = *(*float64)(unsafe.Add(a, uint32(U+W+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dU
E:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aC
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aD
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aE
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	Fn9876(m, b+1312, b+512, b+496, b+480, b+464)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
g:
	ai = c + l1
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+144)))
	dZ = *(*float64)(unsafe.Add(a, uint32(ai)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cI
	Fn10157(m, b+1168, b+336, 454952, 4056000)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aM
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cJ
	if base.I32_wrap_i64(aM) != 6 {
		goto F
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cL
	Fn8778(m, b+1072, b+208)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(aN+-1) {
		goto G
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto h
	}
i:
	as = 0
	d5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dD == 7 {
		goto H
	}
	v = as
I:
	if v == 0 {
		w = as
		goto J
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bW
J:
	if w == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[13])))
	if int32(uint32(I)>>16) != w {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	at = c + bX
	au = I & 65535
	av = au << 3
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dE
	d6 = *(*float64)(unsafe.Add(a, uint32(at+av+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = d6
K:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a6
	a7 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a7
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dJ
	Fn9876(m, b+1168, b+48, b+32, b+16, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
b:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 0 {
		goto L
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dM
M:
	m.G0 = b + 3424
	return
a:
	return
q:
	f = base.I32_trunc_sat_f64_u(dN)
	goto r
d:
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b4
	Fn9162(m, b+1168, b+944, 430904, 4055640)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto t
u:
	ar = c + l1
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+160)))
	d4 = *(*float64)(unsafe.Add(a, uint32(ar)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aW
	de = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = de
	Fn10157(m, b+1312, b+912, 454976, 4056288)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if bP != 6 {
		goto N
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dg
	Fn8778(m, b+1008, b+816)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aX+-1) {
		goto O
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto k
	}
l:
	a2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a2
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a3
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dB
	Fn9870(m, b+1168, b+704, b+688, b+672)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
v:
	h = base.I32_trunc_sat_f64_u(dQ)
	goto w
e:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b8
	Fn9162(m, b+1168, b+656, 430904, 4055712)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto y
z:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cx
	Fn10157(m, b+1248, b+640, 262536, 6228384)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cz
	ae = 0
	dX = *(*float64)(unsafe.Add(a, uint32(l3)))
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cA == 7 {
		goto P
	}
	p = ae
Q:
	if p == 0 {
		q = ae
		goto R
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = by
R:
	if q == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[14])))
	if int32(uint32(F)>>16) != q {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	af = c + bz
	ag = F & 65535
	ah = ag << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cB
	dY = *(*float64)(unsafe.Add(a, uint32(af+ah+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dY
S:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aI
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aK
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aJ
	Fn9876(m, b+1328, b+608, b+592, b+576, b+560)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto g
A:
	X = 0
	dV = *(*float64)(unsafe.Add(a, uint32(l3)))
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ci == 7 {
		goto T
	}
	l = X
U:
	if l == 0 {
		n = X
		goto V
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bt
V:
	if n == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[15])))
	if int32(uint32(B)>>16) != n {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Y = c + bu
	Z = B & 65535
	aa = Z << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cj
	dW = *(*float64)(unsafe.Add(a, uint32(Y+aa+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dW
W:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cn
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	ac = 72
	C = Fn10049(m, ab, ac)
	a = m.M
	D = c + C
	aF = 2
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aF
	ad = 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + ad
	E = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	o = Fn10049(m, ab, ac)
	a = m.M
	e = c + o
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o + ad
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	co = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	Fn10109(m, o, E, b+432)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	J = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(C)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = x
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = J
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cv
	Fn8740(m, b+1312, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto g
B:
	j = base.I32_trunc_sat_f64_u(dT)
	goto C
f:
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cd
	Fn9162(m, b+1168, b+528, 130592, 4055856)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto E
T:
	l = base.I32_trunc_sat_f64_u(dV)
	goto U
n:
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	Fn9162(m, b+1168, b+448, 130592, 4055928)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto W
P:
	p = base.I32_trunc_sat_f64_u(dX)
	goto Q
m:
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cD
	Fn9162(m, b+1168, b+624, 130592, 6228456)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto S
F:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c3
	Fn10157(m, b+1200, b+320, 96720, 6228528)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	an = 0
	d2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c4 == 7 {
		goto X
	}
	t = an
Y:
	if t == 0 {
		u = an
		goto Z
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bK
Z:
	if u == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[17])))
	if int32(uint32(H)>>16) != u {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ao = c + bL
	ap = H & 65535
	aq = ap << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c5
	d3 = *(*float64)(unsafe.Add(a, uint32(ao+aq+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = d3
aa:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aT
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = da
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aU
	aV = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aV
	db = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	Fn9933(m, b+1296, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
h:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cP
	Fn10157(m, b+1264, b+176, 96720, 4056072)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cR
	aj = 0
	d0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cS == 7 {
		goto ab
	}
	r = aj
ac:
	if r == 0 {
		s = aj
		goto ad
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bF
ad:
	if s == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[18])))
	if int32(uint32(G)>>16) != s {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ak = c + bG
	al = G & 65535
	am = al << 3
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cT
	d1 = *(*float64)(unsafe.Add(a, uint32(ak+am+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = d1
ae:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aP
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aQ
	aR = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aR
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	Fn9933(m, b+1168, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
G:
	if aN == 0 {
		goto i
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cN
	bD = Fn10003(m, b+192)
	a = m.M
	if bD == 0 {
		goto i
	}
	goto h
ab:
	r = base.I32_trunc_sat_f64_u(d0)
	goto ac
p:
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cV
	Fn9162(m, b+1168, b+160, 130592, 4056144)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto ae
X:
	t = base.I32_trunc_sat_f64_u(d2)
	goto Y
o:
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c7
	Fn9162(m, b+1168, b+304, 130592, 6228600)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto aa
N:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ds
	Fn10157(m, b+1200, b+896, 96720, 6228672)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	a0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a0
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a1
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dx
	Fn9876(m, b+1296, b+880, b+864, b+848, b+832)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
k:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dk
	Fn10157(m, b+1264, b+784, 96720, 4056360)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aY
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aZ
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dp
	Fn9876(m, b+1168, b+768, b+752, b+736, b+720)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
O:
	if aX == 0 {
		goto l
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = di
	bQ = Fn10003(m, b+800)
	a = m.M
	if bQ == 0 {
		goto l
	}
	goto k
H:
	v = base.I32_trunc_sat_f64_u(d5)
	goto I
j:
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dG
	Fn9162(m, b+1168, b+64, 130592, 4056216)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto K
L:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto M
}
func Fn3123(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bf, b, bg, bh, T, c, f, bi, g, A, bj, U, V, W, bk, X int32
	var h, bl, i, B, bm, Y, Z, aa, bn, bo, bp, bq, ab, br, bs, bt int32
	var bu, bv, bw, bx, ac, j, by, k, C, bz, ad, ae, af, bA, bB, ag int32
	var l, bC, n, D, bD, ah, ai, aj, bE, ak, o, bF, p, E, bG, al int32
	var am, an, bH, bI, bJ, bK, ao, bL, bM, bN, ap, q, bO, r, F, bP int32
	var aq, ar, as, bQ, bR, bS, bT, at, s, bU, t, G, bV, au, av, aw int32
	var bW, bX, bY, ax, u, bZ, v, H, b0, ay, az, aA, b1, b2, b3, b4 int32
	var b5, aB, b6, b7, b8, aC, w, b9, x, I, ca, aD, aE, aF, cb, cc int32
	var cd int32
	var d, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aG, aH, co, aI, cp int64
	var cq, aJ, cr, cs, ct, cu, cv, e, aK, cw, cx, cy, cz, aL, aM, cA int64
	var cB, cC, cD, cE, J, K, aN, aO, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, cQ, aP, aQ, aR, cR, aS, aT, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, L, c1, c2, c3, c4, c5, aU, c6, aV, aW, c7, c8, aX int64
	var c9, aY, da, db, aZ, dc, dd, de, df, dg, dh, di, dj, N, O, a0 int64
	var a1, dk, dl, dm, dn, do, dp, a2, a3, a4, a5, dq, dr, ds, dt, a6 int64
	var a7, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, P int64
	var Q, a8, a9, dI, dJ, ba int64
	var dK, dL, dM, dN, dO, R, dP, bb, y, z, dQ, dR, dS, dT, dU, dV float64
	var dW, S, dX, bc, bd, be, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 float64
	var d8 float64
	bf = m.G0
	b = bf - 3056
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bg-(b+976)) < 131073 {
		goto e
	}
	Fn8678(m, b+976)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
e:
	d = 0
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
	T = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ce == 7 {
		goto u
	}
	f = T
v:
	if f == 0 {
		g = T
		goto w
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = bi
w:
	if g == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[19])))
	if int32(uint32(A)>>16) != g {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	U = c + bj
	V = A & 65535
	W = V << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cf
	dL = *(*float64)(unsafe.Add(a, uint32(U+W+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dL
x:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cj
	X = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l1)))
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ck == 7 {
		goto y
	}
	h = X
z:
	if h == 0 {
		i = X
		goto A
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bl
A:
	if i == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[20])))
	if int32(uint32(B)>>16) != i {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	Y = c + bm
	Z = B & 65535
	aa = Z << 3
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cl
	dN = *(*float64)(unsafe.Add(a, uint32(Y+aa+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dN
B:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	Fn10157(m, b+928, b+672, 125312, 3029136)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if co != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	dO = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_add(dO, float64(1))
D:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if bq != 195 {
		goto c
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if cr != 1 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.F64_ge(R, float64(0)) == 0 {
		goto c
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+960))
	ab = c + base.I32_trunc_sat_f64_u(dP)
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	if base.F64_lt(R, base.F64_convert_i32_s(br)) == 0 {
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(R))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	bb = base.F64_convert_i32_u(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bb
	z = bb
E:
	if base.F64_ge(z, float64(48)) == 0 {
		goto F
	}
	if base.F64_le(z, float64(57)) != 0 {
		goto h
	}
F:
	if base.F64_eq(z, float64(46)) != 0 {
		goto i
	}
b:
	ax = 0
	d3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dm == 7 {
		goto G
	}
	u = ax
H:
	if u == 0 {
		v = ax
		goto I
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bZ
I:
	if v == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[21])))
	if int32(uint32(H)>>16) != v {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ay = c + b0
	az = H & 65535
	aA = az << 3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dn
	d4 = *(*float64)(unsafe.Add(a, uint32(ay+aA+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = d4
J:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	Fn10157(m, b+3040, b+336, 125312, 3029784)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	Fn9067(m, b+944, b+320)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dt
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if b4 != 4 {
		goto K
	}
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a6
	a7 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	Fn9085(m, b+880, b+304)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+888))
	aB = base.B2i32(du == 1)
L:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if dv != 1 {
		goto k
	}
	if aB == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_add(d5, d6)
M:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if b7 == 0 {
		goto N
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dD
	Fn9166(m, b+3040, b+256, 125312, b+240, 3029856, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aC = 0
	d7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dE == 7 {
		goto O
	}
	w = aC
P:
	if w == 0 {
		x = aC
		goto Q
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = b9
Q:
	if x == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[22])))
	if int32(uint32(I)>>16) != x {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aD = c + ca
	aE = I & 65535
	aF = aE << 3
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dF
	d8 = *(*float64)(unsafe.Add(a, uint32(aD+aF+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = d8
m:
	P = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = P
	a8 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a8
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	Fn9870(m, b+3040, b+208, b+192, b+176)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
n:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 3056
	return
a:
	return
u:
	f = base.I32_trunc_sat_f64_u(dK)
	goto v
f:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ch
	Fn9162(m, b+3040, b+704, 45304, 3028992)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto x
y:
	h = base.I32_trunc_sat_f64_u(dM)
	goto z
g:
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cn
	Fn9162(m, b+3040, b+688, 245536, 3029064)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto B
C:
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aI
	cp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cq
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aI
	Fn9558(m, b+912, b+656, b+640)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto D
N:
	Fn10017(m, 42, 96824)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ag = 0
	dS = *(*float64)(unsafe.Add(a, uint32(l1)))
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cH == 7 {
		goto R
	}
	l = ag
S:
	if l == 0 {
		n = ag
		goto T
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bC
T:
	if n == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[23])))
	if int32(uint32(D)>>16) != n {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ah = c + bD
	ai = D & 65535
	aj = ai << 3
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cI
	dT = *(*float64)(unsafe.Add(a, uint32(ah+aj+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dT
U:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cM
	ak = 0
	dU = *(*float64)(unsafe.Add(a, uint32(l1)))
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cN == 7 {
		goto V
	}
	o = ak
W:
	if o == 0 {
		p = ak
		goto X
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bF
X:
	if p == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[24])))
	if int32(uint32(E)>>16) != p {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	al = c + bG
	am = E & 65535
	an = am << 3
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cO
	dV = *(*float64)(unsafe.Add(a, uint32(al+an+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dV
Y:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	Fn10157(m, b+3040, b+432, 125312, 3029424)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aR
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cR
	if aR != 1 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	dW = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_add(dW, float64(2))
aa:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if bK != 195 {
		goto d
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if cW != 1 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.F64_ge(S, float64(0)) == 0 {
		goto d
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+960))
	ao = c + base.I32_trunc_sat_f64_u(dX)
	bL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if base.F64_lt(S, base.F64_convert_i32_s(bL)) == 0 {
		goto d
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(S))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	bc = base.F64_convert_i32_u(bM)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bc
	be = bc
ab:
	if base.F64_ne(be, float64(46)) != 0 {
		goto b
	}
ac:
	ap = 0
	dY = *(*float64)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c2 == 7 {
		goto ad
	}
	q = ap
ae:
	if q == 0 {
		r = ap
		goto af
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bO
af:
	if r == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[25])))
	if int32(uint32(F)>>16) != r {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aq = c + bP
	ar = F & 65535
	as = ar << 3
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c3
	dZ = *(*float64)(unsafe.Add(a, uint32(aq+as+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dZ
ag:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aU
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c6
	if base.I32_wrap_i64(aU) == 0 {
		goto ah
	}
	aV = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aW
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	Fn9303(m, b+3040, b+144, b+128, 1558171334)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aX
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c9
	if aX != 1 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(d0, float64(3))
aj:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	Fn9166(m, b+944, b+80, 125312, b+64, 3029568, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	at = 0
	d1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dg == 7 {
		goto ak
	}
	s = at
al:
	if s == 0 {
		t = at
		goto am
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bU
am:
	if t == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[26])))
	if int32(uint32(G)>>16) != t {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	au = c + bV
	av = G & 65535
	aw = av << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dh
	d2 = *(*float64)(unsafe.Add(a, uint32(au+aw+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = d2
an:
	N = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	a0 = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a0
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	Fn9870(m, b+3040, b+32, b+16, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto n
s:
	if base.I32_wrap_i64(e) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(y) != 46 {
		goto b
	}
	goto i
h:
	ac = 0
	dQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cB == 7 {
		goto ao
	}
	j = ac
ap:
	if j == 0 {
		k = ac
		goto aq
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = by
aq:
	if k == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[27])))
	if int32(uint32(C)>>16) != k {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ad = c + bz
	ae = C & 65535
	af = ae << 3
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cC
	dR = *(*float64)(unsafe.Add(a, uint32(ad+af+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dR
ar:
	J = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aN
	aO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	Fn9870(m, b+3040, b+512, b+496, b+480)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto n
as:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cz
	bu = Fn10149(m, b+592, b+576)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if 2 <= uint32(bu) {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	aL = 4633218854145753088
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aL
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cA
	bw = Fn10149(m, b+560, b+544)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if 0 < bw {
		goto s
	}
	goto h
c:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cv
	Fn9869(m, b+896, b+624, b+608)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+896))
	e = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 4631952216750555136
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aK
	if e != aK {
		goto as
	}
	z = y
	goto E
ao:
	j = base.I32_trunc_sat_f64_u(dQ)
	goto ap
t:
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cE
	Fn9162(m, b+3040, b+528, 265456, 3029208)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto ar
R:
	l = base.I32_trunc_sat_f64_u(dS)
	goto S
o:
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cK
	Fn9162(m, b+3040, b+464, 45304, 3029280)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto U
V:
	o = base.I32_trunc_sat_f64_u(dU)
	goto W
p:
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cQ
	Fn9162(m, b+3040, b+448, 245536, 3029352)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto Y
Z:
	aS = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aT
	cS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	Fn9558(m, b+3040, b+416, b+400)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cV
	goto aa
at:
	if base.I32_wrap_i64(L) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bd) != 46 {
		goto b
	}
	goto ac
d:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c0
	Fn9869(m, b+3040, b+384, b+368)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c1
	bd = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if L != 1 {
		goto at
	}
	be = bd
	goto ab
ad:
	q = base.I32_trunc_sat_f64_u(dY)
	goto ae
q:
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c5
	Fn9162(m, b+3040, b+160, 245536, 3029496)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ag
ah:
	Fn10017(m, 42, 96824)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aY
	da = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = db
	aZ = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	Fn9558(m, b+784, b+112, b+96)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto aj
ak:
	s = base.I32_trunc_sat_f64_u(d1)
	goto al
r:
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	Fn9162(m, b+3040, b+48, 264992, 3029640)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto an
G:
	u = base.I32_trunc_sat_f64_u(d3)
	goto H
j:
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dp
	Fn9162(m, b+3040, b+352, 245536, 3029712)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4607182418800017408
	aB = 1
	goto L
k:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dz
	Fn9558(m, b+864, b+288, b+272)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto M
O:
	w = base.I32_trunc_sat_f64_u(d7)
	goto P
l:
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dH
	Fn9162(m, b+3040, b+224, 264992, 3029928)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn4239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a4, b, a5, a6, y, d, f, a7, g, r, a8, z, A, B, a9, ba int32
	var C, h, bb, i, s, bc, D, E, F, bd, be, bf, G, j, bg, k int32
	var t, bh, H, I, J, bi, bj, bk, bl, bm, l, bn, bo, bp, bq, br int32
	var bs, bt, K, n, bu, o, u, bv, L, N, O, bw, bx, P, by, bz int32
	var bA, bB, bC, bD, bE, bF, Q, p, bG, q, v, bH, R, S, T, bI int32
	var bJ, U, bK, bL, bM, bN int32
	var c, bO, bP, bQ, bR, bS, bT, w, x, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, V, W, X, b2, b3, Y, b4, b5, b6, b7, b8, b9, ca, Z, aa int64
	var cb, cc, cd, ce, cf, cg, ab, ac, ch, ci, cj, ck, ad, cl, cm, ae int64
	var cn, co, af, ag, ah, ai, cp, cq, cr, cs, aj, ak, al, am, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, an, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, ao, ap, cN, cO, cP, cQ, cR, aq, ar, as, at, au, av int64
	var cS, cT, cU, cV, aw, cW, cX, ax, cY, cZ, ay, az, aA, aB, c0, c1 int64
	var c2, c3, aC, aD, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, aE, di, dj, dk, dl, dm, dn, do, dp, aF, aG, dq, dr, ds int64
	var dt, du, aH, aI, aJ, aK, aL, aM, dv, dw, dx, dy, dz, dA, aN, aO int64
	var e, aP, aQ, aR, aS, dB, dC int64
	var dD, dE, dF, dG, aT, aU, dH, dI, dJ, dK, aV, dL, aW, aX, aY, aZ float64
	var dM, dN, dO, a0, a1, a2, a3, dP, dQ float64
	a4 = m.G0
	b = a4 - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a5-(b+1280)) < 131073 {
		goto f
	}
	Fn8678(m, b+1280)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bP
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	dD = *(*float64)(unsafe.Add(a, uint32(l3)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bQ == 7 {
		goto t
	}
	f = y
u:
	if f == 0 {
		g = y
		goto v
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = a7
v:
	if g == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[28])))
	if int32(uint32(r)>>16) != g {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	z = d + a8
	A = r & 65535
	B = A << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bR
	dE = *(*float64)(unsafe.Add(a, uint32(z+B+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dE
w:
	w = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = x
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bX
	Fn9870(m, b+1264, b+816, b+800, b+784)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	C = 0
	dF = *(*float64)(unsafe.Add(a, uint32(l3)))
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bY == 7 {
		goto x
	}
	h = C
y:
	if h == 0 {
		i = C
		goto z
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = bb
z:
	if i == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[29])))
	if int32(uint32(s)>>16) != i {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	D = d + bc
	E = s & 65535
	F = E << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bZ
	dG = *(*float64)(unsafe.Add(a, uint32(D+F+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dG
A:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	Fn10157(m, b+1232, b+752, 444368, 3968592)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(X+-1) {
		goto B
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto c
	}
i:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ac == 0 {
		goto C
	}
	if ac != 7 {
		goto j
	}
	dK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dK) != 0 {
		goto j
	}
C:
	Fn10017(m, 42, 96968)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	f = base.I32_trunc_sat_f64_u(dD)
	goto u
g:
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bT
	Fn9162(m, b+1056, b+832, 447672, 3968448)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto w
x:
	h = base.I32_trunc_sat_f64_u(dF)
	goto y
h:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b1
	Fn9162(m, b+1056, b+768, 444352, 3968520)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto A
k:
	aO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aO
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aP
	aQ = 4691447615563235328
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	aS = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	Fn9118(m, b+912, b+224, b+208, b+192, b+176)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
	Fn10015(m, b+160)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 3328
	return
c:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Y
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b4
	if base.I32_wrap_i64(Y) != 0 {
		goto D
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.I32_trunc_sat_f64_u(dH) == 0 {
		goto i
	}
D:
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b6
	G = 0
	dI = *(*float64)(unsafe.Add(a, uint32(l3)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b7 == 7 {
		goto E
	}
	j = G
F:
	if j == 0 {
		k = G
		goto G
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = bg
G:
	if k == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[30])))
	if int32(uint32(t)>>16) != k {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	H = d + bh
	I = t & 65535
	J = I << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b8
	dJ = *(*float64)(unsafe.Add(a, uint32(H+J+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dJ
H:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Z
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cb
	Fn9870(m, b+1056, b+704, b+688, b+672)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bk == 0 {
		goto I
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	goto b
B:
	if X == 0 {
		goto c
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b3
	bf = Fn10003(m, b+736)
	a = m.M
	if bf != 0 {
		goto i
	}
	goto c
E:
	j = base.I32_trunc_sat_f64_u(dI)
	goto F
l:
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ca
	Fn9162(m, b+1056, b+720, 241168, 3968664)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto H
I:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto b
j:
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ci
	Fn10157(m, b+1248, b+656, 3152, 3968736)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	aV = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ck
	l = d + l1
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	dL = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ad
	if ad != 9 {
		goto J
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cm
	Fn8778(m, b+1040, b+576)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(ae+-1) {
		goto K
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto m
	}
n:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cA
	Fn8800(m, b+1056, b+480, b+464)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cC
L:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cE
M:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(an+-1) {
		goto N
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		goto d
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aV
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aw
	dO = *(*float64)(unsafe.Add(a, uint32(l)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dO
	if aw != 9 {
		goto P
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cX
	Fn8778(m, b+976, b+368)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(ax+-1) {
		goto Q
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto o
	}
p:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = df
	Fn8800(m, b+1136, b+272, b+256)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
R:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dh
S:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(aE+-1) {
		goto T
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) != 1 {
		goto e
	}
	goto k
J:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aj
	Fn10157(m, b+1120, b+640, 97168, 6225576)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = al
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cw
	Fn9870(m, b+1216, b+624, b+608, b+592)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto M
m:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	Fn10157(m, b+1152, b+544, 97168, 3968808)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ah
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cs
	Fn9870(m, b+1200, b+528, b+512, b+496)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto L
K:
	if ae == 0 {
		goto n
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = co
	bn = Fn10003(m, b+560)
	a = m.M
	if bn == 0 {
		goto n
	}
	goto m
q:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bL == 0 {
		goto U
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dA
	goto b
d:
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cI
	K = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l3)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cJ == 7 {
		goto V
	}
	n = K
W:
	if n == 0 {
		o = K
		goto X
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = bu
X:
	if o == 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[31])))
	if int32(uint32(u)>>16) != o {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	L = d + bv
	N = u & 65535
	O = N << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cK
	dN = *(*float64)(unsafe.Add(a, uint32(L+O+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dN
Y:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ao
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if cN&4294967167 != 67 {
		goto Z
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cP
aa:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = as
	at = 4683926956029247488
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = at
	P = b + 1056
	Fn10143(m, P, 3, b+992)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = av
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	Fn9870(m, P, b+32, b+16, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto q
N:
	if an == 0 {
		goto d
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cG
	bt = Fn10003(m, b+448)
	a = m.M
	if bt != 0 {
		goto O
	}
	goto d
V:
	n = base.I32_trunc_sat_f64_u(dM)
	goto W
r:
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	Fn9162(m, b+1056, b+64, 241168, 3968880)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto Y
Z:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	Fn9072(m, b+1056, b+48)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto aa
P:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aC
	Fn10157(m, b+1072, b+432, 97168, 6225648)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c9
	Fn9870(m, b+1056, b+416, b+400, b+384)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = db
	goto S
o:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	Fn10157(m, b+1104, b+336, 97168, 3968952)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c3
	Fn9870(m, b+1136, b+320, b+304, b+288)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto R
Q:
	if ax == 0 {
		goto p
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cZ
	bz = Fn10003(m, b+352)
	a = m.M
	if bz == 0 {
		goto p
	}
	goto o
e:
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dl
	Q = 0
	dP = *(*float64)(unsafe.Add(a, uint32(l3)))
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dm == 7 {
		goto ab
	}
	p = Q
ac:
	if p == 0 {
		q = Q
		goto ad
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = bG
ad:
	if q == 0 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[32])))
	if int32(uint32(v)>>16) != q {
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	R = d + bH
	S = v & 65535
	T = S << 3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dn
	dQ = *(*float64)(unsafe.Add(a, uint32(R+T+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dQ
ae:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aF
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if dq&4294967167 != 67 {
		goto af
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ds
ag:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aJ
	aK = 4687006138342834176
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aK
	U = b + 1056
	Fn10143(m, U, 3, b+928)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aM
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dx
	Fn9870(m, U, b+112, b+96, b+80)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto q
T:
	if aE == 0 {
		goto e
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dj
	bF = Fn10003(m, b+240)
	a = m.M
	if bF != 0 {
		goto k
	}
	goto e
ab:
	p = base.I32_trunc_sat_f64_u(dP)
	goto ac
s:
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dp
	Fn9162(m, b+1056, b+144, 241168, 3969024)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto ae
af:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = du
	Fn9072(m, b+1056, b+128)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto ag
U:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto b
}
func Fn4291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, b, ah, ai, f, i, e, aj, g, c, h, ak, al, am, an, ao int32
	var ap, p, j, aq, q, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, r, s, a9, t, u, ba, v, w, bb, x, y, bc, bd, be, bf int32
	var d, z, bg, bh, bi, A, B, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, C, bC, bD, bE, bF, bG int64
	var D, bH, bI, bJ, bK, bL, E, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var F, bV, bW, bX, bY, bZ, G, H, I, b0, b1, b2, b3, b4, b5, J int64
	var b6, b7, b8, b9, ca, K, cb, cc, cd, ce, cf, L, cg, ch, ci, cj int64
	var ck, N, cl, cm, cn, co, cp, O, cq, cr, cs, ct, cu, P, cv, cw int64
	var cx, Q, cy, cz, cA, cB, cC, R, cD, cE, cF, cG, cH, S, cI, cJ int64
	var cK, cL, cM, T, cN, cO, cP, cQ, cR, U, cS, cT, cU, cV, cW, V int64
	var cX, cY, cZ, c0, c1, W, c2, c3, c4, X, k, c5, Y, Z, l, c6 int64
	var aa, ab, n, c7, ac, ad, o, c8, ae, c9, da, db, dc, af int64
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds float64
	ag = m.G0
	b = ag - 3376
	m.G0 = b
	if 33030144 <= uint32(b+1328) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+1328)) < 131073 {
		goto b
	}
	Fn8678(m, b+1328)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	f = Fn10114(m, l1, 11)
	a = m.M
	i = 0
	e = *(*int32)(unsafe.Add(a, _consts[33]))
	aj = Fn10113(m, e+3714, i)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + g
	h = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(aj)
	Fn10056(m, f)
	a = m.M
	ak = Fn10113(m, e+3713, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(ak)
	Fn10056(m, f)
	a = m.M
	al = Fn10113(m, e+3722, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(al)
	Fn10056(m, f)
	a = m.M
	am = Fn10113(m, e+3725, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(am)
	Fn10056(m, f)
	a = m.M
	an = Fn10113(m, e+3732, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = base.F64_convert_i32_u(an)
	Fn10056(m, f)
	a = m.M
	ao = Fn10113(m, e+3726, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = base.F64_convert_i32_u(ao)
	Fn10056(m, f)
	a = m.M
	ap = Fn10113(m, e+3727, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(ap)
	Fn10056(m, f)
	a = m.M
	p = 2
	Fn9120(m, b+1296, p)
	a = m.M
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	j = g + base.I32_trunc_sat_f64_u(dd)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aq)
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if q != 0 {
		goto c
	}
	ar = Fn10115(m, 465376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(ar)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bi
	Fn9394(m, b+1312, b+928, 2278968, b+912)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = A
	B = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = B
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bm
	Fn9304(m, b+1312, b+896, b+880, b+864)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bn
	de = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = de
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au == 0 {
		goto e
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = br
	Fn9166(m, b+1008, b+848, 464368, b+832, 4187112, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bt
	aw = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if aw == 6 {
		goto f
	}
	ax = Fn10113(m, e+3721, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(ax)
f:
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bx
	Fn9166(m, b+1312, b+816, 431000, b+800, 4188120, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if az == 6 {
		goto g
	}
	aA = Fn10113(m, e+3735, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aA)
g:
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bB
	Fn9166(m, b+1008, b+784, 455736, b+768, 4188408, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = C
	df = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = df
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = C
	Fn9166(m, b+1008, b+752, 464408, b+736, 4189992, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bG
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = D
	dg = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dg
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	Fn9166(m, b+1008, b+720, 464424, b+704, 4190496, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bL
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = E
	dh = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dh
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	Fn9166(m, b+1008, b+688, 464384, b+672, 4190856, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bQ
	aF = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if aF == 6 {
		goto h
	}
	aG = Fn10113(m, e+3728, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aG)
h:
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bU
	Fn9166(m, b+1008, b+656, 464440, b+640, 4191432, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = F
	di = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = di
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	Fn9166(m, b+1008, b+624, 96720, b+608, 4192080, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bZ
	G = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1240)))
	if G == 6 {
		I = G
		goto i
	}
	aJ = Fn10113(m, e+3715, 0)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(aJ)
	I = H
i:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b3
	Fn9166(m, b+1008, b+592, 463496, b+576, 4192584, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b5
	aL = Fn10113(m, e+3729, 0)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(aL)
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	Fn9166(m, b+1008, b+560, 464152, b+544, 4193160, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ca
	aN = Fn10113(m, e+3730, 0)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(aN)
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	Fn9166(m, b+1008, b+528, 455720, b+512, 4193448, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cf
	aP = Fn10113(m, e+3733, 0)
	a = m.M
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(aP)
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	Fn9166(m, b+1008, b+496, 457408, b+480, 4193736, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ck
	aR = Fn10113(m, e+3734, f)
	a = m.M
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(aR)
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	Fn9166(m, b+1008, b+464, 429968, b+448, 4194312, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cp
	aT = Fn10113(m, e+3724, f)
	a = m.M
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aT)
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	Fn9166(m, b+1008, b+432, 455016, b+416, 4194672, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cu
	aV = Fn10113(m, e+3723, f)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(aV)
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = P
	Fn9166(m, b+1008, b+400, 289144, b+384, 4196616, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Q
	dj = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dj
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	Fn9166(m, b+1008, b+368, 464168, b+352, 4196688, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cC
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = R
	dk = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dk
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	Fn9166(m, b+1008, b+336, 455760, b+320, 4196760, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cH
	aZ = Fn10113(m, e+3731, f)
	a = m.M
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aZ)
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	Fn9166(m, b+1008, b+304, 460344, b+288, 4197192, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cM
	a1 = Fn10113(m, e+3718, 0)
	a = m.M
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(a1)
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	Fn9166(m, b+1008, b+272, 211104, b+256, 4197336, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cR
	a3 = Fn10113(m, e+3719, 0)
	a = m.M
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(a3)
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	Fn9166(m, b+1008, b+240, 463528, b+224, 4197624, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cW
	a5 = Fn10113(m, e+3720, f)
	a = m.M
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(a5)
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn9166(m, b+1008, b+208, 211112, b+192, 4197768, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c1
	a7 = Fn10113(m, e+3717, f)
	a = m.M
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(a7)
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	Fn9166(m, b+1008, b+176, 463512, b+160, 4199712, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(r)
	s = g + r
	X = int64(*(*uint8)(unsafe.Add(a, uint32(s)+1792)))
	dl = *(*float64)(unsafe.Add(a, uint32(s)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = X
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c5
	Fn9881(m, b+1008, b+144, b+128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = dm
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto j
	}
	Fn10056(m, f)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(t)
	u = g + t
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(u)+2432)))
	dn = *(*float64)(unsafe.Add(a, uint32(u)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Z
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	Fn9881(m, b+1008, b+112, b+96)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = do
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto k
	}
	Fn10056(m, f)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(v)
	w = g + v
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(w)+2464)))
	dp = *(*float64)(unsafe.Add(a, uint32(w)+2456))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ab
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	Fn9881(m, b+1008, b+80, b+64)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = dq
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto l
	}
	Fn10056(m, f)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(x)
	y = g + x
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(y)+576)))
	dr = *(*float64)(unsafe.Add(a, uint32(y)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ad
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c8
	Fn9881(m, b+1008, b+48, b+32)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = ds
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto m
	}
	Fn10056(m, f)
	a = m.M
m:
	if base.I32_wrap_i64(I) == 6 {
		goto n
	}
	bd = Fn10113(m, e+3715, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(bd)
n:
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	Fn9166(m, b+1008, b+16, 464128, b, 4199784, 1)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		af = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
		*(*int64)(unsafe.Add(a, uint32(l0))) = af
		m.G0 = b + 3376
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, br, b, X, B, Y, bs, bt, Z, c, g, bu, h, C, bv, aa int32
	var ab, ac, bw, bx, ad, i, by, j, D, bz, ae, af, ag, bA, bB, bC int32
	var bD, bE, ah, k, bF, l, E, bG, ai, aj, ak, bH, bI, al, n, bJ int32
	var o, F, bK, am, an, ao, bL, ap, p, bM, q, G, bN, aq, ar, as int32
	var bO, bP, bQ, bR, at, r, bS, s, H, bT, au, av, aw, bU, bV, ax int32
	var t, bW, u, I, bX, ay, az, aA, bY, bZ, b0, aB, aC, b1, b2, aD int32
	var J, K, f, aE, b3, b4, aF, b5, aG, b6, aH, aI, d, aJ, aK, v int32
	var b7, w, L, b8, aL, aM, aN, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, aO, x, cl, y, N, cm, aP, aQ, aR, cn, co, cp, aS int32
	var aT, O, aU, aV, cq, P, cr, cs int32
	var e, ct, cu, cv, cw, cx, cy, Q, R, aW, aX, cz, cA, cB, cC, cD int64
	var cE, aY, aZ, cF, cG, cH, cI, a0, a1, cJ, cK, a2, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, S, T, a3, a4, a5, a6, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, a7, a8, c1, c2, c3, c4, a9, ba, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, U, V, bb, bc, dj, dk, dl, dm int64
	var dn, do, bd, be, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, bf, bg int64
	var bh, bi, bj, bk, dz, dA, dB, dC, dD, dE, z, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, A, dP, dQ, dR, dS, dT, dU, bl, bm, bn, bo int64
	var dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, bp, bq, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed float64
	var ee, ef, eg, eh float64
	_, _, _, _, _ = b0, b2, b3, cd, ci
	W = 0
	br = m.G0
	b = br - 3424
	m.G0 = b
	X = -1
	B = W
	Y = W
r:
	if X == 1 {
		d = B
		aJ = Y
		goto c
	}
	if 33030144 <= uint32(b+1360) {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bs-(b+1360)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = B
	Fn8678(m, b+1360)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cu
	Z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cv == 7 {
		goto s
	}
	g = Z
t:
	if g == 0 {
		h = Z
		goto u
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bu
u:
	if h == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[35])))
	if int32(uint32(C)>>16) != h {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aa = c + bv
	ab = C & 65535
	ac = ab << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cw
	d1 = *(*float64)(unsafe.Add(a, uint32(aa+ac+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = d1
v:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Q
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aW
	aX = 4688771404261228544
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = R
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cz
	Fn9870(m, b+1168, b+744, b+728, b+712)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ad = 0
	d2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cB == 7 {
		goto w
	}
	i = ad
x:
	if i == 0 {
		j = ad
		goto y
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = by
y:
	if j == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[36])))
	if int32(uint32(D)>>16) != j {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ae = c + bz
	af = D & 65535
	ag = af << 3
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cC
	d3 = *(*float64)(unsafe.Add(a, uint32(ae+ag+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = d3
z:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aZ
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cG
	Fn9881(m, b+1296, b+680, b+664)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cI
	Fn9907(m, b+1136, b+648)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a0
	a1 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a0
	Fn9906(m, b+1120, b+632, b+616)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(a2+-1) {
		goto A
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) != 1 {
		goto b
	}
g:
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cW
	al = 0
	d6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cX == 7 {
		goto B
	}
	n = al
C:
	if n == 0 {
		o = al
		goto D
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bJ
D:
	if o == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[37])))
	if int32(uint32(F)>>16) != o {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	am = c + bK
	an = F & 65535
	ao = an << 3
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cY
	d7 = *(*float64)(unsafe.Add(a, uint32(am+ao+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = d7
E:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a7
	ap = 0
	d8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c1 == 7 {
		goto F
	}
	p = ap
G:
	if p == 0 {
		q = ap
		goto H
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bM
H:
	if q == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[38])))
	if int32(uint32(G)>>16) != q {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aq = c + bN
	ar = G & 65535
	as = ar << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c2
	d9 = *(*float64)(unsafe.Add(a, uint32(aq+as+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d9
I:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	Fn10157(m, b+1248, b+472, 262960, 3372576)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c7
	Fn9870(m, b+1280, b+456, b+440, b+424)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dc
	Fn9907(m, b+992, b+408)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = de
	at = 0
	ea = *(*float64)(unsafe.Add(a, uint32(l1)))
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if df == 7 {
		goto J
	}
	r = at
K:
	if r == 0 {
		s = at
		goto L
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bS
L:
	if s == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[39])))
	if int32(uint32(H)>>16) != s {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	au = c + bT
	av = H & 65535
	aw = av << 3
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dg
	eb = *(*float64)(unsafe.Add(a, uint32(au+aw+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = eb
M:
	U = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = U
	bb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bb
	bc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dj
	Fn9870(m, b+1232, b+376, b+360, b+344)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ax = 0
	ec = *(*float64)(unsafe.Add(a, uint32(l1)))
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dl == 7 {
		goto N
	}
	t = ax
O:
	if t == 0 {
		u = ax
		goto P
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bW
P:
	if u == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[40])))
	if int32(uint32(I)>>16) != u {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ay = c + bX
	az = I & 65535
	aA = az << 3
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dm
	ed = *(*float64)(unsafe.Add(a, uint32(ay+aA+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ed
Q:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = be
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dq
	Fn9881(m, b+928, b+312, b+296)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = 0
	aB = *(*int32)(unsafe.Add(a, _consts[41]))
	aC = aB + 1
	*(*int32)(unsafe.Add(a, _consts[41])) = aC
	b1 = *(*int32)(unsafe.Add(a, _consts[42]))
	if aB < b1 {
		aG = aC
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	b2 = 0
	aD = *(*int32)(unsafe.Add(a, _consts[41]))
	J = *(*int32)(unsafe.Add(a, _consts[42]))
	if aD <= J {
		aE = J
		goto R
	}
	K = J
S:
	if K != 0 {
		goto T
	}
	f = 8
U:
	if f < aD {
		K = f
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = f
	aE = f
R:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[43]))
	aF = Fn8674(m, b4, aE*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[43])) = aF
	if aF != 0 {
		goto V
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = b + 3424
	return
a:
	cp = int32(m.ExcTag)
	dZ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cp == 0 {
		goto X
	}
	m.ExcPending = 1
Y:
	return
c:
	if aJ != 0 {
		goto Z
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = du
	aK = 0
	ee = *(*float64)(unsafe.Add(a, uint32(l1)))
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dv == 7 {
		goto aa
	}
	v = aK
ab:
	if v == 0 {
		w = aK
		goto ac
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(d+v)+6)))
	w = b7
ac:
	if w == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+w<<2&28)+uint32(_consts[44])))
	if int32(uint32(L)>>16) != w {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d+v)+12))
	aL = d + b8
	aM = L & 65535
	aN = aM << 3
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dw
	ef = *(*float64)(unsafe.Add(a, uint32(aL+aN+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ef
ad:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bg
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bh
	bi = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bj
	bk = 4684027286465282048
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bg
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dz
	Fn9933(m, b+896, b+216, b+200, b+184, b+168, b+152)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dE
	cb = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if cb != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = d
	Fn10017(m, 42, 96824)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto m
s:
	g = base.I32_trunc_sat_f64_u(d0)
	goto t
e:
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cy
	Fn9162(m, b+1200, b+760, 265360, 3372216)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto v
w:
	i = base.I32_trunc_sat_f64_u(d2)
	goto x
f:
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cE
	Fn9162(m, b+1152, b+696, 244960, 3372288)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto z
b:
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cO
	ah = 0
	d4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cP == 7 {
		goto af
	}
	k = ah
ag:
	if k == 0 {
		l = ah
		goto ah
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bF
ah:
	if l == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[45])))
	if int32(uint32(E)>>16) != l {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ai = c + bG
	aj = E & 65535
	ak = aj << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cQ
	d5 = *(*float64)(unsafe.Add(a, uint32(ai+ak+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = d5
ai:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = S
	a3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a3
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a4
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a5
	a6 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cT
	Fn9876(m, b+1040, b+568, b+552, b+536, b+520)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto g
A:
	if a2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cM
	bE = Fn10003(m, b+600)
	a = m.M
	if bE != 0 {
		goto g
	}
	goto b
af:
	k = base.I32_trunc_sat_f64_u(d4)
	goto ag
o:
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cS
	Fn9162(m, b+1088, b+584, 227976, 3372360)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto ai
B:
	n = base.I32_trunc_sat_f64_u(d6)
	goto C
h:
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c0
	Fn9162(m, b+1024, b+504, 269176, 3372432)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto E
F:
	p = base.I32_trunc_sat_f64_u(d8)
	goto G
i:
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c4
	Fn9162(m, b+1008, b+488, 245536, 3372504)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto I
J:
	r = base.I32_trunc_sat_f64_u(ea)
	goto K
j:
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = di
	Fn9162(m, b+976, b+392, 268856, 3372648)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto M
N:
	t = base.I32_trunc_sat_f64_u(ec)
	goto O
k:
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = c
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = do
	Fn9162(m, b+944, b+328, 268928, 3372720)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto Q
l:
	b6 = *(*int32)(unsafe.Add(a, _consts[43]))
	aH = b6 + aG*164 + -164
	aI = b + 780
	if aI == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	d = c
	aJ = 0
	goto c
V:
	b5 = *(*int32)(unsafe.Add(a, _consts[41]))
	aG = b5
	goto l
T:
	f = K << 1
	goto U
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = d
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dO
	Fn9166(m, b+848, b+136, 127048, b+120, 3372864, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = cj + -1
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = d
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn9881(m, b+816, b+104, b+88)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aO = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l1)))
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dR == 7 {
		goto ak
	}
	x = aO
al:
	if x == 0 {
		y = aO
		goto am
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(d+x)+6)))
	y = cl
am:
	if y == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+y<<2&28)+uint32(_consts[46])))
	if int32(uint32(N)>>16) != y {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d+x)+12))
	aP = d + cm
	aQ = N & 65535
	aR = aQ << 3
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dS
	eh = *(*float64)(unsafe.Add(a, uint32(aP+aR+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = eh
an:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bm
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bn
	bo = 4681746349593460736
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	dV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dW = *(*int64)(unsafe.Add(a, uint32(l1)))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dV
	Fn9876(m, l0, b+56, b+40, b+24, b+8)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto W
Z:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = ce + -1
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = z
	dF = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dF
	dG = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = d
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	Fn9881(m, b+816, b+280, b+264)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = d
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dK
	Fn10015(m, b+248)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto m
aa:
	v = base.I32_trunc_sat_f64_u(ee)
	goto ab
n:
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = d
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dy
	Fn9162(m, b+912, b+232, 292672, 3372792)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto ad
ak:
	x = base.I32_trunc_sat_f64_u(eg)
	goto al
p:
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = d
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	Fn9162(m, b+800, b+72, 245008, 3372936)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto an
X:
	aS = int32(dZ)
	m.G0 = b
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = b + 780
	aV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aV == 0 {
		goto q
	}
	if aU == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	if cq == aU {
		goto ao
	}
	P = 0
ap:
	if P != 0 {
		cr = *(*int32)(unsafe.Add(a, uint32(b)+3420))
		X = P
		B = cr
		Y = aT
		goto r
	}
	Fn66(m, O, aT)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	P = aV
	goto ap
}
func Fn5844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var av, a, aw, ax, g, w, e, ay, x, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, y, aM, z, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, A, a0, B, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, s, i, bf, bg, j, bh, bi, bj, bk int32
	var bl, C, d, bm, D, bn, bo, bp int32
	var c, t, bq, br, bs, bt, E, bu, bv, bw, bx, by, k, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, F, bJ, bK, bL, bM, bN, bO, G, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, H, I, b0, b1, b2, b3 int64
	var l, b4, b5, b6, b7, b8, b9, ca, cb, n, cc, J, K, L, N, cd int64
	var ce, cf, cg, o, ch, ci, cj, ck, cl, cm, O, cn, co, P, Q, R int64
	var S, cp, cq, cr, cs, T, U, V, W, ct, cu, cv, cw, cx, p, cy int64
	var cz, cA, cB, cC, h, X, Y, cD, cE, cF, cG, cH, cI, q, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, Z, cR, cS, aa, ab, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, r, c9, da, db, dc int64
	var dd, de, ac, ad, ae, af, df, dg, ag, ah, f, ai, aj, ak, dh, di int64
	var dj, dk, u, dl, dm, al, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, am, an, dy, dz, ao, ap, dA, dB, v, aq, ar, dC, dD, as float64
	var at, au, dE float64
	av = m.G0
	a = av - 3632
	m.G0 = a
	if 33030144 <= uint32(a+1584) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aw-(a+1584)) < 131073 {
		goto f
	}
	Fn8678(m, a+1584)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	g = Fn10114(m, l1, 2)
	b = m.M
	t = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if t == c {
		goto g
	}
	dw = *(*float64)(unsafe.Add(b, uint32(l3)))
	w = base.I32_trunc_sat_f64_u(dw)
	if t != 7 {
		goto q
	}
	if w == 0 {
		goto g
	}
q:
	e = *(*int32)(unsafe.Add(b, _consts[33]))
	ay = Fn10113(m, e+8553, g)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(ay)
	x = base.I32_wrap_i64(t)
	if x == 81 {
		goto r
	}
	if x != 72 {
		goto s
	}
	az = 0
	aA = *(*int32)(unsafe.Add(b, _consts[0]))
	aB = *(*int32)(unsafe.Add(b, uint32(aA+w)+12))
	if aB == az {
		goto t
	}
	bq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bt
	Fn10157(m, a+1392, a+992, 97256, 5417736)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	dx = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = dx
	E = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = E
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	bw = *(*int64)(unsafe.Add(b, uint32(l3)))
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bv
	Fn9870(m, a+1536, a+976, a+960, a+944)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
u:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bG
h:
	n = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = n
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cc
	if n == 0 {
		goto i
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	y = base.I32_trunc_sat_f64_u(dz)
	if n != 7 {
		goto v
	}
	if y == 0 {
		goto i
	}
v:
	aM = Fn10113(m, e+8554, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(aM)
	z = base.I32_wrap_i64(n)
	if z == 81 {
		goto w
	}
	if z != 72 {
		goto x
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(b, _consts[0]))
	aP = *(*int32)(unsafe.Add(b, uint32(aO+y)+12))
	if aP == aN {
		goto y
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = J
	Fn10157(m, a+1472, a+672, 129848, 5417952)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = L
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cg
	Fn9870(m, a+1504, a+656, a+640, a+624)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	dB = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	h = cC
	v = dB
z:
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = h
	if h == 0 {
		goto j
	}
	A = base.I32_trunc_sat_f64_u(v)
	if h != 7 {
		goto A
	}
	if A == 0 {
		goto j
	}
A:
	a0 = Fn10113(m, e+8555, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(a0)
	B = base.I32_wrap_i64(h)
	if B == 81 {
		goto B
	}
	if B != 72 {
		goto C
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(b, _consts[0]))
	a3 = *(*int32)(unsafe.Add(b, uint32(a2+A)+12))
	if a3 == a1 {
		goto D
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = X
	Fn10157(m, a+1424, a+352, 97256, 5418312)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cI
	Fn9870(m, a+1456, a+336, a+320, a+304)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
E:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cO
k:
	ac = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ad
	ae = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ae
	af = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = af
	df = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dg
	Fn9121(m, a+1392, a+176, a+160, a+144)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	dC = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	i = s + g
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(ag)
	*(*float64)(unsafe.Add(b, uint32(i)+8)) = dC
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto F
	}
	Fn10056(m, g)
	b = m.M
F:
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ah
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = f
	ai = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = f
	aj = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Fn8869(m, l0, a+128, a+112, a+96)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	dD = *(*float64)(unsafe.Add(b, uint32(l0)))
	*(*float64)(unsafe.Add(b, uint32(i)+24)) = dD
	ak = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*uint8)(unsafe.Add(b, uint32(i)+32)) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto G
	}
	Fn10056(m, g)
	b = m.M
G:
	dh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = di
	Fn10157(m, a+1568, a+80, 217536, 5418456)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dk
	j = 0
	bh = Fn10113(m, e+8556, j)
	b = m.M
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = u
	as = base.F64_convert_i32_u(bh)
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = as
	bi = Fn10113(m, e+8557, j)
	b = m.M
	bj = Fn10113(m, e+8558, j)
	b = m.M
	bk = Fn10113(m, e+8559, j)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = u
	at = base.F64_convert_i32_u(bk)
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = at
	bl = Fn10113(m, e+8560, g)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = u
	au = base.F64_convert_i32_u(bl)
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = au
	C = 5
	Fn9120(m, a+1392, C)
	b = m.M
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dm
	dE = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	d = s + base.I32_trunc_sat_f64_u(dE)
	bm = 6
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(bm)
	*(*int32)(unsafe.Add(b, uint32(d)+17)) = 101058054
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = as
	*(*float64)(unsafe.Add(b, uint32(d)+32)) = base.F64_convert_i32_u(bi)
	*(*float64)(unsafe.Add(b, uint32(d)+40)) = base.F64_convert_i32_u(bj)
	*(*float64)(unsafe.Add(b, uint32(d)+48)) = at
	*(*float64)(unsafe.Add(b, uint32(d)+56)) = au
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(C)
	D = *(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[49])))
	if D != 0 {
		goto H
	}
	bn = Fn10115(m, 708816)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_convert_i32_u(bn)
	al = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = al
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dp
	Fn9394(m, a+1392, a+64, 2468256, a+48)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
I:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	dt = *(*int64)(unsafe.Add(b, uint32(l2)))
	du = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a))) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ds
	Fn9870(m, a+1392, a+32, a+16, a)
	b = m.M
	bp = m.ExcPending
	if bp == 0 {
		m.G0 = a + 3632
		return
	}
a:
	return
l:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cb
	goto h
c:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = l
	b4 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = l
	Fn9106(m, a+1392, a+1040, a+1024, a+1008)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = b9
	goto l
g:
	Fn10017(m, 42, 97192)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bZ
	Fn10157(m, a+1488, a+880, 97256, 6288792)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = I
	b0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	b1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = b0
	Fn9870(m, a+1552, a+864, a+848, a+832)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto h
r:
	bH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bI
	Fn8778(m, a+1360, a+1136)
	b = m.M
	F = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if 1 < uint64(F+-1) {
		goto J
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto m
	}
	goto c
t:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = k
	bz = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = k
	Fn8733(m, a+1392, a+928, a+912, a+896)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bE
	goto u
m:
	bL = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bO
	Fn10157(m, a+1392, a+1104, 97256, 5417808)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	dy = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = dy
	G = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = G
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	bR = *(*int64)(unsafe.Add(b, uint32(l3)))
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bQ
	Fn9870(m, a+1392, a+1088, a+1072, a+1056)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bV
	goto l
J:
	if F == 0 {
		goto c
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bK
	aF = Fn10003(m, a+1120)
	b = m.M
	if aF == 0 {
		goto c
	}
	goto m
d:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = p
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = p
	Fn9052(m, a+1504, a+720, a+704, a+688)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
i:
	Fn10017(m, 42, 97192)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = T
	Fn10157(m, a+1440, a+560, 129848, 6288864)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = V
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cw
	Fn9870(m, a+1392, a+544, a+528, a+512)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	dA = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	h = cx
	v = dA
	goto z
w:
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cm
	Fn8778(m, a+1312, a+816)
	b = m.M
	O = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if 1 < uint64(O+-1) {
		goto K
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto n
	}
	goto d
y:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = o
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = o
	Fn8724(m, a+1504, a+608, a+592, a+576)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
n:
	P = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = P
	Fn10157(m, a+1472, a+784, 129848, 5418024)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = R
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cs
	Fn9870(m, a+1504, a+768, a+752, a+736)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
K:
	if O == 0 {
		goto d
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = co
	aT = Fn10003(m, a+800)
	b = m.M
	if aT == 0 {
		goto d
	}
	goto n
o:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = de
	goto k
e:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = r
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = r
	Fn9106(m, a+1456, a+400, a+384, a+368)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto o
j:
	Fn10017(m, 42, 97192)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c0
	Fn10157(m, a+1408, a+240, 97256, 6288936)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c6
	Fn9870(m, a+1392, a+224, a+208, a+192)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c8
	goto k
B:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cQ
	Fn8778(m, a+1264, a+496)
	b = m.M
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if 1 < uint64(Z+-1) {
		goto L
	}
	aq = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto p
	}
	goto e
D:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = q
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = q
	Fn8733(m, a+1456, a+288, a+272, a+256)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto E
p:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aa
	Fn10157(m, a+1424, a+464, 97256, 5418384)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cY
	Fn9870(m, a+1456, a+448, a+432, a+416)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto o
L:
	if Z == 0 {
		goto e
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cS
	a7 = Fn10003(m, a+480)
	b = m.M
	if a7 == 0 {
		goto e
	}
	goto p
H:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(D)
	goto I
}
func Fn8684(m *base.Module) {
	a := m.M
	var h, Q, i, R, j, S, T, U float64
	var k, l, n, o, V, b, W, p, q, r, s, t, X, c, Y, u int64
	var v, w, x, y, Z, d, aa, z int64
	var ab, e, A, ac, f, B, ad, g, C, D, ae, E, af, F, ag, ah int32
	var ai, G, aj, H, I, ak, al, am, an, J, ao, K, ap, L, aq, ar int32
	var as, N, at, O, P, au, av, aw, ax int32
	_, _, _, _ = ae, aj, ao, at
	h = *(*float64)(unsafe.Add(a, _consts[50]))
	k = *(*int64)(unsafe.Add(a, _consts[51]))
	l = k + -1
	if 3 < uint64(l) {
		goto a
	}
	switch base.I32_wrap_i64(l) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto n
	}
	n = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(n) {
		goto o
	}
	o = n
p:
	b = o
e:
	ab = m.G0
	e = ab - 16
	m.G0 = e
	if uint64(b) < 18444492273895866368 {
		goto f
	}
	if b&4398046511104 == 0 {
		goto q
	}
	Fn9998(m, e, b)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(e)+8))
	p = W
r:
	A = base.I32_wrap_i64(p)
	if uint32(A) < 3 {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(e)))
	Fn10038(m, Q, A)
	a = m.M
f:
	m.G0 = e + 16
	i = *(*float64)(unsafe.Add(a, _consts[52]))
	q = *(*int64)(unsafe.Add(a, _consts[53]))
	r = q + -1
	if 3 < uint64(r) {
		goto b
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto s
	}
	s = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(s) {
		goto t
	}
	t = s
u:
	c = t
g:
	ac = m.G0
	f = ac - 16
	m.G0 = f
	if uint64(c) < 18444492273895866368 {
		goto h
	}
	if c&4398046511104 == 0 {
		goto v
	}
	Fn9998(m, f, c)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	u = Y
w:
	B = base.I32_wrap_i64(u)
	if uint32(B) < 3 {
		goto h
	}
	R = *(*float64)(unsafe.Add(a, uint32(f)))
	Fn10038(m, R, B)
	a = m.M
h:
	m.G0 = f + 16
	j = *(*float64)(unsafe.Add(a, _consts[54]))
	v = *(*int64)(unsafe.Add(a, _consts[55]))
	w = v + -1
	if 3 < uint64(w) {
		goto c
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto x
	}
	x = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(x) {
		goto y
	}
	y = x
z:
	d = y
i:
	ad = m.G0
	g = ad - 16
	m.G0 = g
	if uint64(d) < 18444492273895866368 {
		goto j
	}
	if d&4398046511104 == 0 {
		goto A
	}
	Fn9998(m, g, d)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(g)+8))
	z = aa
B:
	C = base.I32_wrap_i64(z)
	if uint32(C) < 3 {
		goto j
	}
	S = *(*float64)(unsafe.Add(a, uint32(g)))
	Fn10038(m, S, C)
	a = m.M
j:
	m.G0 = g + 16
k:
	D = *(*int32)(unsafe.Add(a, _consts[56]))
	if D < 1 {
		goto C
	}
	ae = 0
	E = D + -1
	*(*int32)(unsafe.Add(a, _consts[56])) = E
	af = *(*int32)(unsafe.Add(a, _consts[57]))
	F = af + E<<3
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn10076(m, ag, ah)
	a = m.M
	goto k
a:
	b = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto e
n:
	if base.F64_ge(h, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto a
	}
D:
	V = Fn9997(m, h)
	a = m.M
	b = V
	goto e
o:
	o = 9221120237041090560
	goto p
q:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(b))
	p = int64(uint64(b)>>43) & 255
	goto r
b:
	c = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto g
s:
	if base.F64_ge(i, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
E:
	X = Fn9997(m, i)
	a = m.M
	c = X
	goto g
t:
	t = 9221120237041090560
	goto u
v:
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	u = int64(uint64(c)>>43) & 255
	goto w
c:
	d = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto i
x:
	if base.F64_ge(j, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto c
	}
F:
	Z = Fn9997(m, j)
	a = m.M
	d = Z
	goto i
y:
	y = 9221120237041090560
	goto z
A:
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	z = int64(uint64(d)>>43) & 255
	goto B
G:
	al = Fn10092(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[58]))
	an = Fn10085(m, am)
	a = m.M
	if al|an == 0 {
		goto l
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[56]))
	if J < 1 {
		goto H
	}
	ao = 0
	K = J + -1
	*(*int32)(unsafe.Add(a, _consts[56])) = K
	ap = *(*int32)(unsafe.Add(a, _consts[57]))
	L = ap + K<<3
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	ar = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn10076(m, aq, ar)
	a = m.M
	goto d
C:
	ai = 0
	G = *(*int32)(unsafe.Add(a, _consts[59]))
	if G == ai {
		goto G
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = G + -1
	H = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = (H + 1) & 15
	I = H << 4
	T = *(*float64)(unsafe.Add(a, uint32(I)+uint32(_consts[61])))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	Fn10067(m, T, ak)
	a = m.M
	goto k
l:
	return
m:
	av = Fn10092(m)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[58]))
	ax = Fn10085(m, aw)
	a = m.M
	if av|ax != 0 {
		goto d
	}
	goto l
H:
	as = 0
	N = *(*int32)(unsafe.Add(a, _consts[59]))
	if N == as {
		goto m
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = N + -1
	O = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = (O + 1) & 15
	P = O << 4
	U = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[61])))
	au = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[62])))
	Fn10067(m, U, au)
	a = m.M
	goto d
	goto m
}
func Fn8706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, O, P, Q, a4, a5, E, a6, R, a7, a8, S, T, a9, ba, bb int64
	var bc, bd, be, bf, bg, U, V, W, bh, bi, X, h, Y, Z, bj, aa int64
	var bk, bl, ab, bm, bn, bo, bp, bq, br, bs, ac, bt, ad, i, ae, af int64
	var bu, bv, bw, bx, by, ag, j, ah, ai, bz, bA, bB, bC, bD, aj, k int64
	var ak, al, bE, bF, bG, bH, bI, am, l, an, ao, bJ, bK, bL, bM, bN int64
	var ap, n, aq, ar, bO, bP, bQ, bR, bS, as, o, at, au, bT, bU, bV int64
	var bW, bX, av, p, aw, ax, bY, bZ, b0, b1, b2, ay, b3, q, b4, b5 int64
	var b6, g, b7, b8, b9, ca, cb, cc, cd, ce, az, cf, cg, ch, aA, ci int64
	var cj, aB, aC, ck, cl, cm, cn, co, cp int64
	var cq, b, cr, F, cs, z, ct, aD, cu, cv, cw, cx, G, aE, cy, f int32
	var c, r, H, cz, A, cA, aF, cB, cC, cD, cE, aG, cF, cG, cH, cI int32
	var cJ, cK, cL, aH, cM, cN, cO, cP, aI, cQ, cR, cS, cT, aJ, cU, cV int32
	var cW, cX, aK, cY, cZ, c0, c1, aL, c2, c3, c4, c5, aM, c6, c7, c8 int32
	var c9, aN, da, db, dc, dd, de, df, dg, dh, di, aO, dj, dk, I, aP int32
	var dl int32
	var aQ, aR, dm, dn, do, dp, dq, dr, s, aS, ds, J, aT, aU, dt, du float64
	var B, t, C, aV, K, aW, dv, aX, L, u, v, w, x, y, dw, dx float64
	var D, aY, dy, N, aZ, a0, e, a1, a2, a3, dz, dA float64
	d = 0
	cq = m.G0
	b = cq - 800
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cr != 0 {
		goto r
	}
	F = b + 784
	cs = m.G0
	z = cs - 16
	m.G0 = z
	ct = *(*int32)(unsafe.Add(a, _consts[63]))
	aD = Fn8693(m, ct, 1, z+8)
	a = m.M
	if aD == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = aD
t:
	m.G0 = z + 16
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+792))
	cv = base.I32_div_s(cu, int32(1000000))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_add(base.F64_mul(base.F64_convert_i64_s(a5), float64(1000)), base.F64_convert_i32_s(cv))
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	Fn8707(m, b+704, b+80)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(E) < uint64(R+-1) {
		goto u
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto o
	}
c:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
v:
	m.G0 = b + 800
	return
r:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	do = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = f + base.I32_trunc_sat_f64_u(do)
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	switch r {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cK != 0 {
		goto y
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ad
e:
	af = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = af
	bu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bu
	if base.I32_wrap_i64(af) != 1 {
		goto z
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bw
A:
	dt = *(*float64)(unsafe.Add(a, uint32(b)+784))
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cN) < 2 {
		goto B
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(cO) {
		goto C
	}
B:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ag
f:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ai
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bz
	if base.I32_wrap_i64(ai) != 1 {
		goto D
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bB
E:
	du = *(*float64)(unsafe.Add(a, uint32(b)+784))
	B = float64(0)
	if r < 3 {
		aX = float64(1)
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cR) < 3 {
		goto F
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(cS) {
		goto G
	}
F:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aj
g:
	al = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = al
	bE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bE
	if base.I32_wrap_i64(al) != 1 {
		goto H
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bG
I:
	t = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if r == 3 {
		aX = t
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cV) < 4 {
		goto J
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < uint32(cW) {
		goto K
	}
J:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = am
h:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ao
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bJ
	if base.I32_wrap_i64(ao) != 1 {
		goto L
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bL
M:
	C = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if 5 <= uint32(r) {
		goto N
	}
	aV = float64(0)
	u = t
	v = B
	w = C
	x = aV
	y = aV
i:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dt
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	Fn8710(m, b+784, b+352)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = du
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = u
	dw = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dw
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	Fn9092(m, b+656, b+336, b+320, b+304)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = v
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	Fn8711(m, b+576, b+288, b+272, b+256, b+240)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ce
	Fn8712(m, b+784, b+224, b+208)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dx
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	cf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cf
	Fn8713(m, b+704, b+192)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if dg == 1 {
		goto O
	}
	e = math.Float64frombits(uint64(0x7ff8000000000000))
b:
	di = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	aO = Fn10049(m, di, 10)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+aO))) = e
	a1 = base.F64_convert_i32_u(aO)
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aA+-1) {
		goto P
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto n
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*float64)(unsafe.Add(a, uint32(l0))) = a1
	goto v
s:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
	O = *(*int64)(unsafe.Add(a, uint32(z)+8))
	P = 1000000000
	Q = base.I64_div_u_s(O, P)
	*(*int64)(unsafe.Add(a, uint32(F))) = Q
	a4 = O - Q*P
	*(*uint32)(unsafe.Add(a, uint32(F)+8)) = uint32(a4)
	goto t
o:
	dm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dm) == 87776 {
		goto c
	}
	S = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = T
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9303(m, b+784, b+48, b+32, 132808088)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if G&-129 == 67 {
		goto c
	}
	if G < 6 {
		goto c
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aE = 0
	if base.B2i32(G != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dn) != aE) == aE {
		goto c
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn9306(m, b+752, b+16, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto c
u:
	if R == 0 {
		goto c
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	cw = Fn10003(m, b+64)
	a = m.M
	if cw == 0 {
		goto c
	}
	goto o
a:
	return
x:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cD != 0 {
		goto Q
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = X
j:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	bj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bj
	if base.I32_wrap_i64(Z) != 10 {
		goto R
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+720))
	dq = *(*float64)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(dp))))
	s = dq
S:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = s
	bt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bt
	Fn8709(m, b+784, b+480)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aS = math.Float64frombits(uint64(0x7ff8000000000000))
	ds = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_eq(ds, float64(0)) != 0 {
		e = aS
		goto b
	}
	if base.F64_gt(base.F64_abs(s), float64(8.64e+15)) != 0 {
		e = aS
		goto b
	}
	J = float64(0)
	if base.F64_gt(s, J)|base.F64_lt(s, J) != 1 {
		e = J
		goto b
	}
	aT = float64(0)
	aU = base.F64_trunc(s)
	if base.F64_eq(aU, aT) != 0 {
		e = aT
		goto b
	}
	e = aU
	goto b
w:
	H = b + 784
	cz = m.G0
	A = cz - 16
	m.G0 = A
	cA = *(*int32)(unsafe.Add(a, _consts[63]))
	aF = Fn8693(m, cA, 1, A+8)
	a = m.M
	if aF == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = aF
U:
	m.G0 = A + 16
	bi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+792))
	cC = base.I32_div_s(cB, int32(1000000))
	e = base.F64_add(base.F64_mul(base.F64_convert_i64_s(bi), float64(1000)), base.F64_convert_i32_s(cC))
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	U = *(*int64)(unsafe.Add(a, uint32(A)+8))
	V = 1000000000
	W = base.I64_div_u_s(U, V)
	*(*int64)(unsafe.Add(a, uint32(H))) = W
	bh = U - W*V
	*(*uint32)(unsafe.Add(a, uint32(H)+8)) = uint32(bh)
	goto U
Q:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+cE)))
	if h == 0 {
		Y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = Y
		goto j
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
		goto j
	}
	if h&4398046511104 != 0 {
		aG = b + 784
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
R:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aa
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	ab = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	Fn9293(m, b+688, b+544, b+528)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if bm&4294967167 != 67 {
		goto V
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	Fn8708(m, b+784, b+496)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
q:
	dr = *(*float64)(unsafe.Add(a, uint32(b)+784))
	s = dr
	goto S
V:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if cH == 1 {
		bp = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = bp
		bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = bq
		goto q
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bs
	Fn9062(m, b+784, b+512)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto q
y:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+cL)))
	if i == 0 {
		ae = 0
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = ae
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = ae
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		aH = b + 784
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
z:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	Fn9062(m, b+784, b+464)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto A
C:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+cP)+8))
	if j == 0 {
		ah = 0
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = ah
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = ah
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = j
		goto f
	}
	if j&4398046511104 != 0 {
		aI = b + 784
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
D:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bD
	Fn9062(m, b+784, b+448)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto E
p:
	L = float64(0)
	u = aX
	v = B
	w = L
	x = L
	y = L
	goto i
G:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+cT)+16))
	if k == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = ak
		goto g
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = k
		goto g
	}
	if k&4398046511104 != 0 {
		aJ = b + 784
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
H:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bI
	Fn9062(m, b+784, b+432)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto I
K:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+cX)+24))
	if l == 0 {
		an = 0
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = an
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = an
		goto h
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = l
		goto h
	}
	if l&4398046511104 != 0 {
		aK = b + 784
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
L:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bN
	Fn9062(m, b+784, b+416)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto M
N:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cZ) < 5 {
		goto W
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(c0) {
		goto X
	}
W:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ap
k:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ar
	bO = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bO
	if base.I32_wrap_i64(ar) != 1 {
		goto Y
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bQ
Z:
	K = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if r != 5 {
		goto aa
	}
	u = t
	v = B
	w = C
	x = float64(0)
	y = K
	goto i
X:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int64)(unsafe.Add(a, uint32(f+c1)+32))
	if n == 0 {
		aq = 0
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = aq
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = aq
		goto k
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = n
		goto k
	}
	if n&4398046511104 != 0 {
		aL = b + 784
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto k
Y:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	Fn9062(m, b+784, b+400)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto Z
aa:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(c3) < 6 {
		goto ab
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 5 < uint32(c4) {
		goto ac
	}
ab:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = as
l:
	au = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = au
	bT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bT
	if base.I32_wrap_i64(au) != 1 {
		goto ad
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bV
ae:
	aW = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if uint32(r) < 7 {
		u = t
		v = B
		w = C
		x = aW
		y = K
		goto i
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(c7) < 7 {
		goto af
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 6 < uint32(c8) {
		goto ag
	}
af:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = av
m:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ax
	bY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bY
	if base.I32_wrap_i64(ax) != 1 {
		goto ah
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b0
ai:
	dv = *(*float64)(unsafe.Add(a, uint32(b)+784))
	u = t
	v = dv
	w = C
	x = aW
	y = K
	goto i
ac:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int64)(unsafe.Add(a, uint32(f+c5)+40))
	if o == 0 {
		at = 0
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = at
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = at
		goto l
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = o
		goto l
	}
	if o&4398046511104 != 0 {
		aM = b + 784
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto l
ad:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	Fn9062(m, b+784, b+384)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ae
ag:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int64)(unsafe.Add(a, uint32(f+c9)+48))
	if p == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = aw
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = aw
		goto m
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = p
		goto m
	}
	if p&4398046511104 != 0 {
		aN = b + 784
		*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto m
ah:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b2
	Fn9062(m, b+784, b+368)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto ai
O:
	D = *(*float64)(unsafe.Add(a, uint32(b)+704))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	Fn8709(m, b+784, b+176)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aY = math.Float64frombits(uint64(0x7ff8000000000000))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_eq(dy, float64(0)) != 0 {
		e = aY
		goto b
	}
	if base.F64_gt(base.F64_abs(D), float64(8.64e+15)) != 0 {
		e = aY
		goto b
	}
	N = float64(0)
	if base.F64_gt(D, N)|base.F64_lt(D, N) != 1 {
		e = N
		goto b
	}
	aZ = float64(0)
	a0 = base.F64_trunc(D)
	if base.F64_eq(a0, aZ) != 0 {
		e = aZ
		goto b
	}
	e = a0
	goto b
n:
	dz = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dz) == 87776 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 10
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a1
	aB = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	Fn9303(m, b+784, b+144, b+128, 132808088)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if I&-129 == 67 {
		goto d
	}
	if I < 6 {
		goto d
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aP = 0
	if base.B2i32(I != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dA) != aP) == aP {
		goto d
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cp
	Fn9306(m, b+752, b+112, b+96)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto d
P:
	if aA == 0 {
		goto d
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	dj = Fn10003(m, b+160)
	a = m.M
	if dj == 0 {
		goto d
	}
	goto n
	goto n
}
func Fn8784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, bT, b, aD, U, V, W, e, c, f, j, h, aE, bU, I, bV int32
	var J, bW, K, bX, bY, bZ, b0, aF, aG, b1, b2, aH, an, ao, L, aI int32
	var b3, b4, aJ, b5, aK, b6, aL, aM, q, r, aN, b7, b8, b9, ca, aO int32
	var cb, aP, D, cc, aQ, aR, aS, aT, s, cd, d, ce, aU, cf, aV, cg int32
	var ch, i, k, l, X, Y, aW, aX, t, aY, ci, cj, aZ, a0, a1, ck int32
	var cl, a2, ap, aq, N, a3, cm, cn, a4, co, a5, cp, a6, a7, E, Z int32
	var a8, O, aa, cq, cr, cs, ct, cu, ar, cv, cw, cx, a9, cy, cz, ba int32
	var bb, cA, cB, bc, as, at, P, bd, cC, cD, be, cE, bf, cF, bg, bh int32
	var ab, ac, bi, cG, cH, cI, cJ, cK, n, o, cL, Q, R, u, bj, au int32
	var cM, cN, cO, cP, cQ, bk, bl, bm, cR, bn, ad, cS, ae, af, bo, S int32
	var bp, bq, T, av, cT, aw, ax, cU, ay, br, az, bs, cV, cW, cX, x int32
	var cY, cZ, c0, c1, bt, bu, aA, bv, bw, c2, aB, c3, c4, c5, c6, c7 int32
	var c8 int32
	var g, F, G, H, c9, da, db, bx, dc, by, p, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, bz, dv, dw int64
	var dx, dy, bA, ag, dz, dA, ah, dB, dC, dD, dE, dF, dG, dH, dI, y int64
	var dJ, dK, bB, bC, bD, ai, dL, dM, dN, dO, bE, bF, bG, bH, bI, z int64
	var bJ, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, bK, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, v, aj, d8, d9, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei, bL, bM, bN, ak, ej, ek, el, bO int64
	var em, bP, en, bQ, eo, ep, aC, eq, er, bR, A, es, et, eu, ev, bS float64
	var ew, al, ex, am, w, ey, B float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = b0, b2, b3, b8, cg, cl, cm, cr, ct, cz, cB, cC, cH, cJ
	C = 0
	bT = m.G0
	b = bT - 1088
	m.G0 = b
	aD = -1
	U = C
	V = C
	W = C
	e = C
	c = C
	f = C
B:
	switch aD + -1 {
	case 0:
		q = U
		r = V
		aN = W
		goto k
	case 1:
		E = U
		Z = V
		a8 = W
		O = e
		aa = f
		goto l
	case 2:
		ab = U
		ac = V
		bi = W
		goto m
	default:
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	h = j + l1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if aE != 11 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = j
	Fn10002(m, l1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
b:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	m.G0 = b + 1088
	return
a:
	c1 = int32(m.ExcTag)
	el = int64(m.ExcVals[0])
	m.ExcPending = 0
	if c1 == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	return
e:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bN
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	ej = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ek
	Fn9870(m, b+728, b+96, b+80, b+64)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
h:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bL
	goto e
i:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+33)))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if cL != 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 1
	if base.F64_ne(bR, float64(0)) != 0 {
		goto G
	}
	A = float64(2)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+952)) = A
	Q = *(*int32)(unsafe.Add(a, uint32(b)+1008))
	if 80 < Q {
		goto I
	}
	if Q == 67 {
		goto n
	}
	if Q != 72 {
		goto o
	}
	R = base.I32_trunc_sat_f64_u(A)
	if 2147483646 < uint32(R) {
		goto p
	}
	if base.F64_ne(A, base.F64_convert_i32_u(R)) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = n
	u = b + 664
	es = *(*float64)(unsafe.Add(a, uint32(b)+1000))
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	au = bj + base.I32_trunc_sat_f64_u(es)
	cM = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(cM) <= uint32(R) {
		goto J
	}
	cN = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(R) < uint32(cN) {
		goto K
	}
J:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(u))) = bI
f:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	et = *(*float64)(unsafe.Add(a, uint32(b)+664))
	x = c
	B = et
	v = dP
c:
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+952)) = B
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ea
	Fn9870(m, b+584, b+304, b+288, b+272)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto b
m:
	if bi != 0 {
		goto L
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bD
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ai
	dL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dM
	Fn9870(m, b+696, b+528, b+512, b+496)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = cI + -1
	dN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 4607182418800017408
	bE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bE
	eq = *(*float64)(unsafe.Add(a, uint32(b)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bE
	n = ab
	o = ac
	goto i
M:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dK
	if aE != 0 {
		goto N
	}
	aC = float64(1)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aC
	bB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bB
	cy = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if cy != 6 {
		n = j
		o = h
		goto i
	}
	cz = 0
	ba = *(*int32)(unsafe.Add(a, _consts[41]))
	bb = ba + 1
	*(*int32)(unsafe.Add(a, _consts[41])) = bb
	cA = *(*int32)(unsafe.Add(a, _consts[42]))
	if ba < cA {
		bf = bb
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = j
	cB = 0
	bc = *(*int32)(unsafe.Add(a, _consts[41]))
	as = *(*int32)(unsafe.Add(a, _consts[42]))
	if bc <= as {
		bd = as
		goto P
	}
	at = as
Q:
	if at != 0 {
		goto R
	}
	P = 8
S:
	if P < bc {
		at = P
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = P
	bd = P
P:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[43]))
	be = Fn8674(m, cD, bd*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[43])) = be
	if be != 0 {
		goto T
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if a8 != 0 {
		goto U
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = E
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	dF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dG
	Fn9894(m, b+776, b+48, b+32, b+16, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = cs + -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = i
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1000))
	X = Fn10114(m, 0, 2)
	a = m.M
	Y = i + X
	*(*uint8)(unsafe.Add(a, uint32(Y)+32)) = uint8(bA)
	*(*float64)(unsafe.Add(a, uint32(Y)+24)) = ep
	if uint32(base.I32_wrap_i64(bA)) < 3 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = i
	Fn10056(m, X)
	a = m.M
V:
	aW = 2
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	aX = 0
	t = Fn10106(m, aX, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = i
	aY = *(*int32)(unsafe.Add(a, _consts[66]))
	ci = Fn10113(m, aY+6, X)
	a = m.M
	ag = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1048)) = base.F64_convert_i32_u(ci)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dz
	Fn10112(m, t, aX, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = i
	cj = Fn10113(m, aY+7, X)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1048)) = base.F64_convert_i32_u(cj)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dA
	aZ = 1
	Fn10112(m, t, aZ, b+112)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[41]))
	a1 = a0 + aZ
	*(*int32)(unsafe.Add(a, _consts[41])) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = base.F64_convert_i32_u(t)
	ck = *(*int32)(unsafe.Add(a, _consts[42]))
	if a0 < ck {
		a5 = a1
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = i
	cl = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[41]))
	ap = *(*int32)(unsafe.Add(a, _consts[42]))
	if a2 <= ap {
		a3 = ap
		goto W
	}
	aq = ap
X:
	if aq != 0 {
		goto Y
	}
	N = 8
Z:
	if N < a2 {
		aq = N
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = N
	a3 = N
W:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[43]))
	a4 = Fn8674(m, cn, a3*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[43])) = a4
	if a4 != 0 {
		goto aa
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if aN != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = q
	da = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = db
	Fn9172(m, b+856, b+224)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = b9 + -1
	bP = *(*float64)(unsafe.Add(a, uint32(b)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bP
	bx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bx
	ca = *(*int32)(unsafe.Add(a, _consts[67]))
	if ca != 0 {
		aP = 87832
		D = f
		bQ = bP
		by = bx
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = q
	aO = Fn9365(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+968)))
	en = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aP = aO
	D = aO
	bQ = en
	by = dc
ac:
	if base.I32_wrap_i64(by) != 6 {
		i = q
		k = r
		l = D
		goto d
	}
	if aP != base.I32_trunc_sat_f64_u(bQ) {
		i = q
		k = r
		l = D
		goto d
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = de
	cc = 0
	aQ = Fn9480(m, b+208, b+192, cc)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	df = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dg
	aR = 1
	aS = Fn9480(m, b+176, b+160, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = q
	dh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	aT = b + 808
	s = b + 144
	cd = m.G0
	d = cd - 128
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = p
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	eo = *(*float64)(unsafe.Add(a, uint32(s)))
	aU = ce + base.I32_trunc_sat_f64_u(eo)
	*(*uint8)(unsafe.Add(a, uint32(aU)+34)) = uint8(aR)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+32)))
	switch cf {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	dr = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ds
	Fn9170(m, d+112, d+16)
	a = m.M
	dt = *(*int64)(unsafe.Add(a, uint32(d)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = dt
	du = *(*int64)(unsafe.Add(a, uint32(d)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = du
	Fn9479(m, d+96, aS, d)
	a = m.M
s:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(aT))) = bz
	m.G0 = d + 128
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = j
	I = b + 1016
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int64)(unsafe.Add(a, uint32(bV+l1)))
	if 18444492273895866367 < uint64(F) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(I))) = F
t:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = j
	J = b + 1000
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int64)(unsafe.Add(a, uint32(bW+l1)+8))
	if 18444492273895866367 < uint64(G) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(J))) = G
u:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = j
	K = b + 984
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int64)(unsafe.Add(a, uint32(bX+l1)+16))
	if 18444492273895866367 < uint64(H) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(K))) = H
v:
	bY = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bY != 1 {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if bZ != 6 {
		i = j
		k = h
		l = f
		goto d
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1016))
	if base.I32_trunc_sat_f64_u(em) != 94368 {
		i = j
		k = h
		l = f
		goto d
	}
	c9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+992)))
	if c9 != 32 {
		i = j
		k = h
		l = f
		goto d
	}
	b0 = 0
	aF = *(*int32)(unsafe.Add(a, _consts[41]))
	aG = aF + 1
	*(*int32)(unsafe.Add(a, _consts[41])) = aG
	b1 = *(*int32)(unsafe.Add(a, _consts[42]))
	if aF < b1 {
		aK = aG
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = j
	b2 = 0
	aH = *(*int32)(unsafe.Add(a, _consts[41]))
	an = *(*int32)(unsafe.Add(a, _consts[42]))
	if aH <= an {
		aI = an
		goto ai
	}
	ao = an
aj:
	if ao != 0 {
		goto ak
	}
	L = 8
al:
	if L < aH {
		ao = L
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = L
	aI = L
ai:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[43]))
	aJ = Fn8674(m, b4, aI*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[43])) = aJ
	if aJ != 0 {
		goto am
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if F&4398046511104 != 0 {
		Fn9998(m, I, F)
		a = m.M
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto t
ag:
	if G&4398046511104 != 0 {
		Fn9998(m, J, G)
		a = m.M
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto u
ah:
	if H&4398046511104 != 0 {
		Fn9998(m, K, H)
		a = m.M
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto v
w:
	b6 = *(*int32)(unsafe.Add(a, _consts[43]))
	aL = b6 + aK*164 + -164
	aM = b + 548
	if aM == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	q = j
	r = h
	aN = 0
	goto k
am:
	b5 = *(*int32)(unsafe.Add(a, _consts[41]))
	aK = b5
	goto w
ak:
	L = ao << 1
	goto al
an:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = ch + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = q
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dw
	dx = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dx
	dy = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dy
	Fn9168(m, b+1032, b+256, b+240)
	a = m.M
	goto b
ae:
	dn = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = do
	Fn9170(m, d+112, d+80)
	a = m.M
	dp = *(*int64)(unsafe.Add(a, uint32(d)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(d)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = dq
	Fn9479(m, d+96, aQ, d+64)
	a = m.M
	goto s
ad:
	dj = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = dk
	aV = d + 96
	Fn9039(m, aV, d+48, aQ)
	a = m.M
	dl = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dm
	Fn8917(m, aV, d+32, aS)
	a = m.M
	goto s
r:
	cp = *(*int32)(unsafe.Add(a, _consts[43]))
	a6 = cp + a5*164 + -164
	a7 = b + 548
	if a7 == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	E = i
	Z = k
	a8 = 0
	O = t
	aa = l
	goto l
aa:
	co = *(*int32)(unsafe.Add(a, _consts[41]))
	a5 = co
	goto r
Y:
	N = aq << 1
	goto Z
ao:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = cu + -1
	dH = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dH
	dI = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dI
	ar = E + O
	cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(cv) < 2 {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(cw) <= 1 {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	y = *(*int64)(unsafe.Add(a, uint32(E+cx)+8))
	if y == 0 {
		goto h
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
		goto e
	}
	if y&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1072)) = O
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1076)) = aa
		*(*int32)(unsafe.Add(a, uint32(b)+1080)) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+1084)) = E
		a9 = b + 760
		*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto e
N:
	aC = float64(0)
	goto O
q:
	cF = *(*int32)(unsafe.Add(a, _consts[43]))
	bg = cF + bf*164 + -164
	bh = b + 548
	if bh == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	ab = j
	ac = h
	bi = 0
	goto m
T:
	cE = *(*int32)(unsafe.Add(a, _consts[41]))
	bf = cE
	goto q
R:
	P = at << 1
	goto S
ap:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = cK + -1
	bF = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 0
	bH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bH
	er = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bH
	n = ab
	o = ac
	goto i
F:
	if base.F64_eq(bR, float64(0)) != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = n
	eb = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ee
	Fn9167(m, b+568, b+448, b+432)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
G:
	A = float64(1)
	goto H
o:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = n
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d6
	Fn9290(m, b+616, b+336, b+320)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	ey = *(*float64)(unsafe.Add(a, uint32(b)+616))
	x = c
	B = ey
	v = d7
	goto c
ar:
	bS = float64(0)
	bK = 0
	if base.F64_ne(A, base.F64_trunc(A)) != 0 {
		x = c
		B = bS
		v = bK
		goto c
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1000))
	bk = n + base.I32_trunc_sat_f64_u(ew)
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != -1 {
		br = bl
		az = c
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = n
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d1
	bm = b + 416
	al = float64(0)
	cR = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	ex = *(*float64)(unsafe.Add(a, uint32(bm)))
	ad = bn + base.I32_trunc_sat_f64_u(ex)
	cS = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	af = *(*int32)(unsafe.Add(a, uint32(bn+(cS-ae)+-4)))
	if af < cR {
		w = al
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ad)))
	if -1 < bo {
		ax = bo
		goto x
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	S = base.I32_wrap_i64(d2)
	if 83 <= S {
		goto at
	}
	T = 1
j:
	av = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if -1 < av {
		goto au
	}
	if af < ae {
		w = al
		goto g
	}
	am = base.F64_floor(base.F64_div(base.F64_convert_i32_s(af-ae), base.F64_convert_i32_u(T)))
	if base.F64_gt(am, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(am, float64(2.147483648e+09)) == 0 {
		goto y
	}
	aw = base.I32_trunc_sat_f64_s(am)
av:
	if aw < 0 {
		w = al
		goto g
	}
	ax = aw
x:
	w = base.F64_convert_i32_u(ax)
g:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto z
	}
	ay = base.I32_trunc_sat_f64_s(w)
aw:
	br = ay
	az = ay
as:
	bs = base.I32_trunc_sat_f64_u(A)
	if uint32(br) <= uint32(bs) {
		x = az
		B = bS
		v = bK
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(n+cV+bs)+4)))
	x = az
	B = base.F64_convert_i32_u(cW)
	v = 1
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = n
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dY
	Fn9290(m, b+648, b+368, b+352)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	ev = *(*float64)(unsafe.Add(a, uint32(b)+648))
	x = c
	B = ev
	v = dZ
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = n
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dT
	Fn9060(m, b+632, b+400, b+384)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	eu = *(*float64)(unsafe.Add(a, uint32(b)+632))
	x = c
	B = eu
	v = dU
	goto c
I:
	if Q == 81 {
		goto ar
	}
	if Q != 195 {
		goto o
	}
	goto n
K:
	cO = *(*int32)(unsafe.Add(a, uint32(au)+4))
	z = *(*int64)(unsafe.Add(a, uint32(bj+cO+R<<3)))
	if z == 0 {
		bJ = 0
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = bJ
		*(*int64)(unsafe.Add(a, uint32(u))) = bJ
		goto f
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(u))) = z
		goto f
	}
	if z&4398046511104 != 0 {
		Fn9998(m, u, z)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto f
at:
	if !(85 <= uint32(S)) {
		T = 2
		goto j
	}
	if !(87 <= uint32(S)) {
		T = 4
		goto j
	}
	if S == 90 {
		goto ax
	}
	bp = 8
ay:
	if S == 89 {
		goto az
	}
	bq = bp
aA:
	T = bq
	goto j
ax:
	bp = 4
	goto ay
az:
	bq = 2
	goto aA
y:
	cT = Fn10005(m, am)
	a = m.M
	aw = cT
	goto av
au:
	if av*T+ae <= af {
		ax = av
		goto x
	}
	w = al
	goto g
z:
	cU = Fn10005(m, w)
	a = m.M
	ay = cU
	goto aw
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = n
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ei
	Fn9168(m, b+552, b+480, b+464)
	a = m.M
	goto b
D:
	bt = int32(el)
	m.G0 = b
	bu = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = b + 548
	bw = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bw == 0 {
		goto A
	}
	if bv == 0 {
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if c2 == bv {
		goto aB
	}
	aB = 0
aC:
	if aB != 0 {
		c3 = *(*int32)(unsafe.Add(a, uint32(b)+1084))
		c4 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
		c5 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
		c6 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
		c7 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
		aD = aB
		U = c3
		V = c4
		W = bu
		e = c6
		c = c7
		f = c5
		goto B
	}
	Fn66(m, aA, bu)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aB = bw
	goto aC
}
func Fn8828(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, bt, y, T, ar, k, as, bu, bv, at, au, bw, bx, U, av int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, aw, ax, ay, o, az, bI int64
	var bJ, bK, bL, V, l, bM, bN, bO, bP, bQ, p, aA, W, bR, bS, bT int64
	var bU, bV, bW, q, bX, bY, aB, bZ, b0, b1, b2, b3, aC, C, b4, b5 int64
	var b6, b7, aD, b8, b9, aE, ca, cb, cc, cd, ce, cf, cg, ch, n, aF int64
	var ci, cj, ck, cl, cm, aG, cn, co, cp, cq, cr, cs, ct, cu, aH, cv int64
	var cw, cx, cy, cz, aI, aJ, cA, cB, aK, cC int64
	var cD, b, c, r, cE, cF, cG, aL, cH, cI, cJ, aM, cK, D, cL, cM int32
	var cN, e, aN, g, aO, cO, E, F, aP, aQ, z, X, aR, aS, Y, aT int32
	var aU, aV, G, Z, cP, aa, cQ, aW, s, cR, cS, cT, aX, cU, aY, H int32
	var aZ, cV, I, J, ab, a0, a1, a2, a3, ac, cW, cX, cY, ad, a4, cZ int32
	var c0, a5, c1, c2, c3, ae, a6, c4, c5, af, c6, c7, c8, K, c9, da int32
	var a7, a8, A, db, B, t, a9, u, dc, dd, de, ba, df, dg, ag, bb int32
	var dh, di, bc, dj, dk, L, dl, dm, bd, be, bf, bg, N, bh, ah, dn int32
	var bi, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, O, ai, bj, dA, dB, dC, P, v, h, bk, aj, dD, ak, bl float64
	var al, am, f, an, dE, w, bm, Q, i, ao, ap, bn, dF, bo, bp, dG float64
	var R, aq, bq, x, dH, dI, S, dJ, dK, br, bs float64
	d = 0
	cD = m.G0
	b = cD - 896
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = c + base.I32_trunc_sat_f64_u(dy)
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cE) < 2 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(cF) < 2 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+cG)+8))
	if j == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(j) {
		goto M
	}
	ai = base.F64_reinterpret_i64(j)
	T = 1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ai
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if cH == 0 {
		goto N
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cI != 0 {
		goto O
	}
N:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ar
d:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bv
	at = 4679715001861144576
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	bw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	Fn9224(m, b+880, b+608, b+592)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+880))
	U = *(*int64)(unsafe.Add(a, uint32(b)+888))
	av = U & 4294967295
	if av != 0 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(bj) != 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if D&-129 == 67 {
		goto g
	}
	if D < 6 {
		goto g
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.B2i32(D == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dA) == 0) != 0 {
		goto g
	}
	if D != 33 {
		goto P
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	Fn8828(m, b+880, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	dB = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dB))
R:
	m.G0 = b + 896
	return
b:
	Fn10017(m, 42, 25856)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if j&4398046511104 == 0 {
		goto S
	}
	aL = b + 880
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+888))
	dz = *(*float64)(unsafe.Add(a, uint32(b)+880))
	O = dz
	y = bt
T:
	if y == 0 {
		goto b
	}
	if y != 7 {
		ai = O
		T = y
		goto p
	}
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto b
	}
	ai = O
	T = y
	goto p
S:
	O = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	y = int64(uint64(j)>>43) & 255
	goto T
O:
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+cJ)))
	if k == 0 {
		as = 0
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = as
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = as
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = k
		goto d
	}
	if k&4398046511104 != 0 {
		aM = b + 880
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
a:
	return
g:
	Fn10017(m, 42, 5040)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 42, 72464)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 72536)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn10017(m, 42, 72584)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn10017(m, 42, 72656)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 5040)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn10017(m, 42, 72872)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn10017(m, 42, 72792)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn10017(m, 42, 72712)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if av != 6 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	bC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
	Fn9870(m, b+768, b+576, b+560, b+544)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bH
	aw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aw
	e = base.I32_wrap_i64(aw)
	if e&-129 == 67 {
		goto h
	}
	if e < 6 {
		goto h
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aN = base.I32_trunc_sat_f64_u(dC)
	if base.B2i32(e == 7)&base.B2i32(aN == 0) != 0 {
		goto h
	}
	g = c + aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if aO != -1 {
		G = aO
		goto r
	}
	P = float64(0)
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c+(cO-E)+-4)))
	if F < 0 {
		h = P
		goto e
	}
	if 83 <= uint32(e) {
		goto aa
	}
	z = 1
j:
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if -1 < X {
		goto ab
	}
	if F < E {
		h = P
		goto e
	}
	v = base.F64_floor(base.F64_div(base.F64_convert_i32_s(F-E), base.F64_convert_i32_u(z)))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto s
	}
	Y = base.I32_trunc_sat_f64_s(v)
ac:
	if Y < 0 {
		h = P
		goto e
	}
	aT = Y
ad:
	h = base.F64_convert_i32_u(aT)
e:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto t
	}
	G = base.I32_trunc_sat_f64_s(h)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	bk = base.F64_convert_i32_s(G)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bk
	Z = Fn10106(m, 0, 4)
	a = m.M
	ax = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	ay = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ay
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	aj = float64(0)
	Fn8869(m, b+880, b+528, b+512, b+496)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aa = base.I32_trunc_sat_f64_u(dD)
	ak = base.F64_convert_i32_u(aa)
	bl = float64(0)
	if G != 0 {
		goto ae
	}
	al = bl
af:
	if base.F64_lt(al, float64(0)) != 0 {
		goto ag
	}
	am = al
ah:
	if base.F64_gt(am, float64(0)) == 0 {
		goto ai
	}
	f = float64(0)
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f
	if 80 < e {
		goto ak
	}
	if e == 67 {
		goto u
	}
	if base.B2i32(e == 72) == 0 {
		goto v
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto w
	}
	s = base.I32_trunc_sat_f64_u(f)
al:
	if 2147483646 < uint32(s) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(s)) != 0 {
		goto x
	}
	an = float64(0)
	V = 0
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(cR) <= uint32(s) {
		p = V
		w = an
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(cS) <= uint32(s) {
		p = V
		w = an
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+cT+s<<3)))
	if l == 0 {
		p = V
		w = an
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto am
	}
	p = 1
	w = base.F64_reinterpret_i64(l)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = w
k:
	ap = *(*float64)(unsafe.Add(a, uint32(b)+752))
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	ad = base.I32_wrap_i64(q)
	if ad == 5 {
		goto y
	}
	if ad == 67 {
		goto y
	}
	if ad != 195 {
		goto V
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 11
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ap
	a4 = *(*int32)(unsafe.Add(a, uint32(c+aa)+8))
	if a4 == 0 {
		goto z
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	cZ = Fn9426(m, b+384)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(cZ)
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b3
	a5 = Fn8756(m, b+368, b+352, b+336)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if a5 == -1 {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+a4+a5<<2)))
	if c2 != 0 {
		goto W
	}
z:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ap
	aC = 11
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	Fn8823(m, b+864, b+320, b+304, b+288)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b6
	Fn10120(m, b+880, Z, b+272)
	a = m.M
	bn = base.F64_add(f, float64(1))
	if base.F64_lt(bn, am) != 0 {
		f = bn
		goto aj
	}
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if ae&-129 == 67 {
		x = aj
		goto l
	}
	if ae < 6 {
		x = aj
		goto l
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.B2i32(ae == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dF) == 0) != 0 {
		x = aj
		goto l
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b7
	aD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aD
	a6 = base.I32_wrap_i64(aD)
	if a6 == 7 {
		goto A
	}
	if a6 != 33 {
		goto an
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b9
	Fn8776(m, b+880, b+256)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(aE+-1) {
		goto ao
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bp = float64(0)
	af = base.F64_gt(bo, bp) | base.F64_lt(bo, bp) ^ 1
B:
	R = base.F64_convert_i32_u(af)
C:
	aq = float64(0)
	if base.F64_gt(R, aq)|base.F64_lt(R, aq) != 0 {
		goto ap
	}
	bq = float64(1)
aq:
	x = bq
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if K&-129 == 67 {
		goto i
	}
	if K < 6 {
		goto i
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dH) == 0) != 0 {
		goto i
	}
	if K != 33 {
		goto ar
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cf
	Fn8828(m, b+880, b+192)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
as:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	dI = *(*float64)(unsafe.Add(a, uint32(b)+880))
	a7 = base.I32_trunc_sat_f64_u(dI)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(c+Z)))
	A = c + a7
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	if db == 0 {
		bi = a8
		goto at
	}
	B = 0
	S = float64(0)
	t = a8
au:
	if -1 < B {
		u = B
		goto av
	}
	if base.F64_gt(S, float64(0)) != 0 {
		goto aw
	}
	a9 = 0
ax:
	u = a9
av:
	if 2147483646 < uint32(u) {
		goto D
	}
	if base.F64_ne(S, base.F64_convert_i32_u(u)) != 0 {
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(dc) <= uint32(u) {
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(dd) <= uint32(u) {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+de+u<<3)))
	if n == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(n) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = n
n:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = co
az:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	Fn9305(m, b+720, b+144, b+128)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 11
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ak
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(c+aa)+8))
	if bb == ag {
		L = ag
		goto E
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	dh = Fn9426(m, b+112)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(dh)
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	cv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	bc = Fn8756(m, b+96, b+80, b+64)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if bc == -1 {
		L = ag
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c+bb+bc<<2)))
	L = base.B2i32(dk != 0)
E:
	aI = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aJ
	cA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Fn9303(m, b+880, b+48, b+32, 378559351)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	cC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cC
	if base.I32_wrap_i64(aK) != 2 {
		goto o
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+728))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if dm|base.I32_trunc_sat_f64_u(dJ) == 0 {
		goto o
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(dK) != 0 {
		goto o
	}
	if L == 0 {
		goto Z
	}
	bd = -2147483648
	if t == bd {
		goto aA
	}
	be = t + -1
aB:
	N = be
F:
	bh = B + 1
	if bh < B {
		goto aC
	}
	ah = bh
aD:
	br = base.F64_convert_i32_s(ah)
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(br, base.F64_convert_i32_u(dn)) != 0 {
		B = ah
		S = br
		t = N
		goto au
	}
	bi = N
at:
	bs = float64(0)
	if base.F64_gt(x, bs)|base.F64_lt(x, bs) != 0 {
		goto aE
	}
	if bi != 0 {
		goto X
	}
aE:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	goto R
P:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	Fn9310(m, b+880, b+16, 3)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto Q
aa:
	if !(85 <= uint32(e)) {
		z = 2
		goto j
	}
	if !(87 <= uint32(e)) {
		z = 4
		goto j
	}
	if e == 90 {
		goto aF
	}
	aP = 8
aG:
	if e == 89 {
		goto aH
	}
	aQ = aP
aI:
	z = aQ
	goto j
aF:
	aP = 4
	goto aG
aH:
	aQ = 2
	goto aI
s:
	if base.F64_lt(v, float64(0)) != 0 {
		goto aJ
	}
	aR = 2147483647
aK:
	if base.F64_ne(v, v) != 0 {
		goto aL
	}
	aS = aR
aM:
	Y = aS
	goto ac
ab:
	if X*z+E <= F {
		aT = X
		goto ad
	}
	h = P
	goto e
aJ:
	aR = -2147483648
	goto aK
aL:
	aS = 0
	goto aM
t:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aN
	}
	aU = 2147483647
aO:
	if base.F64_ne(h, h) != 0 {
		goto aP
	}
	aV = aU
aQ:
	G = aV
	goto r
aN:
	aU = -2147483648
	goto aO
aP:
	aV = 0
	goto aQ
ae:
	al = bk
	goto af
ag:
	am = bl
	goto ah
v:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bU
	Fn9290(m, b+880, b+416, b+400)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bW
	goto k
aR:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto G
	}
	H = base.I32_trunc_sat_f64_u(f)
aS:
	bm = float64(0)
	aA = 0
	if base.F64_ne(f, base.F64_convert_i32_u(H)) != 0 {
		W = aA
		ao = bm
		goto H
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ != -1 {
		ac = aZ
		goto I
	}
	Q = float64(0)
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c+(cV-I)+-4)))
	if J < 0 {
		i = Q
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if -1 < ab {
		goto aT
	}
	if J < I {
		i = Q
		goto f
	}
	a0 = J - I
	if 0 <= a0 {
		a1 = a0
		goto J
	}
	i = Q
f:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto K
	}
	ac = base.I32_trunc_sat_f64_s(i)
I:
	if uint32(ac) <= uint32(H) {
		W = aA
		ao = bm
		goto H
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c+cW+H)+4)))
	W = 1
	ao = base.F64_convert_i32_u(cX)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ao
	goto k
w:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aU
	}
	aW = 0
aV:
	s = aW
	goto al
u:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	Fn9060(m, b+752, b+480, b+464)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto k
ak:
	if e == 81 {
		goto aR
	}
	if e != 195 {
		goto v
	}
	goto u
aU:
	aW = -1
	goto aV
L:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	dE = *(*float64)(unsafe.Add(a, uint32(b)+880))
	p = bQ
	w = dE
	goto c
x:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	Fn9290(m, b+880, b+448, b+432)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto L
am:
	if l&4398046511104 != 0 {
		aX = b + 880
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto L
	}
	p = int64(uint64(l)>>43) & 255
	w = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto c
G:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aW
	}
	aY = 0
aX:
	H = aY
	goto aS
aW:
	aY = -1
	goto aX
J:
	i = base.F64_convert_i32_u(a1)
	goto f
aT:
	if J < ab+I {
		i = Q
		goto f
	}
	a1 = ab
	goto J
K:
	if base.F64_lt(i, float64(0)) != 0 {
		goto aY
	}
	a2 = 2147483647
aZ:
	if base.F64_ne(i, i) != 0 {
		goto a0
	}
	a3 = a2
a1:
	ac = a3
	goto I
aY:
	a2 = -2147483648
	goto aZ
a0:
	a3 = 0
	goto a1
A:
	dG = *(*float64)(unsafe.Add(a, uint32(b)+864))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dG))+4)))
	R = base.F64_convert_i32_u(c8 & 1)
	goto C
an:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cd
	Fn9295(m, b+864, b+224)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if c7 != 7 {
		R = float64(0)
		goto C
	}
	goto A
ao:
	if base.B2i32(aE == 0) != 0 {
		af = 1
		goto B
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cb
	c5 = Fn10003(m, b+240)
	a = m.M
	af = base.B2i32(c5 == 0)
	goto B
ap:
	bq = aq
	goto aq
ar:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ch
	Fn9310(m, b+880, b+208, 3)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto as
aw:
	a9 = -1
	goto ax
m:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aG
	goto n
D:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = S
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aF
	ci = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	ck = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ck
	Fn9290(m, b+880, b+176, b+160)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cm
	goto az
ay:
	if n&4398046511104 != 0 {
		ba = b + 880
		*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto n
o:
	if base.F64_ne(x, float64(0)) != 0 {
		N = t
		goto F
	}
	if L == 0 {
		goto Y
	}
	bf = -2147483648
	if t == bf {
		goto a2
	}
	bg = t + -1
a3:
	N = bg
	goto F
aA:
	be = bd
	goto aB
a2:
	bg = bf
	goto a3
aC:
	ah = 2147483647
	goto aD
}
func Fn8839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var aB, cq, cr, cs, ct, cu, cv, cw, cx, aC, aD, aE, aF, cy, aG, G int64
	var cz, cA, cB, aH, H, cC, cD, cE, aI, aJ, cF, cG, aK, I, cH, cI int64
	var cJ, aL, J, cK, cL, cM, aM, aN, K, cN, cO, aO, aP, aQ, aR, cP int64
	var cQ, aS, aT, cR, cS, cT, cU, cV, cW, aU, aV, aW, cX, cY, aX, aY int64
	var cZ, c0, c1, c2, ac, L, c3, c4, c5, N, c6, c7, aZ, c8, O, c9 int64
	var da, a0, a1, a2, db, dc, a3, a4, dd, de, df, dg, a5, a6, dh, di int64
	var dj, dk, dl, dm int64
	var dn, b, y, q, e, a7, g, h, ad, a8, z, r, s, a9, t, ae int32
	var do, ba, bb, P, bc, af, bd, be, bf, l, bg, dp, bh, Q, ag, u int32
	var dq, dr, ds, dt, du, dv, dw, A, bi, bj, dx, dy, ah, bk, dz, bl int32
	var bm, dA, ai, d, bn, bo, aj, bp, B, v, c, ak, al, dB, bq, n int32
	var dC, br, C, dD, R, bs, dE, bt, am, an, ao, dF, bu, w, D, ap int32
	var dG, dH, bv, bw, aq, bx, by, E, f, bz, dI, S, dJ, dK, bA, ar int32
	var T, x, dL, dM, bB, bC, bD, dN, as, dO, dP, dQ, bE, bF, bG, dR int32
	var dS, bH, bI, bJ, U, dT, V, at, bK, bL, dU, dV, bM, bN, bO, bP int32
	var dW, W, dX, bQ, bR, dY, dZ, X, bS, bT, bU, d0, d1, bV, d2, d3 int32
	var d4, Y, d5, d6, au, Z, av, aw, bW, aa, bX, bY, ax, ay, bZ, d7 int32
	var d8, d9, ea int32
	var eb, ec, b0, b1, o, ed, az, b2, b3, b4, ee, k, ef, F, i, p float64
	var eg, b5, b6, b7, b8, aA, ab, eh, b9, ca, ei, ej float64
	_, _, _ = dx, dy, dS
	j = 0
	dn = m.G0
	b = dn - 1120
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	eb = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = y + base.I32_trunc_sat_f64_u(eb)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	ec = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	if h == 67 {
		goto r
	}
	b0 = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = b0
	ad = base.I32_trunc_sat_f64_u(ec)
	a8 = 2147483647
	if uint32(ad) < uint32(a8) {
		goto t
	}
	z = a8
u:
	r = y + z
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	a9 = g & 144
	if a9 != 0 {
		goto v
	}
	b1 = float64(0)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = b1
	if a9 == 0 {
		goto x
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cc
x:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ce
	t = y + a7
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	bc = (P+e)<<3 + 1536
	af = *(*int32)(unsafe.Add(a, _consts[68]))
	if bc <= af {
		goto y
	}
	if af != 0 {
		goto z
	}
	o = float64(1024)
A:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto i
	}
	bf = base.I32_trunc_sat_f64_s(o)
B:
	l = bf
C:
	if l < bc {
		l = l << 1
		goto C
	}
	bg = b + 1104
	if uint32(l) < 8193 {
		goto D
	}
	dp = Fn10019(m, l, 0)
	a = m.M
	A = dp
g:
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 195
	bi = 2147483647
	if uint32(A) < uint32(bi) {
		goto E
	}
	bj = bi
F:
	*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_convert_i32_u(bj)
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, _consts[69])) = cf
	dx = 0
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, _consts[70])) = cg
	*(*int32)(unsafe.Add(a, _consts[68])) = l
y:
	dy = 0
	ed = *(*float64)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[71])) = base.I32_trunc_sat_f64_u(ed)
	if s < l4+bb {
		goto b
	}
	ah = a7 + 40
	if g&32 == 0 {
		goto G
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ck
	bk = Fn9481(m, ah, z, s, b+800, b+784, g, e, P, l4)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if bk == -1 {
		goto b
	}
	T = l4
	x = bk
j:
	dL = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = T
	if g&33 == dL {
		bB = T
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = x
	dM = *(*int32)(unsafe.Add(a, _consts[72]))
	bB = dM
H:
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cx
	bC = b + 1104
	bD = b + 688
	dN = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	eg = *(*float64)(unsafe.Add(a, uint32(b+704)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(as+base.I32_trunc_sat_f64_u(eg))+23)))
	if dO == dN {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 2
J:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(bC))) = aE
	switch l3 + -1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	dW = 0
	W = *(*int32)(unsafe.Add(a, _consts[71]))
	dX = *(*int32)(unsafe.Add(a, _consts[72]))
	bQ = e + 1
	bR = Fn10106(m, dW, bQ)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(bR)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aF
	cy = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cy
	b8 = base.F64_convert_i32_u(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 0
	aA = base.F64_convert_i32_s(x)
	ab = base.F64_convert_i32_s(dX)
	if h != 195 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aA
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aG
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = G
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cB
	Fn9531(m, b+944, b+624, b+608, b+592)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
N:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aJ
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Fn10120(m, b+1104, base.I32_trunc_sat_f64_u(eh), b+576)
	a = m.M
	if e == 0 {
		goto O
	}
	X = y + W
	bS = e
P:
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if bT == -1 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if bU == -1 {
		goto k
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 0
	b9 = base.F64_convert_i32_s(bU)
	ca = base.F64_convert_i32_s(bT)
	if h != 195 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = b9
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aK
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = I
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cJ
	Fn9531(m, b+944, b+496, b+480, b+464)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
R:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Fn10120(m, b+1104, base.I32_trunc_sat_f64_u(ei), b+448)
	a = m.M
S:
	bV = bS + -1
	if bV != 0 {
		X = X + 8
		bS = bV
		goto P
	}
O:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cO
	Fn9295(m, b+1104, b+432)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ab
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ej))
	aO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aO
	aP = 4676457148908044288
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	cP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cQ
	Fn9338(m, b+1104, b+416, b+400, b+384, 14)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	aS = 4676459347931299840
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	cR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cU
	Fn9338(m, b+1104, b+368, b+352, b+336, 14)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cW
	if Y != 0 {
		goto T
	}
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aU
U:
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aX
	aY = 4676461546954555392
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c2
	Fn9338(m, b+1104, b+288, b+272, b+256, 14)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if g&64 == 0 {
		goto V
	}
	au = 0
	Z = Fn10106(m, au, bQ)
	a = m.M
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(Z)
	av = Fn10106(m, au, 2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ab
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c3
	aw = b + 1104
	Fn10120(m, aw, av, b+240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c4
	Fn10120(m, aw, av, b+224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(av)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	Fn10120(m, aw, Z, b+208)
	a = m.M
	if e == au {
		goto W
	}
	bW = e
	aa = y + W
X:
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bX == -1 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if bY == -1 {
		goto l
	}
	ax = Fn10106(m, 0, 2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(bX)
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c6
	ay = b + 1104
	Fn10120(m, ay, ax, b+176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(bY)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	Fn10120(m, ay, ax, b+160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(ax)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c8
	Fn10120(m, ay, Z, b+144)
	a = m.M
Y:
	bZ = bW + -1
	if bZ != 0 {
		bW = bZ
		aa = aa + 8
		goto X
	}
W:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = da
	Fn9295(m, b+1024, b+128)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if Y != 0 {
		goto Z
	}
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a0
m:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a3
	a4 = 4676461546954555392
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a4
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	df = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	Fn9338(m, b+1104, b+80, b+64, b+48, 14)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	a5 = 4676463745977810944
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	dh = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dk
	Fn9338(m, b+1104, b+32, b+16, b, 14)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
V:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dm
d:
	m.G0 = b + 1120
	return
r:
	b0 = float64(1)
	goto s
t:
	z = ad
	goto u
v:
	b1 = float64(1)
	goto w
i:
	if base.F64_lt(o, float64(0)) != 0 {
		goto aa
	}
	bd = 2147483647
ab:
	if base.F64_ne(o, o) != 0 {
		goto ac
	}
	be = bd
ad:
	bf = be
	goto B
z:
	o = base.F64_convert_i32_s(af)
	goto A
aa:
	bd = -2147483648
	goto ab
ac:
	be = 0
	goto ad
D:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[74]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[75]))))
	ag = bh * 12
	u = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[76])))
	dq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[77])))
	if uint32(dq) <= uint32(u) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[76]))) = u + Q
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[78]))
	dt = 254
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(u)>>4)))) = uint8(dt)
	if Q == dr {
		A = u
		goto g
	}
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dv+u, du, Q)
	A = u
	goto g
ae:
	dw = Fn10019(m, Q, 0)
	a = m.M
	A = dw
	goto g
E:
	bj = A
	goto F
b:
	if g&33 == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
af:
	switch l3 + -1 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
G:
	if g&4 != 0 {
		goto n
	}
	if ba&255 != 1 {
		goto n
	}
	if l4 != 0 {
		goto b
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = co
	bl = 0
	bm = Fn9481(m, ah, z, s, b+736, b+720, g, e, P, bl)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bm != -1 {
		T = bl
		x = bm
		goto j
	}
	goto b
a:
	return
n:
	ai = ba & 255
	if ai != 2 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	k = float64(2)
aj:
	d = s - bb
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aj = base.I32_trunc_sat_f64_s(k)
ak:
	if d < l4 {
		goto b
	}
	bp = t + 8
	B = r + 4
	v = d + 1
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	c = l4
	F = k
al:
	switch aj + -2 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	if aj != 1 {
		f = c
		p = F
		goto c
	}
	if c == 0 {
		f = c
		p = F
		goto c
	}
	if d < c {
		goto b
	}
	D = c
	ap = r + 2 + c<<1
ao:
	if h != 67 {
		goto ap
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	i = base.F64_convert_i32_u(dG)
aq:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aq = base.I32_trunc_sat_f64_s(i)
ar:
	switch aq + -10 {
	case 0, 3:
		f = D
		p = i
		goto c
	case 1, 2:
		goto as
	default:
	}
	if uint32(aq+-8232) < 2 {
		f = D
		p = i
		goto c
	}
as:
	bx = D + 1
	if v != bx {
		D = bx
		ap = ap + 2
		goto ao
	}
	goto b
ai:
	if ai == 1 {
		goto at
	}
	az = float64(0)
au:
	if do&255 != 0 {
		goto av
	}
	b2 = float64(3)
aw:
	if h == 67 {
		goto ax
	}
	b3 = float64(3)
ay:
	if ai == 3 {
		goto az
	}
	b4 = az
aA:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = b4
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cp
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aB
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	k = ee
	goto aj
at:
	az = float64(1)
	goto au
av:
	b2 = az
	goto aw
ax:
	b3 = b2
	goto ay
az:
	b4 = b3
	goto aA
o:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aB
	}
	bn = 2147483647
aC:
	if base.F64_ne(k, k) != 0 {
		goto aD
	}
	bo = bn
aE:
	aj = bo
	goto ak
aB:
	bn = -2147483648
	goto aC
aD:
	bo = 0
	goto aE
c:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ct
	bz = Fn9481(m, ah, z, s, b+768, b+752, g, e, P, f)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bz == -1 {
		goto aF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = p
	T = f
	x = bz
	goto j
e:
	if d < E {
		goto b
	}
	f = E
	p = F
	goto c
q:
	E = by
	goto e
an:
	if h == 67 {
		goto aG
	}
	if d < c {
		w = c
		goto f
	}
	R = c
aH:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(B+R))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(bs)>>3)))))
	if int32(uint32(dE)>>(uint(bs&7)%32))&1 != 0 {
		w = R
		goto f
	}
	bt = R + 1
	if v != bt {
		R = bt
		goto aH
	}
aI:
	w = v
f:
	if d < w {
		goto b
	}
	f = w
	p = F
	goto c
am:
	if h != 67 {
		goto aJ
	}
	if d < c {
		E = c
		goto e
	}
	ak = c
	al = B + c<<1
aK:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if dB == ae {
		E = ak
		goto e
	}
	bq = ak + 1
	if v != bq {
		ak = bq
		al = al + 2
		goto aK
	}
aL:
	E = v
	goto e
aJ:
	n = c
aM:
	if d < n+3 {
		goto aN
	}
	dC = *(*int32)(unsafe.Add(a, uint32(B+n)))
	br = dC ^ ae*16843009
	if (br^-1)&(br+-16843009)&-2139062144 == 0 {
		n = n + 4
		goto aM
	}
aN:
	if d < n {
		by = n
		goto q
	}
	C = n
aO:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(B+C))))
	if ae == dD {
		by = C
		goto q
	}
	if C < d {
		C = C + 1
		goto aO
	}
	goto aL
aG:
	if d < c {
		w = c
		goto f
	}
	am = c
	an = B + c<<1
aP:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if 255 < uint32(ao) {
		goto aQ
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(ao)>>3)))))
	if int32(uint32(dF)>>(uint(ao&7)%32))&1 != 0 {
		w = am
		goto f
	}
aQ:
	bu = am + 1
	if v != bu {
		am = bu
		an = an + 2
		goto aP
	}
	goto aI
ap:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(r+3+D))))
	i = base.F64_convert_i32_u(dH)
	goto aq
p:
	if base.F64_lt(i, float64(0)) != 0 {
		goto aR
	}
	bv = 2147483647
aS:
	if base.F64_ne(i, i) != 0 {
		goto aT
	}
	bw = bv
aU:
	aq = bw
	goto ar
aR:
	bv = -2147483648
	goto aS
aT:
	bw = 0
	goto aU
aF:
	S = f + 1
	if base.F64_eq(ef, float64(0)) != 0 {
		goto h
	}
	if s <= S {
		goto h
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(r+S<<1)+4)))
	if dJ&64512 != 56320 {
		goto h
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(r+f<<1)+4)))
	if dK&64512 == 55296 {
		goto aV
	}
	bA = S
aW:
	ar = bA
aX:
	if ar <= d {
		c = ar
		F = p
		goto al
	}
	goto b
h:
	ar = S
	goto aX
aV:
	bA = f + 2
	goto aW
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto d
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
I:
	b5 = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_ne(b5, float64(0)) != 0 {
		b7 = b5
		goto aY
	}
	dP = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	dQ = 0
	bE = Fn10049(m, dP, dQ)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[81])) = 195
	bF = 2147483647
	if uint32(bE) < uint32(bF) {
		goto aZ
	}
	bG = bF
a0:
	b6 = base.F64_convert_i32_u(bG)
	*(*float64)(unsafe.Add(a, _consts[79])) = b6
	b7 = b6
aY:
	dR = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
	aC = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, _consts[82])) = aC
	dS = 8
	aD = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, _consts[83])) = aD
	*(*int64)(unsafe.Add(a, _consts[84])) = aC
	*(*int64)(unsafe.Add(a, _consts[85])) = aD
	bH = base.I32_trunc_sat_f64_u(b7)
	bI = 2147483647
	if uint32(bH) < uint32(bI) {
		goto a1
	}
	bJ = bI
a2:
	U = as + bJ
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(U))) = bB
	dT = *(*int32)(unsafe.Add(a, _consts[71]))
	V = -72
	at = dR
a3:
	bK = -1
	if e <= at {
		bM = bK
		bN = bK
		goto a4
	}
	bL = as + dT + V
	dU = *(*int32)(unsafe.Add(a, uint32(bL+76)))
	dV = *(*int32)(unsafe.Add(a, uint32(bL+72)))
	bM = dV
	bN = dU
a4:
	bO = U + V
	*(*int32)(unsafe.Add(a, uint32(bO+88))) = bN
	*(*int32)(unsafe.Add(a, uint32(bO+84))) = bM
	bP = V + 8
	if bP != 0 {
		V = bP
		at = at + 1
		goto a3
	}
	goto J
aZ:
	bG = bE
	goto a0
a1:
	bJ = bH
	goto a2
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(x)
	goto d
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
M:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aA
	aH = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aH
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = H
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cE
	Fn9566(m, b+944, b+672, b+656, b+640)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto N
k:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	Fn10120(m, b+1104, bR, b+560)
	a = m.M
	goto S
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = b9
	aL = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aL
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = J
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cM
	Fn9566(m, b+944, b+544, b+528, b+512)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto R
T:
	aV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aV
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	Fn8838(m, b+1008, Y, W, b+320, h, b+304)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto U
l:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn10120(m, b+1104, Z, b+192)
	a = m.M
	goto Y
Z:
	a1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a1
	a2 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a2
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	Fn8838(m, b+1008, Y, W, b+112, h, b+96)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn9007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, bn, b, N, u, O, X, Y, Z, ay, az, bo, bp, aa, c, h int32
	var ab, ac, j, ad, i, I, bq, P, aA, v, ae, br, bs, bt, aB, bu int32
	var aC, af, aD, w, ag, bv, bw, bx, aE, by, bz, bA, bB, J, ah, x int32
	var ai, aF, y, bC, bD, bE, aG, bF, bG, aH, e, f, g, bH, aI, z int32
	var aj, bI, bJ, bK, aJ, bL, bM, aK, A, bN, bO, bP, aL, bQ, bR, bS int32
	var bT, aM, B, ak, bU, bV, bW, aN, bX, aO, C, bY, bZ, b0, aP, b1 int32
	var aQ, aR, aS, aT, Q, al, am, b2, aU, aV, aW, aX, R, an, ao, b3 int32
	var D, K, k, ap, S, E, L, aY, F, b4, b5, b6, aZ, b7, a0, T int32
	var a1, b8, a2, a3 int32
	var d, l, a4, b9, ca, cb, a5, cc, cd, ce, cf, n, a6, cg, ch, ci int64
	var a7, cj, ck, U, cl, cm, cn, co, cp, cq, cr, cs, o, a8, ct, cu int64
	var cv, a9, cw, cx, cy, cz, cA, cB, ba, cC, cD, cE, cF, cG, cH, cI int64
	var p, bb, cJ, cK, cL, cM, cN, bc, cO, cP, cQ, cR, q, bd, cS, cT int64
	var cU, cV, cW, be, cX, cY, V, cZ, c0, c1, c2, c3, c4, bf, c5, c6 int64
	var r, c7, c8, c9, da, bg, db, dc, s, dd, de, df, dg, dh, di, bh int64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, bi, dt, du, dv, dw, dx int64
	var dy, dz, dA, dB, dC, bj, dD, dE, t, dF, dG, dH, dI, bk, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, bl int64
	var aq, dV, ar, dW, dX, dY, as, at, bm, dZ, G, d0, H, d1, au, d2 float64
	var av, d3, d4, aw, ax, d5 float64
	_, _, _ = bq, bH, bM
	W = 0
	d = 0
	bn = m.G0
	b = bn - 896
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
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
	N = Fn10106(m, W, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(N)
	if W < l2 {
		goto J
	}
	u = W
K:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	X = O + N
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(Y) <= uint32(u) {
		aa = O
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(Z) <= uint32(u) {
		aa = O
		goto t
	}
	if uint32(Y) < uint32(Z) {
		goto L
	}
	ay = Z
M:
	az = (ay - u) << 3
	if az == 0 {
		goto N
	}
	bo = *(*int32)(unsafe.Add(a, uint32(X)+4))
	base.MemoryFill(m, O+bo+u<<3, int32(0), az)
N:
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = bp
t:
	*(*int32)(unsafe.Add(a, uint32(aa+N))) = u
	if l2 < 2 {
		goto O
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + N
	ab = 1
P:
	ac = ab << 1
	j = 0
Q:
	ad = j + ab
	if ad < l2 {
		goto R
	}
	i = l2
S:
	I = j + ac
	bq = base.B2i32(I < l2)
	if I < l2 {
		goto T
	}
	P = l2
U:
	if i == P {
		goto b
	}
	aq = base.F64_convert_i32_s(i)
	if -1 < i {
		v = i
		goto V
	}
	if base.F64_gt(aq, float64(0)) != 0 {
		goto W
	}
	aA = 0
X:
	v = aA
V:
	if 2147483646 < uint32(v) {
		goto u
	}
	if base.F64_ne(aq, base.F64_convert_i32_u(v)) != 0 {
		goto u
	}
	dV = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = c + base.I32_trunc_sat_f64_u(dV)
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(br) <= uint32(v) {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(bs) <= uint32(v) {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bt+v<<3)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = l
d:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cd
Z:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cf
	aC = -1
	af = i + aC
	ar = base.F64_convert_i32_s(af)
	if aC < af {
		w = af
		goto aa
	}
	if base.F64_gt(ar, float64(0)) != 0 {
		goto ab
	}
	aD = 0
ac:
	w = aD
aa:
	if 2147483646 < uint32(w) {
		goto v
	}
	if base.F64_ne(ar, base.F64_convert_i32_u(w)) != 0 {
		goto v
	}
	dW = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = c + base.I32_trunc_sat_f64_u(dW)
	bv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(bv) <= uint32(w) {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(bw) <= uint32(w) {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+bx+w<<3)))
	if n == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(n) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = n
f:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ck
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if bz == 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if bA == 0 {
		goto af
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = U
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	cn = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cq
	Fn9876(m, b+880, b+560, b+544, b+528, b+512)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_lt(dX, float64(0)) == 0 {
		goto b
	}
af:
	J = i - j
	if J < 1 {
		goto w
	}
	dY = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = c + base.I32_trunc_sat_f64_u(dY)
	as = float64(0)
	x = 0
ag:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cs
	ai = j + x
	at = base.F64_convert_i32_s(ai)
	if -1 < ai {
		y = ai
		goto ah
	}
	if base.F64_gt(at, float64(0)) != 0 {
		goto ai
	}
	aF = 0
aj:
	y = aF
ah:
	if 2147483646 < uint32(y) {
		goto x
	}
	if base.F64_ne(at, base.F64_convert_i32_u(y)) != 0 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(bC) <= uint32(y) {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(bD) <= uint32(y) {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+bE+y<<3)))
	if o == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(o) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = o
h:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cx
al:
	bm = base.F64_convert_i32_u(x)
	if x == 2147483647 {
		goto y
	}
	if base.F64_ne(bm, as) != 0 {
		goto y
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cz
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Fn10112(m, base.I32_trunc_sat_f64_u(dZ), x, b+416)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cB
am:
	aH = x + 1
	if aH < J {
		as = base.F64_add(as, float64(1))
		x = aH
		goto ag
	}
	if P <= ad {
		goto w
	}
	e = i
	f = 0
	g = j
an:
	G = base.F64_convert_i32_s(e)
	bH = base.B2i32(-1 < e)
	if -1 < e {
		z = e
		goto ao
	}
	if base.F64_gt(G, float64(0)) != 0 {
		goto ap
	}
	aI = 0
aq:
	z = aI
ao:
	if 2147483646 < uint32(z) {
		goto z
	}
	if base.F64_ne(G, base.F64_convert_i32_u(z)) != 0 {
		goto z
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = c + base.I32_trunc_sat_f64_u(d0)
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(bI) <= uint32(z) {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(bJ) <= uint32(z) {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+bK+z<<3)))
	if p == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(p) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = p
j:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cP
as:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cR
	H = base.F64_convert_i32_s(f)
	bM = base.B2i32(-1 < f)
	if -1 < f {
		A = f
		goto at
	}
	if base.F64_gt(H, float64(0)) != 0 {
		goto au
	}
	aK = 0
av:
	A = aK
at:
	if 2147483646 < uint32(A) {
		goto A
	}
	if base.F64_ne(H, base.F64_convert_i32_u(A)) != 0 {
		goto A
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bN) <= uint32(A) {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bO) <= uint32(A) {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+bP+A<<3)))
	if q == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(q) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = q
l:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cY
ax:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if bR == 0 {
		goto B
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if bS == 0 {
		goto ay
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = V
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c4
	Fn9876(m, b+880, b+336, b+320, b+304, b+288)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_lt(d1, float64(0)) == 0 {
		goto B
	}
ay:
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = G
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c6
	au = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = au
	if -1 < e {
		B = e
		goto az
	}
	if base.F64_gt(G, float64(0)) != 0 {
		goto aA
	}
	aM = 0
aB:
	B = aM
az:
	if 2147483646 < uint32(B) {
		goto C
	}
	if base.F64_ne(G, base.F64_convert_i32_u(B)) != 0 {
		goto C
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = c + base.I32_trunc_sat_f64_u(d2)
	bU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(bU) <= uint32(B) {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(bV) <= uint32(B) {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+bW+B<<3)))
	if r == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(r) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = r
n:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = du
aD:
	aU = 1
	aV = e + aU
	aW = g + aU
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if -1 < g {
		R = g
		goto aE
	}
	if base.F64_gt(au, float64(0)) != 0 {
		goto aF
	}
	aX = 0
aG:
	R = aX
aE:
	if aV < e {
		goto aH
	}
	an = aV
aI:
	if aW < g {
		goto aJ
	}
	ao = aW
aK:
	if 2147483646 < uint32(R) {
		goto D
	}
	if base.F64_ne(au, base.F64_convert_i32_u(R)) != 0 {
		goto D
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dw
	Fn10112(m, base.I32_trunc_sat_f64_u(d4), R, b+192)
	a = m.M
	D = ao
	K = an
	k = f
o:
	if J <= k {
		ap = D
		S = k
		goto E
	}
	if K < P {
		e = K
		f = k
		g = D
		goto an
	}
	ap = D
	S = k
E:
	if J <= S {
		goto b
	}
	E = ap
	L = S
aL:
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bj
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dE
	aw = base.F64_convert_i32_s(E)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aw
	ax = base.F64_convert_i32_s(L)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ax
	if -1 < L {
		F = L
		goto aM
	}
	if base.F64_gt(ax, float64(0)) != 0 {
		goto aN
	}
	aY = 0
aO:
	F = aY
aM:
	if 2147483646 < uint32(F) {
		goto F
	}
	if base.F64_ne(ax, base.F64_convert_i32_u(F)) != 0 {
		goto F
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(b4) <= uint32(F) {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(b5) <= uint32(F) {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+b6+F<<3)))
	if t == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(t) {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = t
q:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dK
aQ:
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if -1 < E {
		T = E
		goto aR
	}
	if base.F64_gt(aw, float64(0)) != 0 {
		goto aS
	}
	a0 = 0
aT:
	T = a0
aR:
	a1 = E + 1
	if 2147483646 < uint32(T) {
		goto G
	}
	if base.F64_ne(aw, base.F64_convert_i32_u(T)) != 0 {
		goto G
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = dM
	Fn10112(m, base.I32_trunc_sat_f64_u(d5), T, b)
	a = m.M
	dN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dO
aU:
	if a1 < E {
		goto aV
	}
	a2 = a1
aW:
	a3 = L + 1
	if a3 < J {
		E = a2
		L = a3
		goto aL
	}
b:
	if I < l2 {
		j = I
		goto Q
	}
	if ac < l2 {
		ab = ac
		goto P
	}
O:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	m.G0 = b + 896
	return
J:
	u = l2
	goto K
L:
	ay = Y
	goto M
R:
	i = ad
	goto S
T:
	P = I
	goto U
W:
	aA = -1
	goto X
c:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a5
	goto d
u:
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aq
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a4
	Fn9290(m, b+832, b+624, b+608)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto Z
Y:
	if l&4398046511104 != 0 {
		aB = b + 880
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto d
a:
	return
ab:
	aD = -1
	goto ac
e:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a7
	goto f
v:
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ar
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a6
	Fn9290(m, b+800, b+592, b+576)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto ae
ad:
	if n&4398046511104 != 0 {
		aE = b + 880
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
w:
	ap = j
	S = 0
	goto E
ai:
	aF = -1
	goto aj
g:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a9
	goto h
x:
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = at
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	Fn9290(m, b+816, b+496, b+480)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto al
ak:
	if o&4398046511104 != 0 {
		aG = b + 880
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto h
y:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bm
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ba
	cC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	cE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cG
	Fn9292(m, b+880, b+464, b+448, b+432)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cI
	goto am
ap:
	aI = -1
	goto aq
i:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bc
	goto j
z:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = G
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	cL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cJ
	Fn9290(m, b+880, b+400, b+384)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cN
	goto as
ar:
	if p&4398046511104 != 0 {
		aJ = b + 880
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto j
au:
	aK = -1
	goto av
k:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = be
	goto l
A:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = H
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bd
	cS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	cU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cU
	Fn9290(m, b+880, b+368, b+352)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cW
	goto ax
aw:
	if q&4398046511104 != 0 {
		aL = b + 880
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto l
m:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bi
	goto n
B:
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = H
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dc
	av = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = av
	if -1 < f {
		C = f
		goto aX
	}
	if base.F64_gt(H, float64(0)) != 0 {
		goto aY
	}
	aO = 0
aZ:
	C = aO
aX:
	if 2147483646 < uint32(C) {
		goto H
	}
	if base.F64_ne(H, base.F64_convert_i32_u(C)) != 0 {
		goto H
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bY) <= uint32(C) {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bZ) <= uint32(C) {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+b0+C<<3)))
	if s == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(s) {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = s
s:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dk
a1:
	aQ = 1
	aR = f + aQ
	aS = g + aQ
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if -1 < g {
		Q = g
		goto a2
	}
	if base.F64_gt(av, float64(0)) != 0 {
		goto a3
	}
	aT = 0
a4:
	Q = aT
a2:
	if aR < f {
		goto a5
	}
	al = aR
a6:
	if aS < g {
		goto a7
	}
	am = aS
a8:
	if 2147483646 < uint32(Q) {
		goto I
	}
	if base.F64_ne(av, base.F64_convert_i32_u(Q)) != 0 {
		goto I
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	Fn10112(m, base.I32_trunc_sat_f64_u(d3), Q, b+96)
	a = m.M
	D = am
	K = e
	k = al
	goto o
aA:
	aM = -1
	goto aB
C:
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = da
	Fn9290(m, b+736, b+272, b+256)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto aD
aC:
	if r&4398046511104 != 0 {
		aN = b + 880
		*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto n
aY:
	aO = -1
	goto aZ
r:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bh
	goto s
H:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dg
	Fn9290(m, b+880, b+176, b+160)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = di
	goto a1
a0:
	if s&4398046511104 != 0 {
		aP = b + 880
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto s
a3:
	aT = -1
	goto a4
a5:
	al = 2147483647
	goto a6
a7:
	am = 2147483647
	goto a8
I:
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ds
	Fn9292(m, b+880, b+144, b+128, b+112)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	D = am
	K = e
	k = al
	goto o
aF:
	aX = -1
	goto aG
aH:
	an = 2147483647
	goto aI
aJ:
	ao = 2147483647
	goto aK
D:
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dC
	Fn9292(m, b+880, b+240, b+224, b+208)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	D = ao
	K = an
	k = f
	goto o
aN:
	aY = -1
	goto aO
p:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bk
	goto q
F:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dI
	Fn9290(m, b+784, b+80, b+64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto aQ
aP:
	if t&4398046511104 != 0 {
		aZ = b + 880
		*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto q
aS:
	a0 = -1
	goto aT
G:
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	Fn9292(m, b+768, b+48, b+32, b+16)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aU
aV:
	a2 = 2147483647
	goto aW
}
func Fn9997(m *base.Module, l0 float64) int64 {
	a := m.M
	var g, c, h, b, d, e int32
	var f int64
	if base.F64_ge(l0, float64(2.251799813685248e+15)) == 0 {
		goto a
	}
	if base.F64_lt(l0, float64(2.251804108652544e+15)) == 0 {
		goto a
	}
	e = base.I32_trunc_sat_f64_u(base.F64_add(l0, float64(-2.251799813685248e+15)))
b:
	return base.I64_extend_i32_u(e) | -2212217395085312
a:
	g = 0
	c = Fn10049(m, g, 4)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	b = c + h
	f = base.I64_trunc_sat_f64_u(base.F64_abs(l0))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = base.F64_lt(l0, float64(0))
	if uint64(f) < 4294967296 {
		goto c
	}
	d = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = c
	goto b
c:
	d = 1
	goto d
}
func Fn10019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, c, f, av, J, aw, ax, q, K, ay, g, L, az, aA, N, aB int32
	var aC, aD, aE, aF, h, aG, aH, aI, r, O, P, s, j, Q, R, aJ int32
	var S, aK, aL, i, t, k, b, u, v, aM, aN, aO, T, l, w, x int32
	var aP, aQ, aR, aS, U, aT, aU, e, aV, y, V, W, X, aW, aX, aY int32
	var Y, Z, aZ, a0, a1, a2, a3, z, a4, n, A, d, a5, a6, a7, aa int32
	var ab, ac, a8, a9, o, B, ba, bb, bc, bd, C, be int32
	var bf, bg, D, E, bh, bi, ad, ae, F, af, G, ag, ah, p, ai, aj int64
	var ak, bj, bk, al, H, am, an, I, ao, ap, aq, bl, bm, ar, as, bn int64
	var bo, bp, at, bq, br, bs int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aw, ay, aA, aC, aD, aE, aG, aJ, aP, a0, a3, ba, be
	au = m.G0
	c = au - 32
	m.G0 = c
	f = l0
c:
	av = *(*int32)(unsafe.Add(a, _consts[86]))
	if av != 0 {
		goto h
	}
	J = base.MemoryGrow(m, int32(16384))
	a = m.M
	if J == -1 {
		goto i
	}
	aw = 0
	*(*int64)(unsafe.Add(a, _consts[87])) = 1073741824
	*(*int32)(unsafe.Add(a, _consts[0])) = J << 16
	ax = *(*int32)(unsafe.Add(a, _consts[88]))
	q = (ax + 8191) & -8192
	*(*int32)(unsafe.Add(a, _consts[86])) = q
	*(*int32)(unsafe.Add(a, _consts[89])) = q
	Fn10022(m, base.I64_extend_i32_u(q+65536))
	a = m.M
	K = base.MemoryGrow(m, int32(1672))
	a = m.M
	if K == -1 {
		goto j
	}
	ay = 0
	g = K << 16
	*(*int32)(unsafe.Add(a, _consts[78])) = g
	*(*int32)(unsafe.Add(a, _consts[90])) = g + 67108864
	*(*int32)(unsafe.Add(a, _consts[91])) = g + 100663296
	*(*int32)(unsafe.Add(a, _consts[92])) = g + 102760448
	*(*int32)(unsafe.Add(a, _consts[93])) = g + 103284736
	goto c
k:
	B = 16
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(c+B))) = bb
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	bs = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bs) >> 20)
	bc = *(*int32)(unsafe.Add(a, _consts[95]))
	bd = m.G0
	C = bd - B
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	be = Fn9976(m, bc, 33555012, c)
	a = m.M
	m.G0 = C + B
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return o
l:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[76]))) = d + n
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[78]))
	if l1 == 250 {
		goto m
	}
	aa = a6
n:
	if uint32(l1) < 196 {
		goto o
	}
	ab = aa
p:
	if l1 != 0 {
		goto q
	}
	ac = -2
r:
	*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(d)>>4)))) = uint8(ac)
	if l1 != 0 {
		o = d
		goto a
	}
	if n == 0 {
		o = d
		goto a
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, a9+d, a8, n)
	o = d
	goto a
h:
	aD = 0
	bf = *(*int64)(unsafe.Add(a, _consts[96]))
	bg = *(*int64)(unsafe.Add(a, _consts[97]))
	D = bf + bg
	E = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	bh = *(*int64)(unsafe.Add(a, _consts[99]))
	if bh < 51 {
		G = E
		goto s
	}
	bi = *(*int64)(unsafe.Add(a, _consts[100]))
	ad = bi << 1
	ae = 134217728
	if ad < ae {
		goto t
	}
	F = ae
u:
	if E < F {
		goto v
	}
	af = E
w:
	G = af
s:
	ag = 1073741824
	ah = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(ah) < uint64(ag) {
		goto x
	}
	p = 0
y:
	ai = 1048576
	if uint64(ai) < uint64(p) {
		goto z
	}
	aj = ai
A:
	if uint64(p) < uint64(G) {
		goto B
	}
	ak = G
C:
	if D < ak {
		goto D
	}
	aE = 0
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	aF = m.G0
	h = aF - 16
	m.G0 = h
	aG = Fn8704(m, 35111348, h)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[101])) = 1
	bj = *(*int64)(unsafe.Add(a, _consts[102]))
	bk = *(*int64)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = base.I32_div_s(aH, int32(1000000))
	al = bk*1000 + base.I64_extend_i32_s(aI)
	*(*int64)(unsafe.Add(a, _consts[102])) = al
	H = *(*int64)(unsafe.Add(a, _consts[100]))
	am = H << 3
	an = 1048576
	if uint64(an) < uint64(am) {
		goto E
	}
	I = an
F:
	ao = 8388608
	if uint64(I) < uint64(ao) {
		goto G
	}
	ap = ao
H:
	if 8388607 < uint64(H) {
		goto I
	}
	r = base.I32_wrap_i64(ap)
J:
	aq = al - bj
	if 49 < aq {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, _consts[98]))
	P = O << 1
	if uint32(r) < uint32(P) {
		j = O
		goto d
	}
	R = P
L:
	*(*int32)(unsafe.Add(a, _consts[98])) = R
b:
	aJ = 0
	bl = *(*int64)(unsafe.Add(a, _consts[99]))
	S = base.B2i32(8388607 < uint64(H)) & base.B2i32(bl < 51)
	Fn10032(m, S)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, _consts[103]))
	ar = 1
	if ar < D {
		goto M
	}
	as = ar
N:
	bn = base.I64_div_s(bm*100, as)
	*(*int64)(unsafe.Add(a, _consts[99])) = bn
	if S != 1 {
		goto e
	}
	aK = Fn10027(m, 0)
	a = m.M
	if aK == 0 {
		goto e
	}
	Fn10032(m, 0)
	a = m.M
e:
	m.G0 = h + 16
D:
	if uint32(f) < 8193 {
		goto O
	}
	aL = m.G0
	i = aL - 16
	m.G0 = i
	t = f + 8191
	k = int32(uint32(t) >> 13)
	b = Fn10031(m, k)
	a = m.M
	if b == 0 {
		goto P
	}
	u = 0
	bo = *(*int64)(unsafe.Add(a, _consts[96]))
	v = t & -8192
	*(*int64)(unsafe.Add(a, _consts[96])) = bo + base.I64_extend_i32_u(v)
	aM = *(*int32)(unsafe.Add(a, _consts[92]))
	aN = 2
	*(*uint8)(unsafe.Add(a, uint32(aM+b))) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, _consts[93]))
	T = b * 12
	l = aO + T
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(u)
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(u)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(u)
	if uint32(t) < 16384 {
		goto Q
	}
	w = T + 20
	x = 1
R:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[92]))
	aR = 3
	*(*uint8)(unsafe.Add(a, uint32(aQ+b+x))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(aS+w))) = b
	U = x + 1
	if k != U {
		w = w + 12
		x = U
		goto R
	}
Q:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[90]))
	e = aU + b<<8&134217472
	bp = *(*int64)(unsafe.Add(a, uint32(e)))
	at = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = bp | at
	bq = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bq | at
	br = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = br & -2
	aV = *(*int32)(unsafe.Add(a, _consts[78]))
	y = b << 13
	if l1 == 250 {
		goto S
	}
	V = aT
T:
	if uint32(l1) < 196 {
		goto U
	}
	W = V
V:
	if l1 != 0 {
		goto W
	}
	X = -2
X:
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(y)>>4)))) = uint8(X)
	if l1 != 0 {
		goto f
	}
	if v == 0 {
		goto f
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aX+y, aW, v)
f:
	aY = *(*int32)(unsafe.Add(a, _consts[93]))
	Y = aY + b*12
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if Z&1 != 0 {
		goto Y
	}
	aZ = Z | 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+2)) = uint8(aZ)
	Fn10021(m, 35132672, b)
	a = m.M
Y:
	m.G0 = i + 16
	o = y
	goto a
j:
	N = 1
	aB = *(*int32)(unsafe.Add(a, _consts[95]))
	aC = Fn9970(m, 33554900, 39, N, aB)
	a = m.M
	Fn9990(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	L = 1
	az = *(*int32)(unsafe.Add(a, _consts[95]))
	aA = Fn9970(m, 33554940, 33, L, az)
	a = m.M
	Fn9990(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	F = ad
	goto u
v:
	af = F
	goto w
x:
	p = int64(uint64(ag-ah) >> 2)
	goto y
z:
	aj = p
	goto A
B:
	ak = aj
	goto C
E:
	I = am
	goto F
G:
	ap = I
	goto H
I:
	r = 33554432
	goto J
g:
	R = int32(uint32(Q) >> 1)
	goto L
Z:
	if uint32(s) < 1048577 {
		goto b
	}
	Q = s
	goto g
d:
	if uint32(j) <= uint32(r) {
		goto b
	}
	if 1048576 < uint32(j) {
		Q = j
		goto g
	}
	goto b
K:
	s = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1000 < uint64(aq) {
		goto Z
	}
	j = s
	goto d
M:
	as = D
	goto N
O:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[74]))))
	a4 = Fn10048(m, z)
	a = m.M
	if a4 == 0 {
		goto k
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[75]))))
	A = z * 12
	d = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[76])))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[77])))
	if uint32(a5) <= uint32(d) {
		f = n
		goto c
	}
	goto l
P:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, _consts[95]))
	a3 = Fn9991(m, a2, 33555084, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	V = l1
	goto T
U:
	W = l1
	goto V
W:
	X = W
	goto X
m:
	aa = l1
	goto n
o:
	ab = l1
	goto p
q:
	ac = ab
	goto r
}
func Fn10031(m *base.Module, l0 int32) int32 {
	a := m.M
	var ca, au, av, cb, cc, aw, cd, K, ce, ax, r, cf, ay, az, L, N int32
	var aA, O, P, aB, b, Q, s, aC, aD, R, aE, aF, aG, aH, aI, f int32
	var aJ, t, aK, aL, aM, aN, k, g, aO, aP, aQ, cg, S, l, ch, ci int32
	var aR, cj, ck, aS, aT, aU, cl, aV, aW, cm, cn, aX, co, T, cp, aY int32
	var u, cq, aZ, a0, U, V, a1, W, X, a2, c, Y, v, a3, a4, Z int32
	var a5, a6, a7, a8, a9, h, ba, w, bb, bc, bd, be, x, y, cr, z int32
	var bf, bg, cs, ct, cu, A, cv, bh, bi, cw, cx, bj, cy, aa, cz, bk int32
	var B, cA, bl, bm, ab, ac, bn, ad, ae, bo, d, af, C, bp, bq, ag int32
	var br, bs, bt, bu, bv, i, bw, D, bx, by, bz, bA, n, bB, cB, bC int32
	var bD, cC, cD, bE, cE, ah, cF, bF, E, cG, bG, bH, ai, aj, bI, ak int32
	var al, bJ, e, am, F, bK, bL, an, bM, bN, bO, bP, bQ, j, bR, G int32
	var bS, bT, bU, bV, o, cH, bW, p, bX, ao, cI, ap, cJ, H, cK, cL int32
	var cM, bY, I, cN, bZ int32
	var cO, cP, cQ, cR, cS, cT, cU, q, cV, aq, J, cW, b0, b1, ar, cX int64
	var b2, b3, as, b4, b5, cY, cZ, b6, b7, b8, c0, c1, c2, c3, c4, c5 int64
	var at, c6, b9, c7 int64
	_, _, _, _, _, _, _, _, _ = cd, co, cr, cs, cy, cE, cL, cM, cN
	if l0 != 1 {
		goto u
	}
	ca = Fn10026(m)
	a = m.M
	k = ca
a:
	if uint32(l0) < 2 {
		y = k
		goto g
	}
	if k != 0 {
		y = k
		goto g
	}
	g = 2
v:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[104]))))
	if aO == 0 {
		goto w
	}
	aP = aO
x:
	aQ = aP + -1
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[104]))) = uint8(aQ)
	cg = *(*int32)(unsafe.Add(a, uint32(g<<5+35198352+aQ&255<<2)))
	S = 0
y:
	l = cg + S
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*uint8)(unsafe.Add(a, uint32(l+ci))) = uint8(ch)
	aR = int32(uint32(l)>>3) & 536870904
	cR = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[105]))) = cR | int64(1)<<(uint(base.I64_extend_i32_u(l))%64)
	cj = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = cj + 1
	ck = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(ck) <= uint32(l) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = l
z:
	aS = S + 1
	if g != aS {
		S = aS
		goto y
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[104]))))
	if aT != 0 {
		aP = aT
		goto x
	}
w:
	aU = g + 1
	if aU != 17 {
		g = aU
		goto v
	}
	if l0 != 1 {
		goto A
	}
	cl = Fn10026(m)
	a = m.M
	x = cl
b:
	y = x
g:
	q = base.I64_extend_i32_u(l0) << 13
	if y != 0 {
		I = y
		goto c
	}
	cr = 0
	cV = *(*int64)(unsafe.Add(a, _consts[108]))
	aq = *(*int64)(unsafe.Add(a, _consts[100]))
	z = -64
	J = aq
B:
	cW = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[109])))
	if 7 < cV-cW {
		ar = J
		goto C
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[110])))
	if uint64(b0) < uint64(J) {
		goto D
	}
	b1 = J
E:
	ar = b1
C:
	bf = z + 8
	if bf != 0 {
		z = bf
		J = ar
		goto B
	}
	bg = 1
	cX = *(*int64)(unsafe.Add(a, _consts[111]))
	b2 = cX + q
	b3 = 134217728
	if uint64(b3) < uint64(aq) {
		goto F
	}
	as = b3
G:
	b4 = 268435456
	if uint64(as) < uint64(b4) {
		goto H
	}
	b5 = b4
I:
	if b5 < b2 {
		A = bg
		goto d
	}
	cs = 0
	cY = *(*int64)(unsafe.Add(a, _consts[112]))
	cZ = *(*int64)(unsafe.Add(a, _consts[99]))
	b6 = ar << (uint(base.I64_extend_i32_u(base.B2i32(25 < cZ))) % 64)
	b7 = 268435456
	if uint64(b6) < uint64(b7) {
		goto J
	}
	b8 = b7
K:
	if b8 < cY {
		A = bg
		goto d
	}
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(cu) < 1073741825 {
		A = ct
		goto d
	}
	A = base.B2i32(67108864 < b2)
d:
	if A == 0 {
		goto L
	}
	Fn10032(m, 0)
	a = m.M
	if l0 != 1 {
		goto M
	}
	cv = Fn10026(m)
	a = m.M
	n = cv
e:
	if n != 0 {
		I = n
		goto c
	}
L:
	bB = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint64(q+base.I64_extend_i32_u(bB)) < 1073741825 {
		p = bB
		goto N
	}
	Fn10032(m, 0)
	a = m.M
	if l0 != 1 {
		goto O
	}
	cB = Fn10026(m)
	a = m.M
	o = cB
f:
	if o != 0 {
		I = o
		goto c
	}
	cH = 0
	bW = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741824 < uint64(q+base.I64_extend_i32_u(bW)) {
		bZ = cH
		goto P
	}
	p = bW
N:
	bX = l0 << 13
	ao = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(ao) <= uint32(p) {
		ap = p
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(p+bX) <= uint32(cI) {
		ap = p
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = ao
	ap = ao
h:
	at = q + base.I64_extend_i32_u(ap)
	cJ = m.G0
	H = cJ - 16
	m.G0 = H
	c6 = *(*int64)(unsafe.Add(a, _consts[87]))
	if uint64(at) <= uint64(c6) {
		goto Q
	}
	b9 = at&-1048576 + 1048576
	if 1073741825 <= uint64(at) {
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[87])) = b9
Q:
	m.G0 = H + 16
	cM = 0
	bY = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = bY + bX
	I = int32(uint32(bY) >> 13)
c:
	cN = 0
	c7 = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, _consts[111])) = c7 + q
	bZ = I
P:
	return bZ
u:
	if 16 < uint32(l0) {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))))
	if au == 0 {
		goto i
	}
	av = au + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))) = uint8(av)
	cb = *(*int32)(unsafe.Add(a, uint32(l0<<5+av&255<<2)+uint32(_consts[115])))
	aN = cb
S:
	k = aN
	goto a
i:
	cc = 0
	aw = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(aw) < uint32(l0) {
		aN = cc
		goto S
	}
	cd = 0
	K = *(*int32)(unsafe.Add(a, _consts[116]))
	ce = *(*int32)(unsafe.Add(a, _consts[86]))
	ax = 13
	r = int32(uint32(ce) >> (uint(ax) % 32))
	cf = *(*int32)(unsafe.Add(a, _consts[89]))
	ay = int32(uint32(cf) >> (uint(ax) % 32))
	if uint32(K) < uint32(ay) {
		goto T
	}
	az = r
U:
	if uint32(r) <= uint32(K) {
		goto V
	}
	L = r
W:
	N = 1
X:
	aA = N & 1
	if aA != 0 {
		goto Y
	}
	O = r
Z:
	if aA != 0 {
		goto aa
	}
	P = L
ab:
	if uint32(P) <= uint32(O) {
		f = 0
		goto j
	}
	aB = 0
	b = O
	Q = aB
	s = aB
ac:
	aC = b & 63
	if aC|s != 0 {
		goto k
	}
	cO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3))+uint32(_consts[105])))
	if cO != 0 {
		goto k
	}
	aD = b | 63
ad:
	aF = aD
	aG = Q
	aH = 0
ae:
	aI = aF + 1
	if uint32(aI) < uint32(P) {
		b = aI
		Q = aG
		s = aH
		goto ac
	}
	f = 0
j:
	aJ = 0
	if N&base.B2i32(f == aJ) != 0 {
		N = aJ
		goto X
	}
	if f != 0 {
		goto af
	}
	k = 0
	goto a
T:
	az = K
	goto U
V:
	L = az
	goto W
Y:
	O = L
	goto Z
aa:
	P = ay
	goto ab
ag:
	if s != 0 {
		goto ah
	}
	R = b
ai:
	aE = s + 1
	if aE == l0 {
		f = R
		goto j
	}
	aF = b
	aG = R
	aH = aE
	goto ae
k:
	cP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&536870904)+uint32(_consts[105])))
	if base.B2i32(int64(uint64(cP)>>(uint(base.I64_extend_i32_u(aC))%64))&1 == 0) == 0 {
		goto ag
	}
	aD = b
	goto ad
ah:
	R = Q
	goto ai
af:
	if l0 == 0 {
		goto aj
	}
	t = f
	aK = l0
ak:
	aL = int32(uint32(t)>>3) & 536870904
	cQ = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[105]))) = cQ & base.I64_rotl(int64(-2), base.I64_extend_i32_u(t))
	aM = aK + -1
	if aM != 0 {
		t = t + 1
		aK = aM
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = aw - l0
aj:
	*(*int32)(unsafe.Add(a, _consts[116])) = f + l0
	k = f
	goto a
A:
	if 16 < uint32(l0) {
		goto l
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))))
	if aV == 0 {
		goto l
	}
	aW = aV + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))) = uint8(aW)
	cm = *(*int32)(unsafe.Add(a, uint32(l0<<5+aW&255<<2)+uint32(_consts[115])))
	be = cm
al:
	x = be
	goto b
l:
	cn = 0
	aX = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(aX) < uint32(l0) {
		be = cn
		goto al
	}
	co = 0
	T = *(*int32)(unsafe.Add(a, _consts[116]))
	cp = *(*int32)(unsafe.Add(a, _consts[86]))
	aY = 13
	u = int32(uint32(cp) >> (uint(aY) % 32))
	cq = *(*int32)(unsafe.Add(a, _consts[89]))
	aZ = int32(uint32(cq) >> (uint(aY) % 32))
	if uint32(T) < uint32(aZ) {
		goto am
	}
	a0 = u
an:
	if uint32(u) <= uint32(T) {
		goto ao
	}
	U = u
ap:
	V = 1
aq:
	a1 = V & 1
	if a1 != 0 {
		goto ar
	}
	W = u
as:
	if a1 != 0 {
		goto at
	}
	X = U
au:
	if uint32(X) <= uint32(W) {
		h = 0
		goto m
	}
	a2 = 0
	c = W
	Y = a2
	v = a2
av:
	a3 = c & 63
	if a3|v != 0 {
		goto n
	}
	cS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3))+uint32(_consts[105])))
	if cS != 0 {
		goto n
	}
	a4 = c | 63
aw:
	a6 = a4
	a7 = Y
	a8 = 0
ax:
	a9 = a6 + 1
	if uint32(a9) < uint32(X) {
		c = a9
		Y = a7
		v = a8
		goto av
	}
	h = 0
m:
	ba = 0
	if V&base.B2i32(h == ba) != 0 {
		V = ba
		goto aq
	}
	if h != 0 {
		goto ay
	}
	x = 0
	goto b
am:
	a0 = T
	goto an
ao:
	U = a0
	goto ap
ar:
	W = U
	goto as
at:
	X = aZ
	goto au
az:
	if v != 0 {
		goto aA
	}
	Z = c
aB:
	a5 = v + 1
	if a5 == l0 {
		h = Z
		goto m
	}
	a6 = c
	a7 = Z
	a8 = a5
	goto ax
n:
	cT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&536870904)+uint32(_consts[105])))
	if base.B2i32(int64(uint64(cT)>>(uint(base.I64_extend_i32_u(a3))%64))&1 == 0) == 0 {
		goto az
	}
	a4 = c
	goto aw
aA:
	Z = Y
	goto aB
ay:
	if l0 == 0 {
		goto aC
	}
	w = h
	bb = l0
aD:
	bc = int32(uint32(w)>>3) & 536870904
	cU = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[105]))) = cU & base.I64_rotl(int64(-2), base.I64_extend_i32_u(w))
	bd = bb + -1
	if bd != 0 {
		w = w + 1
		bb = bd
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = aX - l0
aC:
	*(*int32)(unsafe.Add(a, _consts[116])) = h + l0
	x = h
	goto b
D:
	b1 = b0
	goto E
F:
	as = aq
	goto G
H:
	b5 = as
	goto I
J:
	b8 = b6
	goto K
M:
	if 16 < uint32(l0) {
		goto o
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))))
	if bh == 0 {
		goto o
	}
	bi = bh + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))) = uint8(bi)
	cw = *(*int32)(unsafe.Add(a, uint32(l0<<5+bi&255<<2)+uint32(_consts[115])))
	bA = cw
aE:
	n = bA
	goto e
o:
	cx = 0
	bj = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(bj) < uint32(l0) {
		bA = cx
		goto aE
	}
	cy = 0
	aa = *(*int32)(unsafe.Add(a, _consts[116]))
	cz = *(*int32)(unsafe.Add(a, _consts[86]))
	bk = 13
	B = int32(uint32(cz) >> (uint(bk) % 32))
	cA = *(*int32)(unsafe.Add(a, _consts[89]))
	bl = int32(uint32(cA) >> (uint(bk) % 32))
	if uint32(aa) < uint32(bl) {
		goto aF
	}
	bm = B
aG:
	if uint32(B) <= uint32(aa) {
		goto aH
	}
	ab = B
aI:
	ac = 1
aJ:
	bn = ac & 1
	if bn != 0 {
		goto aK
	}
	ad = B
aL:
	if bn != 0 {
		goto aM
	}
	ae = ab
aN:
	if uint32(ae) <= uint32(ad) {
		i = 0
		goto p
	}
	bo = 0
	d = ad
	af = bo
	C = bo
aO:
	bp = d & 63
	if bp|C != 0 {
		goto q
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(d)>>3))+uint32(_consts[105])))
	if c0 != 0 {
		goto q
	}
	bq = d | 63
aP:
	bs = bq
	bt = af
	bu = 0
aQ:
	bv = bs + 1
	if uint32(bv) < uint32(ae) {
		d = bv
		af = bt
		C = bu
		goto aO
	}
	i = 0
p:
	bw = 0
	if ac&base.B2i32(i == bw) != 0 {
		ac = bw
		goto aJ
	}
	if i != 0 {
		goto aR
	}
	n = 0
	goto e
aF:
	bm = aa
	goto aG
aH:
	ab = bm
	goto aI
aK:
	ad = ab
	goto aL
aM:
	ae = bl
	goto aN
aS:
	if C != 0 {
		goto aT
	}
	ag = d
aU:
	br = C + 1
	if br == l0 {
		i = ag
		goto p
	}
	bs = d
	bt = ag
	bu = br
	goto aQ
q:
	c1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(d)>>3)&536870904)+uint32(_consts[105])))
	if base.B2i32(int64(uint64(c1)>>(uint(base.I64_extend_i32_u(bp))%64))&1 == 0) == 0 {
		goto aS
	}
	bq = d
	goto aP
aT:
	ag = af
	goto aU
aR:
	if l0 == 0 {
		goto aV
	}
	D = i
	bx = l0
aW:
	by = int32(uint32(D)>>3) & 536870904
	c2 = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[105]))) = c2 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(D))
	bz = bx + -1
	if bz != 0 {
		D = D + 1
		bx = bz
		goto aW
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = bj - l0
aV:
	*(*int32)(unsafe.Add(a, _consts[116])) = i + l0
	n = i
	goto e
O:
	if 16 < uint32(l0) {
		goto r
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))))
	if bC == 0 {
		goto r
	}
	bD = bC + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))) = uint8(bD)
	cC = *(*int32)(unsafe.Add(a, uint32(l0<<5+bD&255<<2)+uint32(_consts[115])))
	bV = cC
aX:
	o = bV
	goto f
r:
	cD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(bE) < uint32(l0) {
		bV = cD
		goto aX
	}
	cE = 0
	ah = *(*int32)(unsafe.Add(a, _consts[116]))
	cF = *(*int32)(unsafe.Add(a, _consts[86]))
	bF = 13
	E = int32(uint32(cF) >> (uint(bF) % 32))
	cG = *(*int32)(unsafe.Add(a, _consts[89]))
	bG = int32(uint32(cG) >> (uint(bF) % 32))
	if uint32(ah) < uint32(bG) {
		goto aY
	}
	bH = E
aZ:
	if uint32(E) <= uint32(ah) {
		goto a0
	}
	ai = E
a1:
	aj = 1
a2:
	bI = aj & 1
	if bI != 0 {
		goto a3
	}
	ak = E
a4:
	if bI != 0 {
		goto a5
	}
	al = ai
a6:
	if uint32(al) <= uint32(ak) {
		j = 0
		goto s
	}
	bJ = 0
	e = ak
	am = bJ
	F = bJ
a7:
	bK = e & 63
	if bK|F != 0 {
		goto t
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(e)>>3))+uint32(_consts[105])))
	if c3 != 0 {
		goto t
	}
	bL = e | 63
a8:
	bN = bL
	bO = am
	bP = 0
a9:
	bQ = bN + 1
	if uint32(bQ) < uint32(al) {
		e = bQ
		am = bO
		F = bP
		goto a7
	}
	j = 0
s:
	bR = 0
	if aj&base.B2i32(j == bR) != 0 {
		aj = bR
		goto a2
	}
	if j != 0 {
		goto ba
	}
	o = 0
	goto f
aY:
	bH = ah
	goto aZ
a0:
	ai = bH
	goto a1
a3:
	ak = ai
	goto a4
a5:
	al = bG
	goto a6
bb:
	if F != 0 {
		goto bc
	}
	an = e
bd:
	bM = F + 1
	if bM == l0 {
		j = an
		goto s
	}
	bN = e
	bO = an
	bP = bM
	goto a9
t:
	c4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&536870904)+uint32(_consts[105])))
	if base.B2i32(int64(uint64(c4)>>(uint(base.I64_extend_i32_u(bK))%64))&1 == 0) == 0 {
		goto bb
	}
	bL = e
	goto a8
bc:
	an = am
	goto bd
ba:
	if l0 == 0 {
		goto be
	}
	G = j
	bS = l0
bf:
	bT = int32(uint32(G)>>3) & 536870904
	c5 = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[105]))) = c5 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(G))
	bU = bS + -1
	if bU != 0 {
		G = G + 1
		bS = bU
		goto bf
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = bE - l0
be:
	*(*int32)(unsafe.Add(a, _consts[116])) = j + l0
	o = j
	goto f
R:
	*(*int64)(unsafe.Add(a, uint32(H))) = b9
	cK = *(*int32)(unsafe.Add(a, _consts[95]))
	cL = Fn9991(m, cK, 33554974, H)
	a = m.M
	Fn9990(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10032(m *base.Module, l0 int32) {
	a := m.M
	var db, b, dc, dd, de, df, h, q, D, E, dg, dh, F, G, aC, r int32
	var i, di, dj, aD, aE, dk, dl, aF, aG, aH, Y, dm, dn, s, aI, H int32
	var aJ, aK, aL, t, j, do, aM, dp, I, J, dq, aN, aO, aP, Z, dr int32
	var K, aQ, aR, aS, aT, aa, ds, L, aU, aV, aW, aX, ab, dt, N, aY int32
	var aZ, a0, a1, a2, du, dv, a3, O, dw, a4, ac, a5, dx, dy, dz, dA int32
	var a6, a7, dB, a8, dC, dD, a9, ad, ba, dE, dF, bb, dG, dH, bc, ae int32
	var bd, dI, dJ, dK, be, dL, dM, u, dN, bf, bg, dO, v, dP, P, bh int32
	var dQ, af, ag, w, dR, dS, dT, ah, dU, x, dV, Q, bi, dW, ai, aj int32
	var y, dX, dY, dZ, ak, bj, d0, bk, d1, bl, d2, d3, d4, bm, d5, bn int32
	var bo, d6, d7, d8, bp, bq, br, d9, al, k, ea, z, am, eb, ec, ed int32
	var ee, ef, eg, bs, bt, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int32
	var bu, es, bv, et, bw, eu, ev, ew, bx, ex, by, bz, ey, ez, bA, bB int32
	var an, eA, eB, eC, d, eD, bC, bD, eE, eF, e, ao, bE, bF, bG, eG int32
	var bH, l, bI, bJ, bK, R, bL, eH, bM, eI, eJ, bN, bO, eK, eL, bP int32
	var bQ, eM, eN, n, eO, bR, ap, eP, eQ, eR, bS, eS, eT, bT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, bU, e6, bV, e7, bW, e8 int32
	var e9, fa, bX, fb, bY, bZ, fc, b0, fd, fe, ff, aq, b1, fg, b2, fh int32
	var fi, b3, b4, fj, ar, b5, b6, b7, b8, b9, fk, fl, ca, cb, fm, fn int32
	var cc, as, fo, cd, c, at, fp, fq, fr, fs, ft, ce, fu, f, au, cf int32
	var cg, ch, ci, fv, cj, o, ck, cl, cm, S, cn, fw, co, fx, fy, cp int32
	var cq, fz, fA, fB, cr, cs, fC, p, fD, ct, cu, fE, cv, fF, A, fG int32
	var fH, fI, T, fJ, fK, cw, cx, fL, fM, g, cy, cz, cA, fN, av, B int32
	var fO, fP, cB, fQ, fR, cC, cD, cE, fS, fT, cF, cG, fU, aw, ax, cH int32
	var cI, cJ, cK, ay, cL int32
	var U, fV, cM, fW, fX, az, cN, fY, cO, fZ, f0, cP, f1, f2, aA, cQ int64
	var f3, cR, cS, f4, cT, f5, cU, cV, f6, cW, f7, f8, cX, f9, cY, cZ int64
	var c0, ga, gb, c1, gc, c2, c3, gd, c4, c5, ge, gf, c6, gg, gh, gi int64
	var c7, C, gj, V, gk, gl, gm, gn, aB, gp, c8, c9, da int64
	var gq, W, gr, X, gs, gt, gu, gv float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = do, dp, dq, dx, dE, dI, dO, dQ, dU, dW, d0, d5, d7, eh, es, ex
	_, _, _, _, _, _, _, _, _, _, _ = eA, eM, eQ, eV, e6, fb, fd, fm, fB, fG, fT
	db = m.G0
	b = db - 16
	m.G0 = b
	dc = *(*int32)(unsafe.Add(a, _consts[110]))
	if dc != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 1
g:
	m.G0 = b + 16
	return
v:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[86]))
	if de == dd {
		goto g
	}
	df = 0
	U = 0
	*(*int64)(unsafe.Add(a, _consts[118])) = U
	*(*int64)(unsafe.Add(a, _consts[119])) = U
	*(*int64)(unsafe.Add(a, _consts[120])) = U
	*(*int64)(unsafe.Add(a, _consts[121])) = U
	h = df
w:
	q = h * 12
	if 23 < uint32(h+-32) {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	E = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76])))
	if uint32(E) <= uint32(D) {
		t = D
		j = E
		goto a
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[75]))))
	dh = *(*int32)(unsafe.Add(a, _consts[90]))
	F = D
y:
	G = dh + int32(uint32(F)>>5)&134217696
	fV = *(*int64)(unsafe.Add(a, uint32(G)))
	cM = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(F)>>4))) % 64)
	*(*int64)(unsafe.Add(a, uint32(G))) = fV | cM
	fW = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = fW | cM
	aC = F + dg
	if uint32(aC) < uint32(E) {
		F = aC
		goto y
	}
	t = D
	j = E
a:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122]))) = j
	do = 0
	f0 = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, _consts[97])) = f0 + base.I64_extend_i32_u(j-t)
	aM = h + 1
	if aM != 56 {
		h = aM
		goto w
	}
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = l0
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	J = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[124])) = base.B2i32(33554432 < uint32(I-J))
	if l0 != 0 {
		goto b
	}
	dq = 0
	cP = 0
	*(*int64)(unsafe.Add(a, _consts[112])) = cP
	*(*int64)(unsafe.Add(a, _consts[111])) = cP
	aN = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(I) <= uint32(aN) {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(aO) <= uint32(J) {
		goto h
	}
	aP = int32(uint32(int32(uint32(aN)>>4)+63) >> 6)
	Z = int32(uint32(J) >> 10)
	if uint32(aP) <= uint32(Z) {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, _consts[90]))
	K = Z << 2
	aQ = aP - Z
A:
	aR = 3
	*(*int64)(unsafe.Add(a, uint32(dr+K&536870880<<(uint(aR)%32)+K&28<<(uint(aR)%32)+8))) = 0
	aS = aQ + -1
	if aS != 0 {
		K = K + 4
		aQ = aS
		goto A
	}
z:
	aT = int32(uint32(int32(uint32(I)>>4)+63) >> 6)
	aa = int32(uint32(aO) >> 10)
	if uint32(aT) <= uint32(aa) {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, _consts[90]))
	L = aa << 2
	aU = aT - aa
B:
	aV = 3
	*(*int64)(unsafe.Add(a, uint32(ds+L&536870880<<(uint(aV)%32)+L&28<<(uint(aV)%32)+8))) = 0
	aW = aU + -1
	if aW != 0 {
		L = L + 4
		aU = aW
		goto B
	}
b:
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = a1
	a2 = *(*int32)(unsafe.Add(a, _consts[126]))
	if a2 == a1 {
		goto i
	}
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[127]))
	a3 = dv << 3
	if a3 == du {
		goto i
	}
	base.MemoryFill(m, a2, int32(0), a3)
i:
	O = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = O
	*(*int32)(unsafe.Add(a, _consts[56])) = O
	*(*int32)(unsafe.Add(a, _consts[129])) = O
	*(*int32)(unsafe.Add(a, _consts[130])) = O
	dw = *(*int32)(unsafe.Add(a, _consts[131]))
	if dw < 1 {
		goto C
	}
	a4 = 0
	ac = a4
	a5 = a4
D:
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[132]))
	dz = *(*int32)(unsafe.Add(a, _consts[133]))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+ac)))
	a6 = 4
	a7 = dy + dA<<(uint(a6)%32)
	gq = *(*float64)(unsafe.Add(a, uint32(a7)))
	dB = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	Fn10038(m, gq, dB)
	a = m.M
	a8 = a5 + 1
	dC = *(*int32)(unsafe.Add(a, _consts[131]))
	if a8 < dC {
		ac = ac + a6
		a5 = a8
		goto D
	}
C:
	dD = *(*int32)(unsafe.Add(a, _consts[134]))
	if dD < 1 {
		goto E
	}
	a9 = 0
	ad = a9
	ba = a9
F:
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[135]))
	f1 = *(*int64)(unsafe.Add(a, uint32(dF+ad)))
	Fn10070(m, f1)
	a = m.M
	bb = ba + 1
	dG = *(*int32)(unsafe.Add(a, _consts[134]))
	if bb < dG {
		ad = ad + 8
		ba = bb
		goto F
	}
E:
	dH = *(*int32)(unsafe.Add(a, _consts[136]))
	if dH < 1 {
		goto G
	}
	bc = 0
	ae = bc
	bd = bc
H:
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[137]))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+ae)))
	Fn10038(m, base.F64_convert_i32_u(dK), 29)
	a = m.M
	be = bd + 1
	dL = *(*int32)(unsafe.Add(a, _consts[136]))
	if be < dL {
		ae = ae + 4
		bd = be
		goto H
	}
G:
	dM = m.G0
	u = dM - 16
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	dN = *(*int32)(unsafe.Add(a, _consts[138]))
	if uint32(dN) <= uint32(u+8) {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = u + 8
I:
	bf = *(*int32)(unsafe.Add(a, _consts[41]))
	if bf < 1 {
		goto J
	}
	bg = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn10101(m, bg, bg+bf*164)
	a = m.M
J:
	Fn10073(m)
	a = m.M
	Fn9866(m)
	a = m.M
	Fn10039(m)
	a = m.M
	m.G0 = u + 16
	dO = 0
	W = *(*float64)(unsafe.Add(a, _consts[47]))
	v = *(*int32)(unsafe.Add(a, _consts[48]))
	dP = *(*int32)(unsafe.Add(a, _consts[124]))
	if dP != 0 {
		goto K
	}
	Fn10067(m, W, v)
	a = m.M
j:
	dU = 0
	X = *(*float64)(unsafe.Add(a, _consts[139]))
	x = *(*int32)(unsafe.Add(a, _consts[140]))
	dV = *(*int32)(unsafe.Add(a, _consts[124]))
	if dV != 0 {
		goto L
	}
	Fn10067(m, X, x)
	a = m.M
k:
	Fn9862(m)
	a = m.M
l:
	bj = *(*int32)(unsafe.Add(a, _consts[56]))
	if bj < 1 {
		goto M
	}
	d0 = 0
	bk = bj + -1
	*(*int32)(unsafe.Add(a, _consts[56])) = bk
	d1 = *(*int32)(unsafe.Add(a, _consts[57]))
	bl = d1 + bk<<3
	d2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	Fn10076(m, d2, d3)
	a = m.M
	goto l
x:
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76])))
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	if uint32(r) <= uint32(i) {
		t = i
		j = r
		goto a
	}
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[93]))
	aD = int32(uint32(i) >> 13)
	aE = dj + aD*12
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	if dk&8 == di {
		aF = aD
		goto N
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = dl
N:
	aG = 4
	aH = int32(uint32(i) >> (uint(aG) % 32))
	Y = int32(uint32(r) >> (uint(aG) % 32))
	if uint32(Y) <= uint32(aH) {
		t = i
		j = r
		goto a
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[141]))))
	dn = *(*int32)(unsafe.Add(a, _consts[90]))
	s = aH
O:
	aI = int32(uint32(s) >> 1)
	H = dn + aI&2147483392 + aI&224
	fX = *(*int64)(unsafe.Add(a, uint32(H)))
	az = -1
	aJ = s & -64
	aK = Y - aJ
	if uint32(aK) < 64 {
		goto P
	}
	cN = az
Q:
	fY = *(*int64)(unsafe.Add(a, uint32(dm<<3+35115136+int32(uint32(s-aF<<9&268434944)>>3)&536870904)))
	cO = cN & (int64(-1) << (uint(base.I64_extend_i32_u(s)) % 64)) & fY
	*(*int64)(unsafe.Add(a, uint32(H))) = fX | cO
	fZ = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = fZ | cO
	aL = aJ + 64
	if uint32(aL) < uint32(Y) {
		s = aL
		goto O
	}
	t = i
	j = r
	goto a
P:
	cN = az<<(uint(base.I64_extend_i32_u(aK))%64) ^ az
	goto Q
h:
	aX = int32(uint32(int32(uint32(I)>>4)+63) >> 6)
	ab = int32(uint32(J) >> 10)
	if uint32(aX) <= uint32(ab) {
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, _consts[90]))
	N = ab << 2
	aY = aX - ab
R:
	aZ = 3
	*(*int64)(unsafe.Add(a, uint32(dt+N&536870880<<(uint(aZ)%32)+N&28<<(uint(aZ)%32)+8))) = 0
	a0 = aY + -1
	if a0 != 0 {
		N = N + 4
		aY = a0
		goto R
	}
	goto b
K:
	P = base.I32_trunc_sat_f64_s(W)
	if P != 0 {
		goto S
	}
	if v != 4 {
		goto c
	}
S:
	bh = *(*int32)(unsafe.Add(a, _consts[86]))
	if v&-129 != 67 {
		goto T
	}
	if uint32(P) < uint32(bh) {
		goto c
	}
T:
	if P < 1 {
		goto U
	}
	if !(uint32(P) < uint32(bh)) {
	}
U:
	dQ = 0
	af = *(*int32)(unsafe.Add(a, _consts[60]))
	ag = *(*int32)(unsafe.Add(a, _consts[59]))
	if ag != 16 {
		goto V
	}
	w = af << 4
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142]))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[62]))) = v
	gr = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[61]))) = W
	*(*int32)(unsafe.Add(a, _consts[60])) = (af + 1) & 15
	Fn10067(m, gr, dS)
	a = m.M
	goto j
c:
	goto j
V:
	dT = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = ag + 1
	ah = (af + ag) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[142]))) = dT
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[62]))) = v
	*(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[61]))) = W
	goto c
L:
	Q = base.I32_trunc_sat_f64_s(X)
	if Q != 0 {
		goto W
	}
	if x != 4 {
		goto d
	}
W:
	bi = *(*int32)(unsafe.Add(a, _consts[86]))
	if x&-129 != 67 {
		goto X
	}
	if uint32(Q) < uint32(bi) {
		goto d
	}
X:
	if Q < 1 {
		goto Y
	}
	if !(uint32(Q) < uint32(bi)) {
	}
Y:
	dW = 0
	ai = *(*int32)(unsafe.Add(a, _consts[60]))
	aj = *(*int32)(unsafe.Add(a, _consts[59]))
	if aj != 16 {
		goto Z
	}
	y = ai << 4
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142]))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62]))) = x
	gs = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[61]))) = X
	*(*int32)(unsafe.Add(a, _consts[60])) = (ai + 1) & 15
	Fn10067(m, gs, dY)
	a = m.M
	goto k
d:
	goto k
Z:
	dZ = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = aj + 1
	ak = (ai + aj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[142]))) = dZ
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[62]))) = x
	*(*float64)(unsafe.Add(a, uint32(ak)+uint32(_consts[61]))) = X
	goto d
aa:
	if l0 == 0 {
		goto ab
	}
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[86]))
	bp = 9
	bq = int32(uint32(d8) >> (uint(bp) % 32))
	br = bq & 8388600
	d9 = *(*int32)(unsafe.Add(a, _consts[89]))
	al = int32(uint32(d9) >> (uint(bp) % 32))
	if uint32(al) <= uint32(br) {
		goto ac
	}
	k = br
ad:
	ea = *(*int32)(unsafe.Add(a, _consts[91]))
	f2 = *(*int64)(unsafe.Add(a, uint32(ea+k)))
	if f2 == 0 {
		goto ae
	}
	z = 0
af:
	am = k + z
	if uint32(am) < uint32(bq) {
		goto e
	}
	if uint32(al) <= uint32(am) {
		goto e
	}
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[91]))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec+k+z))))
	if ed == eb {
		goto e
	}
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = ee
	Fn10103(m, am)
	a = m.M
	Fn10039(m)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, _consts[91]))
	eg = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*uint8)(unsafe.Add(a, uint32(ef+k+z))) = uint8(eg)
e:
	bs = z + 1
	if bs != 8 {
		z = bs
		goto af
	}
ae:
	bt = k + 8
	if uint32(bt) < uint32(al) {
		k = bt
		goto ad
	}
ac:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[144]))
	ej = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn10083(m, ei, ej)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, _consts[146]))
	Fn10062(m, ek)
	a = m.M
	el = *(*int32)(unsafe.Add(a, _consts[147]))
	Fn10062(m, el)
	a = m.M
	em = *(*int32)(unsafe.Add(a, _consts[148]))
	Fn10062(m, em)
	a = m.M
	en = *(*int32)(unsafe.Add(a, _consts[149]))
	Fn10088(m, en)
	a = m.M
	Fn8684(m)
	a = m.M
	eo = Fn10092(m)
	a = m.M
	ep = Fn9864(m)
	a = m.M
	if eo|ep == 0 {
		goto ag
	}
ah:
	Fn10039(m)
	a = m.M
	eq = Fn10092(m)
	a = m.M
	er = Fn9864(m)
	a = m.M
	if eq|er != 0 {
		goto ah
	}
ag:
	Fn10094(m)
	a = m.M
	Fn10096(m)
	a = m.M
	Fn10097(m)
	a = m.M
	Fn9865(m)
	a = m.M
m:
	bu = *(*int32)(unsafe.Add(a, _consts[56]))
	if bu < 1 {
		goto ai
	}
	es = 0
	bv = bu + -1
	*(*int32)(unsafe.Add(a, _consts[56])) = bv
	et = *(*int32)(unsafe.Add(a, _consts[57]))
	bw = et + bv<<3
	eu = *(*int32)(unsafe.Add(a, uint32(bw)))
	ev = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	Fn10076(m, eu, ev)
	a = m.M
	goto m
M:
	d4 = 0
	bm = *(*int32)(unsafe.Add(a, _consts[59]))
	if bm == d4 {
		goto aa
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bm + -1
	bn = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = (bn + 1) & 15
	bo = bn << 4
	gt = *(*float64)(unsafe.Add(a, uint32(bo)+uint32(_consts[61])))
	d6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[62])))
	Fn10067(m, gt, d6)
	a = m.M
	goto l
n:
	fT = 0
	cF = *(*int32)(unsafe.Add(a, _consts[89]))
	cG = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(cF) <= uint32(cG) {
		goto o
	}
	fU = *(*int32)(unsafe.Add(a, _consts[106]))
	aw = cF
	ax = fU
aj:
	cH = int32(uint32(aw)>>13) + -1
	cI = int32(uint32(cH)>>3) & 536870904
	c9 = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[105])))
	da = int64(1) << (uint(base.I64_extend_i32_u(cH)) % 64)
	if c9&da == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[105]))) = c9 & (da ^ -1)
	if ax != 0 {
		goto ak
	}
	cK = 0
al:
	ay = aw + -8192
	*(*int32)(unsafe.Add(a, _consts[89])) = ay
	if uint32(cG) < uint32(ay) {
		aw = ay
		ax = cK
		goto aj
	}
o:
	cL = 0
	*(*int64)(unsafe.Add(a, _consts[103])) = c8
	base.MemoryFill(m, int32(35198896), cL, int32(672))
	*(*int64)(unsafe.Add(a, _consts[97])) = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = cL
	goto g
p:
	fS = 0
	gp = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, _consts[112])) = gp + aB
	*(*int32)(unsafe.Add(a, _consts[150])) = fS
	c8 = aB
	goto n
am:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aB = gn
	goto p
ab:
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[144]))
	eX = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn10083(m, eW, eX)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, _consts[146]))
	Fn10062(m, eY)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, _consts[147]))
	Fn10062(m, eZ)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, _consts[148]))
	Fn10062(m, e0)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, _consts[149]))
	Fn10088(m, e1)
	a = m.M
	Fn8684(m)
	a = m.M
	e2 = Fn10092(m)
	a = m.M
	e3 = Fn9864(m)
	a = m.M
	if e2|e3 == 0 {
		goto an
	}
ao:
	Fn10039(m)
	a = m.M
	e4 = Fn10092(m)
	a = m.M
	e5 = Fn9864(m)
	a = m.M
	if e4|e5 != 0 {
		goto ao
	}
an:
	Fn10094(m)
	a = m.M
	Fn10096(m)
	a = m.M
	Fn10097(m)
	a = m.M
	Fn9865(m)
	a = m.M
q:
	bU = *(*int32)(unsafe.Add(a, _consts[56]))
	if bU < 1 {
		goto ap
	}
	e6 = 0
	bV = bU + -1
	*(*int32)(unsafe.Add(a, _consts[56])) = bV
	e7 = *(*int32)(unsafe.Add(a, _consts[57]))
	bW = e7 + bV<<3
	e8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	Fn10076(m, e8, e9)
	a = m.M
	goto q
aq:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	ez = *(*int32)(unsafe.Add(a, _consts[150]))
	if ez < 1 {
		aB = aA
		goto p
	}
	bA = 0
	bB = bA
	an = bA
ar:
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[92]))
	eC = *(*int32)(unsafe.Add(a, _consts[151]))
	d = *(*int32)(unsafe.Add(a, uint32(eC+an)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(eB+d))))
	switch eD + -1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
r:
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[93]))
	bS = eR + d*12
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+2)))
	eT = eS & 254
	*(*uint8)(unsafe.Add(a, uint32(bS)+2)) = uint8(eT)
	bT = bB + 1
	eU = *(*int32)(unsafe.Add(a, _consts[150]))
	if eU <= bT {
		goto am
	}
	bB = bT
	an = an + 4
	goto ar
ai:
	ew = 0
	bx = *(*int32)(unsafe.Add(a, _consts[59]))
	if bx == ew {
		goto aq
	}
	ex = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bx + -1
	by = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = (by + 1) & 15
	bz = by << 4
	gu = *(*float64)(unsafe.Add(a, uint32(bz)+uint32(_consts[61])))
	ey = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[62])))
	Fn10067(m, gu, ey)
	a = m.M
	goto m
at:
	bP = 8
	bQ = b + bP
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[90]))
	n = eN + d<<(uint(bP)%32)&134217472
	cU = *(*int64)(unsafe.Add(a, uint32(n)+16))
	cV = cU & 1
	eO = *(*int32)(unsafe.Add(a, _consts[93]))
	bR = eO + d*12
	ap = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if base.I32_wrap_i64(cV) != 0 {
		goto au
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f6 + base.I64_extend_i32_u(ap)<<13
s:
	goto r
as:
	bC = 1
	bD = b + 8
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[93]))
	e = eF + d*12
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[152]))))
	bF = bE << 3
	if uint32(bC) < uint32(bF) {
		goto av
	}
	bG = bC
aw:
	eG = *(*int32)(unsafe.Add(a, _consts[90]))
	cQ = int64(*(*uint16)(unsafe.Add(a, uint32(e))))
	bH = eE
	l = eG + d<<8
	bI = bG
ax:
	f3 = *(*int64)(unsafe.Add(a, uint32(l)))
	bJ = l + 16
	cR = *(*int64)(unsafe.Add(a, uint32(bJ)))
	bK = l + 8
	cS = *(*int64)(unsafe.Add(a, uint32(bK)))
	f4 = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(bD))) = base.I64_popcnt(cR&cS)*cQ + f4
	*(*int64)(unsafe.Add(a, uint32(bK))) = 0
	cT = f3 & (cS | (cR ^ -1))
	*(*int64)(unsafe.Add(a, uint32(l))) = cT
	*(*int64)(unsafe.Add(a, uint32(bJ))) = 0
	R = bH + base.I32_wrap_i64(base.I64_popcnt(cT))
	bL = bI + -1
	if bL != 0 {
		bH = R
		l = l + 32
		bI = bL
		goto ax
	}
	if R != 0 {
		goto ay
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if eH&4 == 0 {
		goto az
	}
	Fn10104(m, d)
	a = m.M
az:
	bM = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bM)
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bM)
	Fn10028(m, d, bE)
	a = m.M
aA:
	goto r
av:
	bG = bF
	goto aw
ay:
	eI = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(eI)
	f5 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f5 + base.I64_extend_i32_u(R)*cQ
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[153]))))
	if uint32(eJ) <= uint32(R) {
		goto t
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if bN&4 != 0 {
		goto t
	}
	bO = ao << 2
	eK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eK
	eL = bN | 4
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(eL)
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[154]))) = d + 1
t:
	goto aA
au:
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cU & -2
	cW = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if base.I32_wrap_i64(cW)&1 == 0 {
		eP = 0
		*(*uint8)(unsafe.Add(a, uint32(bR)+2)) = uint8(eP)
		f7 = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(n))) = f7 & -2
		Fn10028(m, d, ap)
		a = m.M
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cW & -2
	f8 = *(*int64)(unsafe.Add(a, uint32(b)))
	cX = base.I64_extend_i32_u(ap) << 13
	*(*int64)(unsafe.Add(a, uint32(b))) = f8 + cX
	if cV == 0 {
		goto aB
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(bQ))) = f9 + cX
aB:
	goto s
aC:
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cY
	*(*int64)(unsafe.Add(a, uint32(b))) = cY
	b0 = *(*int32)(unsafe.Add(a, _consts[150]))
	if b0 < 1 {
		goto aD
	}
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[151]))
	ff = *(*int32)(unsafe.Add(a, _consts[93]))
	aq = fe
	b1 = b0
aE:
	fg = *(*int32)(unsafe.Add(a, uint32(aq)))
	b2 = ff + fg*12
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+2)))
	fi = fh & 254
	*(*uint8)(unsafe.Add(a, uint32(b2)+2)) = uint8(fi)
	b3 = b1 + -1
	if b3 != 0 {
		aq = aq + 4
		b1 = b3
		goto aE
	}
aD:
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = b4
	fj = *(*int32)(unsafe.Add(a, _consts[93]))
	ar = b4
aF:
	b5 = ar << 2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[154])))
	if b6 == 0 {
		goto aG
	}
	b7 = b6
aH:
	b8 = fj + b7*12
	b9 = b8 + -10
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	fl = fk & 251
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(fl)
	ca = *(*int32)(unsafe.Add(a, uint32(b8+-4)))
	if ca != 0 {
		b7 = ca
		goto aH
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[154]))) = 0
	cb = ar + 1
	if cb != 56 {
		ar = cb
		goto aF
	}
	cZ = 0
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[86]))
	cc = 13
	as = int32(uint32(fn) >> (uint(cc) % 32))
	fo = *(*int32)(unsafe.Add(a, _consts[89]))
	cd = int32(uint32(fo) >> (uint(cc) % 32))
	if uint32(cd) <= uint32(as) {
		c7 = cZ
		C = cZ
		goto aI
	}
	c = as
	at = as*12 | 2
aJ:
	fp = *(*int32)(unsafe.Add(a, _consts[92]))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp+c))))
	switch fq + -1 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
f:
	cv = c + 1
	if cd != cv {
		c = cv
		at = at + 12
		goto aJ
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gi = *(*int64)(unsafe.Add(a, uint32(b)))
	c7 = gh
	C = gi
aI:
	*(*int64)(unsafe.Add(a, _consts[100])) = C
	fF = m.G0
	A = fF - 16
	m.G0 = A
	fG = Fn8704(m, 35111348, A)
	a = m.M
	gj = *(*int64)(unsafe.Add(a, uint32(A)))
	fH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fI = base.I32_div_s(fH, int32(1000000))
	V = base.I64_div_s(gj*1000+base.I64_extend_i32_s(fI), int64(125))
	T = base.I32_wrap_i64(V) & 7 << 3
	gk = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[155])))
	if V != gk {
		goto aM
	}
	gl = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[109])))
	if uint64(gl) <= uint64(C) {
		goto aN
	}
aM:
	*(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[109]))) = C
aN:
	*(*int64)(unsafe.Add(a, _consts[108])) = V
	*(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[155]))) = V
	m.G0 = A + 16
	fJ = 0
	*(*int64)(unsafe.Add(a, _consts[94])) = C
	fK = *(*int32)(unsafe.Add(a, _consts[89]))
	cw = *(*int32)(unsafe.Add(a, _consts[86]))
	cx = int32(uint32(fK-cw)>>9) + 1
	if cx == fJ {
		goto aO
	}
	fL = 0
	fM = *(*int32)(unsafe.Add(a, _consts[91]))
	base.MemoryFill(m, fM+int32(uint32(cw)>>9), fL, cx)
aO:
	g = 2
aP:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[104]))))
	if cy == 0 {
		goto aQ
	}
	cz = cy
aR:
	cA = cz + -1
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[104]))) = uint8(cA)
	fN = *(*int32)(unsafe.Add(a, uint32(g<<5+35198352+cA&255<<2)))
	av = 0
aS:
	B = fN + av
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*uint8)(unsafe.Add(a, uint32(B+fP))) = uint8(fO)
	cB = int32(uint32(B)>>3) & 536870904
	gm = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[105]))) = gm | int64(1)<<(uint(base.I64_extend_i32_u(B))%64)
	fQ = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = fQ + 1
	fR = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(fR) <= uint32(B) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = B
aT:
	cC = av + 1
	if g != cC {
		av = cC
		goto aS
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[104]))))
	if cD != 0 {
		cz = cD
		goto aR
	}
aQ:
	cE = g + 1
	if cE != 17 {
		g = cE
		goto aP
	}
	c8 = c7
	goto n
ap:
	fa = 0
	bX = *(*int32)(unsafe.Add(a, _consts[59]))
	if bX == fa {
		goto aC
	}
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bX + -1
	bY = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = (bY + 1) & 15
	bZ = bY << 4
	gv = *(*float64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[61])))
	fc = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[62])))
	Fn10067(m, gv, fc)
	a = m.M
	goto q
aL:
	fB = 0
	cr = 8
	cs = b + cr
	fC = *(*int32)(unsafe.Add(a, _consts[90]))
	p = fC + c<<(uint(cr)%32)&134217472
	c4 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	fD = *(*int32)(unsafe.Add(a, _consts[93]))
	ct = fD + c*12
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = c4 & -2
	c5 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if base.I32_wrap_i64(c5)&1 != 0 {
		goto aU
	}
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(ct)+2)) = uint8(fE)
	ge = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = ge & -2
	Fn10028(m, c, cu)
	a = m.M
aV:
	goto f
aK:
	fr = *(*int32)(unsafe.Add(a, _consts[93]))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr+at))))
	if fs&8 != 0 {
		goto f
	}
	ft = 0
	ce = b + 8
	fu = *(*int32)(unsafe.Add(a, _consts[93]))
	f = fu + c*12
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[152]))))
	cg = cf << 3
	ch = 1
	if uint32(ch) < uint32(cg) {
		goto aW
	}
	ci = ch
aX:
	fv = *(*int32)(unsafe.Add(a, _consts[90]))
	c0 = int64(*(*uint16)(unsafe.Add(a, uint32(f))))
	cj = ft
	o = fv + c<<8
	ck = ci
aY:
	ga = *(*int64)(unsafe.Add(a, uint32(o)))
	cl = o + 16
	gb = *(*int64)(unsafe.Add(a, uint32(cl)))
	cm = o + 8
	c1 = *(*int64)(unsafe.Add(a, uint32(cm)))
	gc = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(ce))) = base.I64_popcnt(gb&c1)*c0 + gc
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(cm))) = c2
	c3 = ga & (c1 | c2)
	*(*int64)(unsafe.Add(a, uint32(o))) = c3
	*(*int64)(unsafe.Add(a, uint32(cl))) = 0
	S = cj + base.I32_wrap_i64(base.I64_popcnt(c3))
	cn = ck + -1
	if cn != 0 {
		cj = S
		o = o + 32
		ck = cn
		goto aY
	}
	if S != 0 {
		goto aZ
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if fw&4 == 0 {
		goto a0
	}
	Fn10104(m, c)
	a = m.M
a0:
	co = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(co)
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(co)
	Fn10028(m, c, cf)
	a = m.M
a1:
	goto f
aW:
	ci = cg
	goto aX
aZ:
	fx = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fx)
	gd = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gd + base.I64_extend_i32_u(S)*c0
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[153]))))
	if uint32(fy) <= uint32(S) {
		goto u
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if cp&4 != 0 {
		goto u
	}
	cq = au << 2
	fz = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fz
	fA = cp | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(fA)
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[154]))) = c + 1
u:
	goto a1
aU:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = c5 & -2
	gf = *(*int64)(unsafe.Add(a, uint32(b)))
	c6 = base.I64_extend_i32_u(cu) << 13
	*(*int64)(unsafe.Add(a, uint32(b))) = gf + c6
	if c4&1 == 0 {
		goto a2
	}
	gg = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(cs))) = gg + c6
a2:
	goto aV
ak:
	cJ = ax + -1
	*(*int32)(unsafe.Add(a, _consts[106])) = cJ
	cK = cJ
	goto al
}
func Fn10048(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, ai, bd, be, aj, ak, bf, bg, w, h, x, y, bh, bi, z int32
	var A, al, i, f, bj, bk, am, an, bl, bm, ao, ap, aq, L, bn, bo int32
	var j, ar, B, as, at, au, k, g, bp, av, aw, C, bq, l, br, ax int32
	var D, N, bs, O, ay, az, P, aA, aB, aC, bt, aD, aE, Q, aF, bu int32
	var bv, bw, aG, n, o, p, q, bx, by, bz, aH, bA, bB, aI, E, bC int32
	var r, bD, aJ, F, R, bE, S, aK, aL, T, aM, aN, aO, bF, aP, aQ int32
	var bG, bH, bI, G, H, aR, c, U, bJ, I, bK, aS, aT, aU, bL, aV int32
	var s, aW, V, bM, W, bN, aX, J, bO, d, aY, bP, X, t, Y, Z int32
	var bQ, aa, bR, aZ, a0, ab, ac, bS, bT, u, bU, a1, bV, a2, a3, ad int32
	var bW, bX, a4, a5, a6, bY, bZ, a7, K, b0, ae, af, b1, a8, ag, a9 int32
	var b2, ba, b3, b4, ah, bb, b5, bc, b6, b7, v, b8 int64
	_, _, _, _, _, _ = bp, bu, bG, bN, bO, bZ
	b = l0
	e = b * 12
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	if ai == 0 {
		goto g
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[93]))
	aj = int32(uint32(ai+-1) >> 13)
	ak = be + aj*12
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	if bf&8 == bd {
		w = aj
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	w = bg & 524287
h:
	h = b * 12
	if 23 < uint32(b+-32) {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	if uint32(y) <= uint32(x) {
		k = x
		g = y
		goto a
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[75]))))
	bi = *(*int32)(unsafe.Add(a, _consts[90]))
	z = x
j:
	A = bi + int32(uint32(z)>>5)&134217696
	b2 = *(*int64)(unsafe.Add(a, uint32(A)))
	ba = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(z)>>4))) % 64)
	*(*int64)(unsafe.Add(a, uint32(A))) = b2 | ba
	b3 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = b3 | ba
	al = z + bh
	if uint32(al) < uint32(y) {
		z = al
		goto j
	}
	k = x
	g = y
a:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122]))) = g
	bp = 0
	b7 = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, _consts[97])) = b7 + base.I64_extend_i32_u(g-k)
	av = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = av
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))) = 0
	aw = 1
	C = w << 13
	bq = *(*int32)(unsafe.Add(a, _consts[93]))
	l = bq + w*12
	br = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	ax = b << (uint(aw) % 32)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+uint32(_consts[156]))))
	N = Fn10046(m, C, b, br, D, av)
	a = m.M
	if uint32(N) < uint32(D) {
		goto k
	}
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(D)
	aE = 0
l:
	if aE != 0 {
		goto d
	}
g:
	Q = b << 2
	aF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	if aF == 0 {
		goto m
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[92]))
	bw = *(*int32)(unsafe.Add(a, _consts[93]))
	aG = aF
	n = bv
	o = bw
n:
	p = aG + -1
	q = o + p*12
	bx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154]))) = bx
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	by = int32(*(*uint8)(unsafe.Add(a, uint32(n+p))))
	if by != 1 {
		G = n
		H = o
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	if bz != b&255 {
		G = n
		H = o
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if aH&4 == 0 {
		G = n
		H = o
		goto b
	}
	bA = aH & 251
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(bA)
	bB = 0
	aI = 1
	E = p << 13
	bC = *(*int32)(unsafe.Add(a, _consts[93]))
	r = bC + p*12
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	aJ = b << (uint(aI) % 32)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[156]))))
	R = Fn10046(m, E, b, bD, F, bB)
	a = m.M
	if uint32(R) < uint32(F) {
		goto o
	}
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(F)
	aQ = 0
p:
	if aQ != 0 {
		goto d
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[92]))
	bI = *(*int32)(unsafe.Add(a, _consts[93]))
	G = bH
	H = bI
b:
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	if aR != 0 {
		aG = aR
		n = G
		o = H
		goto n
	}
m:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))))
	U = Fn10030(m, c)
	a = m.M
	if uint32(c) < 2 {
		I = U
		goto e
	}
	if U != 0 {
		I = U
		goto e
	}
	Fn10029(m)
	a = m.M
	bJ = Fn10030(m, c)
	a = m.M
	I = bJ
e:
	v = base.I64_extend_i32_u(c) << 13
	if I != 0 {
		J = I
		goto c
	}
	bK = Fn10027(m, v)
	a = m.M
	if bK == 0 {
		goto q
	}
	Fn10032(m, 0)
	a = m.M
	aS = Fn10030(m, c)
	a = m.M
	if aS != 0 {
		J = aS
		goto c
	}
q:
	aT = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint64(v+base.I64_extend_i32_u(aT)) < 1073741825 {
		s = aT
		goto r
	}
	Fn10032(m, 0)
	a = m.M
	aU = Fn10030(m, c)
	a = m.M
	if aU != 0 {
		J = aU
		goto c
	}
	bL = 0
	aV = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741824 < uint64(v+base.I64_extend_i32_u(aV)) {
		d = bL
		goto s
	}
	s = aV
r:
	aW = c << 13
	V = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(V) <= uint32(s) {
		W = s
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(s+aW) <= uint32(bM) {
		W = s
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = V
	W = V
f:
	Fn10022(m, v+base.I64_extend_i32_u(W))
	a = m.M
	bN = 0
	aX = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aX + aW
	J = int32(uint32(aX) >> 13)
c:
	bO = 0
	b8 = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, _consts[111])) = b8 + v
	d = J
s:
	if d != 0 {
		goto t
	}
	return 0
d:
	return 1
i:
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	if uint32(i) <= uint32(f) {
		k = f
		g = i
		goto a
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[93]))
	am = int32(uint32(f) >> 13)
	an = bk + am*12
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	if bl&8 == bj {
		ao = am
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = bm
u:
	ap = 4
	aq = int32(uint32(f) >> (uint(ap) % 32))
	L = int32(uint32(i) >> (uint(ap) % 32))
	if uint32(L) <= uint32(aq) {
		k = f
		g = i
		goto a
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[141]))))
	bo = *(*int32)(unsafe.Add(a, _consts[90]))
	j = aq
v:
	ar = int32(uint32(j) >> 1)
	B = bo + ar&2147483392 + ar&224
	b4 = *(*int64)(unsafe.Add(a, uint32(B)))
	ah = -1
	as = j & -64
	at = L - as
	if uint32(at) < 64 {
		goto w
	}
	bb = ah
x:
	b5 = *(*int64)(unsafe.Add(a, uint32(bn<<3+35115136+int32(uint32(j-ao<<9&268434944)>>3)&536870904)))
	bc = bb & (int64(-1) << (uint(base.I64_extend_i32_u(j)) % 64)) & b5
	*(*int64)(unsafe.Add(a, uint32(B))) = b4 | bc
	b6 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = b6 | bc
	au = as + 64
	if uint32(au) < uint32(L) {
		j = au
		goto v
	}
	k = f
	g = i
	goto a
w:
	bb = ah<<(uint(base.I64_extend_i32_u(at))%64) ^ ah
	goto x
k:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+uint32(_consts[75]))))
	O = 4
	ay = 1
	az = Fn10046(m, C, b, N+int32(uint32(bs)>>(uint(O)%32)), D, ay)
	a = m.M
	P = b * 12
	aA = N<<(uint(O)%32) + C
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[122]))) = aA
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[76]))) = aA
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[77]))) = az<<(uint(O)%32) + C
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if aB&ay != 0 {
		aD = aw
		goto y
	}
	aC = 1
	bt = aB | aC
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(bt)
	Fn10021(m, 35132672, w)
	a = m.M
	aD = aC
y:
	aE = aD
	goto l
o:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[75]))))
	S = 4
	aK = 1
	aL = Fn10046(m, E, b, R+int32(uint32(bE)>>(uint(S)%32)), F, aK)
	a = m.M
	T = b * 12
	aM = R<<(uint(S)%32) + E
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[122]))) = aM
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[76]))) = aM
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[77]))) = aL<<(uint(S)%32) + E
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if aN&aK != 0 {
		aP = aI
		goto z
	}
	aO = 1
	bF = aN | aO
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(bF)
	Fn10021(m, 35132672, p)
	a = m.M
	aP = aO
z:
	aQ = aP
	goto p
t:
	aY = 0
	bP = *(*int32)(unsafe.Add(a, _consts[93]))
	X = d * 12
	t = bP + X
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aY
	*(*uint8)(unsafe.Add(a, uint32(t)+3)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(aY)
	Y = 1
	Z = b << (uint(Y) % 32)
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[156]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(bQ)
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[75]))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aa)
	bR = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*uint8)(unsafe.Add(a, uint32(bR+d))) = uint8(Y)
	if int64(1)<<(uint(base.I64_extend_i32_u(b))%64)&8795536274439424 == 0 {
		goto A
	}
	aZ = 2
	if uint32(aZ) < uint32(c) {
		goto B
	}
	a0 = aZ
C:
	ab = d + 1
	ac = 0
D:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[93]))
	u = bT + X + ac
	*(*int32)(unsafe.Add(a, uint32(u+20))) = d
	*(*uint16)(unsafe.Add(a, uint32(u+16))) = uint16(bS)
	*(*uint8)(unsafe.Add(a, uint32(u+15))) = uint8(b)
	bU = 8
	*(*uint8)(unsafe.Add(a, uint32(u+14))) = uint8(bU)
	a1 = 12
	*(*uint16)(unsafe.Add(a, uint32(u+a1))) = uint16(aa)
	bV = *(*int32)(unsafe.Add(a, _consts[92]))
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(bV+ab))) = uint8(a2)
	a3 = ac + a1
	if a0*12+-12 != a3 {
		ab = ab + a2
		ac = a3
		goto D
	}
A:
	ad = d << 13
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))) = ad
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[153]))))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77]))) = bW*aa + ad
	bX = *(*int32)(unsafe.Add(a, _consts[93]))
	a4 = bX + X
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+2)))
	if a5&1 != 0 {
		a9 = Y
		goto E
	}
	a6 = 1
	bY = a5 | a6
	*(*uint8)(unsafe.Add(a, uint32(a4)+2)) = uint8(bY)
	bZ = 35132672
	a7 = *(*int32)(unsafe.Add(a, _consts[151]))
	K = *(*int32)(unsafe.Add(a, _consts[150]))
	b0 = *(*int32)(unsafe.Add(a, _consts[157]))
	if K != b0 {
		a8 = a7
		ag = K
		goto F
	}
	if K != 0 {
		goto G
	}
	ae = 64
H:
	*(*int32)(unsafe.Add(a, _consts[157])) = ae
	af = Fn8674(m, a7, ae<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[151])) = af
	if af == 0 {
		goto I
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[150]))
	a8 = af
	ag = b1
F:
	*(*int32)(unsafe.Add(a, _consts[150])) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(a8+ag<<2))) = d
	a9 = a6
E:
	return a9
B:
	a0 = c
	goto C
I:
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ae = K << 1
	goto H
}
func Fn10049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, u, v, w, n, o, p, x, y, z, d, e, A, B int32
	var C, j, D, g, k, c, E, F, G, q, r, s, H, I, h, J int32
	var K, L, N, l int32
	var O, P, t, Q, R int64
	_, _, _ = B, J, N
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[75]))))
	i = l0 * 12
	b = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	if uint32(u) <= uint32(b) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76]))) = b + f
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[78]))
	if l1 == 250 {
		goto e
	}
	n = v
f:
	if uint32(l1) < 196 {
		goto g
	}
	o = n
h:
	if l1 != 0 {
		goto i
	}
	p = -2
j:
	*(*uint8)(unsafe.Add(a, uint32(w+int32(uint32(b)>>4)))) = uint8(p)
	if l1 != 0 {
		l = b
		goto b
	}
	if f == 0 {
		l = b
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, y+b, x, f)
	return b
b:
	return l
d:
	z = m.G0
	d = z - 32
	m.G0 = d
	e = f
c:
	A = *(*int32)(unsafe.Add(a, _consts[86]))
	if A != 0 {
		goto k
	}
	Fn10023(m)
	a = m.M
	goto c
e:
	n = l1
	goto f
g:
	o = l1
	goto h
i:
	p = o
	goto j
l:
	l = h
	goto b
m:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	R = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(R) >> 20)
	L = *(*int32)(unsafe.Add(a, _consts[95]))
	N = Fn9991(m, L, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 32
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76]))) = c + g
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[78]))
	if l1 == 250 {
		goto o
	}
	q = F
p:
	if uint32(l1) < 196 {
		goto q
	}
	r = q
r:
	if l1 != 0 {
		goto s
	}
	s = -2
t:
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(c)>>4)))) = uint8(s)
	if l1 != 0 {
		h = c
		goto a
	}
	if g == 0 {
		h = c
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, I+c, H, g)
	h = c
	goto a
k:
	B = 0
	O = *(*int64)(unsafe.Add(a, _consts[96]))
	P = *(*int64)(unsafe.Add(a, _consts[97]))
	t = O + P
	Q = Fn10050(m)
	a = m.M
	if t < Q {
		goto u
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn10051(m, t)
	a = m.M
u:
	if !(uint32(e) < 8193) {
		C = Fn10052(m, e, l1)
		a = m.M
		h = C
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[74]))))
	D = Fn10048(m, j)
	a = m.M
	if D == 0 {
		goto m
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[75]))))
	k = j * 12
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	if uint32(E) <= uint32(c) {
		e = g
		goto c
	}
	goto n
o:
	q = l1
	goto p
q:
	r = l1
	goto r
s:
	s = r
	goto t
}
func Fn10051(m *base.Module, l0 int64) {
	a := m.M
	var T, p, b, U, c, V, q, W, X, Y, h, r, s, i, d, t int32
	var u, Z, v, aa, e, w, x, ab, ac, ad, f int32
	var y, z, A, ae, af, ag, B, j, C, D, k, E, F, G, ah, ai int64
	var H, I, aj, ak, l, g, al, J, K, n, am, L, N, o, O, P int64
	var an, ao, Q, R, S int64
	_, _, _, _ = W, Z, aa, ab
	T = m.G0
	p = 16
	b = T - p
	m.G0 = b
	U = m.G0
	c = U - p
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[158]))
	q = Fn8693(m, V, 1, c+8)
	a = m.M
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = q
g:
	m.G0 = c + 16
	W = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = 1
	af = *(*int64)(unsafe.Add(a, _consts[102]))
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = base.I32_div_s(X, int32(1000000))
	B = ag*1000 + base.I64_extend_i32_s(Y)
	*(*int64)(unsafe.Add(a, _consts[102])) = B
	j = *(*int64)(unsafe.Add(a, _consts[100]))
	C = j << 3
	D = 1048576
	if uint64(D) < uint64(C) {
		goto h
	}
	k = D
i:
	E = 8388608
	if uint64(k) < uint64(E) {
		goto j
	}
	F = E
k:
	if 8388607 < uint64(j) {
		goto l
	}
	h = base.I32_wrap_i64(F)
m:
	G = B - af
	if 49 < G {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	s = r << 1
	if uint32(h) < uint32(s) {
		d = r
		goto c
	}
	u = s
o:
	*(*int32)(unsafe.Add(a, _consts[98])) = u
a:
	Z = 0
	ah = *(*int64)(unsafe.Add(a, _consts[99]))
	v = base.B2i32(8388607 < uint64(j)) & base.B2i32(ah < 51)
	Fn10032(m, v)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, _consts[103]))
	H = 1
	if H < l0 {
		goto p
	}
	I = H
q:
	aj = base.I64_div_s(ai*100, I)
	*(*int64)(unsafe.Add(a, _consts[99])) = aj
	if v != 1 {
		goto d
	}
	aa = 0
	ak = *(*int64)(unsafe.Add(a, _consts[108]))
	l = *(*int64)(unsafe.Add(a, _consts[100]))
	e = -64
	g = l
r:
	al = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	if 7 < ak-al {
		n = g
		goto s
	}
	J = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	if uint64(J) < uint64(g) {
		goto t
	}
	K = g
u:
	n = K
s:
	w = e + 8
	if w != 0 {
		e = w
		g = n
		goto r
	}
	x = 1
	am = *(*int64)(unsafe.Add(a, _consts[111]))
	L = am + 0
	N = 134217728
	if uint64(N) < uint64(l) {
		goto v
	}
	o = N
w:
	O = 268435456
	if uint64(o) < uint64(O) {
		goto x
	}
	P = O
y:
	if P < L {
		f = x
		goto b
	}
	ab = 0
	an = *(*int64)(unsafe.Add(a, _consts[112]))
	ao = *(*int64)(unsafe.Add(a, _consts[99]))
	Q = n << (uint(base.I64_extend_i32_u(base.B2i32(25 < ao))) % 64)
	R = 268435456
	if uint64(Q) < uint64(R) {
		goto z
	}
	S = R
A:
	if S < an {
		f = x
		goto b
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(ad) < 1073741825 {
		f = ac
		goto b
	}
	f = base.B2i32(67108864 < L)
b:
	if f == 0 {
		goto d
	}
	Fn10032(m, 0)
	a = m.M
d:
	m.G0 = b + 16
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	z = 1000000000
	A = base.I64_div_u_s(y, z)
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	ae = y - A*z
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(ae)
	goto g
h:
	k = C
	goto i
j:
	F = k
	goto k
l:
	h = 33554432
	goto m
e:
	u = int32(uint32(t) >> 1)
	goto o
B:
	if uint32(i) < 1048577 {
		goto a
	}
	t = i
	goto e
c:
	if uint32(d) <= uint32(h) {
		goto a
	}
	if 1048576 < uint32(d) {
		t = d
		goto e
	}
	goto a
n:
	i = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1000 < uint64(G) {
		goto B
	}
	d = i
	goto c
p:
	I = l0
	goto q
t:
	K = J
	goto u
v:
	o = l
	goto w
x:
	P = o
	goto y
z:
	S = Q
	goto A
}
func Fn10052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, d, l, b, n, S, h, T, z, A, B, U, C, f, D, o int32
	var V, p, W, E, i, X, c, q, r, Y, Z, aa, F, j, s, t int32
	var ab, ac, ad, ae, G, af, ag, e, ah, u, H, I, J, ai, aj, ak int32
	var K, L, al, am, N, k, an, v, w, ao, O, x, ap, aq, ar, as int32
	var P, y, at int32
	var g, au, av, aw, Q, ax, ay int64
	_, _, _, _, _, _ = W, X, ab, am, ap, at
	R = m.G0
	d = R - 16
	m.G0 = d
	l = l0 + 8191
	b = int32(uint32(l) >> 13)
	n = Fn10030(m, b)
	a = m.M
	if uint32(b) < 2 {
		h = n
		goto b
	}
	if n != 0 {
		h = n
		goto b
	}
	Fn10029(m)
	a = m.M
	S = Fn10030(m, b)
	a = m.M
	h = S
b:
	g = base.I64_extend_i32_u(b) << 13
	if h != 0 {
		i = h
		goto a
	}
	T = Fn10027(m, g)
	a = m.M
	if T == 0 {
		goto e
	}
	Fn10032(m, 0)
	a = m.M
	z = Fn10030(m, b)
	a = m.M
	if z != 0 {
		i = z
		goto a
	}
e:
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint64(g+base.I64_extend_i32_u(A)) < 1073741825 {
		f = A
		goto f
	}
	Fn10032(m, 0)
	a = m.M
	B = Fn10030(m, b)
	a = m.M
	if B != 0 {
		i = B
		goto a
	}
	U = 0
	C = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741824 < uint64(g+base.I64_extend_i32_u(C)) {
		c = U
		goto g
	}
	f = C
f:
	D = b << 13
	o = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(o) <= uint32(f) {
		p = f
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(f+D) <= uint32(V) {
		p = f
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = o
	p = o
c:
	Fn10022(m, g+base.I64_extend_i32_u(p))
	a = m.M
	W = 0
	E = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = E + D
	i = int32(uint32(E) >> 13)
a:
	X = 0
	au = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, _consts[111])) = au + g
	c = i
g:
	if c == 0 {
		goto h
	}
	q = 0
	av = *(*int64)(unsafe.Add(a, _consts[96]))
	r = l & -8192
	*(*int64)(unsafe.Add(a, _consts[96])) = av + base.I64_extend_i32_u(r)
	Y = *(*int32)(unsafe.Add(a, _consts[92]))
	Z = 2
	*(*uint8)(unsafe.Add(a, uint32(Y+c))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, _consts[93]))
	F = c * 12
	j = aa + F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(q)
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(q)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	if uint32(l) < 16384 {
		goto i
	}
	s = F + 20
	t = 1
j:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[92]))
	ad = 3
	*(*uint8)(unsafe.Add(a, uint32(ac+c+t))) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(ae+s))) = c
	G = t + 1
	if b != G {
		s = s + 12
		t = G
		goto j
	}
i:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[90]))
	e = ag + c<<8&134217472
	aw = *(*int64)(unsafe.Add(a, uint32(e)))
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = aw | Q
	ax = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ax | Q
	ay = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ay & -2
	ah = *(*int32)(unsafe.Add(a, _consts[78]))
	u = c << 13
	if l1 == 250 {
		goto k
	}
	H = af
l:
	if uint32(l1) < 196 {
		goto m
	}
	I = H
n:
	if l1 != 0 {
		goto o
	}
	J = -2
p:
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(u)>>4)))) = uint8(J)
	if l1 != 0 {
		goto d
	}
	if r == 0 {
		goto d
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aj+u, ai, r)
d:
	ak = *(*int32)(unsafe.Add(a, _consts[93]))
	K = ak + c*12
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	if L&1 != 0 {
		goto q
	}
	al = L | 1
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(al)
	am = 35132672
	N = *(*int32)(unsafe.Add(a, _consts[151]))
	k = *(*int32)(unsafe.Add(a, _consts[150]))
	an = *(*int32)(unsafe.Add(a, _consts[157]))
	if k != an {
		O = N
		x = k
		goto r
	}
	if k != 0 {
		goto s
	}
	v = 64
t:
	*(*int32)(unsafe.Add(a, _consts[157])) = v
	w = Fn8674(m, N, v<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[151])) = w
	if w == 0 {
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, _consts[150]))
	O = w
	x = ao
r:
	*(*int32)(unsafe.Add(a, _consts[150])) = x + 1
	*(*int32)(unsafe.Add(a, uint32(O+x<<2))) = c
q:
	m.G0 = d + 16
	return u
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	ar = *(*int32)(unsafe.Add(a, _consts[95]))
	as = m.G0
	P = 16
	y = as - P
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	at = Fn9976(m, ar, 33555084, d)
	a = m.M
	m.G0 = y + P
	base.Wasm_trap_unreachable()
	for {
	}
k:
	H = l1
	goto l
m:
	I = l1
	goto n
o:
	J = I
	goto p
u:
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	v = k << 1
	goto t
}
