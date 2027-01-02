package p192

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p191"
	"unsafe"
)

func Fn410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bc, b, bd, be, bf, f, bg, c, e, bh, bi, bj, G, bk, H, g int32
	var bl, h, y, bm, I, J, K, bn, bo, L, bp, bq, br, N, bs, O int32
	var i, bt, j, z, bu, P, Q, R, bv, bw, S, T, bx, U, k, by int32
	var l, A, bz, V, W, X, bA, Y, n, bB, o, B, bC, Z, aa, ab int32
	var bD, bE, ac, ad, bF, ae, p, bG, q, C, bH, af, ag, ah, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, ai, r, bW, s int32
	var D, bX, aj, ak, al, bY, bZ, d, am, t, b0, u, E, b1, an, ao int32
	var ap, b2, b3, b4, aq, v, b5, w, F, b6, ar, as, at, b7, b8 int32
	var x, b9, ca, au, cb, cc, av, cd, ce, aw, cf, cg, ax, ay, ch, ci int64
	var az, cj, ck, aA, cl, cm, aB, cn, co, aC, cp, cq, aD, cr, cs, aE int64
	var ct, cu, aF, cv, cw, aG, cx, cy, aH, aI, cz, cA, aJ, cB, cC, aK int64
	var aL, cD, cE, cF, cG, cH, cI, cJ, cK, aM, aN, aO, aP, cL, cM, cN int64
	var cO, cP, cQ, aQ, aR, aS, aT, cR, cS, cT, cU, cV, cW, aU, aV, aW int64
	var aX, cX, cY, cZ, c0, c1, c2, aY, aZ, a0, a1, c3, c4, c5, c6, c7 int64
	var c8, a2, a3, a4, a5, c9, da, db, dc, dd, de, df, dg, a6, a7, a8 int64
	var a9, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, ba, bb, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY float64
	var dZ float64
	bc = m.G0
	b = bc - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bd-(b+1296)) < 131073 {
		goto d
	}
	Fn8678(m, b+1296)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
d:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = x
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ca
	Fn10157(m, b+1280, b+976, 368, 3166152)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if f|128 == 195 {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	d = bg
b:
	am = 0
	dW = *(*float64)(unsafe.Add(a, uint32(l1)))
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dl == 7 {
		goto u
	}
	t = am
v:
	if t == 0 {
		u = am
		goto w
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+t)+6)))
	u = b0
w:
	if u == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+u<<2&28)+uint32(_consts[2])))
	if int32(uint32(E)>>16) != u {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d+t)+12))
	an = d + b1
	ao = E & 65535
	ap = ao << 3
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dm
	dX = *(*float64)(unsafe.Add(a, uint32(an+ap+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dX
x:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ds
	Fn10157(m, b+1248, b+128, 368, 3166800)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dw = *(*int64)(unsafe.Add(a, uint32(l1)))
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dv
	Fn9870(m, b+1104, b+112, b+96, b+80)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aq = 0
	dY = *(*float64)(unsafe.Add(a, uint32(l1)))
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dz == 7 {
		goto y
	}
	v = aq
z:
	if v == 0 {
		w = aq
		goto A
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(d+v)+6)))
	w = b5
A:
	if w == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+w<<2&28)+uint32(_consts[3])))
	if int32(uint32(F)>>16) != w {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d+v)+12))
	ar = d + b6
	as = F & 65535
	at = as << 3
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dA
	dZ = *(*float64)(unsafe.Add(a, uint32(ar+at+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dZ
g:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dI
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
c:
	m.G0 = b + 3344
	return
a:
	return
t:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	e = c + base.I32_trunc_sat_f64_u(dJ)
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bh + -3 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	default:
		d = c
		goto b
	}
G:
	ai = 0
	dU = *(*float64)(unsafe.Add(a, uint32(l1)))
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dd == 7 {
		goto H
	}
	r = ai
I:
	if r == 0 {
		s = ai
		goto J
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bW
J:
	if s == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[4])))
	if int32(uint32(D)>>16) != s {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aj = c + bX
	ak = D & 65535
	al = ak << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = de
	dV = *(*float64)(unsafe.Add(a, uint32(aj+al+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dV
K:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a8
	a9 = 4681824414919032832
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a9
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a9
	Fn9876(m, l0, b+912, b+896, b+880, b+864)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto c
i:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a4
	a5 = 4681821116384149504
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a5
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a5
	Fn9876(m, l0, b+688, b+672, b+656, b+640)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
j:
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c8
	Fn9162(m, b+1104, b+704, 245008, 3166512)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto i
k:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a0
	a1 = 4681670483291144192
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a1
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a1
	Fn9876(m, l0, b+576, b+560, b+544, b+528)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto c
l:
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c2
	Fn9162(m, b+1104, b+592, 245008, 3166440)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto k
m:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aW
	aX = 4681806272977174528
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aX
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	Fn9876(m, l0, b+464, b+448, b+432, b+416)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto c
n:
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cW
	Fn9162(m, b+1104, b+480, 245008, 3166368)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto m
o:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aS
	aT = 4681525897512091648
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aT
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	Fn9876(m, l0, b+320, b+304, b+288, b+272)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto c
p:
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cQ
	Fn9162(m, b+1104, b+336, 245008, 3166296)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto o
q:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aO
	aP = 4681442884384194560
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aP
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	Fn9876(m, l0, b+208, b+192, b+176, b+160)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto c
r:
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cK
	Fn9162(m, b+1104, b+224, 245008, 3166224)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto q
E:
	if f != 195 {
		goto L
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ac = bD
M:
	ad = ac & 65535
	if ad == 115 {
		goto N
	}
	if ad != 110 {
		d = c
		goto b
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aE
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cu
	aF = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	bF = Fn10130(m, b+736, b+720)
	a = m.M
	if bF == 0 {
		d = c
		goto b
	}
	ae = 0
	dS = *(*float64)(unsafe.Add(a, uint32(l1)))
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cv == 7 {
		goto O
	}
	p = ae
P:
	if p == 0 {
		q = ae
		goto Q
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bG
Q:
	if q == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[5])))
	if int32(uint32(C)>>16) != q {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	af = c + bH
	ag = C & 65535
	ah = ag << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cw
	dT = *(*float64)(unsafe.Add(a, uint32(af+ah+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dT
	goto i
D:
	if f != 195 {
		goto R
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	S = bv
S:
	T = S & 65535
	if T == 101 {
		goto T
	}
	if T != 109 {
		d = c
		goto b
	}
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aA
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cm
	aB = 4688387949581041664
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	bx = Fn10130(m, b+512, b+496)
	a = m.M
	if bx == 0 {
		d = c
		goto b
	}
	U = 0
	dO = *(*float64)(unsafe.Add(a, uint32(l1)))
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cn == 7 {
		goto U
	}
	k = U
V:
	if k == 0 {
		l = U
		goto W
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = by
W:
	if l == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[6])))
	if int32(uint32(A)>>16) != l {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	V = c + bz
	W = A & 65535
	X = W << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = co
	dP = *(*float64)(unsafe.Add(a, uint32(V+X+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dP
	goto m
s:
	O = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l1)))
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cj == 7 {
		goto X
	}
	i = O
Y:
	if i == 0 {
		j = O
		goto Z
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bt
Z:
	if j == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[7])))
	if int32(uint32(z)>>16) != j {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	P = c + bu
	Q = z & 65535
	R = Q << 3
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ck
	dN = *(*float64)(unsafe.Add(a, uint32(P+R+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dN
	goto o
F:
	if f != 195 {
		goto aa
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	N = bq
ab:
	if N != 98 {
		d = c
		goto b
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ay
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ci
	az = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	bs = Fn10130(m, b+400, b+384)
	a = m.M
	if bs == 0 {
		d = c
		goto b
	}
	goto s
C:
	if f != 195 {
		goto ac
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	L = bn
ad:
	if L != 98 {
		d = c
		goto b
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aw
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cg
	ax = 4688387537264181248
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	bp = Fn10130(m, b+368, b+352)
	a = m.M
	if bp == 0 {
		d = c
		goto b
	}
	goto s
B:
	if f != 195 {
		goto ae
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	G = bi
af:
	if G != 97 {
		d = c
		goto b
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = au
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cc
	av = 4683856037529255936
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	bk = Fn10130(m, b+256, b+240)
	a = m.M
	if bk == 0 {
		d = c
		goto b
	}
	H = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cd == 7 {
		goto ag
	}
	g = H
ah:
	if g == 0 {
		h = H
		goto ai
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bl
ai:
	if h == 0 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[8])))
	if int32(uint32(y)>>16) != h {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	I = c + bm
	J = y & 65535
	K = J << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ce
	dL = *(*float64)(unsafe.Add(a, uint32(I+K+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dL
	goto q
ae:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	G = bj
	goto af
ag:
	g = base.I32_trunc_sat_f64_u(dK)
	goto ah
ac:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	L = bo
	goto ad
aa:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	N = br
	goto ab
X:
	i = base.I32_trunc_sat_f64_u(dM)
	goto Y
R:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	S = bw
	goto S
T:
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aC
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cq
	aD = 4688387674703134720
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aC
	bA = Fn10130(m, b+624, b+608)
	a = m.M
	if bA == 0 {
		d = c
		goto b
	}
	Y = 0
	dQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cr == 7 {
		goto aj
	}
	n = Y
ak:
	if n == 0 {
		o = Y
		goto al
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bB
al:
	if o == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[9])))
	if int32(uint32(B)>>16) != o {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Z = c + bC
	aa = B & 65535
	ab = aa << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cs
	dR = *(*float64)(unsafe.Add(a, uint32(Z+ab+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dR
	goto k
U:
	k = base.I32_trunc_sat_f64_u(dO)
	goto V
aj:
	n = base.I32_trunc_sat_f64_u(dQ)
	goto ak
L:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ac = bE
	goto M
N:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aG
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cy
	aH = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aG
	bI = Fn10130(m, b+960, b+944)
	a = m.M
	if bI != 0 {
		goto G
	}
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aI
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cA
	aJ = 4681375814174900224
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aI
	bJ = Fn10130(m, b+848, b+832)
	a = m.M
	if bJ == 0 {
		d = c
		goto b
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cC
	Fn10155(m, b+1264, b+816, 245008, 3166656, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aK
	aL = 4681826064186474496
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aL
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aL
	Fn9876(m, l0, b+800, b+784, b+768, b+752)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto c
O:
	p = base.I32_trunc_sat_f64_u(dS)
	goto P
H:
	r = base.I32_trunc_sat_f64_u(dU)
	goto I
h:
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dg
	Fn9162(m, b+1104, b+928, 245008, 3166584)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto K
u:
	t = base.I32_trunc_sat_f64_u(dW)
	goto v
e:
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = do
	Fn9162(m, b+1104, b+144, 278120, 3166728)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto x
y:
	v = base.I32_trunc_sat_f64_u(dY)
	goto z
f:
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dC
	Fn9162(m, b+1104, b+64, 278968, 3166872)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var a2, b, a3, a4, S, T, x, d, a5, U, a6, a7, e, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var f, V, W, y, X, Y, z, Z, aa, q, ab, ac, ad, ae, bm, bn int64
	var bo, bp, A, bq, br, af, bs, bt, bu, bv, bw, ag, bx, ah, ai, by int64
	var B, bz, r, aj, ak, al, bA, C, g, am, an, ao, bB, D, ap, aq int64
	var ar, bC, E, bD, bE, bF, bG, bH, bI, bJ, bK, bL, F, bM, s, as int64
	var at, au, bN, G, av, aw, ax, bO, H, ay, az, aA, bP, I, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, J, bZ, t, aB, aC, aD, b0, K, aE int64
	var aF, aG, b1, L, aH, aI, aJ, b2, N, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, O, cc, u, aK, aL, aM, cd, P, aN, aO, aP, ce, Q, aQ int64
	var aR, aS, cf, R, cg, ch, ci, cj, ck, cl, cm, cn, co, aT, aU, v int64
	var aV, aW, cp, cq, cr, cs, ct, cu, cv, cw, cx, aX, aY, w, aZ, a0 int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, a1, cL, h, i, cM, cN, cO, cP, cQ, j, c, cR, k, l, cS float64
	var n, o, cT, p, cU, cV float64
	a2 = m.G0
	b = a2 - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a3-(b+1024)) < 131073 {
		goto n
	}
	Fn8678(m, b+1024)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
n:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(V) != 0 {
		y = V
		goto A
	}
	W = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	y = W
A:
	X = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(X) != 0 {
		z = X
		goto B
	}
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	z = Y
B:
	Z = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.I32_wrap_i64(Z) != 0 {
		q = Z
		goto C
	}
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	q = aa
C:
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if ab != 0 {
		ad = ab
		goto D
	}
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	ad = ac
D:
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l9)+8)))
	if ae == 0 {
		goto E
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l9)))
	S = base.I32_wrap_i64(ae)
	a1 = cK
F:
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bp
	cL = *(*float64)(unsafe.Add(a, uint32(l8)))
	h = *(*float64)(unsafe.Add(a, uint32(l7)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = 7
	Fn9120(m, b+960, T)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*float64)(unsafe.Add(a, uint32(b)+960))
	d = x + base.I32_trunc_sat_f64_u(cM)
	cN = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cN
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	a5 = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a5)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681439036093497344
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(A)
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bq)
	cO = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cO
	br = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = h
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = a1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(T)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = cL
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if U != 0 {
		goto G
	}
	a6 = Fn10115(m, 179680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(a6)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = af
	bs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bu
	Fn9394(m, b+912, b+544, 2165784, b+528)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
H:
	e = x + l1
	cP = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cP
	bv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bw
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ag
	bx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bx
	Fn10157(m, b+976, b+512, 97536, 2767056)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ai
	by = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = by
	cQ = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	Fn10157(m, b+912, b+496, 130592, 2767128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = B
	bz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bz
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	j = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aj = B + -1
	if 3 < uint64(aj) {
		goto b
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto I
	}
	ak = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ak) {
		goto J
	}
	al = ak
K:
	C = al
o:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	c = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	g = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	am = g + -1
	if 3 < uint64(am) {
		goto c
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto L
	}
	an = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(an) {
		goto M
	}
	ao = an
N:
	D = ao
p:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = -536561674224096
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = D
	ap = A + -1
	if 3 < uint64(ap) {
		goto d
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto O
	}
	aq = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aq) {
		goto P
	}
	ar = aq
Q:
	E = ar
q:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = E
	bD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bI
	Fn9895(m, b+912, b+480, b+464, b+448, 5, b+840)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bJ
	cR = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cR
	bK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bL
	Fn10157(m, b+912, b+432, 3152, 2767200)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = F
	bM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bM
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = s
	k = *(*float64)(unsafe.Add(a, uint32(b)+976))
	as = F + -1
	if 3 < uint64(as) {
		goto e
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto R
	}
	at = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(at) {
		goto S
	}
	au = at
T:
	G = au
r:
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = G
	av = g + -1
	if 3 < uint64(av) {
		goto f
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto U
	}
	aw = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aw) {
		goto V
	}
	ax = aw
W:
	H = ax
s:
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ay = y + -1
	if 3 < uint64(ay) {
		goto g
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto X
	}
	az = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(az) {
		goto Y
	}
	aA = az
Z:
	I = aA
t:
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = I
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	Fn9895(m, b+912, b+416, b+400, b+384, 5, b+768)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bW
	cS = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cS
	bX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	Fn10157(m, b+912, b+368, 127912, 2767272)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bZ
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	n = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aB = J + -1
	if 3 < uint64(aB) {
		goto h
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aa
	}
	aC = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aC) {
		goto ab
	}
	aD = aC
ac:
	K = aD
u:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	aE = g + -1
	if 3 < uint64(aE) {
		goto i
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ad
	}
	aF = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aF) {
		goto ae
	}
	aG = aF
af:
	L = aG
v:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = L
	o = *(*float64)(unsafe.Add(a, uint32(l6)))
	aH = z + -1
	if 3 < uint64(aH) {
		goto j
	}
	switch base.I32_wrap_i64(aH) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ag
	}
	aI = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(aI) {
		goto ah
	}
	aJ = aI
ai:
	N = aJ
w:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = N
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b8
	Fn9895(m, b+912, b+352, b+336, b+320, 5, b+696)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b9
	cT = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cT
	ca = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cb
	Fn10157(m, b+912, b+304, 136208, 2767344)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = O
	cc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cc
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = u
	p = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aK = O + -1
	if 3 < uint64(aK) {
		goto k
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aj
	}
	aL = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aL) {
		goto ak
	}
	aM = aL
al:
	P = aM
x:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = P
	aN = g + -1
	if 3 < uint64(aN) {
		goto l
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto am
	}
	aO = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aO) {
		goto an
	}
	aP = aO
ao:
	Q = aP
y:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = -536561674218480
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	aQ = q + -1
	if 3 < uint64(aQ) {
		goto m
	}
	switch base.I32_wrap_i64(aQ) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto ap
	}
	aR = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aR) {
		goto aq
	}
	aS = aR
ar:
	R = aS
z:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	cg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	Fn9895(m, b+912, b+288, b+272, b+256, 5, b+624)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cm
	cU = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cU
	cn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = co
	Fn10157(m, b+912, b+240, 130528, 2767416)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aU
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = v
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aV
	aW = 4683706229069971456
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	cp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	ct = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	Fn9924(m, b+912, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cv
	cV = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cV
	cw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	Fn10157(m, b+912, b+128, 124360, 2767488)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aY
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	a0 = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	cy = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	cC = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cD
	Fn9924(m, b+912, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bl == 0 {
		goto as
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cH
	Fn10004(m, l0, b+16, b)
	a = m.M
at:
	m.G0 = b + 3072
	return
a:
	return
E:
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l9))) = 0
	S = 2
	a1 = float64(0)
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(U)
	goto H
b:
	C = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
I:
	if base.F64_ge(j, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
au:
	bA = Fn9997(m, j)
	a = m.M
	C = bA
	goto o
J:
	al = 9221120237041090560
	goto K
c:
	D = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
L:
	if base.F64_ge(c, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
av:
	bB = Fn9997(m, c)
	a = m.M
	D = bB
	goto p
M:
	ao = 9221120237041090560
	goto N
d:
	E = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto q
O:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
aw:
	bC = Fn9997(m, i)
	a = m.M
	E = bC
	goto q
P:
	ar = 9221120237041090560
	goto Q
e:
	G = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto r
R:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ax:
	bN = Fn9997(m, k)
	a = m.M
	G = bN
	goto r
S:
	au = 9221120237041090560
	goto T
f:
	H = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
U:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ay:
	bO = Fn9997(m, c)
	a = m.M
	H = bO
	goto s
V:
	ax = 9221120237041090560
	goto W
g:
	I = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto t
X:
	if base.F64_ge(l, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
az:
	bP = Fn9997(m, l)
	a = m.M
	I = bP
	goto t
Y:
	aA = 9221120237041090560
	goto Z
h:
	K = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto u
aa:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
aA:
	b0 = Fn9997(m, n)
	a = m.M
	K = b0
	goto u
ab:
	aD = 9221120237041090560
	goto ac
i:
	L = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
ad:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
aB:
	b1 = Fn9997(m, c)
	a = m.M
	L = b1
	goto v
ae:
	aG = 9221120237041090560
	goto af
j:
	N = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto w
ag:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto j
	}
aC:
	b2 = Fn9997(m, o)
	a = m.M
	N = b2
	goto w
ah:
	aJ = 9221120237041090560
	goto ai
k:
	P = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
aj:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aD:
	cd = Fn9997(m, p)
	a = m.M
	P = cd
	goto x
ak:
	aM = 9221120237041090560
	goto al
l:
	Q = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
am:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aE
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aE:
	ce = Fn9997(m, c)
	a = m.M
	Q = ce
	goto y
an:
	aP = 9221120237041090560
	goto ao
m:
	R = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto z
ap:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aF
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto m
	}
aF:
	cf = Fn9997(m, h)
	a = m.M
	R = cf
	goto z
aq:
	aS = 9221120237041090560
	goto ar
as:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
	goto at
}
func Fn1799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, aE, aF, d, o, g, h, aG, p, aH, aI, aJ, aK, c, aL int32
	var q, aM, r, s, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, e, t, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by int32
	var f, u, bz, bA, bB, v, w, bC, bD, bE, bF, x, bG, i, bH, bI int64
	var bJ, bK, y, j, bL, z, A, k, bM, l, bN, bO, bP, B, bQ, bR int64
	var n, bS, bT, bU, C, bV, bW, D, bX, bY, E, bZ, b0, F, b1, b2 int64
	var G, b3, b4, H, b5, b6, I, b7, b8, J, b9, ca, K, cb, cc, L int64
	var N, cd, O, P, Q, R, ce, cf, S, T, U, cg, ch, ci, V, W int64
	var X, cj, ck, cl, Y, Z, aa, cm, cn, co, ab, ac, ad, cp, cq, cr int64
	var ae, af, ag, cs, ct, cu, ah, ai, aj, cv, cw, cx, ak, al, am, cy int64
	var cz, cA, an, ao, ap, cB, cC, cD, aq, ar, as, cE, cF, cG, at, au int64
	var av, cH, cI, cJ, aw, ax, ay, cK, cL, cM, az, aA, aB, cN, cO, cP int64
	var cQ, cR, cS, cT, aC int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 float64
	var da float64
	aD = m.G0
	b = aD - 3664
	m.G0 = b
	if 33030144 <= uint32(b+1616) {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aE-(b+1616)) < 131073 {
		goto b
	}
	Fn8678(m, b+1616)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f
	d = Fn10114(m, l1, 13)
	a = m.M
	o = 2
	Fn9120(m, b+1584, o)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	h = g + base.I32_trunc_sat_f64_u(cU)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aG)
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if p != 0 {
		goto d
	}
	aH = Fn10115(m, 469728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(aH)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = u
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bB
	Fn9394(m, b+1600, b+1024, 2288256, b+1008)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
e:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = v
	w = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = w
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = v
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bF
	Fn9304(m, b+1600, b+992, b+976, b+960)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = x
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bG
	if base.I32_wrap_i64(x) == 0 {
		goto f
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = i
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	Fn9166(m, b+1488, b+944, 6328, b+928, 4240680, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bK
	c = g + d
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	q = g + aL
	y = int64(*(*uint8)(unsafe.Add(a, uint32(q)+2688)))
	cV = *(*float64)(unsafe.Add(a, uint32(q)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = y
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bL
	Fn9881(m, b+1488, b+912, b+896)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	z = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = cW
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(r)
	s = g + r
	A = int64(*(*uint8)(unsafe.Add(a, uint32(s)+576)))
	cX = *(*float64)(unsafe.Add(a, uint32(s)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = cX
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bM
	Fn9881(m, b+1568, b+880, b+864)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = l
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bN
	if l == 0 {
		goto c
	}
	if l != 7 {
		goto h
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.I32_trunc_sat_f64_u(cY) == 0 {
		goto c
	}
h:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bP
	Fn10157(m, b+1600, b+848, 179528, 4240752)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	B = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = cZ
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bR
	Fn10157(m, b+1488, b+832, 216848, 4240824)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = n
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bS
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = c0
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bU
	Fn10157(m, b+1488, b+816, 182800, 4240896)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	C = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = c1
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bW
	Fn10157(m, b+1488, b+800, 183536, 4240968)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	D = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = c2
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	Fn10157(m, b+1488, b+784, 183736, 4241040)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	E = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = c3
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b0
	Fn10157(m, b+1488, b+768, 183808, 4241112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	F = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = c4
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b2
	Fn10157(m, b+1488, b+752, 183936, 4241184)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	G = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = c5
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b4
	Fn10157(m, b+1488, b+736, 184000, 4241256)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	H = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = c6
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b6
	Fn10157(m, b+1488, b+720, 185856, 4241328)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	I = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = c7
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b8
	Fn10157(m, b+1488, b+704, 188632, 4241400)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	J = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = c8
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto r
	}
	Fn10056(m, d)
	a = m.M
r:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ca
	Fn10157(m, b+1488, b+688, 195976, 4241472)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	K = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = c9
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cc
	Fn10157(m, b+1488, b+672, 196040, 4241544)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	L = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = da
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	a0 = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	t = e + 3863
	a1 = Fn10113(m, t, a0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(a1)
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cd
	Fn10157(m, b+1488, b+656, 376, 4242048)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = P
	Q = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	Fn9136(m, b+1488, b+640, b+624, b+608, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn10113(m, e+3864, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(a4)
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = S
	T = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = T
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ci
	Fn9430(m, b+1488, b+592, b+576, b+560)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn10113(m, e+3865, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(a6)
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = V
	W = 4683249381988630528
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = W
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cl
	Fn9430(m, b+1488, b+544, b+528, b+512)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn10113(m, e+3866, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(a8)
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Y
	Z = 4681372515640016896
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = Z
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = co
	Fn9430(m, b+1488, b+496, b+480, b+464)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn10113(m, e+3867, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(ba)
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ab
	ac = 4684929710633779200
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	Fn9430(m, b+1488, b+448, b+432, b+416)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn10113(m, e+3868, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(bc)
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ae
	af = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = af
	ag = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cu
	Fn9430(m, b+1488, b+400, b+384, b+368)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn10113(m, e+3869, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(be)
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ah
	ai = 4691816089397493760
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ai
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cx
	Fn9430(m, b+1488, b+352, b+336, b+320)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn10113(m, e+3870, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(bg)
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ak
	al = 4683242235163049984
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = al
	am = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cA
	Fn9430(m, b+1488, b+304, b+288, b+272)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn10113(m, e+3871, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(bi)
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = an
	ao = 4691816364275400704
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ao
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cD
	Fn9430(m, b+1488, b+256, b+240, b+224)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn10113(m, e+3872, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(bk)
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aq
	ar = 4691817051470168064
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ar
	as = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cG
	Fn9430(m, b+1488, b+208, b+192, b+176)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn10113(m, e+3873, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(bm)
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = at
	au = 4691816776592261120
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = au
	av = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	Fn9430(m, b+1488, b+160, b+144, b+128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn10113(m, e+3874, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(bo)
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aw
	ax = 4688679320162402304
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ax
	ay = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	Fn9430(m, b+1488, b+112, b+96, b+80)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn10113(m, e+3875, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(bq)
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = az
	aA = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aA
	aB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	Fn9430(m, b+1488, b+64, b+48, b+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if bs == 6 {
		goto u
	}
	bt = Fn10113(m, t, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(bt)
u:
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu == 0 {
		goto v
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b))) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cT
	Fn9166(m, b+1488, b+16, 6328, b, 4247808, 1)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		aC = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
		*(*int64)(unsafe.Add(a, uint32(l0))) = aC
		m.G0 = b + 3664
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(p)
	goto e
v:
	Fn10017(m, 42, 96824)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var as, a, at, au, k, av, t, aw, ax, ay, az, aA, aB, u, aC, e int32
	var d, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, v, w, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, x, a2, a3, a4 int32
	var a5, y, a6, a7, a8, a9, z, ba, bb, bc, bd int32
	var c, A, be, bf, bg, bh, bi, l, B, g, C, D, bj, bk, E, F int64
	var bl, bm, bn, bo, bp, bq, G, H, br, bs, bt, bu, bv, bw, I, J int64
	var bx, by, K, L, bz, bA, N, bB, bC, O, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, P, bN, bO, Q, R, bP, bQ, bR, bS, n, bT, bU int64
	var bV, bW, bX, bY, h, bZ, b0, b1, b2, b3, b4, i, b5, o, b6, b7 int64
	var S, T, b8, U, V, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int64
	var p, ck, cl, cm, cn, co, cp, W, X, j, cq, cr, cs, ct, q, cu int64
	var cv, cw, cx, cy, cz, cA, cB, Y, Z, cC, cD, aa, cE, ab, ac, cF int64
	var cG, ad, cH, ae, af, cI, ag, cJ, cK, ah, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, ai, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg int64
	var dh, f, di, aj, ak, al, am, dj, r, dk, s, dl, dm, an, ao, dn float64
	var ap, do, dp, dq, aq, ar, dr, ds float64
	as = m.G0
	a = as - 3488
	m.G0 = a
	if 33030144 <= uint32(a+1440) {
		goto f
	}
	at = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(at-(a+1440)) < 131073 {
		goto f
	}
	Fn8678(m, a+1440)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
f:
	c = 0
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
	A = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = A
	be = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	k = base.I32_wrap_i64(A)
	if uint32(k+-80) < 12 {
		g = c
		goto b
	}
	if k == 72 {
		g = 0
		goto b
	}
	if k == 195 {
		g = 0
		goto b
	}
	bf = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bg
	Fn9115(m, a+1408, a+992)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bi
	Fn10116(m, a+976)
	b = m.M
	dh = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	t = base.I32_trunc_sat_f64_u(dh)
	l = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	B = l & 4294967295
	if B != 0 {
		goto g
	}
	if t != 0 {
		goto g
	}
	g = l
b:
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = C
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = D
	bj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = C
	Fn9878(m, a+1376, a+912, a+896)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = E
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = F
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bo
	Fn9878(m, a+1344, a+880, a+864)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bq
	G = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = G
	H = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = H
	br = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bs
	Fn9878(m, a+1104, a+848, a+832)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bu
	u = 0
	N = g
q:
	if N != 0 {
		goto r
	}
	if u == 0 {
		goto s
	}
r:
	Fn10117(m)
	b = m.M
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bC
	Fn9116(m, a+1104, a+816)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
s:
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 37
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = f
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	O = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = O
	di = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = di
	if O != 9 {
		goto t
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bE
	Fn8799(m, a+1264, a+784)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
u:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bM
	Fn9900(m, a+1312, a+768, a+752)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(b, uint32(a)+1320))
	if aG == 0 {
		goto v
	}
	P = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = P
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bO
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = P
	Fn9166(m, a+1296, a+736, 431200, a+720, 4263360, 1)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	if 1 < uint64(R+-1) {
		goto w
	}
	aj = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto h
	}
i:
	S = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = S
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = f
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	w = e + v
	T = int64(*(*uint8)(unsafe.Add(b, uint32(w)+32)))
	dl = *(*float64)(unsafe.Add(b, uint32(w)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = S
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_convert_i32_u(v)
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = T
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = b8
	Fn10157(m, a+1248, a+576, 128816, 4263576)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = U
	Fn10157(m, a+1104, a+560, 183536, 4263648)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = b9
	dm = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = dm
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cb
	Fn10157(m, a+1184, a+544, 368, 4263720)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ch
	Fn9870(m, a+1216, a+528, a+512, a+496)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cj
	Fn10157(m, a+1104, a+480, 446648, 4263792)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = p
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ck
	if 1 < uint64(p+-1) {
		goto x
	}
	an = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto j
	}
c:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cz
	aW = Fn10129(m, a+368, 6328, 7)
	b = m.M
	if aW == 0 {
		goto k
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cB
	Fn10157(m, a+1104, a+352, 471824, 4263936)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = Y
	aY = Fn10129(m, a+336, 471840, 12)
	b = m.M
	if aY == 0 {
		goto k
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cD
l:
	m.G0 = a + 3488
	return
a:
	return
g:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bw
	Fn9207(m, a+1104, a+960)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = I
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = by
	Fn9207(m, a+1104, a+944)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = K
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bA
	Fn9207(m, a+1328, a+928)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	u = base.B2i32(B == 0) | base.B2i32(t != 0)
	N = l
	goto q
t:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bG
	Fn10157(m, a+1104, a+800, 46288, 4263288)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bI
	goto u
v:
	Fn10017(m, 42, 96824)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bS
	Fn10157(m, a+1104, a+688, 446648, 4263432)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = n
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bT
	if 1 < uint64(n+-1) {
		goto y
	}
	al = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto m
	}
d:
	b6 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b7
	goto l
w:
	if R == 0 {
		goto i
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bQ
	aI = Fn10003(m, a+704)
	b = m.M
	if aI == 0 {
		goto i
	}
	goto h
m:
	bW = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bW
	dj = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = dj
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bY
	Fn10157(m, a+1232, a+656, 446648, 4263504)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = h
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	b2 = *(*int64)(unsafe.Add(b, uint32(l4)))
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b1
	Fn9876(m, a+1104, a+640, a+624, a+608, a+592)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if i == 0 {
		goto z
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if i != 7 {
		o = i
		s = r
		goto n
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		o = i
		s = r
		goto n
	}
z:
	b5 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	dk = *(*float64)(unsafe.Add(b, uint32(l4)))
	o = b5
	s = dk
n:
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = o
	*(*float64)(unsafe.Add(b, uint32(l4))) = s
	goto d
y:
	if n == 0 {
		goto d
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bV
	aK = Fn10003(m, a+672)
	b = m.M
	if aK == 0 {
		goto d
	}
	goto m
j:
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = f
	cn = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	dn = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cp
	Fn10157(m, a+1104, a+448, 446648, 4263864)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = X
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = j
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = W
	Fn9876(m, a+1104, a+432, a+416, a+400, a+384)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if q == 0 {
		goto o
	}
	ap = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if q != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto o
	}
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = ap
B:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cx
	goto c
x:
	if p == 0 {
		goto c
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cm
	aT = Fn10003(m, a+464)
	b = m.M
	if aT == 0 {
		goto c
	}
	goto j
o:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cv
	goto B
k:
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 37
	do = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = do
	aa = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aa
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cE
	Fn10157(m, a+1104, a+320, 471856, 4264008)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ab
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cG
	Fn9886(m, a+1168, a+304, a+288)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = f
	a1 = *(*int32)(unsafe.Add(b, uint32(d)))
	x = e + a1
	ad = int64(*(*uint8)(unsafe.Add(b, uint32(x)+32)))
	dp = *(*float64)(unsafe.Add(b, uint32(x)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ad
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cH
	Fn10157(m, a+1104, a+272, 128816, 4264080)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ae
	Fn10157(m, a+1104, a+256, 185856, 4264152)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cI
	dq = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = dq
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if 1 < uint64(ag+-1) {
		goto C
	}
	aq = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto e
	}
p:
	a9 = *(*int32)(unsafe.Add(b, uint32(d)))
	z = e + a9
	ds = *(*float64)(unsafe.Add(b, uint32(z)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = ds
	ai = int64(*(*uint8)(unsafe.Add(b, uint32(z)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ai
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cW
	Fn10157(m, a+1136, a+144, 128816, 4264368)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cY
	Fn10157(m, a+1120, a+128, 183536, 4264440)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c4
	Fn9870(m, a+1104, a+112, a+96, a+80)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c6
D:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a))) = dg
	Fn9933(m, l0, a+64, a+48, a+32, a+16, a)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto l
e:
	a5 = *(*int32)(unsafe.Add(b, uint32(d)))
	y = e + a5
	dr = *(*float64)(unsafe.Add(b, uint32(y)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = dr
	ah = int64(*(*uint8)(unsafe.Add(b, uint32(y)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ah
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cL
	Fn10157(m, a+1136, a+224, 128816, 4264224)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cN
	Fn10157(m, a+1120, a+208, 188632, 4264296)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cT
	Fn9870(m, a+1104, a+192, a+176, a+160)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cV
	goto D
C:
	if ag == 0 {
		goto p
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cK
	a4 = Fn10003(m, a+240)
	b = m.M
	if a4 == 0 {
		goto p
	}
	goto e
	goto e
}
func Fn2745(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aC, a, aD, aE, f, e, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, s, aV, aW, aX, t, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, u, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, g, h, v, w, bn int32
	var c, x, bo, i, bp, bq, br, bs, y, bt, bu, z, bv, A, B, j int64
	var bw, bx, C, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, D, E, o, F, G, bR, H, I, k, bS int64
	var bT, J, bU, bV, bW, bX, p, K, L, N, O, bY, bZ, b0, b1, l int64
	var b2, b3, b4, b5, b6, b7, b8, b9, P, ca, cb, Q, R, S, T, cc int64
	var cd, ce, cf, U, V, W, X, cg, ch, ci, cj, n, ck, cl, cm, cn int64
	var co, cp, Y, Z, q, r, aa, ab, cq, cr, ac, cs, ct, ad, cu, cv int64
	var cw, cx, ae, cy, cz, af, ag, ah, ai, cA, cB, cC, cD, cE, cF, aj int64
	var ak, al, am, an, ao, cG, cH, cI, cJ, ap, aq, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, d, ar, c0, c1, c2 int64
	var c3, as, at, c4, au, av, c5, c6, aw, ax, c7, ay, az, c8, aA, aB float64
	var c9 float64
	aC = m.G0
	a = aC - 3680
	m.G0 = a
	if 33030144 <= uint32(a+1632) {
		goto e
	}
	aD = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aD-(a+1632)) < 131073 {
		goto e
	}
	Fn8678(m, a+1632)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	e = f + l1
	x = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	c3 = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = x
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bo
	Fn10157(m, a+1600, a+1040, 105888, 2934456)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = i
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bs
	Fn9870(m, a+1424, a+1024, a+1008, a+992)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	if 1 < uint64(y+-1) {
		goto s
	}
	as = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto f
	}
g:
	c4 = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = c4
	z = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = z
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bv
	Fn10157(m, a+1392, a+960, 106912, 2934528)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = B
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = A
	bw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bx
	Fn9870(m, a+1376, a+944, a+928, a+912)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	if 1 < uint64(C+-1) {
		goto t
	}
	au = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto h
	}
i:
	c6 = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = c6
	G = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = G
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bR
	Fn10157(m, a+1392, a+800, 110752, 2934744)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = I
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = H
	bS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bT
	Fn9870(m, a+1264, a+784, a+768, a+752)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if 1 < uint64(J+-1) {
		goto u
	}
	aw = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto j
	}
k:
	cS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cT
	Fn10157(m, a+1392, a+96, 3152, 2935176)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(b, uint32(a)+1400))
	if bk != 0 {
		goto v
	}
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	if base.I32_trunc_sat_f64_u(c9) == 0 {
		goto w
	}
v:
	cU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cV
	Fn10157(m, a+1392, a+80, 3152, 2935248)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = cX
	bm = int32(*(*uint8)(unsafe.Add(b, _consts[13])))
	g = Fn10049(m, bm, 72)
	b = m.M
	h = f + g
	*(*int64)(unsafe.Add(b, uint32(h)+8)) = 2
	v = 16
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = g + v
	w = 0
	*(*int32)(unsafe.Add(b, uint32(h))) = w
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cZ
	Fn10109(m, g, w, a+64)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(h))) = 1
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = d
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a))) = c2
	Fn9185(m, l0, a+48, a+32, a+v, a)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
b:
	m.G0 = a + 3680
	return
a:
	return
f:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4648066659167240192
	goto b
s:
	if y == 0 {
		goto g
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bu
	aH = Fn10003(m, a+976)
	b = m.M
	if aH == 0 {
		goto g
	}
	goto f
h:
	bA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bB
	Fn10157(m, a+1584, a+880, 137896, 2934600)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if bC&4294967167 != 67 {
		goto x
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = bE
y:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	c5 = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	aN = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aN != 9 {
		goto z
	}
	bI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bJ
	Fn8798(m, a+1568, a+832)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
A:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if bM&4294967167 != 67 {
		goto B
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = bO
C:
	D = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = E
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = o
	F = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bH
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = 0
	Fn10143(m, l0, 5, a+1280)
	b = m.M
	goto b
t:
	if C == 0 {
		goto i
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bz
	aK = Fn10003(m, a+896)
	b = m.M
	if aK == 0 {
		goto i
	}
	goto h
x:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bG
	Fn9072(m, a+1392, a+864)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto y
z:
	bK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bL
	Fn10157(m, a+1568, a+848, 46304, 2934672)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto A
B:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bQ
	Fn9072(m, a+1392, a+816)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto C
j:
	bW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bX
	Fn10157(m, a+1584, a+720, 151544, 2934816)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if p == 0 {
		goto l
	}
	c7 = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	s = base.I32_trunc_sat_f64_u(c7)
	if p != 7 {
		goto D
	}
	if s == 0 {
		goto l
	}
D:
	aV = 0
	aW = *(*int32)(unsafe.Add(b, _consts[12]))
	aX = Fn10113(m, aW+1165, aV)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(aX)
	t = base.I32_wrap_i64(p)
	if t == 81 {
		goto E
	}
	if t != 72 {
		goto F
	}
	aY = *(*int32)(unsafe.Add(b, uint32(f+s)+12))
	if aY == 0 {
		goto G
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = K
	Fn10157(m, a+1504, a+560, 97256, 2935032)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = N
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = b1
	Fn9870(m, a+1536, a+544, a+528, a+512)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
H:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = b7
m:
	u = *(*int32)(unsafe.Add(b, uint32(a)+1560))
	if u == 81 {
		goto I
	}
	if u != 72 {
		goto J
	}
	c8 = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	a9 = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(c8))+12))
	if a9 == 0 {
		goto K
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = Y
	Fn10157(m, a+1392, a+256, 97264, 2935104)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = r
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aa
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = q
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cr
	Fn9870(m, a+1520, a+240, a+224, a+208)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
L:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cv
n:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cR
	goto b
u:
	if J == 0 {
		goto k
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bV
	aT = Fn10003(m, a+736)
	b = m.M
	if aT == 0 {
		goto k
	}
	goto j
o:
	co = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cp
	goto m
c:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = n
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = n
	Fn9106(m, a+1488, a+608, a+592, a+576)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto o
l:
	Fn10017(m, 42, 97192)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	U = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = U
	Fn10157(m, a+1472, a+448, 97256, 6194544)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = W
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cj
	Fn9870(m, a+1552, a+432, a+416, a+400)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto m
E:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = b9
	Fn8778(m, a+1216, a+704)
	b = m.M
	P = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	if 1 < uint64(P+-1) {
		goto M
	}
	ay = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto p
	}
	goto c
G:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = l
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = l
	Fn8733(m, a+1536, a+496, a+480, a+464)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto H
p:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Q
	Fn10157(m, a+1456, a+672, 97256, 6194472)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = S
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cf
	Fn9870(m, a+1488, a+656, a+640, a+624)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto o
M:
	if P == 0 {
		goto c
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cb
	a2 = Fn10003(m, a+688)
	b = m.M
	if a2 == 0 {
		goto c
	}
	goto p
q:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cP
	goto n
d:
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aq
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aq
	Fn9179(m, a+1392, a+288, a+272)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cN
	goto q
J:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aj
	Fn10157(m, a+1392, a+160, 97264, 6194688)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = am
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = al
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cH
	Fn9870(m, a+1392, a+144, a+128, a+112)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cJ
	goto n
I:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cx
	Fn8778(m, a+1152, a+384)
	b = m.M
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if 1 < uint64(ae+-1) {
		goto N
	}
	aA = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto r
	}
	goto d
K:
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ac
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ct
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ac
	Fn9192(m, a+1520, a+192, a+176)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto L
r:
	af = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = af
	Fn10157(m, a+1440, a+352, 97264, 6194616)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ah = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ai
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cD
	Fn9870(m, a+1392, a+336, a+320, a+304)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cF
	goto q
N:
	if ae == 0 {
		goto d
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cz
	bd = Fn10003(m, a+368)
	b = m.M
	if bd == 0 {
		goto d
	}
	goto r
w:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
}
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, b, aC, aD, aE, e, c, y, aF, aG, aH, aI, aJ, aK, z, aL int32
	var aM, aN, t, A, f, B, C, D, aO, aP, aQ, aR, E, aS, aT, u int32
	var F, g, G, H, I, aU, aV, aW, o, p, J, aX, aY, aZ, a0, a1 int32
	var a2, v, K, h, L, N, O, a3, a4, a5, P, a6, a7, a8, a9, ba int32
	var bb, bc, Q, i, R, S, bd, be, bf, bg, bh, T, j, U, V, bi int32
	var bj, bk, q, r, W, X, bl, bm, bn, bo, Y, k, Z, aa, bp, bq int32
	var br int32
	var d, bs, bt, l, bu, bv, bw, bx, by, bz, bA, bB, bC, ab, ac, bD int64
	var ad, bE, bF, ae, bG, bH, bI, bJ, bK, bL, bM, bN, bO, af, bP, w int64
	var bQ, bR, ag, bS, bT, bU, bV, bW, ah, bX, bY, bZ, b0, b1, ai, b2 int64
	var aj, b3, b4, ak, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, al, ck, cl, cm, cn, am, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, an, cx, cy, cz, cA, cB, ao, cC, cD, cE, cF, cG, cH, cI int64
	var ap, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aq int64
	var n, ar, s, cS, cT, as, cU, cV, at, au, cW, cX, av, cY, x, aw float64
	var ax, cZ, c0, c1, c2, ay, az, c3, aA, c4, c5, c6, c7, c8, c9, da float64
	var db, dc, dd, de float64
	aB = m.G0
	b = aB - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aC-(b+1072)) < 131073 {
		goto d
	}
	Fn8678(m, b+1072)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bt
	Fn10157(m, b+3136, b+736, 3152, 5533512)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	ar = *(*float64)(unsafe.Add(a, uint32(c)+24))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	l = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = base.I64_extend_i32_u(y) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = ar
	if l != 1 {
		goto e
	}
	if y&255 != 1 {
		goto e
	}
	if base.F64_lt(n, ar) != 0 {
		goto f
	}
b:
	aA = *(*float64)(unsafe.Add(a, uint32(c)+40))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = base.I64_extend_i32_u(P) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = l
	if l != 1 {
		goto g
	}
	if P&255 != 1 {
		goto g
	}
	if base.F64_gt(n, aA) != 0 {
		goto h
	}
c:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = b + 3152
	return
a:
	return
f:
	s = base.F64_convert_i32_u(l1)
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bz
	Fn10157(m, b+1056, b+688, 710344, 5533584)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if aI != 72 {
		goto l
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aJ = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cS))+12))
	if aJ == 0 {
		goto m
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	Fn10157(m, b+3136, b+544, 111680, 5533656)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	as = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = base.I64_extend_i32_u(z) & 255
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	ab = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ab
	cU = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = s
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bC
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ac
	bD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bD
	Fn10157(m, b+960, b+528, 721672, 5533728)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(ad+-1) {
		goto n
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+960))
	au = float64(0)
	t = base.F64_gt(at, au) | base.F64_lt(at, au) ^ 1
i:
	A = 7
	Fn9120(m, b+944, A)
	a = m.M
	cW = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = e + base.I32_trunc_sat_f64_u(cW)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(aL)
	B = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(z)
	C = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4694672758045409280
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = cU
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = base.F64_convert_i32_u(t)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	if D != 0 {
		goto o
	}
	aO = Fn10115(m, 749168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aO)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	bG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bI
	Fn9394(m, b+3136, b+496, 2493168, b+480)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
p:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bO
	Fn9870(m, b+3136, b+464, b+448, b+432)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
e:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bx
	aF = Fn10149(m, b+720, b+704)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != -1 {
		goto b
	}
	goto f
l:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b1
	Fn10157(m, b+944, b+672, 111680, 6296136)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	c0 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	c1 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	c2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = c2
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ai
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b2
	Fn10157(m, b+896, b+656, 721672, 6296208)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(aj+-1) {
		goto q
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+896))
	az = float64(0)
	v = base.F64_gt(ay, az) | base.F64_lt(ay, az) ^ 1
j:
	K = 7
	Fn9120(m, b+880, K)
	a = m.M
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	h = e + base.I32_trunc_sat_f64_u(c3)
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(aZ)
	L = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(a0)
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(h)+22)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4694672758045409280
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = c1
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(h)+64)) = c0
	*(*float64)(unsafe.Add(a, uint32(h)+72)) = base.F64_convert_i32_u(v)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(K)
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	if O != 0 {
		goto r
	}
	a3 = Fn10115(m, 906816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(a3)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b7
	Fn9394(m, b+3136, b+624, 5533872, b+608)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
s:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cd
	Fn9870(m, b+3136, b+592, b+576, b+560)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
m:
	cX = *(*float64)(unsafe.Add(a, uint32(c)+56))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	av = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	cY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cY
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = base.I64_extend_i32_u(E) & 255
	af = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	Fn10157(m, b+3136, b+416, 721672, 5533800)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	w = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = x
	if 1 < uint64(w+-1) {
		goto t
	}
	aw = float64(0)
	u = base.F64_gt(x, aw) | base.F64_lt(x, aw) ^ 1
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	ax = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ax
	F = 7
	Fn9120(m, b+976, F)
	a = m.M
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	g = e + base.I32_trunc_sat_f64_u(cZ)
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(aR)
	G = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(E)
	H = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4694672758045409280
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = av
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = cX
	*(*float64)(unsafe.Add(a, uint32(g)+72)) = ax
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(F)
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if I != 0 {
		goto u
	}
	aU = Fn10115(m, 749240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aU)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	bS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	Fn9394(m, b+3136, b+384, 2493240, b+368)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
v:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	o = Fn10049(m, aW, 72)
	a = m.M
	p = e + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	J = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	bV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bW
	Fn10109(m, o, J, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(o)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bZ
	Fn9301(m, b+3136, b+336, b+320)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
n:
	if base.B2i32(ad == 0) != 0 {
		t = 1
		goto i
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	aN = Fn10003(m, b+512)
	a = m.M
	t = base.B2i32(aN == 0)
	goto i
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(D)
	goto p
t:
	if base.B2i32(w == 0) != 0 {
		u = 1
		goto k
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bR
	aT = Fn10003(m, b+400)
	a = m.M
	u = base.B2i32(aT == 0)
	goto k
u:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(I)
	goto v
q:
	if base.B2i32(aj == 0) != 0 {
		v = 1
		goto j
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b4
	a2 = Fn10003(m, b+640)
	a = m.M
	v = base.B2i32(a2 == 0)
	goto j
r:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(O)
	goto s
h:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cj
	Fn10157(m, b+3136, b+272, 710344, 5533944)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = al
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ck
	if base.I32_wrap_i64(al) != 72 {
		goto w
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	a9 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(c4))+12))
	if a9 == 0 {
		goto x
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cm
	Fn10157(m, b+3136, b+160, 111680, 5534016)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cn
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = c5
	c6 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	c7 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	Q = 5
	Fn9120(m, b+992, Q)
	a = m.M
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	i = e + base.I32_trunc_sat_f64_u(c8)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(bc)
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(bb)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 4694671040058490880
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = c7
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = c6
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Q)
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	if S != 0 {
		goto y
	}
	bd = Fn10115(m, 749312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bd)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	co = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cq
	Fn9394(m, b+3136, b+144, 2493312, b+128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
z:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	Fn9870(m, b+3136, b+112, b+96, b+80)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto c
g:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	a6 = Fn10149(m, b+304, b+288)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 1 {
		goto c
	}
	goto h
w:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cG
	Fn10157(m, b+3136, b+256, 111680, 6296280)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cI
	dc = *(*float64)(unsafe.Add(a, uint32(c)+56))
	dd = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	Y = 5
	Fn9120(m, b+928, Y)
	a = m.M
	de = *(*float64)(unsafe.Add(a, uint32(b)+928))
	k = e + base.I32_trunc_sat_f64_u(de)
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(bo)
	Z = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(bn)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 4694671040058490880
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = dd
	*(*float64)(unsafe.Add(a, uint32(k)+56)) = dc
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Y)
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if aa != 0 {
		goto A
	}
	bp = Fn10115(m, 906888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(bp)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cL
	Fn9394(m, b+3136, b+240, 5534088, b+224)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
B:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cR
	Fn9870(m, b+3136, b+208, b+192, b+176)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto c
x:
	c9 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	da = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	T = 5
	Fn9120(m, b+1024, T)
	a = m.M
	db = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	j = e + base.I32_trunc_sat_f64_u(db)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(bh)
	U = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(bg)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 4694671040058490880
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = da
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = c9
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(T)
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if V != 0 {
		goto C
	}
	bi = Fn10115(m, 749368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(bi)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cz
	Fn9394(m, b+3136, b+64, 2493384, b+48)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
D:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	q = Fn10049(m, bk, 72)
	a = m.M
	r = e + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	W = 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + W
	X = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	Fn10109(m, q, X, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(q)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = cE
	Fn9301(m, b+3136, b+W, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
y:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(S)
	goto z
C:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(V)
	goto D
A:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aa)
	goto B
}
func Fn5173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aQ, b, aR, aS, c, F, h, aT, i, t, aU, G, H, I, aV, aW int32
	var aX, aY, aZ, a0, a1, J, j, a2, k, u, a3, K, L, N, a4, a5 int32
	var O, P, f, Q, v, a6, a7, a8, R, a9, ba, bb, bc, bd, be, bf int32
	var bg, S, w, bh, bi, bj, bk, bl, bm, bn, bo, T, l, bp, n, x int32
	var bq, U, V, W, br, bs, bt, bu, X, y, bv, bw, bx, Y, o, by int32
	var p, z, bz, Z, aa, ab, bA, ac, bB, q, bC, bD, ad, bE, bF, bG int32
	var d, bH, bI, bJ, bK, ae, af, bL, bM, bN, A, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, ag, ah, g, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, ai, aj, cc, ak, cd, ce, cf, cg, ch, ci int64
	var cj, al, ck, cl, am, an, cm, cn, ao, ap, aq, ar, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, B, cy, as, cz, cA, cB, cC, C, cD, cE int64
	var cF, D, cG, cH, cI, at, cJ, cK, cL, cM, cN, cO, au, av, aw, cP int64
	var cQ, cR, cS, r, ax, cT, cU, cV, cW, cX, cY, cZ, c0, ay, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, az, aA, aB, c9, aC, da, db, dc, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, aD int64
	var e, dn, do, dp, dq, E, dr, ds, dt, du, aE, aF, dv, aG, aH, aI float64
	var aJ, aK, aL, aM, dw, dx, dy, dz, s, dA, dB, aN, aO, aP, dC, dD float64
	var dE, dF float64
	aQ = m.G0
	b = aQ - 2992
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aR-(b+928)) < 131073 {
		goto l
	}
	Fn8678(m, b+928)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
l:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = float64(0)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = e
	F = 0
	dn = *(*float64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bH == 7 {
		goto w
	}
	h = F
x:
	if h == 0 {
		i = F
		goto y
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aT
y:
	if i == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+3397200+i<<2&28)))
	if int32(uint32(t)>>16) != i {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	G = c + aU
	H = t & 65535
	I = H << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bI
	do = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = do
z:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ae
	Fn10157(m, b+880, b+688, 263216, 3397272)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if aX != 72 {
		goto A
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aY = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dp))))
	A = 1
	E = base.F64_convert_i32_u(aY)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = A
	if A != 1 {
		goto C
	}
	if base.F64_lt(e, E) != 0 {
		goto n
	}
c:
	T = 0
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cL == 7 {
		goto D
	}
	l = T
E:
	if l == 0 {
		n = T
		goto F
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bp
F:
	if n == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[20])))
	if int32(uint32(x)>>16) != n {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	U = c + bq
	V = x & 65535
	W = V << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cM
	dx = *(*float64)(unsafe.Add(a, uint32(U+W+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = dx
G:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn10157(m, b+2976, b+240, 263216, 3398064)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aw
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cP
	if base.I32_wrap_i64(aw) != 72 {
		goto H
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bt = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dy))))
	s = base.F64_convert_i32_u(bt)
	r = 1
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = s
	ax = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if ax != 1 {
		goto J
	}
	if r != 1 {
		goto d
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.F64_eq(dA, s) != 0 {
		goto f
	}
d:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	m.G0 = b + 2992
	return
a:
	return
w:
	h = base.I32_trunc_sat_f64_u(dn)
	goto x
m:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bK
	Fn9162(m, b+2976, b+704, 245536, 3397200)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto z
A:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bM
	Fn9872(m, b+2976, b+672)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	A = bN
	E = dq
	goto B
n:
	J = 0
	dr = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS == 7 {
		goto K
	}
	j = J
L:
	if j == 0 {
		k = J
		goto M
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a2
M:
	if k == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+3397344+k<<2&28)))
	if int32(uint32(u)>>16) != k {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	K = c + a3
	L = u & 65535
	N = L << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bT
	ds = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ds
N:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ag
	Fn10157(m, b+832, b+608, 263216, 3397416)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if O != 72 {
		goto O
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto q
	}
	f = base.I32_trunc_sat_f64_u(e)
P:
	if 2147483646 < uint32(f) {
		goto r
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto r
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Q = base.I32_trunc_sat_f64_u(dt)
	v = c + Q
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(a6) <= uint32(f) {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(a7) <= uint32(f) {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+a8+f<<3)))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = g
i:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cc
	if base.I32_wrap_i64(aj) != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(Q)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	cd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	Fn9424(m, b+800, b+496, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
R:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cf
j:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cj
	Fn10157(m, b+848, b+480, 132312, 3397488)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if al == 0 {
		goto e
	}
	if al != 7 {
		goto S
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(du) == 0 {
		goto e
	}
S:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cl
	Fn10157(m, b+2976, b+464, 368, 3397560)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cn
	Fn10157(m, b+2976, b+448, 132312, 3397632)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	Fn10157(m, b+784, b+432, 368, 3397704)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if ar != 1 {
		goto T
	}
	if aq != 1 {
		goto b
	}
	if base.F64_eq(aE, aF) != 0 {
		goto e
	}
b:
	e = base.F64_add(e, float64(1))
	goto v
C:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bR
	a0 = Fn10149(m, b+656, b+640)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != -1 {
		goto c
	}
	goto n
K:
	j = base.I32_trunc_sat_f64_u(dr)
	goto L
p:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bV
	Fn9162(m, b+2976, b+624, 245536, 3397344)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto N
h:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ai
	goto i
O:
	if O&-129 != 67 {
		goto U
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b3
	Fn9060(m, b+2976, b+560, b+544)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b5
	goto j
q:
	if base.F64_gt(e, float64(0)) != 0 {
		goto V
	}
	P = 0
W:
	f = P
	goto P
V:
	P = -1
	goto W
r:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bZ
	Fn9878(m, b+816, b+528, b+512)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto j
Q:
	if g&4398046511104 != 0 {
		R = b + 2976
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
U:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b9
	Fn9878(m, b+2976, b+592, b+576)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cb
	goto j
e:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cx
	Fn10157(m, b+2976, b+352, 139696, 3397776)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = B
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cy
	if B == 0 {
		goto g
	}
	if B != 7 {
		goto X
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(dv) == 0 {
		goto g
	}
X:
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(as+-1) {
		goto Y
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l4)))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto c
	}
s:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cC
	Fn10157(m, b+2976, b+320, 139696, 3397848)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = C
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cD
	aI = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if C != 1 {
		goto Z
	}
	if base.F64_eq(aI, float64(1)) != 0 {
		goto c
	}
g:
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cF
	Fn10157(m, b+2976, b+304, 132312, 3397920)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cG
	if 1 < uint64(D+-1) {
		goto aa
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto t
	}
	goto b
T:
	S = base.I32_wrap_i64(aq)
	w = base.I32_wrap_i64(ar)
	if w&-129 != 67 {
		goto ab
	}
	if S&-129 == 67 {
		goto ac
	}
ab:
	if w != S {
		goto b
	}
	if w != 4 {
		goto ad
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cr
	bh = Fn10146(m, b+416, b+400)
	a = m.M
	if bh == 0 {
		goto e
	}
	goto b
ac:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cv
	bi = Fn10130(m, b+384, b+368)
	a = m.M
	if bi == 0 {
		goto b
	}
	goto e
ad:
	if base.I32_trunc_sat_f64_u(aE) == base.I32_trunc_sat_f64_u(aF) {
		goto e
	}
	goto b
Y:
	if as == 0 {
		goto s
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cA
	bk = Fn10003(m, b+336)
	a = m.M
	if bk != 0 {
		goto c
	}
	goto s
Z:
	if base.I32_wrap_i64(C) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(aI) == 1 {
		goto c
	}
	goto g
t:
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(at+-1) {
		goto ae
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l4)))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto c
	}
	goto b
aa:
	if D == 0 {
		goto b
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cI
	bn = Fn10003(m, b+288)
	a = m.M
	if bn == 0 {
		goto b
	}
	goto t
ae:
	if at == 0 {
		goto b
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cK
	bo = Fn10003(m, b+272)
	a = m.M
	if bo != 0 {
		goto c
	}
	goto b
D:
	l = base.I32_trunc_sat_f64_u(dw)
	goto E
o:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cO
	Fn9162(m, b+2976, b+256, 245536, 3397992)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto G
H:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cR
	Fn9872(m, b+2976, b+224)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	dz = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	s = dz
	r = cS
	goto I
f:
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ay+-1) {
		goto af
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) != 1 {
		goto k
	}
ag:
	aP = float64(98856)
ah:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c4
	Y = 0
	dC = *(*float64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c5 == 7 {
		goto ai
	}
	o = Y
aj:
	if o == 0 {
		p = Y
		goto ak
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = by
ak:
	if p == 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[21])))
	if int32(uint32(z)>>16) != p {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Z = c + bz
	aa = z & 65535
	ab = aa << 3
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c6
	dD = *(*float64)(unsafe.Add(a, uint32(Z+ab+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = dD
al:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(l1)
	ac = c + l1
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+144)))
	dE = *(*float64)(unsafe.Add(a, uint32(ac)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	Fn10157(m, b+768, b+112, 235072, 3398208)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn9120(m, b+752, 2)
	a = m.M
	dF = *(*float64)(unsafe.Add(a, uint32(b)+752))
	q = c + base.I32_trunc_sat_f64_u(dF)
	bC = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(bC)
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = aP
	bD = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bD)
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if ad != 0 {
		goto am
	}
	bE = Fn10115(m, 294552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(bE)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	da = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dc
	Fn9394(m, b+2976, b+96, 2221152, b+80)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
an:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	dh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = df
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dm
	Fn9933(m, b+2976, b+64, b+48, b+32, b+16, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto d
J:
	X = base.I32_wrap_i64(r)
	y = base.I32_wrap_i64(ax)
	if y&-129 != 67 {
		goto ao
	}
	if X&-129 == 67 {
		goto ap
	}
ao:
	if y != X {
		goto d
	}
	if y != 4 {
		goto aq
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cW
	bv = Fn10146(m, b+208, b+192)
	a = m.M
	if bv == 0 {
		goto f
	}
	goto d
ap:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c0
	bw = Fn10130(m, b+176, b+160)
	a = m.M
	if bw == 0 {
		goto d
	}
	goto f
aq:
	dB = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(dB) == base.I32_trunc_sat_f64_u(s) {
		goto f
	}
	goto d
k:
	aP = float64(99384)
	goto ah
af:
	if ay == 0 {
		goto k
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	bx = Fn10003(m, b+144)
	a = m.M
	if bx != 0 {
		goto ag
	}
	goto k
ai:
	o = base.I32_trunc_sat_f64_u(dC)
	goto aj
u:
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c8
	Fn9162(m, b+2976, b+128, 245448, 3398136)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto al
am:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(ad)
	goto an
}
func Fn6266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var N, O, aX, aY, aZ, a0, a1, a2, a3, a4, P, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, i, Q, j, bm int64
	var bn, bo, bp, bq, br, R, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, S, d, T, U, bD, bE, bF, bG, V, bH, bI, bJ, W, bK, bL int64
	var bM, bN, bO, k, X, l, bP, bQ, bR, bS, bT, bU, Y, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, Z, e, aa, ab, b4, b5, b6, b7, ac, b8 int64
	var b9, ca, ad, cb, cc, cd, ce, cf, cg, ch, ci, cj, q, ck, cl, g int64
	var r, s, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, ae, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, af int64
	var cN, b, ag, t, cO, ah, cP, ai, cQ, n, cR, cS, cT, cU, aj, cV int32
	var cW, cX, ak, cY, cZ, c0, c1, o, p, al, c2, c3, c4, c5, u, c6 int32
	var v, c7, c8, c9, am, w, an, da, ao, ap, aq, db, x, dc, dd, de int32
	var df, y, z, dg, A, B, dh, di, dj, ar, dk, dl, dm, dn, C, D int32
	var do, dp, dq, as, E, at, dr, au, av, aw, ds, F, dt, du, dv, G int32
	var H, dw, ax, I, dx, dy, dz, ay, dA, dB, dC, J, dD, az, dE, dF int32
	var dG, dH, K, L, h, dI, aA, dJ, aB, aC, dK, dL int32
	var dM, dN, dO, dP, aD, aE, aF, dQ, dR, dS, aG, aH, aI, dT float64
	_ = cS
	c = 0
	cN = m.G0
	b = cN - 1024
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ag != 0 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= t {
		goto v
	}
	q = -2251799813685248
w:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	J = t
h:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cl
	if J < 2 {
		r = -2251799813685248
		goto i
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	g = *(*int64)(unsafe.Add(a, uint32(l1+dD)+176))
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g
j:
	s = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s
	cm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cm
	if s == 0 {
		goto y
	}
	if s != 7 {
		goto k
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(dT) != 0 {
		goto k
	}
y:
	Fn10017(m, 42, 96968)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 1024
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = K
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l1)+232)) = cI
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = L
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = cK
	h = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if h == 0 {
		goto f
	}
	dI = 0
	aA = *(*int32)(unsafe.Add(a, _consts[24]))
	if aA == dI {
		goto f
	}
	if uint32(h) < uint32(aA) {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[25]))
	aB = int32(uint32(h) >> 5)
	aC = dJ + aB&134217472 + aB&224
	cL = *(*int64)(unsafe.Add(a, uint32(aC)))
	cM = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	if cL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(cM^-1) == 0 {
		goto f
	}
z:
	dK = *(*int32)(unsafe.Add(a, _consts[26]))
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(dK+int32(uint32(h)>>9)))) = uint8(dL)
f:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto b
u:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aU
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	switch ag + -1 {
	case 0:
		goto A
	case 1:
		am = ai
		goto l
	case 2:
		as = ai
		goto m
	default:
	}
	cQ = m.G0
	n = cQ - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(n))) = 33554836
	cR = *(*int32)(unsafe.Add(a, _consts[27]))
	cS = Fn9991(m, cR, 33554854, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	f = *(*int64)(unsafe.Add(a, uint32(l1+cO)+168))
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
		J = t
		goto h
	}
	if f&4398046511104 == 0 {
		q = f
		goto w
	}
	ah = b + 784
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	J = cP
	goto h
g:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = cj
	K = 2
	L = z
	goto e
n:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	Fn9150(m, b+784, b+144, b+128, G)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b3
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	dS = *(*float64)(unsafe.Add(a, uint32(b)+848))
	I = ax + base.I32_trunc_sat_f64_u(dS)
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(dx) < 3 {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 2 < uint32(dy) {
		goto C
	}
B:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
c:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(ab+-1) {
		goto D
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto o
	}
p:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = ch
	K = 3
	L = H
	goto e
q:
	Fn10017(m, 42, 97192)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	E = l1 + 64
E:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = at
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dr == at {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if bV == 38 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 1
H:
	F = E
I:
	bW = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bX
	dt = *(*int32)(unsafe.Add(a, _consts[23]))
	du = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if du == 3 {
		goto E
	}
	G = dt
	H = as
	goto n
r:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	Fn9150(m, b+784, b+320, b+304, y)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bC
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+848))
	B = A + base.I32_trunc_sat_f64_u(dP)
	dh = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(dh) < 3 {
		goto J
	}
	di = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 2 < uint32(di) {
		goto K
	}
J:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = S
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(U+-1) {
		goto L
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto s
	}
	goto g
t:
	Fn10017(m, 42, 97192)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bw
	Fn10015(m, b+592)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = l1 + 64
N:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = an
	da = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if da == an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if bs == 38 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 1
Q:
	x = w
R:
	bt = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bu
	dc = *(*int32)(unsafe.Add(a, _consts[23]))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if dd == 2 {
		goto N
	}
	y = dc
	z = am
	goto r
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if cT != 0 {
		goto M
	}
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cU
	aj = l1 + 168
	aV = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	Fn10157(m, b+880, b+576, 149184, 4416720)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if cW != 72 {
		goto S
	}
	cX = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	dM = *(*float64)(unsafe.Add(a, uint32(b)+880))
	cY = *(*int32)(unsafe.Add(a, uint32(ak+base.I32_trunc_sat_f64_u(dM))+12))
	if cY == cX {
		goto T
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	Fn10157(m, b+816, b+496, 111680, 4416792)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	Fn9870(m, b+848, b+480, b+464, b+448)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
U:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bb
V:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	Fn10157(m, b+784, b+384, 262352, 4416864)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	Q = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Q
	if i == 0 {
		goto t
	}
	if i != 7 {
		goto W
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(dN) == 0 {
		goto t
	}
W:
	u = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn10106(m, u, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6+v))) = u
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	bm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	Fn9881(m, b+752, b+368, b+352)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	Fn9115(m, b+784, b+336)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = br
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = R
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if c9 != 2 {
		y = u
		z = v
		goto r
	}
	am = v
	goto l
a:
	return
S:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bd
	Fn10157(m, b+800, b+560, 111680, 6249984)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bj
	Fn9870(m, b+864, b+544, b+528, b+512)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto V
T:
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	o = Fn10049(m, c1, 72)
	a = m.M
	p = ak + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	al = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	Fn10109(m, o, al, b+432)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(o)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a7
	Fn9301(m, b+784, b+416, b+400)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a9
	goto U
O:
	db = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = db
	goto Q
P:
	dO = *(*float64)(unsafe.Add(a, uint32(w)))
	ao = base.I32_trunc_sat_f64_u(dO)
	if ao != 0 {
		goto X
	}
	ap = 2
Y:
	*(*int32)(unsafe.Add(a, _consts[23])) = ap
	if ao != 0 {
		goto Z
	}
	aq = l1 + 48
aa:
	x = aq
	goto R
X:
	ap = 1
	goto Y
Z:
	aq = w
	goto aa
K:
	dj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = *(*int64)(unsafe.Add(a, uint32(A+dj)+16))
	if d == 0 {
		T = 0
		*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
		*(*int64)(unsafe.Add(a, uint32(b)+720)) = T
		goto d
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
		goto d
	}
	if d&4398046511104 != 0 {
		ar = b + 720
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto d
s:
	if y != 2 {
		goto ab
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto b
L:
	if U == 0 {
		goto g
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bE
	dk = Fn10003(m, b+288)
	a = m.M
	if dk == 0 {
		goto g
	}
	goto s
ab:
	aF = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aF
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bJ
	Fn9212(m, b+784, b+272, b+256)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aF
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	bK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bM
	Fn9899(m, b+784, b+240, b+224)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	Fn10157(m, b+784, b+208, 503448, 4416936)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k
	X = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = X
	if k == 0 {
		goto q
	}
	if k != 7 {
		goto ac
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(dQ) == 0 {
		goto q
	}
ac:
	C = 0
	D = Fn10106(m, C, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A+D))) = C
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	Fn9881(m, b+672, b+192, b+176)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	Fn9115(m, b+784, b+160)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Y
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if dq != 3 {
		G = C
		H = D
		goto n
	}
	as = D
	goto m
F:
	ds = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = ds
	goto H
G:
	dR = *(*float64)(unsafe.Add(a, uint32(E)))
	au = base.I32_trunc_sat_f64_u(dR)
	if au != 0 {
		goto ad
	}
	av = 2
ae:
	*(*int32)(unsafe.Add(a, _consts[23])) = av
	if au != 0 {
		goto af
	}
	aw = l1 + 48
ag:
	F = aw
	goto I
ad:
	av = 1
	goto ae
af:
	aw = E
	goto ag
C:
	dz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e = *(*int64)(unsafe.Add(a, uint32(ax+dz)+16))
	if e == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = aa
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = aa
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		ay = b + 640
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
o:
	if G != 2 {
		goto ah
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	goto b
D:
	if ab == 0 {
		goto p
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	dA = Fn10003(m, b+112)
	a = m.M
	if dA == 0 {
		goto p
	}
	goto o
ah:
	aI = base.F64_convert_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aI
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ca
	Fn9212(m, b+784, b+96, b+80)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aI
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	Fn9899(m, b+784, b+64, b+48)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
x:
	if g&4398046511104 == 0 {
		r = g
		goto i
	}
	az = b + 784
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	goto j
k:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	Fn10157(m, b+960, b+32, 149184, 4416504)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	Fn10157(m, b+928, b+16, 262352, 4416576)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	Fn10157(m, b+896, b, 503448, 4416648)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = ae
	cx = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cy
	K = 1
	L = 0
	goto e
}
func Fn6296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aE, b, aF, aG, c, A, aH, aI, aJ, aK, aL, aM, B, e, aN, f int32
	var r, aO, C, D, E, aP, aQ, aR, aS, aT, F, g, aU, h, s, aV int32
	var G, H, I, aW, aX, aY, aZ, a0, J, i, a1, j, t, a2, K, L int32
	var N, a3, a4, O, k, a5, l, u, a6, P, Q, R, a7, a8, S, n int32
	var a9, o, v, ba, T, U, V, bb, bc, W, p, bd, q, w, be, X int32
	var Y, Z, bf, bg, bh, bi int32
	var d, aa, bj, bk, ab, bl, bm, ac, ad, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, ae, af, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ag, ah, bT, bU, ai int64
	var aj, bV, bW, bX, bY, bZ, b0, ak, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var al, am, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, x, cj, ck, cl int64
	var cm, cn, co, cp, an, ao, cq, cr, cs, ct, cu, cv, cw, cx, y, z int64
	var ap, aq, cy, cz, cA, cB, cC, cD, ar, as, cE, cF, cG, cH, cI, cJ int64
	var at, au, cK, cL, av, aw, cM, cN, cO, cP, cQ, cR, ax int64
	var cS, ay, az, cT, cU, aA, aB, cV, cW, aC, aD, cX, cY, cZ, c0, c1 float64
	var c2, c3, c4 float64
	aE = m.G0
	b = aE - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aF-(b+864)) < 131073 {
		goto d
	}
	Fn8678(m, b+864)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
d:
	d = 0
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
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	A = c + l1
	cS = *(*float64)(unsafe.Add(a, uint32(A)+184))
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(A)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cS
	if aa != 6 {
		goto o
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bk
	Fn8778(m, b+736, b+608)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(ab+-1) {
		goto p
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+736))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto e
	}
f:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ae
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bI
	Fn9870(m, b+720, b+496, b+480, b+464)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bK
q:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bM
r:
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bO
	B = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l3)))
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bP == 7 {
		goto s
	}
	e = B
t:
	if e == 0 {
		f = B
		goto u
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aN
u:
	if f == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[28])))
	if int32(uint32(r)>>16) != f {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	C = c + aO
	D = r & 65535
	E = D << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bQ
	cU = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cU
v:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ag
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	Fn10157(m, b+720, b+432, 368, 3950664)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aj
	bV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bX
	Fn9870(m, b+720, b+416, b+400, b+384)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	Fn10157(m, b+848, b+368, 162144, 3950736)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(ak+-1) {
		goto w
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto h
	}
b:
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	Fn10157(m, b+720, b+256, 6328, 3950952)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = x
	cj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cj
	if 1 < uint64(x+-1) {
		goto x
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto i
	}
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bi == 0 {
		goto y
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
z:
	m.G0 = b + 2912
	return
a:
	return
o:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bw
	Fn10157(m, b+752, b+688, 96720, 6224568)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bE
	Fn9876(m, b+816, b+672, b+656, b+640, b+624)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto r
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	Fn10157(m, b+768, b+576, 96720, 3950520)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	Fn9876(m, b+800, b+560, b+544, b+528, b+512)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto q
p:
	if ab == 0 {
		goto f
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bm
	aH = Fn10003(m, b+592)
	a = m.M
	if aH == 0 {
		goto f
	}
	goto e
s:
	e = base.I32_trunc_sat_f64_u(cT)
	goto t
g:
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bS
	Fn9162(m, b+720, b+448, 444072, 3950592)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto v
h:
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b4
	F = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l3)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b5 == 7 {
		goto A
	}
	g = F
B:
	if g == 0 {
		h = F
		goto C
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aU
C:
	if h == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[29])))
	if int32(uint32(s)>>16) != h {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	G = c + aV
	H = s & 65535
	I = H << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b6
	cW = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cW
D:
	al = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = al
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ca
	Fn10157(m, b+784, b+320, 162144, 3950880)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cd
	Fn9870(m, b+720, b+304, b+288, b+272)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
w:
	if ak == 0 {
		goto b
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b2
	aT = Fn10003(m, b+352)
	a = m.M
	if aT == 0 {
		goto b
	}
	goto h
A:
	g = base.I32_trunc_sat_f64_u(cV)
	goto B
j:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	Fn9162(m, b+720, b+336, 443768, 3950808)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto D
i:
	J = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l3)))
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cm == 7 {
		goto E
	}
	i = J
F:
	if i == 0 {
		j = J
		goto G
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a1
G:
	if j == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[30])))
	if int32(uint32(t)>>16) != j {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	K = c + a2
	L = t & 65535
	N = L << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cn
	cY = *(*float64)(unsafe.Add(a, uint32(K+N+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cY
H:
	an = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cr
	Fn9881(m, b+720, b+208, b+192)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ct
	O = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cu == 7 {
		goto I
	}
	k = O
J:
	if k == 0 {
		l = O
		goto K
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a5
K:
	if l == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[31])))
	if int32(uint32(u)>>16) != l {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	P = c + a6
	Q = u & 65535
	R = Q << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cv
	c0 = *(*float64)(unsafe.Add(a, uint32(P+R+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c0
L:
	y = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	ap = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ap
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	Fn9870(m, b+720, b+160, b+144, b+128)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	S = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cA == 7 {
		goto M
	}
	n = S
N:
	if n == 0 {
		o = S
		goto O
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a9
O:
	if o == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[32])))
	if int32(uint32(v)>>16) != o {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	T = c + ba
	U = v & 65535
	V = U << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cB
	c2 = *(*float64)(unsafe.Add(a, uint32(T+V+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c2
P:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cF
	Fn9881(m, b+720, b+96, b+80)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	W = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cG == 7 {
		goto Q
	}
	p = W
R:
	if p == 0 {
		q = W
		goto S
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bd
S:
	if q == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[33])))
	if int32(uint32(w)>>16) != q {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	X = c + be
	Y = w & 65535
	Z = Y << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cH
	c4 = *(*float64)(unsafe.Add(a, uint32(X+Z+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c4
T:
	at = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = at
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	Fn10157(m, b+720, b+48, 6328, 3951312)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aw
	cM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	Fn9870(m, b+720, b+32, b+16, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto c
x:
	if x == 0 {
		goto c
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cl
	a0 = Fn10003(m, b+240)
	a = m.M
	if a0 == 0 {
		goto c
	}
	goto i
E:
	i = base.I32_trunc_sat_f64_u(cX)
	goto F
k:
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cp
	Fn9162(m, b+720, b+224, 444040, 3951024)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto H
I:
	k = base.I32_trunc_sat_f64_u(cZ)
	goto J
l:
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	Fn9162(m, b+720, b+176, 444056, 3951096)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto L
M:
	n = base.I32_trunc_sat_f64_u(c1)
	goto N
m:
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cD
	Fn9162(m, b+720, b+112, 444040, 3951168)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto P
Q:
	p = base.I32_trunc_sat_f64_u(c3)
	goto R
n:
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	Fn9162(m, b+720, b+64, 443768, 3951240)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto T
y:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto z
}
func Fn7143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var a2, b, a3, a4, S, T, x, d, a5, U, a6, a7, e, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var f, V, W, y, X, Y, z, Z, aa, q, ab, ac, ad, ae, bm, bn int64
	var bo, bp, A, bq, br, af, bs, bt, bu, bv, bw, ag, bx, ah, ai, by int64
	var B, bz, r, aj, ak, al, bA, C, g, am, an, ao, bB, D, ap, aq int64
	var ar, bC, E, bD, bE, bF, bG, bH, bI, bJ, bK, bL, F, bM, s, as int64
	var at, au, bN, G, av, aw, ax, bO, H, ay, az, aA, bP, I, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, J, bZ, t, aB, aC, aD, b0, K, aE int64
	var aF, aG, b1, L, aH, aI, aJ, b2, N, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, O, cc, u, aK, aL, aM, cd, P, aN, aO, aP, ce, Q, aQ int64
	var aR, aS, cf, R, cg, ch, ci, cj, ck, cl, cm, cn, co, aT, aU, v int64
	var aV, aW, cp, cq, cr, cs, ct, cu, cv, cw, cx, aX, aY, w, aZ, a0 int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, a1, cL, h, i, cM, cN, cO, cP, cQ, j, c, cR, k, l, cS float64
	var n, o, cT, p, cU, cV float64
	a2 = m.G0
	b = a2 - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a3-(b+1024)) < 131073 {
		goto n
	}
	Fn8678(m, b+1024)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
n:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(V) != 0 {
		y = V
		goto A
	}
	W = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	y = W
A:
	X = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(X) != 0 {
		z = X
		goto B
	}
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	z = Y
B:
	Z = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.I32_wrap_i64(Z) != 0 {
		q = Z
		goto C
	}
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	q = aa
C:
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if ab != 0 {
		ad = ab
		goto D
	}
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	ad = ac
D:
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l9)+8)))
	if ae == 0 {
		goto E
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l9)))
	S = base.I32_wrap_i64(ae)
	a1 = cK
F:
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bp
	cL = *(*float64)(unsafe.Add(a, uint32(l8)))
	h = *(*float64)(unsafe.Add(a, uint32(l7)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = 7
	Fn9120(m, b+960, T)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*float64)(unsafe.Add(a, uint32(b)+960))
	d = x + base.I32_trunc_sat_f64_u(cM)
	cN = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cN
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	a5 = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a5)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681560532128366592
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(A)
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bq)
	cO = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cO
	br = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = h
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = a1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(T)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = cL
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	if U != 0 {
		goto G
	}
	a6 = Fn10115(m, 180320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(a6)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = af
	bs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bu
	Fn9394(m, b+912, b+544, 2166360, b+528)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
H:
	e = x + l1
	cP = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cP
	bv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bw
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ag
	bx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bx
	Fn10157(m, b+976, b+512, 99304, 2770656)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ai
	by = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = by
	cQ = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	Fn10157(m, b+912, b+496, 130592, 2770728)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = B
	bz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bz
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	j = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aj = B + -1
	if 3 < uint64(aj) {
		goto b
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto I
	}
	ak = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ak) {
		goto J
	}
	al = ak
K:
	C = al
o:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	c = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	g = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	am = g + -1
	if 3 < uint64(am) {
		goto c
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto L
	}
	an = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(an) {
		goto M
	}
	ao = an
N:
	D = ao
p:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = -536561674224096
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = D
	ap = A + -1
	if 3 < uint64(ap) {
		goto d
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto O
	}
	aq = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aq) {
		goto P
	}
	ar = aq
Q:
	E = ar
q:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = E
	bD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bI
	Fn9895(m, b+912, b+480, b+464, b+448, 5, b+840)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bJ
	cR = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cR
	bK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bL
	Fn10157(m, b+912, b+432, 3152, 2770800)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = F
	bM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bM
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = s
	k = *(*float64)(unsafe.Add(a, uint32(b)+976))
	as = F + -1
	if 3 < uint64(as) {
		goto e
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto R
	}
	at = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(at) {
		goto S
	}
	au = at
T:
	G = au
r:
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = G
	av = g + -1
	if 3 < uint64(av) {
		goto f
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto U
	}
	aw = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aw) {
		goto V
	}
	ax = aw
W:
	H = ax
s:
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ay = y + -1
	if 3 < uint64(ay) {
		goto g
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto X
	}
	az = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(az) {
		goto Y
	}
	aA = az
Z:
	I = aA
t:
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = I
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	Fn9895(m, b+912, b+416, b+400, b+384, 5, b+768)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bW
	cS = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cS
	bX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	Fn10157(m, b+912, b+368, 127912, 2770872)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bZ
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	n = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aB = J + -1
	if 3 < uint64(aB) {
		goto h
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aa
	}
	aC = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aC) {
		goto ab
	}
	aD = aC
ac:
	K = aD
u:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	aE = g + -1
	if 3 < uint64(aE) {
		goto i
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ad
	}
	aF = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aF) {
		goto ae
	}
	aG = aF
af:
	L = aG
v:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = L
	o = *(*float64)(unsafe.Add(a, uint32(l6)))
	aH = z + -1
	if 3 < uint64(aH) {
		goto j
	}
	switch base.I32_wrap_i64(aH) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ag
	}
	aI = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(aI) {
		goto ah
	}
	aJ = aI
ai:
	N = aJ
w:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = N
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b8
	Fn9895(m, b+912, b+352, b+336, b+320, 5, b+696)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b9
	cT = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cT
	ca = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cb
	Fn10157(m, b+912, b+304, 136208, 2770944)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = O
	cc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cc
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = u
	p = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aK = O + -1
	if 3 < uint64(aK) {
		goto k
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aj
	}
	aL = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aL) {
		goto ak
	}
	aM = aL
al:
	P = aM
x:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = P
	aN = g + -1
	if 3 < uint64(aN) {
		goto l
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto am
	}
	aO = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aO) {
		goto an
	}
	aP = aO
ao:
	Q = aP
y:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = -536561674218480
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	aQ = q + -1
	if 3 < uint64(aQ) {
		goto m
	}
	switch base.I32_wrap_i64(aQ) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto ap
	}
	aR = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aR) {
		goto aq
	}
	aS = aR
ar:
	R = aS
z:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	cg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	Fn9895(m, b+912, b+288, b+272, b+256, 5, b+624)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cm
	cU = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cU
	cn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = co
	Fn10157(m, b+912, b+240, 130528, 2771016)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aU
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = v
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aV
	aW = 4683706229069971456
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	cp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	ct = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	Fn9924(m, b+912, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cv
	cV = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cV
	cw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	Fn10157(m, b+912, b+128, 124360, 2771088)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aY
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	a0 = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	cy = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	cC = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cD
	Fn9924(m, b+912, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bl == 0 {
		goto as
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cH
	Fn10004(m, l0, b+16, b)
	a = m.M
at:
	m.G0 = b + 3072
	return
a:
	return
E:
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l9))) = 0
	S = 2
	a1 = float64(0)
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(U)
	goto H
b:
	C = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
I:
	if base.F64_ge(j, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
au:
	bA = Fn9997(m, j)
	a = m.M
	C = bA
	goto o
J:
	al = 9221120237041090560
	goto K
c:
	D = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
L:
	if base.F64_ge(c, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
av:
	bB = Fn9997(m, c)
	a = m.M
	D = bB
	goto p
M:
	ao = 9221120237041090560
	goto N
d:
	E = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto q
O:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
aw:
	bC = Fn9997(m, i)
	a = m.M
	E = bC
	goto q
P:
	ar = 9221120237041090560
	goto Q
e:
	G = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto r
R:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ax:
	bN = Fn9997(m, k)
	a = m.M
	G = bN
	goto r
S:
	au = 9221120237041090560
	goto T
f:
	H = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
U:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ay:
	bO = Fn9997(m, c)
	a = m.M
	H = bO
	goto s
V:
	ax = 9221120237041090560
	goto W
g:
	I = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto t
X:
	if base.F64_ge(l, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
az:
	bP = Fn9997(m, l)
	a = m.M
	I = bP
	goto t
Y:
	aA = 9221120237041090560
	goto Z
h:
	K = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto u
aa:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
aA:
	b0 = Fn9997(m, n)
	a = m.M
	K = b0
	goto u
ab:
	aD = 9221120237041090560
	goto ac
i:
	L = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
ad:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
aB:
	b1 = Fn9997(m, c)
	a = m.M
	L = b1
	goto v
ae:
	aG = 9221120237041090560
	goto af
j:
	N = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto w
ag:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto j
	}
aC:
	b2 = Fn9997(m, o)
	a = m.M
	N = b2
	goto w
ah:
	aJ = 9221120237041090560
	goto ai
k:
	P = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
aj:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aD:
	cd = Fn9997(m, p)
	a = m.M
	P = cd
	goto x
ak:
	aM = 9221120237041090560
	goto al
l:
	Q = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
am:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aE
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aE:
	ce = Fn9997(m, c)
	a = m.M
	Q = ce
	goto y
an:
	aP = 9221120237041090560
	goto ao
m:
	R = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto z
ap:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aF
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto m
	}
aF:
	cf = Fn9997(m, h)
	a = m.M
	R = cf
	goto z
aq:
	aS = 9221120237041090560
	goto ar
as:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
	goto at
}
func Fn7651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, ax, ay, d, e, az, z, aA, aB, A, aC, aD, B, aE, aF int32
	var aG, aH, aI, aJ, aK, h, i, C, D, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, E, aX, aY, aZ, a0, a1, F, G, H, a2, a3 int32
	var a4, a5, I, a6, a7, a8, a9, ba, j, J, K, bb, bc, bd, be, q int32
	var bf, bg, f, r, bh, L, N, O, P, bi, bj, bk, bl, bm, k, l int32
	var Q, bn, bo, bp, bq, br int32
	var c, bs, R, bt, n, bu, bv, S, bw, T, bx, by, bz, o, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var U, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var s, b7, b8, V, W, b9, ca, cb, cc, t, X, cd, ce, Y, cf, cg int64
	var ch, ci, u, cj, ck, Z, cl, cm, cn, co, cp, cq, cr, cs, ct, v int64
	var aa, cu, cv, cw, cx, cy, ab, ac, cz, cA, w, cB, cC, ad, ae, cD int64
	var af, ag, cE, cF, ah, cG, cH, cI, cJ, cK, cL, cM, cN, ai, cO, g int64
	var aj, x, ak, p, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, al, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, am int64
	var dj, dk, dl, dm, dn, y, an, ao, ap, do, aq, dp, ar, dq, as, at float64
	var au, av, dr, ds, dt float64
	aw = m.G0
	b = aw - 3360
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ax-(b+1296)) < 131073 {
		goto d
	}
	Fn8678(m, b+1296)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bs&4294967167 != 67 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	dj = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	Fn10157(m, b+1264, b+304, 710344, 5497152)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = n
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bu
	if n == 0 {
		goto e
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	z = base.I32_trunc_sat_f64_u(dk)
	if n != 7 {
		goto o
	}
	if z == 0 {
		goto e
	}
o:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(d+aA)))
	A = d + aB
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bv
	dl = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dl
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	dm = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	Fn10157(m, b+1120, b+288, 3152, 5497224)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	B = d + aD
	dn = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = dn
	T = int64(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	Fn10157(m, b+1072, b+272, 721928, 5497296)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	Fn10157(m, b+1056, b+256, 722080, 5497368)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	Fn9933(m, b+1040, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if base.I32_wrap_i64(n) != 72 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+z)+12))
	if aH == 0 {
		goto q
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	Fn10157(m, b+1024, b+96, 111680, 5497440)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	Fn9870(m, b+3344, b+80, b+64, b+48)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	m.G0 = b + 3360
	return
a:
	return
f:
	Fn10017(m, 42, 97192)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = f + l1
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	dr = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cO
	Fn10157(m, b+3344, b+544, 710344, 5498520)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = g
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aj
	if g == 0 {
		goto f
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	L = base.I32_trunc_sat_f64_u(ds)
	if g != 7 {
		goto s
	}
	if L == 0 {
		goto f
	}
s:
	x = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = x
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(N)
	O = *(*int32)(unsafe.Add(a, uint32(f+N)))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(O)
	P = f + O
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[35]))))
	dt = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ak
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ak
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cR
	Fn9870(m, b+3344, b+528, b+512, b+496)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cT
	if base.I32_wrap_i64(g) != 72 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f+L)+12))
	if bj == 0 {
		goto u
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cV
	Fn10157(m, b+1104, b+416, 111680, 5498592)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c1
	Fn9870(m, b+3344, b+400, b+384, b+368)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c3
	goto b
h:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cC
	J = *(*int32)(unsafe.Add(a, uint32(j+l1)))
	K = j + J
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	dq = *(*float64)(unsafe.Add(a, uint32(K)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dq
	ae = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ae
	as = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cD
	Fn10157(m, b+3344, b+640, 721928, 5498232)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = af
	Fn10157(m, b+1184, b+624, 722080, 5498304)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cF
	Fn10157(m, b+1168, b+608, 721672, 5498376)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(ah+-1) {
		goto v
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	au = float64(0)
	q = base.F64_gt(at, au) | base.F64_lt(at, au) ^ 1
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(q)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bf == 0 {
		goto r
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cL
	Fn9166(m, b+1136, b+576, 123656, b+560, 5498448, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cN
	f = j
	av = as
	goto g
w:
	Fn10017(m, 42, 96824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 97192)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b6
	Fn10157(m, b+3344, b+880, 726456, 5497512)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	s = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = y
	if 1 < uint64(s+-1) {
		goto A
	}
	an = float64(0)
	if base.F64_gt(y, an)|base.F64_lt(y, an) == 1 {
		goto j
	}
c:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cc
	Fn10157(m, b+3344, b+816, 125304, 5497656)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if t == 0 {
		goto k
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	if t != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto k
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ao
C:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ci
	Fn10157(m, b+3344, b+768, 45304, 5497800)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if u == 0 {
		goto l
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	if u != 7 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto l
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ap
E:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ct
	Fn10157(m, b+3344, b+704, 726400, 5498016)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if v == 0 {
		goto m
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	if v != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto m
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = aq
G:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cA
	Fn10157(m, b+3344, b+656, 123656, 5498160)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if w != 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	j = a5
	goto h
p:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	Fn10157(m, b+992, b+160, 111680, 6291744)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	Fn9870(m, b+3344, b+144, b+128, b+112)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
q:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	h = Fn10049(m, aK, 72)
	a = m.M
	i = d + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	C = 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + C
	D = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	Fn10109(m, h, D, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(h)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	Fn9301(m, b+3344, b+C, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if aQ == 0 {
		goto z
	}
	V = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = W
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	Fn9166(m, b+1280, b+848, 123656, b+832, 5497584, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto c
A:
	if s == 0 {
		goto c
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b8
	aP = Fn10003(m, b+864)
	a = m.M
	if aP == 0 {
		goto c
	}
	goto j
k:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if aT == 0 {
		goto y
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = X
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ce
	Y = 4694448182795436032
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = X
	Fn9166(m, b+1264, b+800, 125304, b+784, 5497728, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cg
	goto C
l:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ck
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aW + l1
	do = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(l1)
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Z
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cl
	Fn10157(m, b+1216, b+752, 3152, 5497872)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aY == 0 {
		goto x
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cp
	Fn9166(m, b+1200, b+736, 45304, b+720, 5497944, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cr
	goto E
m:
	aa = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aa
	a1 = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(F+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(G)
	H = F + G
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cu
	dp = *(*float64)(unsafe.Add(a, uint32(H)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dp
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if a2 == a1 {
		goto w
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cy
	Fn9166(m, b+3344, b+688, 726400, b+672, 5498088, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ab
	goto G
H:
	ar = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if w != 7 {
		goto I
	}
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		j = I
		goto h
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ar
	f = I
	av = base.F64_convert_i32_u(l1)
	goto g
v:
	if base.B2i32(ah == 0) != 0 {
		q = 1
		goto i
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cH
	be = Fn10003(m, b+592)
	a = m.M
	q = base.B2i32(be == 0)
	goto i
t:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dc
	Fn10157(m, b+992, b+480, 111680, 6291816)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = di
	Fn9870(m, b+1152, b+464, b+448, b+432)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
u:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	k = Fn10049(m, bm, 72)
	a = m.M
	l = f + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c5
	Fn10109(m, k, Q, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(k)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c8
	Fn9301(m, b+3344, b+336, b+320)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = da
	goto b
}
func Fn7726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aZ, b, a0, a1, N, c, e, a2, f, w, a3, O, P, Q, a4, a5 int32
	var a6, R, g, a7, h, x, a8, S, T, U, a9, ba, V, i, bb, j int32
	var y, bc, W, X, Y, bd, be, Z, k, bf, l, z, bg, aa, ab, ac int32
	var bh, bi, bj, ad, bk, bl, bm, bn, ae, bo, bp, af, n, bq, o, A int32
	var br, ag, ah, ai, bs, bt, bu, aj, bv, bw, bx, by, ak, bz, bA, al int32
	var p, bB, q, B, bC, am, an, ao, bD, ap, r, bE, s, C, bF, aq int32
	var ar, as, bG, bH, bI, bJ, bK, at, t, bL, u, D, bM, au, av, aw int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var d, bX, bY, bZ, b0, b1, b2, E, F, ax, v, ay, b3, b4, az, b5 int64
	var b6, b7, b8, b9, ca, aA, cb, cc, cd, ce, cf, cg, ch, ci, cj, aB int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, aC, aD, cv, cw, G int64
	var cx, cy, cz, aE, aF, cA, aG, H, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, aH, aI, aJ, aK, I, cR, cS, cT int64
	var aL, aM, aN, cU, aO, J, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, aP, aQ, dd, de, df, dg, aR, aS int64
	var aT, aU, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var K, L, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, aV, aW, dJ, dK, dL, dM, dN, dO, dP, dQ, aX, dR, dS, dT float64
	var dU, dV, aY, dW, dX, dY, dZ, d0, d1, d2 float64
	aZ = m.G0
	b = aZ - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a0-(b+992)) < 131073 {
		goto b
	}
	Fn8678(m, b+992)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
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
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bY
	N = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = *(*float64)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bZ == 7 {
		goto n
	}
	e = N
o:
	if e == 0 {
		f = N
		goto p
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a2
p:
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[37])))
	if int32(uint32(w)>>16) != f {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	O = c + a3
	P = w & 65535
	Q = P << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b0
	dI = *(*float64)(unsafe.Add(a, uint32(O+Q+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dI
q:
	E = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = E
	ax = 4687613068761366528
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ax
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	ay = 4688306310842679296
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = F
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b3
	Fn9876(m, b+976, b+720, b+704, b+688, b+672)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(az+-1) {
		goto r
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto d
	}
e:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dA
	Fn10155(m, b+960, b+48, 227976, 3318720, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dE
	Fn9881(m, b+752, b+32, b+16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = dG
	Fn10015(m, b)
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
n:
	e = base.I32_trunc_sat_f64_u(dH)
	goto o
c:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b2
	Fn9162(m, b+864, b+736, 244760, 3317568)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto q
d:
	R = 0
	dJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b7 == 7 {
		goto s
	}
	g = R
t:
	if g == 0 {
		h = R
		goto u
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a7
u:
	if h == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[38])))
	if int32(uint32(x)>>16) != h {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	S = c + a8
	T = x & 65535
	U = T << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b8
	dK = *(*float64)(unsafe.Add(a, uint32(S+U+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dK
v:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aA
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cb
	if base.I32_wrap_i64(aA) == 0 {
		goto w
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cf
	Fn9166(m, b+944, b+624, 97528, b+608, 3317712, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	V = 0
	dL = *(*float64)(unsafe.Add(a, uint32(l2)))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cg == 7 {
		goto x
	}
	i = V
y:
	if i == 0 {
		j = V
		goto z
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bb
z:
	if j == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[39])))
	if int32(uint32(y)>>16) != j {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	W = c + bc
	X = y & 65535
	Y = X << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ch
	dM = *(*float64)(unsafe.Add(a, uint32(W+Y+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dM
A:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aB
	ck = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ck
	if base.I32_wrap_i64(aB) == 0 {
		goto B
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = co
	Fn9166(m, b+864, b+576, 3152, b+560, 3317856, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cq
	Z = 0
	dN = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr == 7 {
		goto C
	}
	k = Z
D:
	if k == 0 {
		l = Z
		goto E
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bf
E:
	if l == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[40])))
	if int32(uint32(z)>>16) != l {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aa = c + bg
	ab = z & 65535
	ac = ab << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cs
	dO = *(*float64)(unsafe.Add(a, uint32(aa+ac+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dO
F:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	Fn10157(m, b+928, b+528, 125312, 3318000)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cw
	Fn9067(m, b+864, b+512)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = G
	cx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cz
	dP = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ad = base.I32_wrap_i64(G)
	if ad != 4 {
		goto G
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aE
	aF = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	Fn9085(m, b+896, b+496)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+904))
	H = cA
H:
	if ad == 4 {
		goto I
	}
	if H&4294967295 != 4 {
		goto J
	}
I:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cE
	Fn9070(m, b+880, 1, b+448, b+432)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
K:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if bo == 0 {
		goto L
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cM
	Fn9166(m, b+864, b+416, 125312, b+400, 3318072, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	af = 0
	dS = *(*float64)(unsafe.Add(a, uint32(l2)))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cN == 7 {
		goto M
	}
	n = af
N:
	if n == 0 {
		o = af
		goto O
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bq
O:
	if o == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[41])))
	if int32(uint32(A)>>16) != o {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ag = c + br
	ah = A & 65535
	ai = ah << 3
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cO
	dT = *(*float64)(unsafe.Add(a, uint32(ag+ai+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dT
P:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	Fn10157(m, b+864, b+368, 128040, 3318216)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	Fn9067(m, b+864, b+352)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = I
	cR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cT
	dU = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aj = base.I32_wrap_i64(I)
	if aj != 4 {
		goto Q
	}
	aL = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	Fn9085(m, b+864, b+336)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aN
	cU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cU
	J = aN
R:
	if aj == 4 {
		goto S
	}
	if J&4294967295 != 4 {
		goto T
	}
S:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cY
	Fn9070(m, b+864, 1, b+288, b+272)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c0
U:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if bz == 0 {
		goto V
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c8
	Fn9166(m, b+864, b+256, 128040, b+240, 3318288, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	al = 0
	dX = *(*float64)(unsafe.Add(a, uint32(l2)))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c9 == 7 {
		goto W
	}
	p = al
X:
	if p == 0 {
		q = al
		goto Y
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bB
Y:
	if q == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[42])))
	if int32(uint32(B)>>16) != q {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	am = c + bC
	an = B & 65535
	ao = an << 3
	da = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = da
	dY = *(*float64)(unsafe.Add(a, uint32(am+ao+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dY
Z:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aP
	ap = 0
	dZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dd == 7 {
		goto aa
	}
	r = ap
ab:
	if r == 0 {
		s = ap
		goto ac
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bE
ac:
	if s == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[43])))
	if int32(uint32(C)>>16) != s {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aq = c + bF
	ar = C & 65535
	as = ar << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = de
	d0 = *(*float64)(unsafe.Add(a, uint32(aq+as+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = d0
ad:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	Fn10157(m, b+912, b+192, 262960, 3318504)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aT = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	dh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = di
	Fn5576(m, b+864, l1, b+176, b+160)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dk
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if bJ == 0 {
		goto ae
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = do
	Fn9166(m, b+864, b+144, 262960, b+128, 3318576, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dq
	at = 0
	d1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dr == 7 {
		goto af
	}
	t = at
ag:
	if t == 0 {
		u = at
		goto ah
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bL
ah:
	if u == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[44])))
	if int32(uint32(D)>>16) != u {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	au = c + bM
	av = D & 65535
	aw = av << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ds
	d2 = *(*float64)(unsafe.Add(a, uint32(au+aw+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = d2
m:
	K = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dy
	Fn9870(m, l0, b+96, b+80, b+64)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.G0 = b + 3040
	return
r:
	if az == 0 {
		goto e
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b6
	a6 = Fn10003(m, b+656)
	a = m.M
	if a6 == 0 {
		goto e
	}
	goto d
s:
	g = base.I32_trunc_sat_f64_u(dJ)
	goto t
f:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ca
	Fn9162(m, b+864, b+640, 245536, 3317640)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto v
ae:
	Fn10017(m, 42, 96824)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn10017(m, 42, 96824)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 96824)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	i = base.I32_trunc_sat_f64_u(dL)
	goto y
g:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cj
	Fn9162(m, b+864, b+592, 245536, 3317784)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto A
C:
	k = base.I32_trunc_sat_f64_u(dN)
	goto D
h:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cu
	Fn9162(m, b+864, b+544, 245536, 3317928)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto F
G:
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 4607182418800017408
	H = aG
	goto H
J:
	if G == 1 {
		aX = dP
		goto ai
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cG
	Fn9067(m, b+864, b+480)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aX = dQ
ai:
	if H == 1 {
		ae = b + 896
		goto aj
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cI
	Fn9067(m, b+800, b+464)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ae = b + 800
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	dR = *(*float64)(unsafe.Add(a, uint32(ae)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_sub(aX, dR)
	goto K
M:
	n = base.I32_trunc_sat_f64_u(dS)
	goto N
i:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cQ
	Fn9162(m, b+864, b+384, 245536, 3318144)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto P
Q:
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 4607182418800017408
	J = aO
	goto R
T:
	if I == 1 {
		aY = dU
		goto ak
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c2
	Fn9067(m, b+864, b+320)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aY = dV
ak:
	if J == 1 {
		ak = b + 896
		goto al
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	Fn9067(m, b+800, b+304)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ak = b + 800
al:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	dW = *(*float64)(unsafe.Add(a, uint32(ak)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_sub(aY, dW)
	goto U
W:
	p = base.I32_trunc_sat_f64_u(dX)
	goto X
j:
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dc
	Fn9162(m, b+864, b+224, 245536, 3318360)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto Z
aa:
	r = base.I32_trunc_sat_f64_u(dZ)
	goto ab
k:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dg
	Fn9162(m, b+864, b+208, 245536, 3318432)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ad
af:
	t = base.I32_trunc_sat_f64_u(d1)
	goto ag
l:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = du
	Fn9162(m, b+864, b+112, 291264, 3318648)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn8475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aV, b, aW, aX, f, e, z, A, aY, aZ, h, l, a0, d, B, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, s, i, a9, ba, bb, C, bc, bd, D int32
	var be, bf, bg, bh, bi, bj, bk, E, bl, bm, bn, bo, bp, bq, br, t int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, n, o, F, bB, bC, G, bD int32
	var bE, bF, bG, bH, bI, bJ, u, bK, H, I, bL, bM, bN, bO, bP int32
	var c, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, J, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, K, L, N, O, b9, v, P, Q, ca, cb, cc int64
	var cd, R, ce, cf, cg, ch, S, ci, cj, T, U, w, V, ck, cl, W int64
	var X, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, Y, cw, cx, Z, aa int64
	var cy, cz, ab, cA, cB, ac, cC, ad, ae, cD, cE, cF, cG, cH, cI, af int64
	var ag, cJ, cK, ah, ai, aj, ak, g, al, cL, cM, cN, cO, am, cP, an int64
	var ao, ap, aq, ar, as, cQ, cR, cS, cT, at, au, av, aw, ax, ay, cU int64
	var p, az, aA, cV, cW, cX, cY, cZ, c0, c1, c2, c3, aB, aC, c4, c5 int64
	var c6, c7, c8, c9, aD, aE, aF, aG, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, dk, dl, x, aH, aI, q, dm, dn, do, dp, aJ, dq, dr, aK int64
	var ds, dt, aL int64
	var du, dv, aM, aN, j, aO, dw, aP, aQ, aR, dx, dy, dz, dA, k, r float64
	var y, aS, dB, dC, aT, aU, dD float64
	aV = m.G0
	b = aV - 3424
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aW-(b+1360)) < 131073 {
		goto k
	}
	Fn8678(m, b+1360)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(z)
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	A = f + z
	du = *(*float64)(unsafe.Add(a, uint32(A)+56))
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(A)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = du
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bS
	Fn10157(m, b+1296, b+904, 468544, 4236576)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bU
	Fn10157(m, b+1280, b+888, 312776, 4236648)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bW
	h = b + 1168
	l = b + 872
	a0 = m.G0
	d = a0 - 48
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if B == 6 {
		goto t
	}
	if B != 33 {
		goto u
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bY
	Fn8721(m, d+32, d+16)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = b0
	Fn8779(m, h, d)
	a = m.M
l:
	m.G0 = d + 48
	J = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(J+-1) {
		goto v
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto m
	}
n:
	Fn10017(m, 42, 243456)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	dv = *(*float64)(unsafe.Add(a, uint32(l)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(dv))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[45]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(a3)>>4) & 1)
	goto l
u:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto l
m:
	Fn9120(m, b+1264, 8)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b4
	Fn10157(m, b+1248, b+840, 376, 4236720)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b8
	Fn9306(m, b+3408, b+824, b+808)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	K = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	L = K + -1
	if 3 < uint64(L) {
		goto e
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto w
	}
	N = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(N) {
		goto x
	}
	O = N
y:
	v = O
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = v
	P = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Q
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Q
	Fn9895(m, b+1344, b+792, b+776, b+760, 1, b+1160)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cd
	Fn10157(m, b+3408, b+744, 131160, 4236792)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = R
	aO = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aO
	s = base.I32_wrap_i64(R)
	if s|128 != 195 {
		goto c
	}
	i = f + base.I32_trunc_sat_f64_u(aO)
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	switch a9 {
	case 0:
		goto f
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
c:
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	Fn10157(m, b+3408, b+152, 131160, 4237368)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ac
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cC
	t = base.I32_wrap_i64(ac)
	if t < 6 {
		goto g
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dz) == 0) != 0 {
		goto g
	}
	if t|128 == 195 {
		goto g
	}
	ad = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ae
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	Fn9293(m, b+3408, b+136, b+120)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cG
B:
	af = 4691807980499238912
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	Fn9233(m, b+3408, b+104, b+88)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ai
	aj = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aj
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ak
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	al = 7
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	Fn9118(m, b+968, b+72, b+56, b+40, b+24)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	Fn10015(m, b+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if J == 0 {
		goto n
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b2
	a4 = Fn10003(m, b+856)
	a = m.M
	if a4 == 0 {
		goto n
	}
	goto m
e:
	v = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
w:
	if base.F64_ge(j, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
C:
	b9 = Fn9997(m, j)
	a = m.M
	v = b9
	goto o
x:
	O = 9221120237041090560
	goto y
D:
	Fn10017(m, 42, 96824)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bN == 0 {
		goto E
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
F:
	m.G0 = b + 3424
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	r = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = r
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	y = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = base.I64_extend_i32_u(u) & 255
	if 1 < uint32((u+-1)&255) {
		goto G
	}
	aS = float64(0)
	if base.F64_gt(y, aS)|base.F64_lt(y, aS) == 1 {
		goto p
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = r
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aK)
	if uint32(base.I32_wrap_i64(aK)) < 3 {
		goto b
	}
	Fn10056(m, l1)
	a = m.M
	goto b
h:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	Fn10157(m, b+3408, b+328, 444352, 4237224)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	da = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = db
	Fn9881(m, b+3408, b+312, b+296)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dd
	bI = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if bI == 0 {
		goto D
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dh
	Fn9166(m, b+3408, b+280, 151256, b+264, 4237296, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dj
	goto f
i:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cO
	Fn10157(m, b+3408, b+632, 466568, 4237080)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = am
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cP
	if base.I32_wrap_i64(am) != 72 {
		goto H
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bx = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(dA))+12))
	if bx == 0 {
		goto I
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = an
	Fn10157(m, b+1216, b+552, 111680, 4237152)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aq
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ap
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cR
	Fn9870(m, b+3408, b+536, b+520, b+504)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cT
J:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c1
	goto h
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aa
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cz
	ab = 4683495122837438464
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aa
	bp = Fn10130(m, b+728, b+712)
	a = m.M
	if bp == 0 {
		goto c
	}
	goto b
M:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Y
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cx
	Z = 4683494573081624576
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Y
	bo = Fn10130(m, b+696, b+680)
	a = m.M
	if bo != 0 {
		goto f
	}
	goto c
N:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cf
	Fn10157(m, b+1328, b+664, 466568, 4236864)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if bf != 72 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	bg = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(dw))))
	aP = base.F64_convert_i32_u(bg)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aP
	aR = aP
P:
	if base.F64_eq(aR, float64(0)) != 0 {
		goto q
	}
	goto i
A:
	if s != 195 {
		goto Q
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	D = bc
R:
	switch D&65535 + -60 {
	case 0:
		goto L
	default:
		goto c
	case 2:
		goto M
	}
z:
	if s != 195 {
		goto S
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	C = ba
T:
	switch C&65535 + -60 {
	case 0:
		goto b
	default:
		goto c
	case 2:
		goto N
	}
S:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	C = bb
	goto T
Q:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	D = bd
	goto R
q:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cj
	Fn10157(m, b+3408, b+440, 466456, 4236936)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	Fn9067(m, b+3408, b+424)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = w
	V = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = V
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = w
	if base.I32_wrap_i64(w) != 4 {
		goto U
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = W
	X = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	Fn9085(m, b+1216, b+408)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	E = base.B2i32(cm == 1)
V:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if cn != 1 {
		goto r
	}
	if E == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_add(dx, dy)
W:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bm == 0 {
		goto K
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cv
	Fn9166(m, b+3408, b+360, 466456, b+344, 4237008, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto h
X:
	if base.I32_wrap_i64(S) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(aQ) != 0 {
		goto i
	}
	goto q
O:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ch
	Fn9872(m, b+1312, b+648)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	S = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if S != 1 {
		goto X
	}
	aR = aQ
	goto P
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = 4607182418800017408
	E = 1
	goto V
r:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cr
	Fn9558(m, b+1200, b+392, b+376)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto W
g:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cI
	goto B
H:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c3
	Fn10157(m, b+1184, b+616, 111680, 6241200)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aC
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c7
	Fn9870(m, b+3408, b+600, b+584, b+568)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c9
	goto h
I:
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	n = Fn10049(m, bA, 72)
	a = m.M
	o = f + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	F = b + 488
	k = *(*float64)(unsafe.Add(a, uint32(F)))
	av = *(*int64)(unsafe.Add(a, uint32(F)+8))
	aw = av + -1
	if 3 < uint64(aw) {
		goto j
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Y
	}
	ax = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ax) {
		goto Z
	}
	ay = ax
aa:
	p = ay
s:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	G = bC + n
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	if p == 0 {
		goto ab
	}
	az = p
ac:
	*(*int64)(unsafe.Add(a, uint32(G+bB)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1064)) = base.F64_convert_i32_u(n)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cX
	Fn9301(m, b+3408, b+472, b+456)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cZ
	goto J
j:
	p = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto s
Y:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto j
	}
ad:
	cU = Fn9997(m, k)
	a = m.M
	p = cU
	goto s
Z:
	ay = 9221120237041090560
	goto aa
ab:
	az = -2243003720663040
	goto ac
p:
	x = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = x
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(H)
	I = f + H
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(I)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = x
	dB = *(*float64)(unsafe.Add(a, uint32(I)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dB
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = r
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	dC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dC
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aI
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	Fn9876(m, b+1032, b+232, b+216, b+200, b+184)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	if 1 < uint64(aJ+-1) {
		goto ae
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1032))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto d
	}
	goto b
G:
	if u&255 == 0 {
		goto d
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dl
	bK = Fn10003(m, b+248)
	a = m.M
	if bK == 0 {
		goto d
	}
	goto p
ae:
	if aJ == 0 {
		goto b
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dr
	bM = Fn10003(m, b+168)
	a = m.M
	if bM == 0 {
		goto b
	}
	goto d
E:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto F
}
func Fn8554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var ao, b, ap, aq, ar, as, at, p, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, q, r, d, aE, s, aF, aG, aH, aI, aJ, t, aK, u, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, v, w, e, aX, x int32
	var aY, aZ, a0, a1, a2, a3, a4, y, z, f, A, a5, a6, a7 int32
	var c, a8, a9, ba, bb, bc, B, C, bd, be, bf, bg, bh, D, E, F int64
	var bi, bj, bk, bl, bm, bn, G, H, bo, bp, bq, br, bs, bt, k, bu int64
	var I, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, J, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, l, b0, b1, K, b2, b3, b4, b5, b6, b7, b8, b9, L, N, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, O, co, cp int64
	var cq, cr, g, n, cs, ct, cu, cv, cw, P, Q, R, cx, cy, cz, cA int64
	var cB, cC, cD, cE, S, T, cF, U, cG, cH, cI, cJ, cK, cL, V, W int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, X, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, Y, Z, aa, ab, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, ac, dk, dl, ad, dm, dn, do, ae, af int64
	var i, dp, dq, dr, ag, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var o, dB, ah, ai, aj, dC, dD, ak, al, dE, dF, dG, dH, dI, h, dJ float64
	var dK, am, an, dL, dM, dN, dO, j, dP, dQ float64
	ao = m.G0
	b = ao - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1328) {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ap-(b+1328)) < 131073 {
		goto g
	}
	Fn8678(m, b+1328)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	c = 0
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
	ar = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ar != 195 {
		goto c
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if a8 != 1 {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_ge(o, float64(0)) == 0 {
		goto c
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	dB = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = at + base.I32_trunc_sat_f64_u(dB)
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(o, base.F64_convert_i32_s(au)) == as {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(o))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	ah = base.F64_convert_i32_u(av)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ah
	aj = ah
o:
	if base.F64_eq(aj, float64(123)) != 0 {
		goto h
	}
i:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Y
	Z = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Z
	aa = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aa
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ab
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ab
	dg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dj
	Fn8552(m, b+1216, l1, b+992, b+976, b+960, b+944, b+928, b+912, b+896, b+880)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if ac == 0 {
		goto p
	}
	if ac != 7 {
		goto j
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.I32_trunc_sat_f64_u(dN) != 0 {
		goto j
	}
p:
	Fn10017(m, 42, 96968)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 3408
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = j
	dp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dq
	y = 2
	Fn9120(m, b+1264, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	f = z + base.I32_trunc_sat_f64_u(dP)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = j
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dQ
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(dr)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[46])))
	if A != 0 {
		goto q
	}
	a5 = Fn10115(m, 125752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(a5)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = du
	Fn9394(m, b+3392, b+224, 2103072, b+208)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 0 {
		goto s
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dy
	Fn10004(m, l0, b+192, b+176)
	a = m.M
	goto b
h:
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if C == 1 {
		D = C
		goto t
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = be
	Fn9067(m, b+3392, b+832)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bg
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	D = bh
t:
	if base.I32_wrap_i64(D) != 4 {
		goto u
	}
	E = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	Fn9085(m, b+1200, b+816)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bl
	Fn9070(m, b+3392, 0, b+800, b+784)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bn
v:
	G = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = H
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H
	bs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bt
	Fn9890(m, b+1296, b+768, b+752, b+736)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = k
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bu
	if k == 1 {
		goto w
	}
	if base.I32_wrap_i64(k) == 1 {
		goto k
	}
x:
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bZ
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = l
	b0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b1
	K = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if base.I32_wrap_i64(K) == 4 {
		goto y
	}
	if l&4294967295 != 4 {
		goto z
	}
y:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b5
	Fn9070(m, b+1232, 1, b+512, b+496)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
A:
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = L
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = N
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = N
	ck = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cn
	Fn8552(m, b+1248, l1, b+480, b+464, b+448, b+432, b+416, b+400, b+384, b+368)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if O == 0 {
		goto l
	}
	if O != 7 {
		goto B
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.I32_trunc_sat_f64_u(dI) == 0 {
		goto l
	}
B:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cp
	Fn10157(m, b+3392, b+352, 125304, 2695776)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cr
	g = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	h = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	Fn10157(m, b+3392, b+336, 125312, 2695848)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	n = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l5))) = dJ
	if base.I32_wrap_i64(n) == 1 {
		P = n
		goto C
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ct
	Fn9067(m, b+3392, b+320)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cv
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	P = cw
C:
	if base.I32_wrap_i64(P) != 4 {
		goto D
	}
	Q = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	Fn9085(m, b+1120, b+304)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	Fn9070(m, b+3392, 0, b+288, b+272)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cC
E:
	cD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cE
	if g == 1 {
		goto F
	}
	if base.I32_wrap_i64(g) != 7 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		j = h
		i = g
		goto d
	}
G:
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	S = 4697535882029170688
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = S
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cF
	aR = Fn10149(m, b+256, b+240)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 1 {
		j = h
		i = g
		goto d
	}
H:
	U = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(U+-1) {
		goto I
	}
	am = *(*float64)(unsafe.Add(a, uint32(l8)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto m
	}
e:
	cU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cV
	v = 2
	Fn9120(m, b+3392, v)
	a = m.M
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cX
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	e = w + base.I32_trunc_sat_f64_u(dL)
	aX = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = dM
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cY)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	if x != 0 {
		goto J
	}
	aY = Fn10115(m, 125720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(aY)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c1
	Fn9394(m, b+3392, b+48, 2103000, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 0 {
		goto L
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c5
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
M:
	if base.I32_wrap_i64(B) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(ai) != 123 {
		goto i
	}
	goto h
c:
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bc
	Fn9869(m, b+1312, b+1024, b+1008)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	B = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if B != 1 {
		goto M
	}
	aj = ai
	goto o
u:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	dC = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(dC, float64(1))
	goto v
k:
	I = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(I+-1) {
		goto N
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l8)))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto n
	}
f:
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bK
	q = 2
	Fn9120(m, b+3392, q)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bM
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	d = r + base.I32_trunc_sat_f64_u(dE)
	aE = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = dF
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bN)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(q)
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	if s != 0 {
		goto O
	}
	aF = Fn10115(m, 125320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aF)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	Fn9394(m, b+3392, b+608, 2102496, b+592)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
P:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto Q
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	Fn10004(m, l0, b+576, b+560)
	a = m.M
	goto b
w:
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.F64_ne(dD, float64(-1)) != 0 {
		goto x
	}
	goto k
n:
	bx = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = by
	Fn10157(m, b+1264, b+704, 125272, 2694840)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bI
	Fn9933(m, b+3392, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto f
N:
	if I == 0 {
		goto f
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bw
	aB = Fn10003(m, b+720)
	a = m.M
	if aB == 0 {
		goto f
	}
	goto n
O:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	goto P
Q:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bW
	goto b
z:
	if K == 1 {
		t = b + 1296
		goto R
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b7
	Fn9067(m, b+3392, b+544)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	t = b + 3392
R:
	dG = *(*float64)(unsafe.Add(a, uint32(t)))
	if l == 1 {
		u = l5
		goto S
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b9
	Fn9067(m, b+3376, b+528)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = b + 3376
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	dH = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_sub(dG, dH)
	goto A
F:
	if base.F64_gt(h, float64(1.114111e+06)) == 0 {
		j = h
		i = 1
		goto d
	}
	goto H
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
D:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	dK = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(dK, float64(1))
	goto E
m:
	cI = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cL
	Fn10157(m, b+1280, b+144, 125696, 2695920)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	cM = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	Fn9933(m, b+3392, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto e
I:
	if U == 0 {
		goto e
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	aU = Fn10003(m, b+160)
	a = m.M
	if aU == 0 {
		goto e
	}
	goto m
J:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto K
L:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	goto b
j:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dl
	Fn10157(m, b+3392, b+864, 125304, 2695992)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ad
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = do
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	Fn10157(m, b+3392, b+848, 125312, 2696064)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = af
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l5))) = af
	j = dO
	i = ad
	goto d
q:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(A)
	goto r
s:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dA
	goto b
}
func Fn9184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bA, bB, b, c, d, bC, bD, bE, ai, bF, bG, bH, bI, aj, bJ, bK int32
	var bL, ak, al, bM, bN, bO, bP, T, g, bQ, bR, am, an, ao, ap, bS int32
	var bT, bU, bV, bW, aq, bX, bY, bZ, ar, as, b0, b1, U, V, at, au int32
	var av, b2, aw, y, b3, ax, t, b4, z, h, b5, ay, u, b6, b7, b8 int32
	var az, b9, aA, v, ca, cb, cc, aB, aC, cd, aD, E, ce, F, G, aE int32
	var A, aF, aG, B, W, cf, X, Y, cg, aH, aI, ch, aJ, ci, cj, aK int32
	var aL, ck, aM, H, aN, aO, cl, aP, I, cm, J, K, aQ, C, aR, aS int32
	var D, Z, cn, aa, ab, co, aT, aU, cp, cq, cr, cs, ct, aV, ac, cu int32
	var L, cv, cw, cx, aW, cy, cz int32
	var f, cA, cB, aX, l, aY, ad, cC, cD, aZ, a0, cE, cF, cG, a1, cH int64
	var cI, a2, cJ, cK, cL, cM, cN, a3, n, a4, a5, a6, a7, a8, a9, i int64
	var ba, cO, cP, cQ, cR, cS, cT, bb, bc, bd, cU, cV, be, bf, cW, cX int64
	var cY, cZ, bg, o, bh, bi, c0, bj, p, bk, c1, c2, bl, N, c3, bm int64
	var q, bn, c4, c5, c6, c7, c8, bo, c9, da, db, ae, r, dc, dd, de int64
	var df, dg, dh, di, bp, dj, dk, dl, dm, w, dn, do, bq, dp, dq, dr int64
	var af, br, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, bs, s, bt, bu, bv, O, dJ, dK, bw int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, bx, e, ag, P, dV, Q float64
	var j, dW, x, by, R, dX, S, k, ah, bz float64
	_ = b5
	bA = 0
	f = 0
	bB = m.G0
	b = bB - 912
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cB
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dL = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = c + base.I32_trunc_sat_f64_u(dL)
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if bC == bA {
		goto D
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD != 0 {
		goto E
	}
D:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aX
c:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	cC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cC
	if base.I32_wrap_i64(ad) != 4 {
		goto F
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cD
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4607182418800017408
	a0 = aZ & 4294967295
	if a0 == 4 {
		a1 = a0
		goto G
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cF
	Fn9067(m, b+864, b+528)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+872)))
	a1 = cG
G:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cI
	Fn9067(m, b+896, b+512)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a2
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cJ
	if base.I32_wrap_i64(a2) != 4 {
		goto p
	}
	if a1 != 4 {
		goto p
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+864))
	dN = *(*float64)(unsafe.Add(a, uint32(b)+880))
	Fn9010(m, b+816, 1, dM, dN)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
H:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cN
	dP = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Fn10112(m, base.I32_trunc_sat_f64_u(dP), 0, b+496)
	a = m.M
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_ne(dQ, float64(0)) != 0 {
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bJ) < 2 {
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 < uint32(bK) {
		goto K
	}
J:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a3
d:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a5
	if l2 != 3 {
		goto L
	}
	al = 0
	bM = Fn10106(m, al, al)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(bM)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a7
	a8 = 4680765585221484544
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a8
	a9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a9
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	ba = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	cO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	Fn9114(m, b+784, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cS
	bO = 7
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	T = Fn10049(m, bP, bO)
	a = m.M
	g = c + T
	*(*int64)(unsafe.Add(a, uint32(g))) = 281474976972804
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(T)
	bQ = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bQ)
	bR = 514
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(bR)
	cT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(cT)
	am = T + 16
	an = 2147483647
	if uint32(am) < uint32(an) {
		goto M
	}
	ao = an
N:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ao
	bb = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bb
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bb
	dR = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = dR
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if ap != 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = -536561674351552
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = -536561674351584
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = -536561674351640
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = 9011666020728836
	bc = 4701760209998053376
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bc
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	cU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cV
	Fn9394(m, b+896, b+112, 2098104, b+96)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
P:
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = be
	bf = 4678331816233402368
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	cW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	cY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
	Fn9304(m, b+896, b+80, b+64, b+48)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	L = b + 784
q:
	dH = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dI
Q:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cv) < 3 {
		goto R
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(cw) {
		goto S
	}
R:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bs
e:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bv
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dK
	Fn9870(m, b+896, b+32, b+16, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
I:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	m.G0 = b + 912
	return
E:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bE)))
	if l == 0 {
		aY = 0
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = aY
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = aY
		goto c
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = l
		goto c
	}
	if l&4398046511104 != 0 {
		ai = b + 896
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto c
p:
	Fn10017(m, 42, 6552)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if ad == 1 {
		aj = b + 832
		goto T
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cL
	Fn9067(m, b+896, b+544)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aj = b + 896
T:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	dO = *(*float64)(unsafe.Add(a, uint32(aj)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_add(dO, float64(-1))
	goto H
a:
	return
K:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+bL)+8))
	if n == 0 {
		a4 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = a4
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = a4
		goto d
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = n
		goto d
	}
	if n&4398046511104 != 0 {
		ak = b + 896
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto d
L:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bU) < 4 {
		goto U
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 3 < uint32(bV) {
		goto V
	}
U:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bg
f:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bi
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c0
	if base.I32_wrap_i64(bi) != 0 {
		goto W
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(dS) == 0 {
		goto Q
	}
W:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bX) < 4 {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 3 < uint32(bY) {
		goto Y
	}
X:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bj
g:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 72
	dT = *(*float64)(unsafe.Add(a, uint32(b)+832))
	as = base.I32_trunc_sat_f64_u(dT)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(as)
	b0 = 7
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	U = Fn10049(m, b1, b0)
	a = m.M
	V = c + U
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(V))) = 281474976972800
	at = U + 16
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto Z
	}
	av = au
aa:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(U)
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bl
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	Fn9306(m, b+896, b+480, b+464)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aw = b + 752
	y = c + as
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b3 == 0 {
		L = aw
		goto q
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ax = base.I32_trunc_sat_f64_u(dU)
	t = c + ax
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	bx = base.F64_convert_i32_u(ax)
	z = base.I32_wrap_i64(bm)
	h = 0
	e = float64(0)
ab:
	b5 = base.B2i32(-1 < h)
	if -1 < h {
		u = h
		goto ac
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto ad
	}
	ay = 0
ae:
	u = ay
ac:
	if 2147483646 < uint32(u) {
		goto r
	}
	if base.F64_ne(e, base.F64_convert_i32_u(u)) != 0 {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(b6) <= uint32(u) {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(b7) <= uint32(u) {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+b8+u<<3)))
	if q == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(q) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = q
k:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = da
ag:
	db = int64(*(*uint32)(unsafe.Add(a, uint32(b)+824)))
	if 80 < z {
		goto ah
	}
	if z == 67 {
		goto s
	}
	if base.B2i32(z == 72) == 0 {
		goto t
	}
	if -1 < h {
		v = h
		goto ai
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto aj
	}
	aA = 0
ak:
	v = aA
ai:
	if 2147483646 < uint32(v) {
		goto u
	}
	if base.F64_ne(e, base.F64_convert_i32_u(v)) != 0 {
		goto u
	}
	ag = float64(0)
	ae = 0
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ca) <= uint32(v) {
		w = ae
		x = ag
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(cb) <= uint32(v) {
		w = ae
		x = ag
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+cc+v<<3)))
	if r == 0 {
		w = ae
		x = ag
		goto b
	}
	if 18444492273895866367 < uint64(r) {
		goto al
	}
	w = 1
	x = base.F64_reinterpret_i64(r)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = x
l:
	if db != 1 {
		goto am
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dA
	Fn9292(m, b+896, b+240, b+224, b+208)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
an:
	aV = h + 1
	if aV < h {
		goto ao
	}
	ac = aV
ap:
	bz = base.F64_convert_i32_s(ac)
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(bz, base.F64_convert_i32_u(cu)) != 0 {
		h = ac
		e = bz
		goto ab
	}
	L = aw
	goto q
M:
	ao = am
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ap)
	goto P
V:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+bW)+24))
	if o == 0 {
		bh = 0
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = bh
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = bh
		goto f
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = o
		goto f
	}
	if o&4398046511104 != 0 {
		aq = b + 896
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+bZ)+24))
	if p == 0 {
		bk = 0
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = bk
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = bk
		goto g
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = p
		goto g
	}
	if p&4398046511104 != 0 {
		ar = b + 896
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto g
Z:
	av = at
	goto aa
ad:
	ay = -1
	goto ae
j:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bo
	goto k
r:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = e
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bn
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c6
	Fn9290(m, b+896, b+448, b+432)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c8
	goto ag
af:
	if q&4398046511104 != 0 {
		az = b + 896
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto k
t:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = e
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = br
	ds = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = br
	du = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = du
	Fn9290(m, b+736, b+320, b+304)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto l
aq:
	if -1 < h {
		H = h
		goto ar
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto as
	}
	aM = 0
at:
	H = aM
ar:
	by = float64(0)
	bq = 0
	if base.F64_ne(e, base.F64_convert_i32_u(H)) != 0 {
		af = bq
		ah = by
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if aN != -1 {
		aU = aN
		goto au
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dq
	aO = b + 416
	R = float64(0)
	cl = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = *(*float64)(unsafe.Add(a, uint32(aO)))
	I = aP + base.I32_trunc_sat_f64_u(dX)
	cm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	K = *(*int32)(unsafe.Add(a, uint32(aP+(cm-J)+-4)))
	if K < cl {
		k = R
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if -1 < aQ {
		ab = aQ
		goto w
	}
	dr = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	C = base.I32_wrap_i64(dr)
	if 83 <= C {
		goto av
	}
	D = 1
m:
	Z = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if -1 < Z {
		goto aw
	}
	if K < J {
		k = R
		goto h
	}
	S = base.F64_floor(base.F64_div(base.F64_convert_i32_s(K-J), base.F64_convert_i32_u(D)))
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto x
	}
	aa = base.I32_trunc_sat_f64_s(S)
ax:
	if aa < 0 {
		k = R
		goto h
	}
	ab = aa
w:
	k = base.F64_convert_i32_u(ab)
h:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto y
	}
	aT = base.I32_trunc_sat_f64_s(k)
ay:
	aU = aT
au:
	if uint32(aU) <= uint32(H) {
		af = bq
		ah = by
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c+cp+H)+4)))
	af = 1
	ah = base.F64_convert_i32_u(cq)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ah
	goto l
n:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = do
	goto l
az:
	if bm&4294967295 != 195 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 195
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(e, bx)))+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(cj<<3 + 704)
	goto n
z:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+904))
	dW = *(*float64)(unsafe.Add(a, uint32(b)+896))
	w = dm
	x = dW
	goto b
u:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = e
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bp
	dj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	dl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dl
	Fn9290(m, b+896, b+352, b+336)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto z
al:
	if r&4398046511104 == 0 {
		goto aB
	}
	aJ = b + 896
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	goto z
s:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = e
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if aB != -1 {
		aI = aB
		goto aC
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dd
	aC = b + 400
	P = float64(0)
	cd = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	dV = *(*float64)(unsafe.Add(a, uint32(aC)))
	E = aD + base.I32_trunc_sat_f64_u(dV)
	ce = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	G = *(*int32)(unsafe.Add(a, uint32(aD+(ce-F)+-4)))
	if G < cd {
		j = P
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if -1 < aE {
		Y = aE
		goto A
	}
	de = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	A = base.I32_wrap_i64(de)
	if 83 <= A {
		goto aD
	}
	B = 1
o:
	W = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if -1 < W {
		goto aE
	}
	if G < F {
		j = P
		goto i
	}
	Q = base.F64_floor(base.F64_div(base.F64_convert_i32_s(G-F), base.F64_convert_i32_u(B)))
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto B
	}
	X = base.I32_trunc_sat_f64_s(Q)
aF:
	if X < 0 {
		j = P
		goto i
	}
	Y = X
A:
	j = base.F64_convert_i32_u(Y)
i:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto C
	}
	aH = base.I32_trunc_sat_f64_s(j)
aG:
	aI = aH
aC:
	if h < 0 {
		goto aH
	}
	if base.F64_ge(e, base.F64_convert_i32_s(aI)) == 0 {
		goto az
	}
aH:
	df = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = di
	Fn9290(m, b+880, b+384, b+368)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto n
ah:
	if z == 81 {
		goto aq
	}
	if base.B2i32(z == 195) == 0 {
		goto t
	}
	goto s
aj:
	aA = -1
	goto ak
aD:
	if !(85 <= uint32(A)) {
		B = 2
		goto o
	}
	if !(87 <= uint32(A)) {
		B = 4
		goto o
	}
	if A == 90 {
		goto aI
	}
	aF = 8
aJ:
	if A == 89 {
		goto aK
	}
	aG = aF
aL:
	B = aG
	goto o
aI:
	aF = 4
	goto aJ
aK:
	aG = 2
	goto aL
B:
	cf = Fn10005(m, Q)
	a = m.M
	X = cf
	goto aF
aE:
	if W*B+F <= G {
		Y = W
		goto A
	}
	j = P
	goto i
C:
	cg = Fn10005(m, j)
	a = m.M
	aH = cg
	goto aG
aB:
	w = int64(uint64(r)>>43) & 255
	x = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto b
aA:
	aK = Fn10049(m, b4, 67)
	a = m.M
	aL = c + aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = 1
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(e, e), bx)))+4)))
	*(*uint16)(unsafe.Add(a, uint32(aL)+4)) = uint16(ck)
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(aK)
	goto n
as:
	aM = -1
	goto at
av:
	if !(85 <= uint32(C)) {
		D = 2
		goto m
	}
	if !(87 <= uint32(C)) {
		D = 4
		goto m
	}
	if C == 90 {
		goto aM
	}
	aR = 8
aN:
	if C == 89 {
		goto aO
	}
	aS = aR
aP:
	D = aS
	goto m
aM:
	aR = 4
	goto aN
aO:
	aS = 2
	goto aP
x:
	cn = Fn10005(m, S)
	a = m.M
	aa = cn
	goto ax
aw:
	if Z*D+J <= K {
		ab = Z
		goto w
	}
	k = R
	goto h
y:
	co = Fn10005(m, k)
	a = m.M
	aT = co
	goto ay
am:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dG
	Fn9292(m, b+896, b+288, b+272, b+256)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto an
ao:
	ac = 2147483647
	goto ap
S:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+cx)+16))
	if s == 0 {
		bt = 0
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = bt
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = bt
		goto e
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = s
		goto e
	}
	if s&4398046511104 != 0 {
		aW = b + 896
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto e
}
