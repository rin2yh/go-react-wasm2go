package p201

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p200"
	"unsafe"
)

func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, F, f, g, aT, h, t, aU, G, H int32
	var I, aV, aW, J, i, aX, j, u, aY, K, L, N, aZ, a0, O, a1 int32
	var a2, P, a3, e, Q, k, a4, l, v, a5, R, S, T, a6, a7, U int32
	var n, a8, o, w, a9, V, W, X, ba, bb, d, Y, p, bc, q, x int32
	var bd, Z, aa, ab, be, bf, ac, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, ad, r, bs, s, y, bt, ae, af, ag, bu, bv, bw, bx int32
	var by int32
	var c, ah, bz, bA, bB, bC, bD, bE, ai, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, z, A, aj, ak, bN, bO, bP, bQ, bR, bS, al, am, bT, bU, an int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, B, C, ao, ap, b3, b4, b5, b6 int64
	var b7, b8, aq, ar, b9, ca, cb, cc, cd, ce, cf, cg, D, E, as, at int64
	var ch, ci, au, cj, ck, cl, av, cm, cn, co, cp, cq, cr, aw, ax, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, ay, az, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, aA, aB, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, aC, aD, c2, c3, aE, aF, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, dd, aG int64
	var de, aH, aI, df, dg, dh, di, aJ, aK, dj, dk, dl, dm, dn, do, dp float64
	var aL, aM, dq, dr float64
	aN = m.G0
	b = aN - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aO-(b+1104)) < 131073 {
		goto d
	}
	Fn8678(m, b+1104)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ah == c {
		goto e
	}
	if ah != 7 {
		goto p
	}
	de = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(de) == 0 {
		goto e
	}
p:
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	Fn10157(m, b+1072, b+800, 153848, 3857928)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bE
	Fn10157(m, b+1056, b+784, 124360, 3858000)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(ai+-1) {
		goto q
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto f
	}
b:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(an+-1) {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		e = O
		goto g
	}
	d = O
c:
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cc
	Y = 0
	dn = *(*float64)(unsafe.Add(a, uint32(l3)))
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cd == 7 {
		goto s
	}
	p = Y
t:
	if p == 0 {
		q = Y
		goto u
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = bc
u:
	if q == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[2])))
	if int32(uint32(x)>>16) != q {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	Z = d + bd
	aa = x & 65535
	ab = aa << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ce
	do = *(*float64)(unsafe.Add(a, uint32(Z+ab+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = do
v:
	D = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = D
	as = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as
	Fn9870(m, b+928, b+496, b+480, b+464)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(l1)
	ac = d + l1
	au = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	dp = *(*float64)(unsafe.Add(a, uint32(ac)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cj
	Fn10157(m, b+1040, b+448, 445128, 3858432)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if bh != 6 {
		goto w
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cl
	Fn8778(m, b+864, b+320)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(av+-1) {
		goto x
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto i
	}
j:
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cN
	Fn10157(m, b+992, b+176, 170264, 3858648)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	aB = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aB
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	cS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cQ
	Fn9876(m, b+1008, b+160, b+144, b+128, b+112)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
y:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cV
z:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cX
	ad = 0
	dq = *(*float64)(unsafe.Add(a, uint32(l3)))
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cY == 7 {
		goto A
	}
	r = ad
B:
	if r == 0 {
		s = ad
		goto C
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = bs
C:
	if s == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+s<<2&28)+uint32(_consts[3])))
	if int32(uint32(y)>>16) != s {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	ae = d + bt
	af = y & 65535
	ag = af << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cZ
	dr = *(*float64)(unsafe.Add(a, uint32(ae+ag+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dr
D:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aC
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	Fn10157(m, b+928, b+80, 127912, 3858792)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aF
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c6
	Fn9870(m, b+928, b+64, b+48, b+32)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = db
	Fn224(m, b+928, b+16, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if by == 0 {
		goto E
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dd
F:
	m.G0 = b + 3152
	return
a:
	return
e:
	Fn10017(m, 42, 96968)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bI
	F = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	df = *(*float64)(unsafe.Add(a, uint32(l3)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bJ == 7 {
		goto G
	}
	g = F
H:
	if g == 0 {
		h = F
		goto I
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = aT
I:
	if h == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[4])))
	if int32(uint32(t)>>16) != h {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	G = f + aU
	H = t & 65535
	I = H << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bK
	dg = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dg
J:
	z = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = z
	aj = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = A
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aj
	Fn9870(m, b+928, b+736, b+720, b+704)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	J = 0
	dh = *(*float64)(unsafe.Add(a, uint32(l3)))
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bP == 7 {
		goto K
	}
	i = J
L:
	if i == 0 {
		j = J
		goto M
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(f+i)+6)))
	j = aX
M:
	if j == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(f+j<<2&28)+uint32(_consts[5])))
	if int32(uint32(u)>>16) != j {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f+i)+12))
	K = f + aY
	L = u & 65535
	N = L << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bQ
	di = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = di
N:
	al = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bU
	Fn9881(m, b+928, b+672, b+656)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
q:
	if ai == 0 {
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bG
	aS = Fn10003(m, b+768)
	a = m.M
	if aS == 0 {
		goto b
	}
	goto f
G:
	g = base.I32_trunc_sat_f64_u(df)
	goto H
l:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bM
	Fn9162(m, b+928, b+752, 444072, 3858072)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto J
K:
	i = base.I32_trunc_sat_f64_u(dh)
	goto L
m:
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bS
	Fn9162(m, b+928, b+688, 444040, 3858144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto N
g:
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bY
	Q = 0
	dj = *(*float64)(unsafe.Add(a, uint32(l3)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bZ == 7 {
		goto O
	}
	k = Q
P:
	if k == 0 {
		l = Q
		goto Q
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(e+k)+6)))
	l = a4
Q:
	if l == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+l<<2&28)+uint32(_consts[6])))
	if int32(uint32(v)>>16) != l {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+k)+12))
	R = e + a5
	S = v & 65535
	T = S << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b0
	dk = *(*float64)(unsafe.Add(a, uint32(R+T+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dk
R:
	B = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = B
	ao = 4684526189866385408
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = C
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ao
	Fn9870(m, b+928, b+608, b+592, b+576)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	U = 0
	dl = *(*float64)(unsafe.Add(a, uint32(l3)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b5 == 7 {
		goto S
	}
	n = U
T:
	if n == 0 {
		o = U
		goto U
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(e+n)+6)))
	o = a8
U:
	if o == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+o<<2&28)+uint32(_consts[7])))
	if int32(uint32(w)>>16) != o {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	V = e + a9
	W = w & 65535
	X = W << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b6
	dm = *(*float64)(unsafe.Add(a, uint32(V+X+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dm
V:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aq
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ca
	Fn9881(m, b+928, b+544, b+528)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = e
	goto c
r:
	if an == 0 {
		a1 = *(*int32)(unsafe.Add(a, _consts[1]))
		d = a1
		goto c
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bW
	a2 = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = Fn10003(m, b+640)
	a = m.M
	if a3 == a2 {
		d = P
		goto c
	}
	e = P
	goto g
O:
	k = base.I32_trunc_sat_f64_u(dj)
	goto P
n:
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b2
	Fn9162(m, b+928, b+624, 444072, 3858216)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto R
S:
	n = base.I32_trunc_sat_f64_u(dl)
	goto T
o:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b8
	Fn9162(m, b+928, b+560, 444040, 3858288)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto V
s:
	p = base.I32_trunc_sat_f64_u(dn)
	goto t
h:
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cg
	Fn9162(m, b+928, b+512, 444056, 3858360)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto v
w:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cB
	Fn10157(m, b+960, b+432, 96720, 6221040)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cD
	Fn10157(m, b+944, b+416, 170264, 6221112)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ay
	az = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = az
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	cK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	Fn9933(m, b+1024, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto z
i:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cp
	Fn10157(m, b+992, b+288, 96720, 3858504)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cr
	Fn10157(m, b+976, b+272, 170264, 3858576)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aw
	ax = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ax
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	Fn9933(m, b+1008, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto y
x:
	if av == 0 {
		goto j
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	bi = Fn10003(m, b+304)
	a = m.M
	if bi == 0 {
		goto j
	}
	goto i
A:
	r = base.I32_trunc_sat_f64_u(dq)
	goto B
k:
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	Fn9162(m, b+928, b+96, 443768, 3858720)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto D
E:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto F
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, aD, b, d, y, c, j, aE, aF, aG, aH, aI, k, z, aJ, l int32
	var aK, aL, A, B, aM, aN, C, n, o, g, D, aO, aP, E, aQ, F int32
	var aR, G, H, I, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, J, a6, a7, K, p, q, h, L, a8, a9, N, ba, O, bb int32
	var P, Q, R, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, S, T, bv, bw, U, r, s, i, V, bx int32
	var by, W, bz, X, bA, Y, Z, f, aa, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ab, bS, bT, ac, ad, t int32
	var ae, af, bU, u, bV, bW, bX, bY, bZ, b0 int32
	var e, ag, ah, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ai, cb, cc int64
	var cd, aj, ak, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, al, am, co int64
	var cp, cq, cr, v, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, an int64
	var ao, cD, cE, cF, cG, cH, cI, cJ, cK, ap, aq, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, ar, as, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, w, dd, de, df, at, au, dg int64
	var dh, di, dj, dk, dl, av, aw, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, ax, ay, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, az, aA, aB, aC float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aN, aO, a1, a3, a5, a7, a8, bj, bm, bu, bw, bx, bI, bK, bM
	_, _ = bX, bZ
	x = 0
	aD = m.G0
	b = aD - 3216
	m.G0 = b
	d = l5 + 8
	y = -1
	c = x
	j = x
r:
	switch y + -1 {
	case 0:
		I = j
		goto f
	case 1:
		f = c
		aa = j
		goto g
	case 2:
		R = j
		goto h
	default:
	}
	if 33030144 <= uint32(b+1152) {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aE-(b+1152)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	Fn8678(m, b+1152)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ag == e {
		goto s
	}
	if ag != 7 {
		goto j
	}
	dH = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(dH) != 0 {
		goto j
	}
s:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ah
t:
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b6
	aH = Fn10129(m, b+760, 311872, 11)
	a = m.M
	if aH == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	Fn9120(m, b+1008, 2)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	k = Fn10049(m, aI, 72)
	a = m.M
	z = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	l = aJ + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ca
	Fn10109(m, k, z, b+744)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(k)
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ai
	Fn9309(m, l5, b+728, b+712)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = A + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = B
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	if A < aM {
		F = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	aN = 0
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	if C <= n {
		D = n
		goto v
	}
	o = n
w:
	if o != 0 {
		goto x
	}
	g = 8
y:
	if g < C {
		o = g
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = g
	D = g
v:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	E = Fn8674(m, aP, D*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = E
	if E != 0 {
		goto z
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 3216
	return
A:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = b0 + -1
	goto b
B:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dG
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bY + -1
	goto b
a:
	bT = int32(m.ExcTag)
	dE = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bT == 0 {
		goto C
	}
	m.ExcPending = 1
D:
	return
l:
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bS == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = ab
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dD
	Fn10004(m, l0, b+136, b+120)
	a = m.M
	goto A
d:
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dx
	Fn10157(m, b+1072, b+184, 134064, 3652728)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if bP != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	Fn10017(m, 42, 96824)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto c
g:
	if aa != 0 {
		goto F
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if bB != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	db = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dc
	Fn10157(m, b+912, b+360, 262216, 3652512)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = w
	dd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dd
	if 1 < uint64(w+-1) {
		goto H
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto m
	}
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	cX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	Fn657(m, b+800, l1, b+104, b+88)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	Fn10157(m, b+1072, b+72, 244040, 3653016)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c4
	Fn9881(m, b+1056, b+56, b+40)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if br == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c8
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto b
h:
	if R != 0 {
		goto J
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bc != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
f:
	if I != 0 {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aS != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	Fn10017(m, 42, 96824)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b2
	Fn10157(m, b+1120, b+776, 139232, 3650784)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b4
	goto t
k:
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	G = aR + F*164 + -164
	H = b + 796
	if H == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = 0
	goto f
z:
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	F = aQ
	goto k
x:
	g = o << 1
	goto y
N:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a5 = 0
	cB = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cC
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	a6 = *(*int32)(unsafe.Add(a, _consts[10]))
	if J <= a6 {
		O = J
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	a7 = 0
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if K <= p {
		L = p
		goto O
	}
	q = p
P:
	if q != 0 {
		goto Q
	}
	h = 8
R:
	if h < K {
		q = h
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = h
	L = h
O:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[11]))
	N = Fn8674(m, a9, L*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = N
	if N != 0 {
		goto S
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aj
	ak = 4684027286465282048
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	ce = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	Fn9166(m, b+976, b+536, 139232, b+520, 3650856, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cl
	Fn657(m, b+1104, l1, b+504, b+488)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cn
	Fn10157(m, b+944, b+472, 244040, 3652368)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = am
	co = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cp
	Fn9881(m, b+1088, b+456, b+440)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cr
	Fn10157(m, b+928, b+424, 262192, 3652440)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = v
	cs = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cs
	if 1 < uint64(v+-1) {
		goto T
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) != 1 {
		goto e
	}
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cy
	Fn10004(m, l0, b+392, b+376)
	a = m.M
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = a2 + -1
	goto b
T:
	if v == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cu
	aZ = Fn10003(m, b+408)
	a = m.M
	if aZ == 0 {
		goto e
	}
	goto U
V:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cA
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = a4 + -1
	goto b
n:
	bb = *(*int32)(unsafe.Add(a, _consts[11]))
	P = bb + O*164 + -164
	Q = b + 796
	if Q == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = 0
	goto h
S:
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	O = ba
	goto n
Q:
	h = q << 1
	goto R
W:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bn + -1
	goto b
X:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cW
	goto o
J:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bk + -1
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cU
	Fn10015(m, b+696)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
K:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	ao = 4684026736709468160
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	cD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = an
	Fn9166(m, b+848, b+680, 139232, b+664, 3652872, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	cH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cK
	Fn657(m, b+816, l1, b+648, b+632)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	Fn10157(m, b+1072, b+616, 244040, 3652944)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cO
	Fn9881(m, b+1056, b+600, b+584)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bi == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = c
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cS
	Fn10004(m, l0, b+568, b+552)
	a = m.M
	goto o
I:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = da
	goto b
m:
	bu = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = S + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = T
	bv = *(*int32)(unsafe.Add(a, _consts[10]))
	if S < bv {
		X = T
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	bw = 0
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	if U <= r {
		V = r
		goto Y
	}
	s = r
Z:
	if s != 0 {
		goto aa
	}
	i = 8
ab:
	if i < U {
		s = i
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = i
	V = i
Y:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[11]))
	W = Fn8674(m, by, V*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = W
	if W != 0 {
		goto ac
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if w == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	de = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = df
	bt = Fn10003(m, b+344)
	a = m.M
	if bt == 0 {
		goto d
	}
	goto m
p:
	bA = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = bA + X*164 + -164
	Z = b + 796
	if Z == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	f = d
	aa = 0
	goto g
ac:
	bz = *(*int32)(unsafe.Add(a, _consts[9]))
	X = bz
	goto p
aa:
	i = s << 1
	goto ab
ad:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bN + -1
	ab = f
	goto l
G:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = at
	au = 4684026736709468160
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = f
	dg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	Fn9166(m, b+1072, b+328, 139232, b+312, 3652584, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = f
	di = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dl
	Fn657(m, b+880, l1, b+296, b+280)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	Fn10157(m, b+1056, b+264, 244040, 3652656)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = f
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dp
	Fn9881(m, b+1040, b+248, b+232)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bH != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+3212)) = f
		dq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = dq
		dr = *(*int64)(unsafe.Add(a, uint32(b)+1040))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = dr
		ds = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = ds
		dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = dt
		Fn10004(m, l0, b+216, b+200)
		a = m.M
		bI = 0
		bJ = *(*int32)(unsafe.Add(a, _consts[9]))
		*(*int32)(unsafe.Add(a, _consts[9])) = bJ + -2
		goto b
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bL + -2
	goto b
E:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ax
	ay = 4684026736709468160
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = d
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	Fn9166(m, b+1056, b+168, 139232, b+152, 3652800, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ab = d
	goto l
C:
	ac = int32(dE)
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = b + 796
	af = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if af == 0 {
		goto q
	}
	if ae == 0 {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if bU == ae {
		goto ae
	}
	u = 0
af:
	if u != 0 {
		bV = *(*int32)(unsafe.Add(a, uint32(b)+3212))
		y = u
		c = bV
		j = ad
		goto r
	}
	Fn66(m, t, ad)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	u = af
	goto af
}
func Fn1376(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aV, b, aW, aX, s, R, S, e, p, T, t, aY, aZ, a0, a1, a2 int32
	var a3, u, a4, U, a5, a6, a7, a8, a9, ba, V, z, W, v, A, X int32
	var bb, Y, B, C, D, g, h, E, bc, bd, be, Z, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var n, bz, d, aa, ab, bA, F, bB, ac, ad, ae, i, bC, bD, bE, af int32
	var bF, bG, bH, bI, G, bJ, ag, w, bK, bL, bM, ah, x, ai, aj, H int32
	var bN, bO, q, ak, al, bP, bQ, bR, am, an, ao, ap, aq, bS, ar, as int32
	var bT, bU, at, y, bV int32
	var c, I, bW, bX, bY, bZ, au, b0, b1, b2, b3, j, av, aw, b4, b5 int64
	var b6, b7, b8, b9, ax, ca, cb, J, cc, cd, ce, cf, ay, cg, ch, ci int64
	var cj, ck, az, aA, cl, cm, cn, co, cp, aB, aC, cq, cr, aD, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, aE, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, r, aF, cT, cU, cV, cW int64
	var cX, k, cY, K, aG, cZ, c0, L, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, aH, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, aI, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, N, dJ, dK, dL, dM, dN, dO, aJ, aK, dP int64
	var dQ int64
	var dR, dS, dT, aL, aM, o, aN, aO, dU, aP, aQ, dV, f, dW, aR, dX float64
	var dY, aS, dZ, O, d0, d1, d2, d3, l, d4, d5, aT, P, aU, d6, d7 float64
	var Q float64
	_, _ = a0, a7
	aV = m.G0
	b = aV - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+944)) < 131073 {
		goto k
	}
	Fn8678(m, b+944)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
k:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if I == c {
		goto y
	}
	dR = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(dR)
	if I != 7 {
		goto l
	}
	if s != 0 {
		goto l
	}
y:
	R = b + 928
	Fn9120(m, R, 2)
	a = m.M
	y = R
m:
	dP = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dQ
	m.G0 = b + 2992
	return
a:
	return
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn9120(m, b+928, 2)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bW
	bY = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bZ
	S = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	au = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	if au != 7 {
		u = S
		goto g
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+928))
	p = base.I32_trunc_sat_f64_u(dS)
	T = e + p
	t = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if t == 0 {
		u = p
		goto g
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b1
	aY = Fn9094(m, b+688)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		u = p
		goto g
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*int32)(unsafe.Add(a, _consts[14]))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a2+t*24)+22)))
	if a3 == 0 {
		goto A
	}
	u = p
g:
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b3
	Fn8826(m, b+768, b+672)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+768))
	U = base.I32_trunc_sat_f64_u(dT)
	a5 = *(*int32)(unsafe.Add(a, uint32(e+U)))
	V = S
	z = u
	W = U
	v = 65536
	A = a5
B:
	X = b + 912
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	if A == 0 {
		y = X
		goto m
	}
	Y = e + z
	B = e + W
	C = e + s
	D = base.I32_wrap_i64(I)
	g = V + e + 9
	h = 0
	E = e
C:
	if v != 65536 {
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bc) <= uint32(h) {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bd) <= uint32(h) {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = *(*int64)(unsafe.Add(a, uint32(E+be)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j
i:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b5
F:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+6)))
	if v == bh {
		goto d
	}
	if au != 7 {
		goto G
	}
	bi = *(*int32)(unsafe.Add(a, _consts[15]))
	if bi == bb {
		goto d
	}
G:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b9
	Fn9434(m, b+752, b+656, b+640)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ax+-1) {
		goto H
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto d
	}
b:
	at = h + 1
	if A != at {
		g = g + 12
		h = at
		E = E + 8
		goto C
	}
	y = X
	goto m
A:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = *(*int32)(unsafe.Add(a, _consts[14]))
	ba = *(*int32)(unsafe.Add(a, uint32(a8+a9+t*24)+8))
	V = ba + 8
	z = p
	W = 0
	v = t
	A = a6
	goto B
h:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aw
	goto i
D:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if bf&4 == 0 {
		goto b
	}
	av = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if av == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = av
	bg = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(bg)
	goto F
E:
	if j&4398046511104 != 0 {
		Z = b + 768
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+904))
	o = *(*float64)(unsafe.Add(a, uint32(b)+896))
	Fn9120(m, b+880, 2)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cd
	Fn10157(m, b+864, b+608, 96544, 2199840)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if bm != 6 {
		goto I
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cf
	Fn8778(m, b+736, b+512)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(ay+-1) {
		goto J
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto n
	}
o:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cz
	Fn9870(m, b+768, b+400, b+384, b+368)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cE
K:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cG
L:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(aE+-1) {
		goto M
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto p
	}
	goto b
H:
	if ax == 0 {
		goto b
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cb
	bk = Fn10003(m, b+624)
	a = m.M
	if bk == 0 {
		goto b
	}
	goto d
I:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	Fn10157(m, b+768, b+592, 96720, 6195912)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dU
	cq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cr
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	cs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cw
	Fn9876(m, b+848, b+576, b+560, b+544, b+528)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto L
n:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	Fn10157(m, b+816, b+480, 96720, 2953392)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ck
	az = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aA
	cl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cp
	Fn9876(m, b+832, b+464, b+448, b+432, b+416)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto K
J:
	if ay == 0 {
		goto o
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ch
	bn = Fn10003(m, b+496)
	a = m.M
	if bn == 0 {
		goto o
	}
	goto n
p:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cM
	Fn9879(m, b+720, b+336, b+320)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if cN != 1 {
		goto b
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_ne(dV, float64(-1)) != 0 {
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cP
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+904)))
	f = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if D == 72 {
		goto N
	}
	if D != 7 {
		goto O
	}
	if z != s {
		goto c
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+6)))
	if v != bv {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	if bw != base.I32_trunc_sat_f64_u(o) {
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.I32_wrap_i64(J) != bx {
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if by&1 != 0 {
		goto c
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cS
	n = b + 768
	bz = m.G0
	d = bz - 48
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	dW = *(*float64)(unsafe.Add(a, uint32(b+256)))
	ab = aa + base.I32_trunc_sat_f64_u(dW)
	bA = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	F = aa + bA
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+6)))
	if bB != 0 {
		goto P
	}
	ac = F + h*20
	aR = *(*float64)(unsafe.Add(a, uint32(ac)+8))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	if r != 58 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	aF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(d))) = aF
	Fn10127(m, d+32, d)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(n))) = cU
q:
	m.G0 = d + 48
	cW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cX
R:
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+840)))
	if cQ != 1 {
		goto S
	}
	G = base.I32_wrap_i64(aH)
	if G == 72 {
		goto T
	}
	if G == 81 {
		goto U
	}
	if G != 0 {
		goto V
	}
	Fn10017(m, 42, 96824)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if aE == 0 {
		goto b
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cI
	bt = Fn10003(m, b+352)
	a = m.M
	if bt == 0 {
		goto b
	}
	goto p
e:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = di
	goto R
c:
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = de
	Fn9878(m, b+768, b+240, b+224)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dg
	goto e
O:
	if D&-129 != 67 {
		goto c
	}
	if J != 1 {
		goto c
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c8
	Fn9060(m, b+768, b+208, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = da
	goto e
N:
	if J != 1 {
		goto c
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto r
	}
	i = base.I32_trunc_sat_f64_u(o)
W:
	if 2147483646 < uint32(i) {
		goto s
	}
	if base.F64_ne(o, base.F64_convert_i32_u(i)) != 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bC) <= uint32(i) {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bD) <= uint32(i) {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bE+i<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto X
	}
	L = 1
	O = base.F64_reinterpret_i64(k)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = O
	goto e
P:
	ad = h << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(F+h+ad&-64))))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cV
	dX = *(*float64)(unsafe.Add(a, uint32(F+ad+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(n))) = dX
	goto q
Q:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(n))) = aR
	goto q
r:
	if base.F64_gt(o, float64(0)) != 0 {
		goto Y
	}
	ae = 0
Z:
	i = ae
	goto W
Y:
	ae = -1
	goto Z
s:
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c4
	Fn9878(m, b+800, b+304, b+288)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(s)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cZ
	Fn9424(m, b+768, b+272, i)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	L = c0
	O = dZ
	goto t
X:
	if k&4398046511104 == 0 {
		goto aa
	}
	af = b + 768
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	dY = *(*float64)(unsafe.Add(a, uint32(b)+768))
	K = cY
	aS = dY
ab:
	if base.I32_wrap_i64(K) != 0 {
		L = K
		O = aS
		goto t
	}
	goto f
aa:
	K = int64(uint64(k)>>43) & 255
	aS = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto ab
S:
	if aH == 0 {
		goto z
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dO
	Fn9292(m, b+768, b+176, b+160, b+144)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aJ
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = Q
	goto b
V:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dH
	Fn9292(m, b+768, b+32, b+16, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	N = dI
	Q = d7
	goto j
U:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if aI != 1 {
		goto ac
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	l = d2
ad:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto u
	}
	x = base.I32_trunc_sat_f64_u(f)
ae:
	if base.F64_ne(f, base.F64_convert_i32_u(x)) != 0 {
		goto v
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ai = e + base.I32_trunc_sat_f64_u(d4)
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != -1 {
		aq = aj
		goto af
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dz
	H = b + 112
	bN = 0
	bO = m.G0
	q = bO - 16
	m.G0 = q
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	d5 = *(*float64)(unsafe.Add(a, uint32(H)))
	al = ak + base.I32_trunc_sat_f64_u(d5)
	bP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(bP-bQ+ak)))
	if bR&2147483647 == 2147483646 {
		ap = bN
		goto ag
	}
	dA = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dB
	am = Fn9061(m, q)
	a = m.M
	an = 0
	if an < am {
		goto ah
	}
	ao = an
ai:
	ap = ao
ag:
	m.G0 = q + 16
	aq = ap
af:
	if uint32(aq) <= uint32(x) {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ak:
	*(*uint8)(unsafe.Add(a, uint32(e+bS+x)+4)) = uint8(as)
v:
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	N = aI
	Q = d6
	goto j
T:
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto w
	}
	w = base.I32_trunc_sat_f64_u(f)
al:
	if 2147483646 < uint32(w) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(w)) != 0 {
		goto x
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dk
	Fn10112(m, base.I32_trunc_sat_f64_u(d0), w, b+48)
	a = m.M
	dl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dm
am:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+792))
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	N = dt
	Q = d1
	goto j
w:
	if base.F64_gt(f, float64(0)) != 0 {
		goto an
	}
	ag = 0
ao:
	w = ag
	goto al
an:
	ag = -1
	goto ao
x:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	Fn9292(m, b+784, b+96, b+80, b+64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto am
ac:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if bL != 1 {
		goto ap
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dv
aq:
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	l = d3
	goto ad
ap:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dx
	Fn9062(m, b+768, b+128)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto aq
u:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ar
	}
	ah = 0
as:
	x = ah
	goto ae
ar:
	ah = -1
	goto as
ah:
	ao = am
	goto ai
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ar = 0
		goto at
	}
	aT = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aT)), l)
	if base.F64_lt(P, float64(0)) != 0 {
		goto au
	}
	aU = P
av:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
at:
	as = ar
	goto ak
au:
	aU = base.F64_add(P, aT)
	goto av
}
func Fn1612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, K, L, k, c, e, N, f, h, O, l, n, o, P, Q int32
	var p, d, q, r, R, S, i, s, t, T, g, j, U, u, v, w int32
	var V, W, X, Y, Z int32
	var x, aa, ab, ac, ad, y, z, ae, af, ag, ah, ai, A, B, aj, ak int64
	var al, am, an, ao, ap, C, D, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, E, F, aC, aD, aE, aF, G, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, H, I float64
	J = m.G0
	b = J - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aa == 7 {
		goto g
	}
	e = k
h:
	if e == 0 {
		f = k
		goto i
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = N
i:
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[16])))
	if int32(uint32(h)>>16) != f {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + O
	n = h & 65535
	o = n << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	aL = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aL
j:
	y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn9870(m, b+320, b+240, b+224, b+208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+320))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	p = 3
	Fn9120(m, b+336, p)
	a = m.M
	aN = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d = c + base.I32_trunc_sat_f64_u(aN)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ai)
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(q)
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = A
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if r != 0 {
		goto k
	}
	R = Fn10115(m, 290744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(R)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	Fn9394(m, b+320, b+192, 2219208, b+176)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
l:
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am == 7 {
		goto m
	}
	i = 0
n:
	s = c + i
b:
	t = 0
	if i == t {
		g = t
		goto o
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	g = T
o:
	if g == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+3298272+g<<2&28)))
	if int32(uint32(j)>>16) != g {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = c + U
	v = j & 65535
	w = v << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	aP = *(*float64)(unsafe.Add(a, uint32(u+w+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aP
p:
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	Fn9924(m, b+320, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aB
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	F = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn9166(m, b+320, b+48, 290720, b+32, 2219352, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn10157(m, b+272, b+16, 211112, 2219280)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(G+-1) {
		goto q
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+272))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto b
	}
f:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	m.G0 = b + 2416
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aK)
	goto h
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	Fn9162(m, b+320, b+256, 281152, 3298200)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(r)
	goto l
m:
	i = base.I32_trunc_sat_f64_u(aO)
	goto n
e:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	Fn9162(m, b+320, b+160, 281216, 3298272)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto p
q:
	if G == 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	Z = Fn10003(m, b)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto f
	goto f
}
func Fn2134(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aV, b, aW, aX, s, R, S, e, p, T, t, aY, aZ, a0, a1, a2 int32
	var a3, u, a4, U, a5, a6, a7, a8, a9, ba, V, z, W, v, A, X int32
	var bb, Y, B, C, D, g, h, E, bc, bd, be, Z, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var n, bz, d, aa, ab, bA, F, bB, ac, ad, ae, i, bC, bD, bE, af int32
	var bF, bG, bH, bI, G, bJ, ag, w, bK, bL, bM, ah, x, ai, aj, H int32
	var bN, bO, q, ak, al, bP, bQ, bR, am, an, ao, ap, aq, bS, ar, as int32
	var bT, bU, at, y, bV int32
	var c, I, bW, bX, bY, bZ, au, b0, b1, b2, b3, j, av, aw, b4, b5 int64
	var b6, b7, b8, b9, ax, ca, cb, J, cc, cd, ce, cf, ay, cg, ch, ci int64
	var cj, ck, az, aA, cl, cm, cn, co, cp, aB, aC, cq, cr, aD, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, aE, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, r, aF, cT, cU, cV, cW int64
	var cX, k, cY, K, aG, cZ, c0, L, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, aH, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, aI, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, N, dJ, dK, dL, dM, dN, dO, aJ, aK, dP int64
	var dQ int64
	var dR, dS, dT, aL, aM, o, aN, aO, dU, aP, aQ, dV, f, dW, aR, dX float64
	var dY, aS, dZ, O, d0, d1, d2, d3, l, d4, d5, aT, P, aU, d6, d7 float64
	var Q float64
	_, _ = a0, a7
	aV = m.G0
	b = aV - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+944)) < 131073 {
		goto k
	}
	Fn8678(m, b+944)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
k:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if I == c {
		goto y
	}
	dR = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(dR)
	if I != 7 {
		goto l
	}
	if s != 0 {
		goto l
	}
y:
	R = b + 928
	Fn9120(m, R, 2)
	a = m.M
	y = R
m:
	dP = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dQ
	m.G0 = b + 2992
	return
a:
	return
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn9120(m, b+928, 2)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bW
	bY = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bZ
	S = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	au = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	if au != 7 {
		u = S
		goto g
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+928))
	p = base.I32_trunc_sat_f64_u(dS)
	T = e + p
	t = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if t == 0 {
		u = p
		goto g
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b1
	aY = Fn9094(m, b+688)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		u = p
		goto g
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*int32)(unsafe.Add(a, _consts[14]))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a2+t*24)+22)))
	if a3 == 0 {
		goto A
	}
	u = p
g:
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b3
	Fn8826(m, b+768, b+672)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+768))
	U = base.I32_trunc_sat_f64_u(dT)
	a5 = *(*int32)(unsafe.Add(a, uint32(e+U)))
	V = S
	z = u
	W = U
	v = 65536
	A = a5
B:
	X = b + 912
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	if A == 0 {
		y = X
		goto m
	}
	Y = e + z
	B = e + W
	C = e + s
	D = base.I32_wrap_i64(I)
	g = V + e + 9
	h = 0
	E = e
C:
	if v != 65536 {
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bc) <= uint32(h) {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bd) <= uint32(h) {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = *(*int64)(unsafe.Add(a, uint32(E+be)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j
i:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b5
F:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+6)))
	if v == bh {
		goto d
	}
	if au != 7 {
		goto G
	}
	bi = *(*int32)(unsafe.Add(a, _consts[15]))
	if bi == bb {
		goto d
	}
G:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b9
	Fn9434(m, b+752, b+656, b+640)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ax+-1) {
		goto H
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto d
	}
b:
	at = h + 1
	if A != at {
		g = g + 12
		h = at
		E = E + 8
		goto C
	}
	y = X
	goto m
A:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = *(*int32)(unsafe.Add(a, _consts[14]))
	ba = *(*int32)(unsafe.Add(a, uint32(a8+a9+t*24)+8))
	V = ba + 8
	z = p
	W = 0
	v = t
	A = a6
	goto B
h:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aw
	goto i
D:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if bf&4 == 0 {
		goto b
	}
	av = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if av == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = av
	bg = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(bg)
	goto F
E:
	if j&4398046511104 != 0 {
		Z = b + 768
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+904))
	o = *(*float64)(unsafe.Add(a, uint32(b)+896))
	Fn9120(m, b+880, 2)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cd
	Fn10157(m, b+864, b+608, 96544, 2314536)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if bm != 6 {
		goto I
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cf
	Fn8778(m, b+736, b+512)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(ay+-1) {
		goto J
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto n
	}
o:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cz
	Fn9870(m, b+768, b+400, b+384, b+368)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cE
K:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cG
L:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(aE+-1) {
		goto M
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto p
	}
	goto b
H:
	if ax == 0 {
		goto b
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cb
	bk = Fn10003(m, b+624)
	a = m.M
	if bk == 0 {
		goto b
	}
	goto d
I:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	Fn10157(m, b+768, b+592, 96720, 6250416)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dU
	cq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cr
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	cs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cw
	Fn9876(m, b+848, b+576, b+560, b+544, b+528)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto L
n:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	Fn10157(m, b+816, b+480, 96720, 4428168)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ck
	az = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aA
	cl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cp
	Fn9876(m, b+832, b+464, b+448, b+432, b+416)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto K
J:
	if ay == 0 {
		goto o
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ch
	bn = Fn10003(m, b+496)
	a = m.M
	if bn == 0 {
		goto o
	}
	goto n
p:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cM
	Fn9879(m, b+720, b+336, b+320)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if cN != 1 {
		goto b
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_ne(dV, float64(-1)) != 0 {
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cP
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+904)))
	f = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if D == 72 {
		goto N
	}
	if D != 7 {
		goto O
	}
	if z != s {
		goto c
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+6)))
	if v != bv {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	if bw != base.I32_trunc_sat_f64_u(o) {
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.I32_wrap_i64(J) != bx {
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if by&1 != 0 {
		goto c
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cS
	n = b + 768
	bz = m.G0
	d = bz - 48
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	dW = *(*float64)(unsafe.Add(a, uint32(b+256)))
	ab = aa + base.I32_trunc_sat_f64_u(dW)
	bA = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	F = aa + bA
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+6)))
	if bB != 0 {
		goto P
	}
	ac = F + h*20
	aR = *(*float64)(unsafe.Add(a, uint32(ac)+8))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	if r != 58 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	aF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(d))) = aF
	Fn10127(m, d+32, d)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(n))) = cU
q:
	m.G0 = d + 48
	cW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cX
R:
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+840)))
	if cQ != 1 {
		goto S
	}
	G = base.I32_wrap_i64(aH)
	if G == 72 {
		goto T
	}
	if G == 81 {
		goto U
	}
	if G != 0 {
		goto V
	}
	Fn10017(m, 42, 96824)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if aE == 0 {
		goto b
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cI
	bt = Fn10003(m, b+352)
	a = m.M
	if bt == 0 {
		goto b
	}
	goto p
e:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = di
	goto R
c:
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = de
	Fn9878(m, b+768, b+240, b+224)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dg
	goto e
O:
	if D&-129 != 67 {
		goto c
	}
	if J != 1 {
		goto c
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c8
	Fn9060(m, b+768, b+208, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = da
	goto e
N:
	if J != 1 {
		goto c
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto r
	}
	i = base.I32_trunc_sat_f64_u(o)
W:
	if 2147483646 < uint32(i) {
		goto s
	}
	if base.F64_ne(o, base.F64_convert_i32_u(i)) != 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bC) <= uint32(i) {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bD) <= uint32(i) {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bE+i<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto X
	}
	L = 1
	O = base.F64_reinterpret_i64(k)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = O
	goto e
P:
	ad = h << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(F+h+ad&-64))))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cV
	dX = *(*float64)(unsafe.Add(a, uint32(F+ad+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(n))) = dX
	goto q
Q:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(n))) = aR
	goto q
r:
	if base.F64_gt(o, float64(0)) != 0 {
		goto Y
	}
	ae = 0
Z:
	i = ae
	goto W
Y:
	ae = -1
	goto Z
s:
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c4
	Fn9878(m, b+800, b+304, b+288)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(s)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cZ
	Fn9424(m, b+768, b+272, i)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	L = c0
	O = dZ
	goto t
X:
	if k&4398046511104 == 0 {
		goto aa
	}
	af = b + 768
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	dY = *(*float64)(unsafe.Add(a, uint32(b)+768))
	K = cY
	aS = dY
ab:
	if base.I32_wrap_i64(K) != 0 {
		L = K
		O = aS
		goto t
	}
	goto f
aa:
	K = int64(uint64(k)>>43) & 255
	aS = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto ab
S:
	if aH == 0 {
		goto z
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dO
	Fn9292(m, b+768, b+176, b+160, b+144)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aJ
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = Q
	goto b
V:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dH
	Fn9292(m, b+768, b+32, b+16, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	N = dI
	Q = d7
	goto j
U:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if aI != 1 {
		goto ac
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	l = d2
ad:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto u
	}
	x = base.I32_trunc_sat_f64_u(f)
ae:
	if base.F64_ne(f, base.F64_convert_i32_u(x)) != 0 {
		goto v
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ai = e + base.I32_trunc_sat_f64_u(d4)
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != -1 {
		aq = aj
		goto af
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dz
	H = b + 112
	bN = 0
	bO = m.G0
	q = bO - 16
	m.G0 = q
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	d5 = *(*float64)(unsafe.Add(a, uint32(H)))
	al = ak + base.I32_trunc_sat_f64_u(d5)
	bP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(bP-bQ+ak)))
	if bR&2147483647 == 2147483646 {
		ap = bN
		goto ag
	}
	dA = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dB
	am = Fn9061(m, q)
	a = m.M
	an = 0
	if an < am {
		goto ah
	}
	ao = an
ai:
	ap = ao
ag:
	m.G0 = q + 16
	aq = ap
af:
	if uint32(aq) <= uint32(x) {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ak:
	*(*uint8)(unsafe.Add(a, uint32(e+bS+x)+4)) = uint8(as)
v:
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	N = aI
	Q = d6
	goto j
T:
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto w
	}
	w = base.I32_trunc_sat_f64_u(f)
al:
	if 2147483646 < uint32(w) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(w)) != 0 {
		goto x
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dk
	Fn10112(m, base.I32_trunc_sat_f64_u(d0), w, b+48)
	a = m.M
	dl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dm
am:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+792))
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	N = dt
	Q = d1
	goto j
w:
	if base.F64_gt(f, float64(0)) != 0 {
		goto an
	}
	ag = 0
ao:
	w = ag
	goto al
an:
	ag = -1
	goto ao
x:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	Fn9292(m, b+784, b+96, b+80, b+64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto am
ac:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if bL != 1 {
		goto ap
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dv
aq:
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	l = d3
	goto ad
ap:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dx
	Fn9062(m, b+768, b+128)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto aq
u:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ar
	}
	ah = 0
as:
	x = ah
	goto ae
ar:
	ah = -1
	goto as
ah:
	ao = am
	goto ai
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ar = 0
		goto at
	}
	aT = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aT)), l)
	if base.F64_lt(P, float64(0)) != 0 {
		goto au
	}
	aU = P
av:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
at:
	as = ar
	goto ak
au:
	aU = base.F64_add(P, aT)
	goto av
}
func Fn2482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aJ, b, aK, aL, aM, aN, aO, z, h, w, A, p, aP, B, aQ, aR int32
	var C, c, x, D, q, aS, E, aT, aU, F, e, aV, G, aW, aX, s int32
	var aY, H, aZ, a0, I, j, a1, J, a2, a3, K, k, a4, L, a5, a6 int32
	var t, a7, N, a8, a9, O, l, ba, P, bb, bc, bd, Q, i, y, R int32
	var r, be, S, bf, bg, T, f, U, bh, V, bi, bj, u, bk, W, bl int32
	var bm, X, n, bn, Y, bo, bp, bq, Z, g, aa, br, ab, bs, bt, v int32
	var bu, ac, bv, bw, ad, o, bx, ae, by, bz, bA, bB int32
	var d, bC, bD, bE, bF, bG, bH, af, bI, bJ, bK, ag, bL, bM, bN, bO int64
	var ah, ai, bP, bQ, bR, bS, aj, bT, bU, bV, bW, ak, bX, bY, bZ, b0 int64
	var al, b1, b2, b3, b4, am, b5, b6, b7, b8, an, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ao, ci, cj, ck, cl, ap, cm, cn, co, cp, aq, cq int64
	var cr, cs, ct, ar, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, as, cE int64
	var cF, cG, cH, at, cI, cJ, cK, cL, au, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, av, aw, cV, cW int64
	var ax, ay, az, aA, aB, aC, aD, cX, aE, aF, aG, cY, aH, aI, cZ float64
	aJ = m.G0
	b = aJ - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aK-(b+1040)) < 131073 {
		goto c
	}
	Fn8678(m, b+1040)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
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
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bD
	aM = Fn10129(m, b+640, 868864, 15)
	a = m.M
	if aM != 0 {
		goto d
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bF
	aN = Fn10129(m, b+368, 868888, 21)
	a = m.M
	if aN != 0 {
		goto e
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	aO = Fn10129(m, b+192, 868920, 23)
	a = m.M
	if aO == 0 {
		goto f
	}
	z = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	w = 2
	A = Fn10106(m, z, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+A))) = z
	Fn9120(m, b+1024, w)
	a = m.M
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	p = h + base.I32_trunc_sat_f64_u(ax)
	aP = 50115
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(aP)
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = 4695422831133982720
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4681438486337683456
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(w)
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	if B != 0 {
		goto g
	}
	aQ = Fn10115(m, 869600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aQ)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	Fn9394(m, b+896, b+176, 2582232, b+160)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	Z = 5
	Fn9120(m, b+1008, Z)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	g = h + base.I32_trunc_sat_f64_u(aH)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(cD)
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aa)
	br = 49992
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(br)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(A)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693750336509181952
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4691818425859702784
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 4695717294091796480
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Z)
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	if ab != 0 {
		goto i
	}
	bs = Fn10115(m, 869728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(bs)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cG
	Fn9394(m, b+896, b+144, 2582304, b+128)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
j:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	Fn9120(m, b+992, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+992))
	v = h + base.I32_trunc_sat_f64_u(aI)
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = aH
	bu = 1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bu)
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if ac != 0 {
		goto k
	}
	bv = Fn10115(m, 869808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(bv)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	cI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	Fn9394(m, b+896, b+112, 2582376, b+96)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
l:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	ad = 2
	Fn9120(m, b+976, ad)
	a = m.M
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	o = h + base.I32_trunc_sat_f64_u(cZ)
	bx = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(bx)
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(cL)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = aI
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4682409355105009664
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	if ae != 0 {
		goto m
	}
	by = Fn10115(m, 869832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(by)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	cM = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	Fn9394(m, b+896, b+80, 2582448, b+64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
n:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bA == 0 {
		goto o
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 3088
	return
a:
	return
f:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bB == 0 {
		goto p
	}
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cW
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
g:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(B)
	goto h
e:
	Q = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	y = 2
	R = Fn10106(m, Q, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+R))) = Q
	Fn9120(m, b+1024, y)
	a = m.M
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	r = i + base.I32_trunc_sat_f64_u(aE)
	be = 50115
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(be)
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 4695422831133982720
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4681438486337683456
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(y)
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	if S != 0 {
		goto q
	}
	bf = Fn10115(m, 869336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(bf)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ck
	Fn9394(m, b+896, b+352, 2581944, b+336)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
r:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	T = 5
	Fn9120(m, b+1008, T)
	a = m.M
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	f = i + base.I32_trunc_sat_f64_u(aF)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(cl)
	U = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(U)
	bh = 49992
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(bh)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(R)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693750336509181952
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4691818425859702784
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 4695715026349064192
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(T)
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if V != 0 {
		goto s
	}
	bi = Fn10115(m, 869464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(bi)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = co
	Fn9394(m, b+896, b+320, 2582016, b+304)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
t:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	Fn9120(m, b+992, 2)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(b)+992))
	u = i + base.I32_trunc_sat_f64_u(aG)
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(cp)
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = aF
	bk = 1
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bk)
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	if W != 0 {
		goto u
	}
	bl = Fn10115(m, 869544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(bl)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	cq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cs
	Fn9394(m, b+896, b+288, 2582088, b+272)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
v:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	X = 2
	Fn9120(m, b+976, X)
	a = m.M
	cY = *(*float64)(unsafe.Add(a, uint32(b)+976))
	n = i + base.I32_trunc_sat_f64_u(cY)
	bn = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(ct)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4682409355105009664
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	if Y != 0 {
		goto w
	}
	bo = Fn10115(m, 869568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(bo)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	cu = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cw
	Fn9394(m, b+896, b+256, 2582160, b+240)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
x:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bq == 0 {
		goto y
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	Fn10004(m, l0, b+224, b+208)
	a = m.M
	goto b
d:
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	x = 2
	D = Fn10106(m, C, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+D))) = C
	Fn9120(m, b+1024, x)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	q = c + base.I32_trunc_sat_f64_u(ay)
	aS = 50115
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(aS)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 4695422831133982720
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4681438486337683456
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(x)
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if E != 0 {
		goto z
	}
	aT = Fn10115(m, 868952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(aT)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ag
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bN
	Fn9394(m, b+896, b+624, 2581440, b+608)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
A:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	F = 7
	Fn9120(m, b+1008, F)
	a = m.M
	az = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	e = c + base.I32_trunc_sat_f64_u(az)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1010612029
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bO)
	aV = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+21)) = uint16(aV)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4681374714663272448
	ah = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ah
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = ay
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 4693790262525165568
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = 4695711727814180864
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if G != 0 {
		goto B
	}
	aW = Fn10115(m, 869088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(aW)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bR
	Fn9394(m, b+896, b+592, 2581512, b+576)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
C:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	Fn9120(m, b+992, 2)
	a = m.M
	aA = *(*float64)(unsafe.Add(a, uint32(b)+992))
	s = c + base.I32_trunc_sat_f64_u(aA)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(bS)
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = az
	aY = 1
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aY)
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if H != 0 {
		goto D
	}
	aZ = Fn10115(m, 869176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aZ)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	bT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bV
	Fn9394(m, b+896, b+560, 2581584, b+544)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
E:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	I = 2
	Fn9120(m, b+976, I)
	a = m.M
	aB = *(*float64)(unsafe.Add(a, uint32(b)+976))
	j = c + base.I32_trunc_sat_f64_u(aB)
	a1 = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4682409355105009664
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if J != 0 {
		goto F
	}
	a2 = Fn10115(m, 869200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(a2)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	bX = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bZ
	Fn9394(m, b+896, b+528, 2581656, b+512)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
G:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	K = 2
	Fn9120(m, b+960, K)
	a = m.M
	aC = *(*float64)(unsafe.Add(a, uint32(b)+960))
	k = c + base.I32_trunc_sat_f64_u(aC)
	a4 = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(b0)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4693750336509181952
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if L != 0 {
		goto H
	}
	a5 = Fn10115(m, 869232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(a5)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = al
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b3
	Fn9394(m, b+896, b+496, 2581728, b+480)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
I:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	Fn9120(m, b+944, 2)
	a = m.M
	aD = *(*float64)(unsafe.Add(a, uint32(b)+944))
	t = c + base.I32_trunc_sat_f64_u(aD)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(b4)
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = aC
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(a7)
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if N != 0 {
		goto J
	}
	a8 = Fn10115(m, 869280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(a8)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = am
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b7
	Fn9394(m, b+896, b+464, 2581800, b+448)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
K:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	O = 2
	Fn9120(m, b+928, O)
	a = m.M
	cX = *(*float64)(unsafe.Add(a, uint32(b)+928))
	l = c + base.I32_trunc_sat_f64_u(cX)
	ba = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(b8)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4682409355105009664
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if P != 0 {
		goto L
	}
	bb = Fn10115(m, 869304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bb)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cb
	Fn9394(m, b+896, b+432, 2581872, b+416)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
M:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bd == 0 {
		goto N
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cf
	Fn10004(m, l0, b+400, b+384)
	a = m.M
	goto b
z:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(E)
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(G)
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(H)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(J)
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(L)
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(N)
	goto K
L:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(P)
	goto M
N:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	goto b
q:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(S)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(V)
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(W)
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(Y)
	goto x
y:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cC
	goto b
i:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ab)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(ac)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(ae)
	goto n
o:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cU
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn3626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aO, b, aP, aQ, aR, c, f, e, h, aS, i, y, aT, K, L, N int32
	var aU, aV, aW, z, g, O, aX, aY, j, P, aZ, k, a0, l, A, a1 int32
	var Q, R, S, a2, a3, n, T, a4, a5, o, a6, p, B, a7, U, V int32
	var W, a8, a9, X, q, ba, r, C, bb, Y, Z, aa, bc, bd, be, bf int32
	var bg, s, bh, t, D, bi, ab, ac, ad, bj, bk, bl, bm, bn, bo, ae int32
	var u, bp, v, E, bq, af, ag, ah, br, bs, bt, ai, w, bu, x, F int32
	var bv, aj, ak, al, bw, bx, by, bz, bA, bB, am, bC, bD, bE, bF, bG int32
	var d, an, bH, bI, bJ, bK, ao, ap, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, aq, bU, bV, bW, ar, bX, bY, bZ, b0, as, at, b1, b2, au, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, G, H, av, aw, cd, ce, cf int64
	var cg, ch, ci, cj, ck, ax, ay, az, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, aA, cu, cv, cw, cx, cy, cz, cA, cB, cC, aB, cD, cE, cF, cG int64
	var aC, cH, cI, cJ, cK, cL, cM, aD, aE, aF, aG, cN, cO, cP, cQ, cR int64
	var cS, I, J, aH, aI, cT, cU, cV, cW, cX, cY, cZ, c0, aJ, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, aK, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, aL, aM float64
	var aN, dt, du, dv, dw, dx float64
	aO = m.G0
	b = aO - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aP-(b+912)) < 131073 {
		goto c
	}
	Fn8678(m, b+912)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	d = 0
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
	aR = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn10114(m, l1, 4)
	a = m.M
	e = c + f
	dg = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = dg
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(an)
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto l
	}
	Fn10056(m, f)
	a = m.M
l:
	dh = *(*float64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bH == 7 {
		goto m
	}
	h = 0
n:
	if h == 0 {
		i = aR
		goto o
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aS
o:
	if i == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[33])))
	if int32(uint32(y)>>16) != i {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	K = c + aT
	L = y & 65535
	N = L << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	di = *(*float64)(unsafe.Add(a, uint32(K+N+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = di
p:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ao
	Fn10157(m, b+880, b+656, 214544, 3429240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bO
	Fn9881(m, b+752, b+640, b+624)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bQ
	z = 2
	Fn9120(m, b+752, z)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bS
	aK = *(*float64)(unsafe.Add(a, uint32(b)+880))
	g = c + base.I32_trunc_sat_f64_u(aK)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(z)
	bT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bT)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	dj = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = dj
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(z)
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if O != 0 {
		goto q
	}
	aX = Fn10115(m, 295168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aX)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
	bU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bW
	Fn9394(m, b+752, b+608, 2221944, b+592)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
r:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aK
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto s
	}
	Fn10056(m, f)
	a = m.M
s:
	j = 0
	P = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+P))) = j
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_convert_i32_u(P)
	aZ = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aZ)
	Fn10056(m, f)
	a = m.M
	dk = *(*float64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bX == 7 {
		goto t
	}
	k = j
u:
	if k == 0 {
		l = j
		goto v
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a0
v:
	if l == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[35])))
	if int32(uint32(A)>>16) != l {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Q = c + a1
	R = A & 65535
	S = R << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bY
	dl = *(*float64)(unsafe.Add(a, uint32(Q+S+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dl
w:
	as = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = as
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b2
	Fn9881(m, b+864, b+560, b+544)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dm
	au = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(au)
	if uint32(base.I32_wrap_i64(au)) < 3 {
		goto x
	}
	Fn10056(m, f)
	a = m.M
x:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b4
	n = 0
	T = Fn10106(m, n, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+T))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(T)
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if a4 == n {
		goto y
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b8
	Fn9166(m, b+848, b+528, 127048, b+512, 3429384, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	dn = *(*float64)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 7 {
		goto z
	}
	o = 0
A:
	if o == 0 {
		p = n
		goto B
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a6
B:
	if p == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[36])))
	if int32(uint32(B)>>16) != p {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	U = c + a7
	V = B & 65535
	W = V << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ca
	do = *(*float64)(unsafe.Add(a, uint32(U+W+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = do
C:
	G = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	av = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = H
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	Fn9870(m, b+752, b+480, b+464, b+448)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cg
	X = 0
	dp = *(*float64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ch == 7 {
		goto D
	}
	q = X
E:
	if q == 0 {
		r = X
		goto F
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = ba
F:
	if r == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[37])))
	if int32(uint32(C)>>16) != r {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	Y = c + bb
	Z = C & 65535
	aa = Z << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ci
	dq = *(*float64)(unsafe.Add(a, uint32(Y+aa+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dq
G:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ax
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[38]))
	bf = Fn10113(m, be+2128, f)
	a = m.M
	az = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bf)
	cl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cn
	Fn9870(m, b+752, b+416, b+400, b+384)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	dr = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cq == 7 {
		goto H
	}
	s = 0
I:
	if s == 0 {
		t = bd
		goto J
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bh
J:
	if t == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[39])))
	if int32(uint32(D)>>16) != t {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ab = c + bi
	ac = D & 65535
	ad = ac << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cr
	ds = *(*float64)(unsafe.Add(a, uint32(ab+ad+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ds
K:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aA
	cu = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cu
	if base.I32_wrap_i64(aA) == 0 {
		goto L
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cy
	Fn9166(m, b+752, b+352, 124552, b+336, 3430824, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cC
	Fn9907(m, b+752, b+320)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aB
	aL = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aL
	if aB != 72 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	bm = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aL))))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(bm)
N:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(aC+-1) {
		goto O
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		goto b
	}
P:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c0
	Fn10155(m, b+832, b+272, 245448, 3430896, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	am = c + bB
	dx = *(*float64)(unsafe.Add(a, uint32(am)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dx
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(am)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c1
	Fn10157(m, b+800, b+256, 237272, 3430968)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c3
	Fn10155(m, b+784, b+240, 245536, 3431040, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c5
	Fn10157(m, b+768, b+224, 262944, 3431112)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c8
	Fn9876(m, b+704, b+208, b+192, b+176, b+160)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = df
	Fn10015(m, b+144)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	h = base.I32_trunc_sat_f64_u(dh)
	goto n
d:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bK
	Fn9162(m, b+752, b+672, 245368, 3429168)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(O)
	goto r
t:
	k = base.I32_trunc_sat_f64_u(dk)
	goto u
e:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b0
	Fn9162(m, b+752, b+576, 244960, 3429312)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto w
L:
	Fn10017(m, 42, 96824)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	o = base.I32_trunc_sat_f64_u(dn)
	goto A
f:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cc
	Fn9162(m, b+752, b+496, 268080, 3429456)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto C
D:
	q = base.I32_trunc_sat_f64_u(dp)
	goto E
g:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ck
	Fn9162(m, b+752, b+432, 292560, 3429528)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto G
H:
	s = base.I32_trunc_sat_f64_u(dr)
	goto I
h:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	Fn9162(m, b+752, b+368, 245536, 3430752)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto K
M:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cE
	Fn9872(m, b+752, b+304)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cG
	goto N
b:
	ae = 0
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cJ == 7 {
		goto Q
	}
	u = ae
R:
	if u == 0 {
		v = ae
		goto S
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bp
S:
	if v == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[40])))
	if int32(uint32(E)>>16) != v {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	af = c + bq
	ag = E & 65535
	ah = ag << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cK
	du = *(*float64)(unsafe.Add(a, uint32(af+ah+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = du
T:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	Fn10157(m, b+752, b+112, 214584, 3431256)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	cN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cO
	Fn9881(m, b+752, b+96, b+80)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ai = 0
	dv = *(*float64)(unsafe.Add(a, uint32(l2)))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cP == 7 {
		goto U
	}
	w = ai
V:
	if w == 0 {
		x = ai
		goto W
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bu
W:
	if x == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[41])))
	if int32(uint32(F)>>16) != x {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aj = c + bv
	ak = F & 65535
	al = ak << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cQ
	dw = *(*float64)(unsafe.Add(a, uint32(aj+al+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dw
k:
	I = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = J
	aH = 4681544039453949952
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.G0 = b + 2960
	return
O:
	if aC == 0 {
		goto b
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cI
	bo = Fn10003(m, b+288)
	a = m.M
	if bo != 0 {
		goto P
	}
	goto b
Q:
	u = base.I32_trunc_sat_f64_u(dt)
	goto R
i:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cM
	Fn9162(m, b+752, b+128, 245368, 3431184)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto T
U:
	w = base.I32_trunc_sat_f64_u(dv)
	goto V
j:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	Fn9162(m, b+752, b+64, 245008, 3431328)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn4191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, b, af, ag, ah, f, d, ai, h, c, aj, p, i, ak, q, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, r, s int32
	var aA, t, u, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var e, aZ, a0, v, a1, a2, a3, w, x, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, y, bf, bg, bh, z, bi, bj, bk, bl, bm, A, bn int64
	var bo, bp, bq, br, B, bs, bt, bu, bv, bw, C, bx, by, bz, bA, bB int64
	var D, j, bC, E, F, k, bD, l, bE, bF, bG, n, bH, bI, bJ, o int64
	var bK, bL, bM, G, bN, bO, H, bP, bQ, I, bR, bS, J, bT, bU, K int64
	var bV, bW, L, bX, bY, N, bZ, b0, O, b1, b2, P, b3, b4, Q, b5 int64
	var b6, R, b7, b8, S, b9, ca, T, cb, cc, U, cd, ce, V, cf, cg int64
	var W, ch, ci, X, cj, ck, Y, Z, aa, g, ab, ac, ad int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA float64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL float64
	_ = ah
	ae = m.G0
	b = ae - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+976)) < 131073 {
		goto b
	}
	Fn8678(m, b+976)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	ah = 0
	f = *(*int32)(unsafe.Add(a, _consts[38]))
	d = Fn10114(m, l1, 23)
	a = m.M
	ai = Fn10113(m, f+3486, d)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + h
	aj = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(ai)
	Fn10056(m, d)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a0
	p = 2
	Fn9120(m, b+944, p)
	a = m.M
	cl = *(*float64)(unsafe.Add(a, uint32(b)+944))
	i = h + base.I32_trunc_sat_f64_u(cl)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ak)
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	if q != 0 {
		goto d
	}
	al = Fn10115(m, 454304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(al)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a3
	Fn9394(m, b+800, b+688, 2269248, b+672)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	x = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = x
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = w
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a7
	Fn9304(m, b+800, b+656, b+640, b+624)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a8
	cm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cm
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao == 0 {
		goto f
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	Fn9166(m, b+800, b+608, 454328, b+592, 4049232, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = be
	aq = Fn10113(m, f+3490, d)
	a = m.M
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aq)
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	Fn9166(m, b+960, b+576, 454352, b+560, 4049592, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn10113(m, f+3489, d)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(as)
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	Fn9166(m, b+800, b+544, 454384, b+528, 4049808, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bm
	au = Fn10113(m, f+3485, d)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(au)
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	Fn9166(m, b+800, b+512, 453800, b+496, 4050168, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = br
	aw = Fn10113(m, f+3487, d)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(aw)
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	Fn9166(m, b+800, b+480, 454048, b+464, 4050312, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bw
	ay = Fn10113(m, f+3491, d)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(ay)
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	Fn9166(m, b+800, b+448, 435448, b+432, 4050600, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(r)
	s = h + r
	D = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2384)))
	cn = *(*float64)(unsafe.Add(a, uint32(s)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	bC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	Fn9881(m, b+800, b+416, b+400)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+800))
	E = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = co
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(t)
	u = h + t
	F = int64(*(*uint8)(unsafe.Add(a, uint32(u)+576)))
	cp = *(*float64)(unsafe.Add(a, uint32(u)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cp
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	bD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bD
	Fn9881(m, b+848, b+384, b+368)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = l
	bE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bE
	if l == 0 {
		goto c
	}
	if l != 7 {
		goto h
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(cq) == 0 {
		goto c
	}
h:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bG
	Fn10157(m, b+800, b+352, 178504, 4050672)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n
	bH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bH
	cr = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = cr
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bJ
	Fn10157(m, b+800, b+336, 97568, 4050744)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = o
	bK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bK
	cs = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = cs
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bM
	Fn10157(m, b+800, b+320, 97760, 4050816)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+800))
	G = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = ct
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	Fn10157(m, b+800, b+304, 98768, 4050888)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+800))
	H = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = cu
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bQ
	Fn10157(m, b+800, b+288, 100872, 4050960)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+800))
	I = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = cv
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	Fn10157(m, b+800, b+272, 103712, 4051032)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+800))
	J = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = cw
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	Fn10157(m, b+800, b+256, 104144, 4051104)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+800))
	K = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = cx
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bW
	Fn10157(m, b+800, b+240, 104176, 4051176)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+800))
	L = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = cy
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	Fn10157(m, b+800, b+224, 105744, 4051248)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+800))
	N = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = cz
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b0
	Fn10157(m, b+800, b+208, 106088, 4051320)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+800))
	O = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = cA
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto r
	}
	Fn10056(m, d)
	a = m.M
r:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	Fn10157(m, b+800, b+192, 107504, 4051392)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+800))
	P = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = cB
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	Fn10157(m, b+800, b+176, 107664, 4051464)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = cC
	if uint32(base.I32_wrap_i64(Q)) < 3 {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	Fn10157(m, b+800, b+160, 110200, 4051536)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+800))
	R = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = cD
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	Fn10157(m, b+800, b+144, 110576, 4051608)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+800))
	S = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = cE
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto v
	}
	Fn10056(m, d)
	a = m.M
v:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	Fn10157(m, b+800, b+128, 110944, 4051680)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+800))
	T = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = cF
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto w
	}
	Fn10056(m, d)
	a = m.M
w:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cc
	Fn10157(m, b+800, b+112, 110992, 4051752)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+800))
	U = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = cG
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto x
	}
	Fn10056(m, d)
	a = m.M
x:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	Fn10157(m, b+800, b+96, 111216, 4051824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+800))
	V = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = cH
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto y
	}
	Fn10056(m, d)
	a = m.M
y:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	Fn10157(m, b+800, b+80, 111424, 4051896)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+800))
	W = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = cI
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto z
	}
	Fn10056(m, d)
	a = m.M
z:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	Fn10157(m, b+800, b+64, 188752, 4051968)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	X = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = cJ
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto A
	}
	Fn10056(m, d)
	a = m.M
A:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	Fn10157(m, b+800, b+48, 196176, 4052040)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = cK
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto B
	}
	Fn10056(m, d)
	a = m.M
B:
	Z = 4680779878872645632
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Z
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aa
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn8872(m, b+800, b+32, b+16, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = cL
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto C
	}
	Fn10056(m, d)
	a = m.M
C:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	m.G0 = b + 3024
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(q)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var ai, a, aj, ak, o, al, am, e, t, an, ao, ap, aq, i, u, p int32
	var ar, v, w, x, y, d, z, as, at, A, au, q, av, aw, ax, B int32
	var ay, az, aA, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, C, j, k, D, E, aX int32
	var c, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, F, G, ba int64
	var bb, bc, bd, f, be, bf, bg, bh, g, H, I, bi, bj, bk, bl, bm int64
	var J, K, L, N, O, P, Q, R, bn, bo, bp, bq, S, T, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, U, V, bB, W, bC, bD, bE, bF int64
	var bG, X, Y, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, l, bZ, b0, b1, b2, b3, b4, b5, b6, b7, Z int64
	var aa, b8, b9, r, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ab, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, n, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, ac, ad, cF, cG, s, cH, cI, cJ, cK, ae, cL int64
	var cM, cN int64
	var cO, af, cP, ag, ah, cQ, cR, cS, cT float64
	ai = m.G0
	a = ai - 3424
	m.G0 = a
	if 33030144 <= uint32(a+1376) {
		goto h
	}
	aj = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aj-(a+1376)) < 131073 {
		goto h
	}
	Fn8678(m, a+1376)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
h:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	o = Fn10106(m, 0, 2)
	b = m.M
	aY = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aZ
	Fn1978(m, a+1040, l1, a+720)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = a1
	am = 0
	Fn10112(m, o, am, a+704)
	b = m.M
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	t = o + e
	*(*int32)(unsafe.Add(b, uint32(t))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(o)
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 72
	a2 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a3
	Fn10157(m, a+1344, a+688, 316048, 5440776)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a5
	Fn10157(m, a+1328, a+672, 703200, 5440848)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a9
	Fn9881(m, a+1312, a+656, a+640)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = F
	G = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1320)))
	if G == 72 {
		goto k
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bb
	Fn9115(m, a+1296, a+624)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bd
	Fn10116(m, a+608)
	b = m.M
k:
	i = e + l1
	cO = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	u = base.I32_trunc_sat_f64_u(cO)
	p = e + u
	ar = int32(*(*uint8)(unsafe.Add(b, _consts[8])))
	v = a + 848
	w = a + 816
	x = a + 944
	y = a + 912
	af = base.F64_convert_i32_u(l1)
	d = 0
i:
	if G != 72 {
		goto l
	}
	z = *(*int32)(unsafe.Add(b, uint32(p)))
	if z <= d {
		goto b
	}
	if uint32(z) <= uint32(d) {
		goto c
	}
	as = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(as) <= uint32(d) {
		goto c
	}
	at = *(*int32)(unsafe.Add(b, uint32(p)+4))
	f = *(*int64)(unsafe.Add(b, uint32(e+at+d<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = f
d:
	V = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = V
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bB
	if base.I32_wrap_i64(V) != 0 {
		goto n
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_convert_i32_u(u)
	W = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = W
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bC
	Fn9424(m, a+1264, a+400, d)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
n:
	h = d + 1
e:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bD
	cR = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	aG = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(cR))+12))
	if aG == 0 {
		goto o
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = X
	Fn10157(m, a+1232, a+384, 111680, 5440920)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bK
	Fn10157(m, a+1200, a+368, 667232, 5440992)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bM
	Fn10157(m, a+1184, a+352, 111736, 5441064)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	if bN&4294967167 != 67 {
		goto p
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bP
q:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = af
	bU = int64(*(*uint8)(unsafe.Add(b, uint32(i)+1440)))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bU
	cS = *(*float64)(unsafe.Add(b, uint32(i)+1432))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = cS
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bW
	Fn10157(m, a+1120, a+320, 667232, 5441136)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bY
	Fn10157(m, a+1104, a+304, 127048, 5441208)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = b2
	Fn9870(m, a+1088, a+288, a+272, a+256)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	if b3&4294967167 != 67 {
		goto r
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = b5
s:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aa
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(y))) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(y)+8)) = b9
	*(*int64)(unsafe.Add(b, uint32(x))) = aa
	*(*int64)(unsafe.Add(b, uint32(x)+8)) = Z
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = 4694359603389923328
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = 4694359740828876800
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = r
	Fn10143(m, a+1056, 5, a+896)
	b = m.M
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cf
	Fn9870(m, a+1024, a+224, a+208, a+192)
	b = m.M
	aP = m.ExcPending
	if aP == 0 {
		d = h
		goto i
	}
a:
	return
c:
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = U
	goto d
b:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if bk != 0 {
		goto t
	}
	cQ = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	if base.I32_trunc_sat_f64_u(cQ) == 0 {
		goto u
	}
t:
	Fn10117(m)
	b = m.M
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bm
	Fn9116(m, a+1024, a+560)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
u:
	aA = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if aA == 0 {
		goto v
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = K
	L = 4681420344395825152
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = N
	Fn9303(m, a+1024, a+544, a+528, -2121884290)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = P
	Q = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = O
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bo
	Fn9870(m, a+1024, a+512, a+496, a+480)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = bq
w:
	aE = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aE == 0 {
		goto x
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = by
	Fn10004(m, l0, a+432, a+416)
	b = m.M
y:
	m.G0 = a + 3424
	return
l:
	be = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bf
	Fn9207(m, a+1024, a+592)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bh
	cP = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	q = e + base.I32_trunc_sat_f64_u(cP)
	av = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(av) < 3 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(aw) <= 2 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(b, uint32(q)+4))
	g = *(*int64)(unsafe.Add(b, uint32(e+ax)+16))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = g
g:
	I = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if 1 < uint64(I+-1) {
		goto A
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+992))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		h = d
		goto e
	}
	goto b
m:
	if f&4398046511104 != 0 {
		A = a + 1024
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
f:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = H
	goto g
z:
	if g&4398046511104 != 0 {
		B = a + 992
		*(*int64)(unsafe.Add(b, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
A:
	if I == 0 {
		h = d
		goto e
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bj
	ay = Fn10003(m, a+576)
	b = m.M
	if ay == 0 {
		h = d
		goto e
	}
	goto b
v:
	S = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = T
	br = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = T
	Fn9192(m, a+1024, a+464, a+448)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = bu
	goto w
x:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bA
	goto y
o:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ch
	Fn10157(m, a+1248, a+176, 667232, 5441280)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cj
	Fn10157(m, a+1024, a+160, 111736, 5441352)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ab
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ck
	if ab&4294967167 != 67 {
		goto B
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cm
C:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = af
	cr = int64(*(*uint8)(unsafe.Add(b, uint32(i)+1440)))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cr
	cT = *(*float64)(unsafe.Add(b, uint32(i)+1432))
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = cT
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ct
	Fn10157(m, a+1168, a+128, 667232, 5441424)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cv
	Fn10157(m, a+1152, a+112, 127048, 5441496)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cz
	Fn9870(m, a+1136, a+96, a+80, a+64)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	if cA&4294967167 != 67 {
		goto D
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cC
j:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ad
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(w))) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = cG
	*(*int64)(unsafe.Add(b, uint32(v))) = ad
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = ac
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = 4694359603389923328
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = 4694359740828876800
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = 0
	C = a + 1024
	Fn10143(m, C, 5, a+800)
	b = m.M
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cI
	j = Fn10049(m, ar, 72)
	b = m.M
	k = e + j
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = 2
	D = 16
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = j + D
	E = 0
	*(*int32)(unsafe.Add(b, uint32(k))) = E
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cK
	Fn10109(m, j, E, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(k))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(j)
	ae = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ae
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a))) = cN
	Fn9301(m, C, a+D, a)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = h
	goto i
p:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bR
	Fn9072(m, a+1024, a+336)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto q
r:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = b7
	Fn9072(m, a+1024, a+240)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto s
B:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = co
	Fn9072(m, a+1024, a+144)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto C
D:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cE
	Fn9072(m, a+1024, a+48)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aV, b, aW, aX, s, R, S, e, p, T, t, aY, aZ, a0, a1, a2 int32
	var a3, u, a4, U, a5, a6, a7, a8, a9, ba, V, z, W, v, A, X int32
	var bb, Y, B, C, D, g, h, E, bc, bd, be, Z, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var n, bz, d, aa, ab, bA, F, bB, ac, ad, ae, i, bC, bD, bE, af int32
	var bF, bG, bH, bI, G, bJ, ag, w, bK, bL, bM, ah, x, ai, aj, H int32
	var bN, bO, q, ak, al, bP, bQ, bR, am, an, ao, ap, aq, bS, ar, as int32
	var bT, bU, at, y, bV int32
	var c, I, bW, bX, bY, bZ, au, b0, b1, b2, b3, j, av, aw, b4, b5 int64
	var b6, b7, b8, b9, ax, ca, cb, J, cc, cd, ce, cf, ay, cg, ch, ci int64
	var cj, ck, az, aA, cl, cm, cn, co, cp, aB, aC, cq, cr, aD, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, aE, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, r, aF, cT, cU, cV, cW int64
	var cX, k, cY, K, aG, cZ, c0, L, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, aH, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, aI, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, N, dJ, dK, dL, dM, dN, dO, aJ, aK, dP int64
	var dQ int64
	var dR, dS, dT, aL, aM, o, aN, aO, dU, aP, aQ, dV, f, dW, aR, dX float64
	var dY, aS, dZ, O, d0, d1, d2, d3, l, d4, d5, aT, P, aU, d6, d7 float64
	var Q float64
	_, _ = a0, a7
	aV = m.G0
	b = aV - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+944)) < 131073 {
		goto k
	}
	Fn8678(m, b+944)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
k:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if I == c {
		goto y
	}
	dR = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(dR)
	if I != 7 {
		goto l
	}
	if s != 0 {
		goto l
	}
y:
	R = b + 928
	Fn9120(m, R, 2)
	a = m.M
	y = R
m:
	dP = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dQ
	m.G0 = b + 2992
	return
a:
	return
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn9120(m, b+928, 2)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bW
	bY = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bZ
	S = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	au = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	if au != 7 {
		u = S
		goto g
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+928))
	p = base.I32_trunc_sat_f64_u(dS)
	T = e + p
	t = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if t == 0 {
		u = p
		goto g
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b1
	aY = Fn9094(m, b+688)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		u = p
		goto g
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*int32)(unsafe.Add(a, _consts[14]))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a2+t*24)+22)))
	if a3 == 0 {
		goto A
	}
	u = p
g:
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b3
	Fn8826(m, b+768, b+672)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+768))
	U = base.I32_trunc_sat_f64_u(dT)
	a5 = *(*int32)(unsafe.Add(a, uint32(e+U)))
	V = S
	z = u
	W = U
	v = 65536
	A = a5
B:
	X = b + 912
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	if A == 0 {
		y = X
		goto m
	}
	Y = e + z
	B = e + W
	C = e + s
	D = base.I32_wrap_i64(I)
	g = V + e + 9
	h = 0
	E = e
C:
	if v != 65536 {
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bc) <= uint32(h) {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bd) <= uint32(h) {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = *(*int64)(unsafe.Add(a, uint32(E+be)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j
i:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b5
F:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+6)))
	if v == bh {
		goto d
	}
	if au != 7 {
		goto G
	}
	bi = *(*int32)(unsafe.Add(a, _consts[15]))
	if bi == bb {
		goto d
	}
G:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b9
	Fn9434(m, b+752, b+656, b+640)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ax+-1) {
		goto H
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto d
	}
b:
	at = h + 1
	if A != at {
		g = g + 12
		h = at
		E = E + 8
		goto C
	}
	y = X
	goto m
A:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = *(*int32)(unsafe.Add(a, _consts[14]))
	ba = *(*int32)(unsafe.Add(a, uint32(a8+a9+t*24)+8))
	V = ba + 8
	z = p
	W = 0
	v = t
	A = a6
	goto B
h:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aw
	goto i
D:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if bf&4 == 0 {
		goto b
	}
	av = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if av == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = av
	bg = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(bg)
	goto F
E:
	if j&4398046511104 != 0 {
		Z = b + 768
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+904))
	o = *(*float64)(unsafe.Add(a, uint32(b)+896))
	Fn9120(m, b+880, 2)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cd
	Fn10157(m, b+864, b+608, 96544, 2201136)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if bm != 6 {
		goto I
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cf
	Fn8778(m, b+736, b+512)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(ay+-1) {
		goto J
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto n
	}
o:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cz
	Fn9870(m, b+768, b+400, b+384, b+368)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cE
K:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cG
L:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(aE+-1) {
		goto M
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto p
	}
	goto b
H:
	if ax == 0 {
		goto b
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cb
	bk = Fn10003(m, b+624)
	a = m.M
	if bk == 0 {
		goto b
	}
	goto d
I:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	Fn10157(m, b+768, b+592, 96720, 6196560)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dU
	cq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cr
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	cs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cw
	Fn9876(m, b+848, b+576, b+560, b+544, b+528)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto L
n:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	Fn10157(m, b+816, b+480, 96720, 2957856)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ck
	az = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aA
	cl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cp
	Fn9876(m, b+832, b+464, b+448, b+432, b+416)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto K
J:
	if ay == 0 {
		goto o
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ch
	bn = Fn10003(m, b+496)
	a = m.M
	if bn == 0 {
		goto o
	}
	goto n
p:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cM
	Fn9879(m, b+720, b+336, b+320)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if cN != 1 {
		goto b
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_ne(dV, float64(-1)) != 0 {
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cP
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+904)))
	f = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if D == 72 {
		goto N
	}
	if D != 7 {
		goto O
	}
	if z != s {
		goto c
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+6)))
	if v != bv {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	if bw != base.I32_trunc_sat_f64_u(o) {
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.I32_wrap_i64(J) != bx {
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if by&1 != 0 {
		goto c
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cS
	n = b + 768
	bz = m.G0
	d = bz - 48
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	dW = *(*float64)(unsafe.Add(a, uint32(b+256)))
	ab = aa + base.I32_trunc_sat_f64_u(dW)
	bA = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	F = aa + bA
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+6)))
	if bB != 0 {
		goto P
	}
	ac = F + h*20
	aR = *(*float64)(unsafe.Add(a, uint32(ac)+8))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	if r != 58 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	aF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(d))) = aF
	Fn10127(m, d+32, d)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(n))) = cU
q:
	m.G0 = d + 48
	cW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cX
R:
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+840)))
	if cQ != 1 {
		goto S
	}
	G = base.I32_wrap_i64(aH)
	if G == 72 {
		goto T
	}
	if G == 81 {
		goto U
	}
	if G != 0 {
		goto V
	}
	Fn10017(m, 42, 96824)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if aE == 0 {
		goto b
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cI
	bt = Fn10003(m, b+352)
	a = m.M
	if bt == 0 {
		goto b
	}
	goto p
e:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = di
	goto R
c:
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = de
	Fn9878(m, b+768, b+240, b+224)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dg
	goto e
O:
	if D&-129 != 67 {
		goto c
	}
	if J != 1 {
		goto c
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c8
	Fn9060(m, b+768, b+208, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = da
	goto e
N:
	if J != 1 {
		goto c
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto r
	}
	i = base.I32_trunc_sat_f64_u(o)
W:
	if 2147483646 < uint32(i) {
		goto s
	}
	if base.F64_ne(o, base.F64_convert_i32_u(i)) != 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bC) <= uint32(i) {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bD) <= uint32(i) {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bE+i<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto X
	}
	L = 1
	O = base.F64_reinterpret_i64(k)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = O
	goto e
P:
	ad = h << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(F+h+ad&-64))))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cV
	dX = *(*float64)(unsafe.Add(a, uint32(F+ad+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(n))) = dX
	goto q
Q:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(n))) = aR
	goto q
r:
	if base.F64_gt(o, float64(0)) != 0 {
		goto Y
	}
	ae = 0
Z:
	i = ae
	goto W
Y:
	ae = -1
	goto Z
s:
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c4
	Fn9878(m, b+800, b+304, b+288)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(s)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cZ
	Fn9424(m, b+768, b+272, i)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	L = c0
	O = dZ
	goto t
X:
	if k&4398046511104 == 0 {
		goto aa
	}
	af = b + 768
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	dY = *(*float64)(unsafe.Add(a, uint32(b)+768))
	K = cY
	aS = dY
ab:
	if base.I32_wrap_i64(K) != 0 {
		L = K
		O = aS
		goto t
	}
	goto f
aa:
	K = int64(uint64(k)>>43) & 255
	aS = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto ab
S:
	if aH == 0 {
		goto z
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dO
	Fn9292(m, b+768, b+176, b+160, b+144)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aJ
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = Q
	goto b
V:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dH
	Fn9292(m, b+768, b+32, b+16, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	N = dI
	Q = d7
	goto j
U:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if aI != 1 {
		goto ac
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	l = d2
ad:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto u
	}
	x = base.I32_trunc_sat_f64_u(f)
ae:
	if base.F64_ne(f, base.F64_convert_i32_u(x)) != 0 {
		goto v
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ai = e + base.I32_trunc_sat_f64_u(d4)
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != -1 {
		aq = aj
		goto af
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dz
	H = b + 112
	bN = 0
	bO = m.G0
	q = bO - 16
	m.G0 = q
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	d5 = *(*float64)(unsafe.Add(a, uint32(H)))
	al = ak + base.I32_trunc_sat_f64_u(d5)
	bP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(bP-bQ+ak)))
	if bR&2147483647 == 2147483646 {
		ap = bN
		goto ag
	}
	dA = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dB
	am = Fn9061(m, q)
	a = m.M
	an = 0
	if an < am {
		goto ah
	}
	ao = an
ai:
	ap = ao
ag:
	m.G0 = q + 16
	aq = ap
af:
	if uint32(aq) <= uint32(x) {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ak:
	*(*uint8)(unsafe.Add(a, uint32(e+bS+x)+4)) = uint8(as)
v:
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	N = aI
	Q = d6
	goto j
T:
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto w
	}
	w = base.I32_trunc_sat_f64_u(f)
al:
	if 2147483646 < uint32(w) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(w)) != 0 {
		goto x
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dk
	Fn10112(m, base.I32_trunc_sat_f64_u(d0), w, b+48)
	a = m.M
	dl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dm
am:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+792))
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	N = dt
	Q = d1
	goto j
w:
	if base.F64_gt(f, float64(0)) != 0 {
		goto an
	}
	ag = 0
ao:
	w = ag
	goto al
an:
	ag = -1
	goto ao
x:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	Fn9292(m, b+784, b+96, b+80, b+64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto am
ac:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if bL != 1 {
		goto ap
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dv
aq:
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	l = d3
	goto ad
ap:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dx
	Fn9062(m, b+768, b+128)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto aq
u:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ar
	}
	ah = 0
as:
	x = ah
	goto ae
ar:
	ah = -1
	goto as
ah:
	ao = am
	goto ai
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ar = 0
		goto at
	}
	aT = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aT)), l)
	if base.F64_lt(P, float64(0)) != 0 {
		goto au
	}
	aU = P
av:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
at:
	as = ar
	goto ak
au:
	aU = base.F64_add(P, aT)
	goto av
}
func Fn4818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aS, b, aT, aU, d, V, i, e, t, aV, aW, aX, aY, aZ, a0, W int32
	var u, X, Y, G, a1, Z, a2, a3, aa, j, a4, a5, ab, a6, H, ac int32
	var v, a7, I, a8, J, ad, k, a9, ba, bb, ae, bc, bd, o, w, l int32
	var af, K, ag, be, x, bf, ah, bg, bh, y, bi, ai, bj, bk, bl, L int32
	var aj, ak, bm, N, al, bn, am, f, bo, an, bp, bq, br, z, bs, ao int32
	var bt, bu, bv, ap, A, p, B, aq, bw, bx, by, bz, bA, bB, ar, bC int32
	var c, as, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var g, bR, O, at, bS, bT, q, au, C, bU, bV, bW, bX, bY, bZ, P int64
	var b0, b1, b2, b3, b4, b5, n, b6, b7, b8, b9, av, aw, ca, ax, cb int64
	var cc, cd, Q, ay, ce, cf, cg, ch, ci, az, cj, ck, cl, cm, aA, R int64
	var cn, co, cp, D, cq, aB, cr, cs, ct, S, cu, cv, cw, aC, cx, cy int64
	var cz, cA, aD, cB, cC, cD, aE, cE, cF, cG, cH, cI, aF, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, aG, cS, cT, cU, aH, aI, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var aJ, dd, de, df, aK, dg, r, aL, E, T, h, F, s, dh, aM, aN float64
	var aO, di, U, dj, aP, dk, dl, aQ, aR, dm, dn float64
	aS = m.G0
	b = aS - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aT-(b+928)) < 131073 {
		goto h
	}
	Fn8678(m, b+928)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
h:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = 3
	i = Fn10114(m, l2, V)
	a = m.M
	e = d + i
	aJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = aJ
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(as)
	t = base.I32_wrap_i64(as)
	if uint32(t) < uint32(V) {
		goto p
	}
	Fn10056(m, i)
	a = m.M
p:
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	Fn8719(m, b+704, b+576)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_eq(dd, float64(0)) != 0 {
		goto q
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[38]))
	aY = Fn10113(m, aX+1338, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ == aW {
		goto r
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2976
	return
a:
	return
q:
	Fn9120(m, b+912, 2)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bO
	Fn9551(m, b+704, b+560)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bQ
	de = *(*float64)(unsafe.Add(a, uint32(b)+912))
	W = base.I32_trunc_sat_f64_u(de)
	u = d + W
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if X < 1 {
		goto s
	}
	Y = base.I32_trunc_sat_f64_u(aJ)
	G = d + Y
	a1 = 0
	Z = *(*int32)(unsafe.Add(a, _consts[38]))
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	a3 = base.B2i32(t == 72)
	aa = X
	j = a1
t:
	if uint32(aa) <= uint32(j) {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(a4) <= uint32(j) {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+a5+j<<3)))
	if g == 0 {
		goto c
	}
	if uint64(g) < 18444492273895866368 {
		goto u
	}
	if g&4398046511104 == 0 {
		goto v
	}
	ab = b + 704
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	df = *(*float64)(unsafe.Add(a, uint32(b)+704))
	O = bR
	aK = df
w:
	if base.I32_wrap_i64(O) != 0 {
		q = O
		r = aK
		goto x
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(W)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = at
	bS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bS
	Fn9424(m, b+704, b+544, j)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	dg = *(*float64)(unsafe.Add(a, uint32(b)+704))
	q = bT
	r = dg
x:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = r
	H = j + 1
	if a3 == 0 {
		C = q
		v = H
		E = r
		goto i
	}
	if q != 1 {
		P = q
		I = H
		T = r
		goto d
	}
	J = H
	h = r
y:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto j
	}
	k = base.I32_trunc_sat_f64_u(h)
z:
	if 2147483646 < uint32(k) {
		goto k
	}
	if base.F64_ne(h, base.F64_convert_i32_u(k)) != 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(a9) <= uint32(k) {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(ba) <= uint32(k) {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+bb+k<<3)))
	if n == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(n) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n
f:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aw
	ca = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ca
	if base.I32_wrap_i64(aw) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(Y)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	cb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cb
	Fn9424(m, b+848, b+432, k)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
B:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cd
	o = J
	w = 1
	F = h
g:
	s = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = s
	Q = *(*int64)(unsafe.Add(a, uint32(b)+872))
	l = base.I32_wrap_i64(Q)
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(l)
	if uint32(l) < 3 {
		goto C
	}
	Fn10056(m, i)
	a = m.M
C:
	if l&-129 != 67 {
		goto D
	}
	af = 1
	K = Fn10114(m, i, af)
	a = m.M
	ag = d + K
	*(*uint8)(unsafe.Add(a, uint32(ag)+16)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(ag)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(K)
	be = Fn10113(m, Z+1339, K)
	a = m.M
	Fn9120(m, b+816, 2)
	a = m.M
	dh = *(*float64)(unsafe.Add(a, uint32(b)+816))
	x = d + base.I32_trunc_sat_f64_u(dh)
	bf = 6
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(bf)
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = base.F64_convert_i32_u(be)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(af)
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if ah != 0 {
		goto E
	}
	bg = Fn10115(m, 242696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(bg)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	ce = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cg
	Fn9394(m, b+704, b+384, 2200992, b+368)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
F:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ci
G:
	R = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = R
	cn = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cn
	if R == 0 {
		goto l
	}
	if R != 7 {
		goto H
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(di) == 0 {
		goto l
	}
H:
	co = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cp
	Fn10157(m, b+704, b+352, 392, 2957784)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = D
	cq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cq
	U = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = U
	L = base.I32_wrap_i64(D)
	if uint32(L) < 3 {
		goto I
	}
	Fn10056(m, i)
	a = m.M
I:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aj)
	ak = d + aj
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+80)))
	dj = *(*float64)(unsafe.Add(a, uint32(ak)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aB
	cr = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	ct = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	Fn4816(m, b+784, b+336, b+320)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if L&-129 != 67 {
		aP = U
		S = D
		goto J
	}
	N = Fn10114(m, i, 1)
	a = m.M
	al = d + N
	*(*uint8)(unsafe.Add(a, uint32(al)+16)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(al)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(N)
	bn = Fn10113(m, Z+1340, N)
	a = m.M
	aP = base.F64_convert_i32_u(bn)
	S = 6
J:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aP
	cu = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	cv = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	aC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aC
	am = 3
	Fn9120(m, b+704, am)
	a = m.M
	cy = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cz
	dk = *(*float64)(unsafe.Add(a, uint32(b)+800))
	f = d + base.I32_trunc_sat_f64_u(dk)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = F
	bo = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bo)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4687609770226483200
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(w)
	dl = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = dl
	cA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(cA)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if an != 0 {
		goto K
	}
	bp = Fn10115(m, 243624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(bp)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	cB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cD
	Fn9394(m, b+704, b+304, 2201496, b+288)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
L:
	aE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aE+-1) {
		goto M
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l6)))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto m
	}
n:
	ap = b + 736
	Fn9120(m, ap, 2)
	a = m.M
	A = ap
o:
	cM = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cN
	p = Fn10049(m, a2, 72)
	a = m.M
	B = d + p
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p + 16
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aq
	cO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cP
	Fn10109(m, p, aq, b+224)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cR
	Fn10109(m, p, 1, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(p)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	cS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cU
	Fn9309(m, b+704, b+192, b+176)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aI
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	Fn4817(m, b+720, bx, b+160)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bz != 1 {
		goto N
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	Fn9292(m, b+704, b+96, b+80, b+64)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
O:
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if o < ar {
		aa = ar
		j = o
		goto t
	}
s:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC == 0 {
		goto P
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = da
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
r:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	goto b
d:
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b3
	Fn9878(m, b+704, b+496, b+480)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b5
	o = I
	w = base.I32_wrap_i64(P)
	F = T
	goto g
i:
	if t&-129 != 67 {
		P = C
		I = v
		T = E
		goto d
	}
	if C != 1 {
		P = C
		I = v
		T = E
		goto d
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bX
	Fn9060(m, b+704, b+528, b+512)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bZ
	o = v
	w = 1
	F = E
	goto g
u:
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = au
	ac = j + 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	aL = base.F64_reinterpret_i64(g)
	if t == 72 {
		J = ac
		h = aL
		goto y
	}
	C = au
	v = ac
	E = aL
	goto i
v:
	O = int64(uint64(g)>>43) & 255
	aK = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto w
j:
	if base.F64_gt(h, float64(0)) != 0 {
		goto Q
	}
	ad = 0
R:
	k = ad
	goto z
Q:
	ad = -1
	goto R
e:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = av
	goto f
k:
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b9
	Fn9878(m, b+864, b+464, b+448)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = J
	w = 1
	F = h
	goto g
A:
	if n&4398046511104 != 0 {
		ae = b + 704
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
D:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	if l == 6 {
		goto S
	}
	aM = float64(0)
T:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aM
	if l == 6 {
		goto U
	}
	aA = Q
	aO = s
V:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aO
	goto G
E:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(ah)
	goto F
S:
	aM = float64(1)
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = s
	Fn9120(m, b+800, 2)
	a = m.M
	aN = *(*float64)(unsafe.Add(a, uint32(b)+800))
	y = d + base.I32_trunc_sat_f64_u(aN)
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(y)+24)) = s
	bi = 1
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(bi)
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if ai != 0 {
		goto W
	}
	bj = Fn10115(m, 242720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(bj)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	cj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cl
	Fn9394(m, b+704, b+416, 2201064, b+400)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
X:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	aA = cm
	aO = aN
	goto V
W:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(ai)
	goto X
l:
	Fn10017(m, 42, 96968)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(an)
	goto L
m:
	cG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cH
	Fn9120(m, b+720, 2)
	a = m.M
	dm = *(*float64)(unsafe.Add(a, uint32(b)+720))
	z = d + base.I32_trunc_sat_f64_u(dm)
	dn = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = dn
	cI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(cI)
	bs = 1
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bs)
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if ao != 0 {
		goto Y
	}
	bt = Fn10115(m, 243664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(bt)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cL
	Fn9394(m, b+704, b+256, 2201568, b+240)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	A = b + 720
	goto o
M:
	if aE == 0 {
		goto n
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	br = Fn10003(m, b+272)
	a = m.M
	if br == 0 {
		goto n
	}
	goto m
Y:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(ao)
	A = b + 720
	goto o
N:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c6
	Fn9292(m, b+704, b+144, b+128, b+112)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto O
P:
	db = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dc
	goto b
}
func Fn4856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aQ, a, aR, aS, aT, aU, aV, s, e, G, l, aW, aX, o, p, H int32
	var aY, I, J, j, aZ, a0, K, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, L, bf, t, u, N, v, d, O, bg, bh, P int32
	var bi, bj, bk, bl, bm, Q, bn, f, bo, bp, bq, br, bs, bt, bu, R int32
	var S int32
	var c, T, U, V, W, k, X, Y, bv, bw, bx, by, bz, bA, Z, bB int64
	var bC, bD, bE, bF, q, bG, bH, g, bI, w, aa, bJ, bK, x, bL, bM int64
	var ab, bN, bO, ac, ad, ae, af, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, ag, b1, b2, b3, b4, ah, b5, b6, ai, aj, ak, al, am int64
	var an, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, ao int64
	var ap, cl, cm, cn, co, cp, cq, y, aq, ar, as, cr, cs, at, au, h int64
	var ct, z, av, cu, cv, A, cw, cx, B, i, aw, ax, cy, cz, n, cA int64
	var cB, cC, ay, cD, cE, cF, cG, az, cH, cI, aA, aB, cJ, cK, cL, cM int64
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var C, cY, aC, cZ, D, aD, aE, aF, aG, aH, aI, c0, c1, c2, aJ, c3 float64
	var E, F, aK, aL, r, aM, aN, aO, aP float64
	aQ = m.G0
	a = aQ - 3424
	m.G0 = a
	if 33030144 <= uint32(a+1376) {
		goto l
	}
	aR = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aR-(a+1376)) < 131073 {
		goto l
	}
	Fn8678(m, a+1376)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
l:
	c = 0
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
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = T
	U = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = U
	V = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	Fn8869(m, a+1360, a+896, a+880, a+864)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = W
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = k
	X = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = k
	Y = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = k
	Fn8869(m, l0, a+848, a+832, a+816)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bA
	Fn4857(m, a+1344, a+800, a+784, a+768)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	s = 0
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	G = Fn10106(m, s, 2)
	b = m.M
	l = e + G
	*(*int32)(unsafe.Add(b, uint32(l))) = s
	C = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = C
	Z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = Z
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bD
	Fn9212(m, a+1104, a+752, a+736)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(b, _consts[8])))
	o = Fn10049(m, aX, 72)
	b = m.M
	p = e + o
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = o + 16
	H = 0
	*(*int32)(unsafe.Add(b, uint32(p))) = H
	bE = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bF
	Fn10109(m, o, H, a+720)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(p))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = C
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = base.F64_convert_i32_u(o)
	q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = q
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bH
	Fn9301(m, a+1104, a+704, a+688)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l)))
	if I < 1 {
		goto u
	}
	J = I
	j = s
v:
	if uint32(J) <= uint32(j) {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if uint32(aZ) <= uint32(j) {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(l)+4))
	g = *(*int64)(unsafe.Add(b, uint32(e+a0+j<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto w
	}
	D = base.F64_reinterpret_i64(g)
	x = 1
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = x
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = D
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bM
	Fn8778(m, a+1040, a+656)
	b = m.M
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if 1 < uint64(ab+-1) {
		goto x
	}
	aD = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto n
	}
o:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bY
	Fn8803(m, a+1104, a+544, a+528)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = b0
y:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if 1 < uint64(ag+-1) {
		goto z
	}
	aF = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) != 1 {
		goto e
	}
f:
	R = j + 1
	S = *(*int32)(unsafe.Add(b, uint32(l)))
	if R < S {
		J = S
		j = R
		goto v
	}
u:
	m.G0 = a + 3424
	return
a:
	return
b:
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = C
	aa = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aa
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bJ
	Fn9424(m, a+1104, a+672, j)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	cZ = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	D = cZ
	x = bK
	goto m
w:
	if g&4398046511104 == 0 {
		goto A
	}
	K = a + 1104
	*(*int64)(unsafe.Add(b, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	cY = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	aC = cY
	w = bI
B:
	if base.I32_wrap_i64(w) != 0 {
		D = aC
		x = w
		goto m
	}
	goto b
A:
	aC = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	w = int64(uint64(g)>>43) & 255
	goto B
n:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ad
	ae = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = af
	Fn9303(m, a+1280, a+624, a+608, -1535856657)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bU
	Fn9870(m, a+1312, a+592, a+576, a+560)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto y
x:
	if ab == 0 {
		goto o
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bO
	a2 = Fn10003(m, a+640)
	b = m.M
	if a2 == 0 {
		goto o
	}
	goto n
e:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = b4
	Fn8778(m, a+1008, a+496)
	b = m.M
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if 1 < uint64(ah+-1) {
		goto C
	}
	aH = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto p
	}
q:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cg
	Fn8871(m, a+1104, a+384, a+368)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ci
D:
	cj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ck
	Fn10157(m, a+1104, a+352, 127048, 5083224)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ao
	Fn10157(m, a+1296, a+336, 622128, 5083296)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = co
	Fn9900(m, a+1264, a+320, a+304)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cq
	Fn10157(m, a+1104, a+288, 622760, 5083368)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = y
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aq
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aq
	L = 0
	as = y & 4294967295
	if as == 72 {
		t = L
		goto E
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cs
	Fn9115(m, a+1104, a+272)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = at
	Fn10116(m, a+256)
	b = m.M
	c0 = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	t = base.I32_trunc_sat_f64_u(c0)
E:
	u = e + t
	c1 = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	N = base.I32_trunc_sat_f64_u(c1)
	v = e + N
	d = L
c:
	if as != 72 {
		goto F
	}
	O = *(*int32)(unsafe.Add(b, uint32(v)))
	if O <= d {
		goto g
	}
	if uint32(O) <= uint32(d) {
		goto d
	}
	bg = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(bg) <= uint32(d) {
		goto d
	}
	bh = *(*int32)(unsafe.Add(b, uint32(v)+4))
	h = *(*int64)(unsafe.Add(b, uint32(e+bh+d<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto G
	}
	E = base.F64_reinterpret_i64(h)
	A = 1
r:
	f = d + 1
	r = E
	n = A
h:
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = n
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = n
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cC
	Fn9886(m, a+944, a+176, a+160)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if 1 < uint64(ay+-1) {
		goto H
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+944))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		d = f
		goto c
	}
s:
	cF = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cG
	Fn8778(m, a+928, a+128)
	b = m.M
	az = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if 1 < uint64(az+-1) {
		goto I
	}
	aO = *(*float64)(unsafe.Add(b, uint32(a)+928))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto i
	}
t:
	cR = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a))) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cU
	Fn8871(m, a+1104, a+16, a)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	d = f
	goto c
z:
	if ag == 0 {
		goto e
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = b2
	a6 = Fn10003(m, a+512)
	b = m.M
	if a6 != 0 {
		goto f
	}
	goto e
p:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aj
	ak = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = al
	Fn9303(m, a+1104, a+464, a+448, -130334799)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = am
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ca
	Fn9870(m, a+1104, a+432, a+416, a+400)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cc
	goto D
C:
	if ah == 0 {
		goto q
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = b6
	a7 = Fn10003(m, a+480)
	b = m.M
	if a7 == 0 {
		goto q
	}
	goto p
g:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if cV != 0 {
		goto J
	}
	if t == 0 {
		goto f
	}
J:
	Fn10117(m)
	b = m.M
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cX
	Fn9116(m, a+1104, a+208)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto f
F:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cx
	Fn9207(m, a+1104, a+240)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	F = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	bk = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(bk) < 3 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(bl) <= 2 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(b, uint32(u)+4))
	i = *(*int64)(unsafe.Add(b, uint32(e+bm)+16))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = i
k:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if 1 < uint64(ax+-1) {
		goto L
	}
	aK = *(*float64)(unsafe.Add(b, uint32(a)+960))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) != 1 {
		f = d
		r = F
		n = B
		goto h
	}
	goto g
d:
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(N)
	av = 72
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = av
	cu = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cu
	Fn9424(m, a+1104, a+192, d)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	c3 = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	E = c3
	A = cv
	goto r
G:
	if h&4398046511104 == 0 {
		goto M
	}
	P = a + 1104
	*(*int64)(unsafe.Add(b, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	c2 = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	aJ = c2
	z = ct
N:
	if base.I32_wrap_i64(z) != 0 {
		E = aJ
		A = z
		goto r
	}
	goto d
M:
	aJ = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	z = int64(uint64(h)>>43) & 255
	goto N
j:
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aw
	goto k
K:
	if i&4398046511104 != 0 {
		Q = a + 960
		*(*int64)(unsafe.Add(b, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
L:
	if ax == 0 {
		f = d
		r = F
		n = B
		goto h
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cz
	bn = Fn10003(m, a+224)
	b = m.M
	if bn != 0 {
		goto g
	}
	f = d
	r = F
	n = B
	goto h
H:
	if ay == 0 {
		goto s
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cE
	bp = Fn10003(m, a+144)
	b = m.M
	if bp != 0 {
		d = f
		goto c
	}
	goto s
i:
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aA
	aB = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aB
	cJ = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aA
	Fn9303(m, a+1232, a+96, a+80, -130334799)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	cO = *(*int64)(unsafe.Add(b, uint32(l0)))
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cN
	Fn9870(m, a+1104, a+64, a+48, a+32)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	d = f
	goto c
I:
	if az == 0 {
		goto t
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cI
	bq = Fn10003(m, a+112)
	b = m.M
	if bq == 0 {
		goto t
	}
	goto i
	goto i
}
func Fn4956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, j, c, h, H, w, I, J, K, x, L, N, O int32
	var d, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2 int32
	var i, y, z, a3, a4, a5, a6, a7, a8, a9, ba, bb, A, bc, k, l int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, B, C, c3, c4, e, c5, n, c6, c7, c8, c9, da, db, dc int64
	var dd, f, de, o, df, dg, dh, di, dj, dk, dl, dm, dn, do, g, dp int64
	var p, dq, dr, ds, dt, D int64
	var du, dv, dw, q, r, s, t, u, v float64
	E = m.G0
	b = E - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+848)) < 131073 {
		goto b
	}
	Fn8678(m, b+848)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 1)
	a = m.M
	h = j + c
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = du
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto f
	}
	Fn10056(m, c)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	w = j + H
	z = int64(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[47]))))
	dv = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = z
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a3
	Fn10157(m, b+800, b+736, 127168, 5825184)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	Fn9876(m, b+832, b+720, b+704, b+688, b+672)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	x = j + K
	A = int64(*(*uint8)(unsafe.Add(a, uint32(x)+2816)))
	dw = *(*float64)(unsafe.Add(a, uint32(x)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	bc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bc
	Fn10157(m, b+832, b+656, 127168, 5825256)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k
	bd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bi
	Fn9876(m, b+832, b+640, b+624, b+608, b+592)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bk
	O = 0
	d = *(*int32)(unsafe.Add(a, _consts[38]))
	P = Fn10113(m, d+7036, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if Q == O {
		goto g
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bo
	Fn9166(m, b+752, b+576, 468432, b+560, 5825400, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bs
	S = Fn10113(m, d+7037, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(S)
	T = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if T == 0 {
		goto h
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bw
	Fn9166(m, b+752, b+544, 56584, b+528, 5825544, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bA
	V = Fn10113(m, d+7038, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(V)
	W = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if W == 0 {
		goto i
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bE
	Fn9166(m, b+752, b+512, 250352, b+496, 5825688, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bI
	Y = Fn10113(m, d+7039, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if Z == 0 {
		goto j
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bM
	Fn9166(m, b+752, b+480, 468432, b+464, 5825832, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bQ
	ab = Fn10113(m, d+7040, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if ac == 0 {
		goto k
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	Fn9166(m, b+752, b+448, 56584, b+432, 5825976, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bY
	ae = Fn10113(m, d+7041, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if af == 0 {
		goto l
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b2
	Fn9166(m, b+752, b+416, 250344, b+400, 5826120, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b6
	ah = Fn10113(m, d+7042, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if ai == 0 {
		goto m
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	Fn9166(m, b+752, b+384, 468440, b+368, 5826264, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ce
	ak = Fn10113(m, d+7043, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ak)
	al = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if al == 0 {
		goto n
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ci
	Fn9166(m, b+752, b+352, 56576, b+336, 5826408, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cm
	an = Fn10113(m, d+7044, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if ao == 0 {
		goto o
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cq
	Fn9166(m, b+752, b+320, 729296, b+304, 5826552, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cu
	aq = Fn10113(m, d+7045, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if ar == 0 {
		goto p
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cy
	Fn9166(m, b+752, b+288, 729192, b+272, 5826696, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cC
	at = Fn10113(m, d+7046, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if au == 0 {
		goto q
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cG
	Fn9166(m, b+752, b+256, 729224, b+240, 5826840, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cK
	aw = Fn10113(m, d+7047, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if ax == 0 {
		goto r
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cO
	Fn9166(m, b+752, b+224, 729208, b+208, 5826984, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cS
	az = Fn10113(m, d+7048, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(az)
	aA = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if aA == 0 {
		goto s
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cW
	Fn9166(m, b+752, b+192, 729160, b+176, 5827128, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c0
	Fn10157(m, b+832, b+160, 721928, 5827200)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	Fn10157(m, b+816, b+144, 723760, 5827272)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Fn10157(m, b+752, b+128, 725136, 5827344)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c5
	if e == 0 {
		goto t
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if e != 7 {
		n = e
		r = q
		goto c
	}
	if base.I32_trunc_sat_f64_u(q) != 0 {
		n = e
		r = q
		goto c
	}
t:
	n = 7
	r = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = r
	aF = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if aF == 0 {
		goto u
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c9
	Fn9166(m, b+784, b+112, 838872, b+96, 5827416, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dd
	Fn10157(m, b+752, b+80, 724936, 5827488)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	de = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = de
	if f == 0 {
		goto v
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if f != 7 {
		o = f
		t = s
		goto d
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		o = f
		t = s
		goto d
	}
v:
	o = 7
	t = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = t
	aI = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if aI == 0 {
		goto w
	}
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	Fn9166(m, b+752, b+64, 838888, b+48, 5827560, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = do
	Fn10157(m, b+752, b+32, 444352, 5827632)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	dp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dp
	if g == 0 {
		goto x
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if g != 7 {
		p = g
		v = u
		goto e
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		p = g
		v = u
		goto e
	}
x:
	p = 7
	v = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = v
	aL = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if aL == 0 {
		goto y
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	Fn9166(m, b+752, b+16, 444352, b, 5827704, 1)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		m.G0 = b + 2896
		return
	}
a:
	return
y:
	Fn10017(m, 42, 96824)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, b, ae, af, v, w, ag, x, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, d, o, aw, ax, ay, az, aA, y, aB int32
	var aC, z, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var e, p, aR, aS, aT, aU int32
	var c, q, aV, aW, aX, aY, A, B, aZ, a0, a1, a2, f, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, C, bd, be, bf, bg, bh, bi, r, s int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, D, E, bt, bu, bv, bw int64
	var g, bx, by, bz, bA, bB, bC, bD, bE, F, bF, bG, bH, bI, G, h int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, H, i, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, j, b3, b4, b5, b6, b7, I, J, b8, b9 int64
	var ca, cb, k, cc, cd, ce, cf, cg, ch, ci, cj, K, ck, cl, cm, cn int64
	var co, cp, L, N, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, l, cG, cH, cI, cJ, cK, cL, O, cM, cN, cO, cP int64
	var P, n, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, Q int64
	var c1, R, S, T, U, V, t, W, c2, c3, c4, X, Y, Z, aa, ab float64
	var u, ac, c5 float64
	ad = m.G0
	b = ad - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+1248)) < 131073 {
		goto f
	}
	Fn8678(m, b+1248)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	c = 0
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
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if q == c {
		goto g
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	v = base.I32_trunc_sat_f64_u(c1)
	if q != 7 {
		goto t
	}
	if v == 0 {
		goto g
	}
t:
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	ag = Fn10113(m, w+3445, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(ag)
	x = base.I32_wrap_i64(q)
	if x == 81 {
		goto u
	}
	if x != 72 {
		goto v
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+v)+12))
	if aj == ah {
		goto w
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aY
	Fn10157(m, b+1168, b+784, 269488, 4036272)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = B
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aZ
	Fn9870(m, b+1200, b+768, b+752, b+736)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
x:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ba
h:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(F+-1) {
		goto y
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto i
	}
j:
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = j
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b3
	if j == 0 {
		goto z
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	y = base.I32_trunc_sat_f64_u(c4)
	if j != 7 {
		goto k
	}
	if y != 0 {
		goto k
	}
z:
	Fn10017(m, 42, 97192)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bE
	goto h
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	Fn9051(m, b+3296, b+832, b+816, b+800)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bC
	goto l
g:
	Fn10017(m, 42, 97192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bs
	Fn10157(m, b+1136, b+672, 269488, 6227520)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bt
	Fn9870(m, b+1216, b+656, b+640, b+624)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto h
u:
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bc
	Fn8778(m, b+1056, b+928)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(C+-1) {
		goto A
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto m
	}
	goto d
w:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	Fn9187(m, b+3296, b+720, b+704, b+688)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a8
	goto x
m:
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bi
	Fn10157(m, b+3296, b+896, 269488, 4036344)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bm
	Fn9870(m, b+3296, b+880, b+864, b+848)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bo
	goto l
A:
	if C == 0 {
		goto d
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = be
	an = Fn10003(m, b+912)
	a = m.M
	if an == 0 {
		goto d
	}
	goto m
b:
	m.G0 = b + 3312
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	V = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = V
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	d = av + l1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	t = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = base.I64_extend_i32_u(o) & 255
	if 1 < uint32((o+-1)&255) {
		goto B
	}
	W = float64(0)
	if base.F64_gt(t, W)|base.F64_lt(t, W) == 1 {
		goto n
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	c3 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = c3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = H
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bU
	Fn9870(m, b+3296, b+496, b+480, b+464)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bW
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto C
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b0
	Fn10004(m, l0, b+448, b+432)
	a = m.M
	goto b
y:
	if F == 0 {
		goto j
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bG
	au = Fn10003(m, b+608)
	a = m.M
	if au == 0 {
		goto j
	}
	goto i
n:
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	c2 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = c2
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bL
	Fn9870(m, b+1152, b+576, b+560, b+544)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto D
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bP
	Fn10004(m, l0, b+528, b+512)
	a = m.M
	goto b
B:
	if o&255 == 0 {
		goto o
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bI
	aw = Fn10003(m, b+592)
	a = m.M
	if aw == 0 {
		goto o
	}
	goto n
D:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	goto b
C:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	goto b
k:
	aC = Fn10113(m, w+3446, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(aC)
	z = base.I32_wrap_i64(j)
	if z == 81 {
		goto E
	}
	if z != 72 {
		goto F
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+y)+12))
	if aF == aD {
		goto G
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b7
	Fn10157(m, b+1120, b+272, 269488, 4036416)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b8
	Fn9870(m, b+1152, b+256, b+240, b+224)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
H:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ch
p:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(O+-1) {
		goto I
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto q
	}
c:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aU == 0 {
		goto J
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	goto b
r:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cL
	goto p
e:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = l
	cG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	Fn9051(m, b+1152, b+320, b+304, b+288)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto r
F:
	cu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cx
	Fn10157(m, b+1088, b+160, 269488, 6227592)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	Fn9870(m, b+3296, b+144, b+128, b+112)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cF
	goto p
E:
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cj
	Fn8778(m, b+976, b+416)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(K+-1) {
		goto K
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+976))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto s
	}
	goto e
G:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = k
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Fn9187(m, b+1152, b+208, b+192, b+176)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto H
s:
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cp
	Fn10157(m, b+1120, b+384, 269488, 4036488)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cq
	Fn9870(m, b+1152, b+368, b+352, b+336)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto r
K:
	if K == 0 {
		goto e
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cl
	aJ = Fn10003(m, b+400)
	a = m.M
	if aJ == 0 {
		goto e
	}
	goto s
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	ab = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ab
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	e = aQ + l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	u = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = base.I64_extend_i32_u(p) & 255
	if 1 < uint32((p+-1)&255) {
		goto L
	}
	ac = float64(0)
	if base.F64_gt(u, ac)|base.F64_lt(u, ac) != 1 {
		goto c
	}
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ab
	P = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	c5 = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = c5
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	Fn9870(m, b+1104, b+64, b+48, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aT == 0 {
		goto N
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cW
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
I:
	if O == 0 {
		goto c
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	aP = Fn10003(m, b+96)
	a = m.M
	if aP == 0 {
		goto c
	}
	goto q
L:
	if p&255 == 0 {
		goto c
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	aR = Fn10003(m, b+80)
	a = m.M
	if aR == 0 {
		goto c
	}
	goto M
N:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cY
	goto b
J:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto b
}
func Fn8082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var a3, b, a4, a5, a6, a7, E, l, n, a8, o, u, a9, F, G, H int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, I, d, p, bj, q, v, bk int32
	var J, K, L, bl, bm, bn, bo, N, r, bp, s, w, bq, O, P, Q int32
	var br, bs, bt, R, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var c, bE, bF, S, bG, bH, bI, bJ, bK, bL, bM, bN, T, U, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, V, W, b0, b1, X, Y int64
	var Z, b2, b3, aa, b4, b5, ab, b6, b7, b8, b9, ca, cb, ac, ad, cc int64
	var cd, ae, af, ce, cf, ag, cg, ch, ci, cj, ck, cl, ah, ai, cm, cn int64
	var aj, co, cp, cq, ak, al, cr, cs, ct, cu, am, an, ao, ap, aq, cv int64
	var x, ar, as, at, au, cw, y, av, aw, ax, ay, cx, z, az, aA, aB int64
	var aC, cy, A, aD, aE, aF, aG, cz, B, aH, aI, aJ, aK, cA, C, aL int64
	var aM, aN, aO, cB, D, cC, cD, cE, cF, cG, cH, aP, cI, cJ, cK, cL int64
	var t, aQ, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var aR, aS, cU, cV, aT, aU, aV, aW, cW, cX, aX, aY, cY, cZ, c0, e float64
	var f, g, h, i, j, k, aZ, a0, a1, a2 float64
	a3 = m.G0
	b = a3 - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a4-(b+928)) < 131073 {
		goto o
	}
	Fn8678(m, b+928)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
o:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	Fn10157(m, b+912, b+584, 153424, 3206760)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(S+-1) {
		goto D
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto p
	}
d:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V
	W = 4684511621337317376
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = W
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	Fn8736(m, b+784, b+440, b+424)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	Z = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Z
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	Fn9906(m, b+752, b+408, b+392)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(aa+-1) {
		goto E
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto q
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	R = bt + l1
	c0 = *(*float64)(unsafe.Add(a, uint32(R)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = c0
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	co = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = co
	Fn10157(m, b+880, b+200, 376, 3207264)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	Fn8763(m, b+688, b+184)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ak
	al = 4688381489950228480
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	cr = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	Fn9218(m, b+864, b+168, b+152, b+136)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = am
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = an + -1
	if 3 < uint64(ao) {
		goto e
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	ap = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ap) {
		goto G
	}
	aq = ap
H:
	x = aq
r:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	as = ar + -1
	if 3 < uint64(as) {
		goto f
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto I
	}
	at = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(at) {
		goto J
	}
	au = at
K:
	y = au
s:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aw = av + -1
	if 3 < uint64(aw) {
		goto g
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto L
	}
	ax = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ax) {
		goto M
	}
	ay = ax
N:
	z = ay
t:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	az = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aA = az + -1
	if 3 < uint64(aA) {
		goto h
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto O
	}
	aB = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aB) {
		goto P
	}
	aC = aB
Q:
	A = aC
u:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	aD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	aE = aD + -1
	if 3 < uint64(aE) {
		goto i
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto R
	}
	aF = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aF) {
		goto S
	}
	aG = aF
T:
	B = aG
v:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	j = *(*float64)(unsafe.Add(a, uint32(l8)))
	aH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	aI = aH + -1
	if 3 < uint64(aI) {
		goto j
	}
	switch base.I32_wrap_i64(aI) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto U
	}
	aJ = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(aJ) {
		goto V
	}
	aK = aJ
W:
	C = aK
w:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = C
	k = *(*float64)(unsafe.Add(a, uint32(l9)))
	aL = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	aM = aL + -1
	if 3 < uint64(aM) {
		goto k
	}
	switch base.I32_wrap_i64(aM) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto X
	}
	aN = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aN) {
		goto Y
	}
	aO = aN
Z:
	D = aO
x:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	cD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	Fn9895(m, l0, b+120, b+104, b+88, 7, b+600)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(aP+-1) {
		goto aa
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto y
	}
l:
	m.G0 = b + 2976
	return
a:
	return
p:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bJ
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	cU = *(*float64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bK == 7 {
		goto ab
	}
	n = E
ac:
	if n == 0 {
		o = E
		goto ad
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l+n)+6)))
	o = a8
ad:
	if o == 0 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(l+o<<2&28)+uint32(_consts[49])))
	if int32(uint32(u)>>16) != o {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l+n)+12))
	F = l + a9
	G = u & 65535
	H = G << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bL
	cV = *(*float64)(unsafe.Add(a, uint32(F+H+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cV
ae:
	T = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = T
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bP
	Fn10157(m, b+848, b+536, 153424, 3206904)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bR
	Fn10157(m, b+832, b+520, 128032, 3206976)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bT
	Fn10157(m, b+816, b+504, 128016, 3207048)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bW
	Fn9870(m, b+784, b+488, b+472, b+456)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
D:
	if S == 0 {
		goto d
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bH
	a7 = Fn10003(m, b+568)
	a = m.M
	if a7 == 0 {
		goto d
	}
	goto p
ab:
	n = base.I32_trunc_sat_f64_u(cU)
	goto ac
z:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	Fn9162(m, b+784, b+552, 227976, 3206832)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto ae
q:
	ab = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(ab+-1) {
		goto af
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l8)))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) != 1 {
		goto m
	}
	goto b
E:
	if aa == 0 {
		goto b
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b5
	bh = Fn10003(m, b+376)
	a = m.M
	if bh == 0 {
		goto b
	}
	goto q
m:
	I = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	cW = *(*float64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 7 {
		goto ag
	}
	p = I
ah:
	if p == 0 {
		q = I
		goto ai
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = bj
ai:
	if q == 0 {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[50])))
	if int32(uint32(v)>>16) != q {
		goto A
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	J = d + bk
	K = v & 65535
	L = K << 3
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b9
	cX = *(*float64)(unsafe.Add(a, uint32(J+L+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cX
aj:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cd
	Fn9881(m, b+800, b+328, b+312)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ae
	af = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = af
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	Fn9906(m, b+720, b+296, b+280)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(ag+-1) {
		goto ak
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) != 1 {
		goto n
	}
	goto b
af:
	if ab == 0 {
		goto m
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	bi = Fn10003(m, b+360)
	a = m.M
	if bi != 0 {
		goto b
	}
	goto m
ag:
	p = base.I32_trunc_sat_f64_u(cW)
	goto ah
A:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cb
	Fn9162(m, b+784, b+344, 277256, 3207120)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto aj
n:
	N = 0
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ci == 7 {
		goto al
	}
	r = N
am:
	if r == 0 {
		s = N
		goto an
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = bp
an:
	if s == 0 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+s<<2&28)+uint32(_consts[51])))
	if int32(uint32(w)>>16) != s {
		goto B
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	O = d + bq
	P = w & 65535
	Q = P << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	cZ = *(*float64)(unsafe.Add(a, uint32(O+Q+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cZ
ao:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cn
	Fn9881(m, b+784, b+232, b+216)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
ak:
	if ag == 0 {
		goto n
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	bo = Fn10003(m, b+264)
	a = m.M
	if bo != 0 {
		goto b
	}
	goto n
al:
	r = base.I32_trunc_sat_f64_u(cY)
	goto am
B:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cl
	Fn9162(m, b+784, b+248, 227976, 3207192)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto ao
e:
	x = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto r
F:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
ap:
	cv = Fn9997(m, e)
	a = m.M
	x = cv
	goto r
G:
	aq = 9221120237041090560
	goto H
f:
	y = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto s
I:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
aq:
	cw = Fn9997(m, f)
	a = m.M
	y = cw
	goto s
J:
	au = 9221120237041090560
	goto K
g:
	z = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
L:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
ar:
	cx = Fn9997(m, g)
	a = m.M
	z = cx
	goto t
M:
	ay = 9221120237041090560
	goto N
h:
	A = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto u
O:
	if base.F64_ge(h, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
as:
	cy = Fn9997(m, h)
	a = m.M
	A = cy
	goto u
P:
	aC = 9221120237041090560
	goto Q
i:
	B = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto v
R:
	if base.F64_ge(i, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
at:
	cz = Fn9997(m, i)
	a = m.M
	B = cz
	goto v
S:
	aG = 9221120237041090560
	goto T
j:
	C = aH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto w
U:
	if base.F64_ge(j, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto j
	}
au:
	cA = Fn9997(m, j)
	a = m.M
	C = cA
	goto w
V:
	aK = 9221120237041090560
	goto W
k:
	D = aL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto x
X:
	if base.F64_ge(k, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto k
	}
av:
	cB = Fn9997(m, k)
	a = m.M
	D = cB
	goto x
Y:
	aO = 9221120237041090560
	goto Z
aw:
	Fn10017(m, 42, 96824)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	Fn10157(m, b+784, b+56, 3152, 3207336)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = t
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = t
	if 1 < uint64(t+-1) {
		goto ax
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) != 1 {
		goto c
	}
C:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if bB == 0 {
		goto aw
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	Fn9166(m, b+784, b+24, 127936, b+8, 3207408, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto l
aa:
	if aP == 0 {
		goto l
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	by = Fn10003(m, b+72)
	a = m.M
	if by == 0 {
		goto l
	}
	goto y
c:
	cO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cP
	goto C
ax:
	if t == 0 {
		goto c
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cN
	bA = Fn10003(m, b+40)
	a = m.M
	if bA != 0 {
		goto C
	}
	goto c
	goto c
}
func Fn8229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a5, b, a6, a7, Q, c, e, a8, f, B, a9, R, S, T, ba, bb int32
	var U, g, bc, h, C, bd, V, W, X, be, Y, i, bf, j, D, bg int32
	var Z, aa, ab, bh, bi, bj, bk, ac, k, bl, l, E, bm, ad, ae, af int32
	var bn, bo, ag, n, bp, o, F, bq, ah, ai, aj, br, ak, p, bs, q int32
	var G, bt, al, am, an, bu, bv, bw, bx, by, ao, r, bz, s, H, bA int32
	var ap, aq, ar, bB, bC, bD, bE, bF, bG, bH, as, t, bI, u, I, bJ int32
	var at, au, av, bK, bL, bM, bN, aw, v, bO, w, J, bP, ax, ay, az int32
	var bQ, aA, x, bR, y, K, bS, aB, aC, aD, bT, aE, z, bU, A, L int32
	var bV, aF, aG, aH, bW, bX, bY, bZ int32
	var d, b0, b1, b2, b3, aI, aJ, b4, b5, b6, b7, b8, b9, aK, aL, ca int64
	var cb, cc, cd, aM, aN, ce, cf, cg, ch, ci, cj, ck, cl, N, cm, cn int64
	var co, cp, cq, cr, cs, aO, aP, ct, cu, cv, cw, aQ, aR, aS, aT, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, aU, aV, cH, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, O, P, aW, aX, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, aY, aZ, db int64
	var dc, dd, de, a0, a1, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, a2 int64
	var dr, ds, dt, du, dv, dw, dx, dy, a3, a4, dz, dA, dB, dC, dD, dE float64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP float64
	a5 = m.G0
	b = a5 - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a6-(b+752)) < 131073 {
		goto c
	}
	Fn8678(m, b+752)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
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
	Q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dr = *(*float64)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b0 == 7 {
		goto s
	}
	e = Q
t:
	if e == 0 {
		f = Q
		goto u
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a8
u:
	if f == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[52])))
	if int32(uint32(B)>>16) != f {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	R = c + a9
	S = B & 65535
	T = S << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b1
	ds = *(*float64)(unsafe.Add(a, uint32(R+T+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ds
v:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aI
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b5
	Fn9881(m, b+592, b+544, b+528)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	U = 0
	dt = *(*float64)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b6 == 7 {
		goto w
	}
	g = U
x:
	if g == 0 {
		h = U
		goto y
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bc
y:
	if h == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[53])))
	if int32(uint32(C)>>16) != h {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	V = c + bd
	W = C & 65535
	X = W << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b7
	du = *(*float64)(unsafe.Add(a, uint32(V+X+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = du
z:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aK
	Y = 0
	dv = *(*float64)(unsafe.Add(a, uint32(l1)))
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ca == 7 {
		goto A
	}
	i = Y
B:
	if i == 0 {
		j = Y
		goto C
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bf
C:
	if j == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[54])))
	if int32(uint32(D)>>16) != j {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Z = c + bg
	aa = D & 65535
	ab = aa << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cb
	dw = *(*float64)(unsafe.Add(a, uint32(Z+ab+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = dw
D:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	Fn10157(m, b+688, b+480, 125312, 3015240)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if bj == 0 {
		goto E
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ch
	Fn9166(m, b+672, b+464, 128016, b+448, 3015312, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ac = 0
	dx = *(*float64)(unsafe.Add(a, uint32(l1)))
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ci == 7 {
		goto F
	}
	k = ac
G:
	if k == 0 {
		l = ac
		goto H
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bl
H:
	if l == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[55])))
	if int32(uint32(E)>>16) != l {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ad = c + bm
	ae = E & 65535
	af = ae << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cj
	dy = *(*float64)(unsafe.Add(a, uint32(ad+af+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = dy
I:
	N = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = N
	cm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cm
	if 1 < uint64(N+-1) {
		goto J
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto b
	}
h:
	ao = 0
	dD = *(*float64)(unsafe.Add(a, uint32(l1)))
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cD == 7 {
		goto K
	}
	r = ao
L:
	if r == 0 {
		s = ao
		goto M
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bz
M:
	if s == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[56])))
	if int32(uint32(H)>>16) != s {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ap = c + bA
	aq = H & 65535
	ar = aq << 3
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cE
	dE = *(*float64)(unsafe.Add(a, uint32(ap+ar+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = dE
N:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	Fn10157(m, b+720, b+272, 125312, 3015816)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bD != 72 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	dF = *(*float64)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dF))))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(bE)
P:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if cL != 1 {
		goto j
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if cM != 1 {
		goto j
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+720))
	dH = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_ge(dG, dH) != 0 {
		goto k
	}
Q:
	aw = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cZ == 7 {
		goto R
	}
	v = aw
S:
	if v == 0 {
		w = aw
		goto T
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bO
T:
	if w == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[57])))
	if int32(uint32(J)>>16) != w {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ax = c + bP
	ay = J & 65535
	az = ay << 3
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c0
	dL = *(*float64)(unsafe.Add(a, uint32(ax+az+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = dL
U:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c6
	aA = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c7 == 7 {
		goto V
	}
	x = aA
W:
	if x == 0 {
		y = aA
		goto X
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = bR
X:
	if y == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[58])))
	if int32(uint32(K)>>16) != y {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aB = c + bS
	aC = K & 65535
	aD = aC << 3
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c8
	dN = *(*float64)(unsafe.Add(a, uint32(aB+aD+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = dN
Y:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aY
	aE = 0
	dO = *(*float64)(unsafe.Add(a, uint32(l1)))
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if db == 7 {
		goto Z
	}
	z = aE
aa:
	if z == 0 {
		A = aE
		goto ab
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = bU
ab:
	if A == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[59])))
	if int32(uint32(L)>>16) != A {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aF = c + bV
	aG = L & 65535
	aH = aG << 3
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dc
	dP = *(*float64)(unsafe.Add(a, uint32(aF+aH+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = dP
o:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	Fn10157(m, b+624, b+96, 125312, 3016176)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	dj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	Fn9870(m, b+608, b+80, b+64, b+48)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dn
	Fn9870(m, b+592, b+32, b+16, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
ac:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	m.G0 = b + 2800
	return
a:
	return
s:
	e = base.I32_trunc_sat_f64_u(dr)
	goto t
d:
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b3
	Fn9162(m, b+592, b+560, 264976, 3015024)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto v
w:
	g = base.I32_trunc_sat_f64_u(dt)
	goto x
e:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b9
	Fn9162(m, b+592, b+512, 245536, 3015096)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto z
A:
	i = base.I32_trunc_sat_f64_u(dv)
	goto B
f:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	Fn9162(m, b+592, b+496, 245536, 3015168)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto D
ad:
	Fn10017(m, 42, 96824)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	k = base.I32_trunc_sat_f64_u(dx)
	goto G
g:
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cl
	Fn9162(m, b+592, b+432, 264104, 3015384)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto I
b:
	ag = 0
	dz = *(*float64)(unsafe.Add(a, uint32(l1)))
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cp == 7 {
		goto ae
	}
	n = ag
af:
	if n == 0 {
		o = ag
		goto ag
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bp
ag:
	if o == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[60])))
	if int32(uint32(F)>>16) != o {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ah = c + bq
	ai = F & 65535
	aj = ai << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cq
	dA = *(*float64)(unsafe.Add(a, uint32(ah+aj+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = dA
ah:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aO
	ak = 0
	dB = *(*float64)(unsafe.Add(a, uint32(l1)))
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ct == 7 {
		goto ai
	}
	p = ak
aj:
	if p == 0 {
		q = ak
		goto ak
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bs
ak:
	if q == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[61])))
	if int32(uint32(G)>>16) != q {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	al = c + bt
	am = G & 65535
	an = am << 3
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cu
	dC = *(*float64)(unsafe.Add(a, uint32(al+an+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = dC
al:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	Fn10157(m, b+592, b+368, 263688, 3015600)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	cx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cy
	Fn9881(m, b+656, b+352, b+336)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if bx == 0 {
		goto ad
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cC
	Fn9166(m, b+640, b+320, 262944, b+304, 3015672, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto h
J:
	if N == 0 {
		goto b
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = co
	bo = Fn10003(m, b+416)
	a = m.M
	if bo != 0 {
		goto h
	}
	goto b
ae:
	n = base.I32_trunc_sat_f64_u(dz)
	goto af
p:
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cs
	Fn9162(m, b+592, b+400, 245536, 3015456)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto ah
ai:
	p = base.I32_trunc_sat_f64_u(dB)
	goto aj
q:
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cw
	Fn9162(m, b+592, b+384, 245536, 3015528)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto al
K:
	r = base.I32_trunc_sat_f64_u(dD)
	goto L
i:
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	Fn9162(m, b+592, b+288, 245536, 3015744)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto N
O:
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cI
	Fn9872(m, b+592, b+256)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cK
	goto P
k:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cS
	as = 0
	dI = *(*float64)(unsafe.Add(a, uint32(l1)))
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cT == 7 {
		goto am
	}
	t = as
an:
	if t == 0 {
		u = as
		goto ao
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bI
ao:
	if u == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[62])))
	if int32(uint32(I)>>16) != u {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	at = c + bJ
	au = I & 65535
	av = au << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cU
	dJ = *(*float64)(unsafe.Add(a, uint32(at+av+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = dJ
ap:
	O = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	aW = 4639165013028765696
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	Fn9870(m, b+592, b+192, b+176, b+160)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ac
j:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cQ
	bG = Fn10149(m, b+240, b+224)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if 1 < uint32(bG) {
		goto Q
	}
	goto k
am:
	t = base.I32_trunc_sat_f64_u(dI)
	goto an
r:
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cW
	Fn9162(m, b+592, b+208, 264992, 3015888)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto ap
R:
	v = base.I32_trunc_sat_f64_u(dK)
	goto S
l:
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	Fn9162(m, b+592, b+144, 265008, 3015960)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto U
V:
	x = base.I32_trunc_sat_f64_u(dM)
	goto W
m:
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = da
	Fn9162(m, b+592, b+128, 264936, 3016032)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto Y
Z:
	z = base.I32_trunc_sat_f64_u(dO)
	goto aa
n:
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = de
	Fn9162(m, b+592, b+112, 245536, 3016104)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn9295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, i, ci, cj, ck, cl, aN, cm, cn, aO, u, co, cp, aP, cq, cr int64
	var cs, ct, aQ, cu, cv, aR, aS, aT, cw, ab, aU, aV, aW, aX, aY, cx int64
	var K, aZ, cy, cz, cA, cB, cC, cD, cE, cF, cG, a0, a1, a2, cH, cI int64
	var cJ, a3, a4, cK, cL, cM, cN, a5, cO, cP, cQ, a6, cR, cS, cT, a7 int64
	var a8, cU, cV, cW, cX, j, a9, cY, ba, bb, cZ, c0, c1, c2, c3, bc int64
	var bd, c4, c5, be, c6, c7, c8, c9, bf, bg, bh, da, db, dc, bi, bj int64
	var bk, dd, de, df, bl, bm, bn, dg, dh, di, bo, v, dj, dk, dl, dm int64
	var dn, b, d, do, dp, bp, dq, bq, dr, ds, dt, k, w, du, dv, dw int32
	var ac, dx, L, ad, l, dy, dz, dA, dB, dC, N, dD, dE, dF, dG, dH int32
	var ae, dI, dJ, br, c, af, bs, bt, dK, dL, bu, ag, O, dM, dN, x int32
	var y, dO, bv, P, ah, n, dP, dQ, dR, dS, dT, z, dU, dV, dW, bw int32
	var ai, aj, dX, bx, dY, Q, dZ, by, ak, bz, al, bA, d0, d1, bB, bC int32
	var bD, bE, R, am, bF, d2, S, d3, d4, d5, d6, d7, bG, bH, an, ao int32
	var ap, d8, o, A, d9, ea, eb, aq, ec, T, ar, p, ed, ee, ef, eg int32
	var eh, as, ei, ej, ek, el, bI, U, at, q, em, en, eo, ep, eq, r int32
	var B, er, es, et, au, eu, V, av, s, ev, ew, ex, ey, ez, aw, eA int32
	var eB, eC, eD, C, bJ, W, eE, bK, eF, bL, D, eG, eH, eI, bM, eJ int32
	var eK, eL, h, E, bN, bO, bP, eM, eN, bQ, ax, bR, eO, F, bS, bT int32
	var bU, bV, eP, ay, eQ, eR, eS, eT, bW, eU, eV, G, X, eW, f, bX int32
	var eX, eY, eZ, e0, az, aA, bY, bZ, b0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, b1, fc, fd, fe, ff, aB, b2, fg, b3, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, b4, b5, fr, aC, aD, b6, fs, ft, b7 int32
	var aE, Y, fu, fv, H, I, fw, b8, Z, aF, t, fx, fy, fz, fA, fB int32
	var J, fC, fD, fE, b9, aG, aH, fF, ca, cb, fG, fH, fI, aI, aJ, cc int32
	var cd, aK, ce, fJ, cf, cg, ch, fK int32
	var fL, fM, fN, aL, e, aa, fO, fP, fQ, fR, fS, fT, aM float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dv, dD, dG, dK, dV, d5, ea, ei, el, es, eA, eD, eM, fm, fs, fD
	_ = fG
	g = 0
	dn = m.G0
	b = dn - 944
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(i)
	if d != 7 {
		goto z
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
c:
	m.G0 = b + 944
	return
z:
	if d < 6 {
		goto A
	}
	if d != 72 {
		goto k
	}
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	fL = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(dp+base.I32_trunc_sat_f64_u(fL))+12))
	if bp == do {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(bp)
	goto c
A:
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dm
	goto c
k:
	dq = 0
	bq = *(*int32)(unsafe.Add(a, _consts[63]))
	if bq == dq {
		goto B
	}
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	br = bq
	c = dr
C:
	af = *(*int32)(unsafe.Add(a, _consts[64]))
	bs = *(*int32)(unsafe.Add(a, uint32(c+br)))
	if bs < 1 {
		Q = af
		goto l
	}
	if af != 0 {
		Q = af
		goto l
	}
	bt = b + 928
	dK = 0
	dL = m.G0
	bu = 16
	ag = dL - bu
	m.G0 = ag
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	dM = *(*int32)(unsafe.Add(a, _consts[63]))
	dN = *(*int32)(unsafe.Add(a, uint32(O+dM)))
	x = bu
D:
	if x*3 < dN<<3+8 {
		x = x << 1
		goto D
	}
	y = x << 2
	if uint32(y) < 8193 {
		goto E
	}
	dO = Fn10019(m, y, 0)
	a = m.M
	z = dO
e:
	dU = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = z
	if y == dU {
		goto F
	}
	base.MemoryFill(m, O+z, int32(0), y)
F:
	dV = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = x
	dW = *(*int32)(unsafe.Add(a, _consts[63]))
	bw = *(*int32)(unsafe.Add(a, uint32(O+dW)))
	if bw < 1 {
		goto G
	}
	ai = 0
	aj = 8
H:
	dX = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn9038(m, ag, aj+dX, ai)
	a = m.M
	bx = ai + 1
	if bw != bx {
		ai = bx
		aj = aj + 16
		goto H
	}
G:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(bt))) = aO
	m.G0 = ag + 16
	dY = *(*int32)(unsafe.Add(a, _consts[64]))
	Q = dY
l:
	if Q != 0 {
		goto I
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[63]))
	an = dZ
m:
	ao = *(*int32)(unsafe.Add(a, uint32(c+an)+4))
	if bs < ao {
		goto n
	}
	ap = ao << 5
	if uint32(ap) < 8192 {
		goto J
	}
	d8 = m.G0
	o = d8 - 32
	m.G0 = o
	A = ap | 8
o:
	d9 = *(*int32)(unsafe.Add(a, _consts[66]))
	if d9 != 0 {
		goto K
	}
	Fn10023(m)
	a = m.M
	goto o
B:
	ds = 0
	dt = m.G0
	k = dt - 32
	m.G0 = k
	w = 16384
p:
	du = *(*int32)(unsafe.Add(a, _consts[66]))
	if du != 0 {
		goto L
	}
	Fn10023(m)
	a = m.M
	goto p
M:
	*(*int32)(unsafe.Add(a, _consts[63])) = N
	dH = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(N+ae))) = dH
	dI = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(ae+dI)+4)) = 1023
	dJ = *(*int32)(unsafe.Add(a, _consts[63]))
	br = dJ
	c = ae
	goto C
N:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = dE
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	cn = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(cn) >> 20)
	dF = *(*int32)(unsafe.Add(a, _consts[69]))
	dG = Fn9991(m, dF, 33555012, k)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = k + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[70]))) = l + L
	dz = *(*int32)(unsafe.Add(a, _consts[71]))
	dA = -2
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(l)>>4)))) = uint8(dA)
	if L == 0 {
		N = l
		goto f
	}
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dC+l, dB, L)
	N = l
	goto f
L:
	dv = 0
	ck = *(*int64)(unsafe.Add(a, _consts[72]))
	cl = *(*int64)(unsafe.Add(a, _consts[73]))
	aN = ck + cl
	cm = Fn10050(m)
	a = m.M
	if aN < cm {
		goto P
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn10051(m, aN)
	a = m.M
P:
	if !(uint32(w) < 8193) {
		dw = Fn10052(m, w, ds)
		a = m.M
		N = dw
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[74]))))
	dx = Fn10048(m, ac)
	a = m.M
	if dx == 0 {
		goto N
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[75]))))
	ad = ac * 12
	l = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[70])))
	dy = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[76])))
	if uint32(dy) <= uint32(l) {
		w = L
		goto p
	}
	goto O
E:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>3))+uint32(_consts[74]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[75]))))
	ah = bv * 12
	n = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[70])))
	dP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[76])))
	if uint32(dP) <= uint32(n) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[70]))) = n + P
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[71]))
	dS = 254
	*(*uint8)(unsafe.Add(a, uint32(dR+int32(uint32(n)>>4)))) = uint8(dS)
	if P == dQ {
		z = n
		goto e
	}
	base.MemoryFill(m, O+n, int32(0), P)
	z = n
	goto e
Q:
	dT = Fn10019(m, P, 0)
	a = m.M
	z = dT
	goto e
I:
	by = *(*int32)(unsafe.Add(a, _consts[63]))
	fM = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = base.I32_trunc_sat_f64_u(fM)
	bz = 2147483647
	if uint32(ak) < uint32(bz) {
		goto R
	}
	al = bz
S:
	bA = (int32(uint32(al)>>16) ^ al) * 2146121005
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[65]))
	bB = (int32(uint32(bA)>>15) ^ d ^ bA) & (d1 + -1)
	bC = *(*int32)(unsafe.Add(a, uint32(c+Q+bB<<2)))
	if bC == d0 {
		an = by
		goto m
	}
	bD = bC
	bE = bB
	R = by
T:
	am = c + R + bD<<4
	u = *(*int64)(unsafe.Add(a, uint32(am+-8)))
	if 18444492273895866367 < uint64(u) {
		goto U
	}
	S = R
	aL = base.F64_reinterpret_i64(u)
q:
	if base.I32_trunc_sat_f64_u(aL) != ak {
		goto r
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(am+4))))
	if d != d3 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	d4 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d4)
	goto c
R:
	al = ak
	goto S
V:
	an = S
	goto m
U:
	if u&4398046511104 != 0 {
		bF = b + 928
		*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		d2 = *(*int32)(unsafe.Add(a, _consts[63]))
		fN = *(*float64)(unsafe.Add(a, uint32(b)+928))
		S = d2
		aL = fN
		goto q
	}
	S = R
	aL = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto q
r:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[64]))
	d7 = *(*int32)(unsafe.Add(a, _consts[65]))
	bG = (d7 + -1) & (bE + 1)
	bH = *(*int32)(unsafe.Add(a, uint32(c+d6+bG<<2)))
	if bH != 0 {
		bD = bH
		bE = bG
		R = S
		goto T
	}
	goto V
n:
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	eK = 7
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	h = Fn10049(m, eL, eK)
	a = m.M
	E = c + h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 281474976972800
	bN = h + 16
	bO = 2147483647
	if uint32(bN) < uint32(bO) {
		goto W
	}
	bP = bO
X:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bP
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[63]))
	bQ = c + eN
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = ax + 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 7
	aa = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aa
	eO = *(*int32)(unsafe.Add(a, _consts[63]))
	aR = i + -1
	if 3 < uint64(aR) {
		goto g
	}
	switch base.I32_wrap_i64(aR) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Y
	}
	aS = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aS) {
		goto Z
	}
	aT = aS
aa:
	ab = aT
s:
	F = c + eO + ax<<4 + 8
	*(*int64)(unsafe.Add(a, uint32(F))) = ab
	if -1 < h {
		bU = h
		goto ab
	}
	if base.F64_lt(aa, float64(0)) != 0 {
		goto ac
	}
	bS = 2147483647
ad:
	if base.F64_ne(aa, aa) != 0 {
		goto ae
	}
	bT = bS
af:
	bU = bT
ab:
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bU
	bV = int32(uint32(d)>>3) & 28
	eP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[78]))) = int32(int64(eP) | int64(int32(1)<<(uint(d)%32)))
	if d != 6 {
		goto ag
	}
	ay = c + base.I32_trunc_sat_f64_u(e)
	eQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(eQ<<1)+uint32(_consts[79]))))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(eR)
	aU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aW
	aX = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	cx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cx
	Fn9338(m, b+928, b+352, b+336, b+320, 2)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ay)))
	bW = 2
	eU = *(*int32)(unsafe.Add(a, uint32(eT<<(uint(bW)%32))+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(eU)
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	aZ = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	cy = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	cA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cA
	Fn9338(m, b+928, b+304, b+288, b+272, bW)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cC
	G = b + 928
	X = b + 256
	eW = m.G0
	f = eW - 48
	m.G0 = f
	bX = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if bX == 6 {
		goto ah
	}
	if bX != 33 {
		goto ai
	}
	cD = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cE
	Fn8721(m, f+32, f+16)
	a = m.M
	cF = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = cG
	Fn8779(m, G, f)
	a = m.M
t:
	m.G0 = f + 48
	fP = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.F64_eq(fP, float64(0)) != 0 {
		goto aj
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	az = Fn10049(m, e0, 7)
	a = m.M
	aA = c + az
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 281474976776192
	bY = az + 16
	bZ = 2147483647
	if uint32(bY) < uint32(bZ) {
		goto ak
	}
	b0 = bZ
al:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = b0
	a0 = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(az)
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	cH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cJ
	Fn9338(m, b+928, b+128, b+112, b+96, 8)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	a3 = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	cK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	Fn9338(m, b+928, b+80, b+64, b+48, 10)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
b:
	fm = base.B2i32(d == 36)
	if d == 36 {
		goto am
	}
	if d&2147483519 != 67 {
		goto an
	}
am:
	fn = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(e))))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(fn)
	bl = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bl
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bn
	dg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	di = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = di
	Fn9338(m, b+928, b+32, b+16, b, 0)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if d == 36 {
		goto u
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	fq = fp | 1
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(fq)
an:
	if d != 72 {
		goto u
	}
	b4 = 2147483647
	if uint32(h) < uint32(b4) {
		goto ao
	}
	b5 = b4
ap:
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(e))+12)) = b5
u:
	fr = 0
	aC = *(*int32)(unsafe.Add(a, _consts[64]))
	if aC == fr {
		goto aq
	}
	aD = *(*int32)(unsafe.Add(a, _consts[65]))
	if ax<<2+8 <= aD*3 {
		goto ar
	}
aq:
	b6 = b + 928
	fs = 0
	ft = m.G0
	b7 = 16
	aE = ft - b7
	m.G0 = aE
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	fu = *(*int32)(unsafe.Add(a, _consts[63]))
	fv = *(*int32)(unsafe.Add(a, uint32(Y+fu)))
	H = b7
as:
	if H*3 < fv<<3+8 {
		H = H << 1
		goto as
	}
	I = H << 2
	if uint32(I) < 8193 {
		goto at
	}
	fw = Fn10019(m, I, 0)
	a = m.M
	J = fw
h:
	fC = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = J
	if I == fC {
		goto au
	}
	base.MemoryFill(m, Y+J, int32(0), I)
au:
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = H
	fE = *(*int32)(unsafe.Add(a, _consts[63]))
	b9 = *(*int32)(unsafe.Add(a, uint32(Y+fE)))
	if b9 < 1 {
		goto av
	}
	aG = 0
	aH = 8
aw:
	fF = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn9038(m, aE, aH+fF, aG)
	a = m.M
	ca = aG + 1
	if b9 != ca {
		aG = ca
		aH = aH + 16
		goto aw
	}
av:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(b6))) = bo
	m.G0 = aE + 16
ax:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dk
	goto c
d:
	bJ = 2147483647
	if uint32(C) < uint32(bJ) {
		goto ay
	}
	W = bJ
az:
	eE = 0
	bK = *(*int32)(unsafe.Add(a, _consts[63]))
	eF = *(*int32)(unsafe.Add(a, uint32(c+bK)))
	bL = eF << 4
	if bL < eE {
		bM = bK
		goto aA
	}
	D = 0
aB:
	eG = *(*int32)(unsafe.Add(a, _consts[63]))
	eH = *(*int32)(unsafe.Add(a, uint32(c+(D+eG))))
	*(*int32)(unsafe.Add(a, uint32(c+W+D))) = eH
	if D <= bL {
		D = D + 4
		goto aB
	}
	eI = *(*int32)(unsafe.Add(a, _consts[63]))
	bM = eI
aA:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(c+bM))) = eJ
	*(*int32)(unsafe.Add(a, _consts[63])) = W
	*(*int32)(unsafe.Add(a, uint32(c+W)+4)) = ao << 1
	goto n
J:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap)>>3))+uint32(_consts[81]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[75]))))
	at = bI * 12
	q = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[70])))
	em = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[76])))
	if uint32(em) <= uint32(q) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[70]))) = q + U
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[71]))
	ep = 254
	*(*uint8)(unsafe.Add(a, uint32(eo+int32(uint32(q)>>4)))) = uint8(ep)
	if U == en {
		C = q
		goto d
	}
	base.MemoryFill(m, c+q, int32(0), U)
	C = q
	goto d
aD:
	C = as
	goto d
aE:
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = ej
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	cr = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cr) >> 20)
	ek = *(*int32)(unsafe.Add(a, _consts[69]))
	el = Fn9991(m, ek, 33555012, o)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = o + 32
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[70]))) = p + T
	ee = *(*int32)(unsafe.Add(a, _consts[71]))
	ef = -2
	*(*uint8)(unsafe.Add(a, uint32(ee+int32(uint32(p)>>4)))) = uint8(ef)
	if T == 0 {
		as = p
		goto i
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eh+p, eg, T)
	as = p
	goto i
K:
	ea = 0
	co = *(*int64)(unsafe.Add(a, _consts[72]))
	cp = *(*int64)(unsafe.Add(a, _consts[73]))
	aP = co + cp
	cq = Fn10050(m)
	a = m.M
	if aP < cq {
		goto aG
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn10051(m, aP)
	a = m.M
aG:
	if !(uint32(A) < 8193) {
		eb = Fn10052(m, A, 0)
		a = m.M
		as = eb
		goto i
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+7)>>3))+uint32(_consts[74]))))
	ec = Fn10048(m, aq)
	a = m.M
	if ec == 0 {
		goto aE
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[75]))))
	ar = aq * 12
	p = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[70])))
	ed = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[76])))
	if uint32(ed) <= uint32(p) {
		A = T
		goto o
	}
	goto aF
aC:
	eq = m.G0
	r = eq - 32
	m.G0 = r
	B = U
v:
	er = *(*int32)(unsafe.Add(a, _consts[66]))
	if er != 0 {
		goto aH
	}
	Fn10023(m)
	a = m.M
	goto v
aI:
	C = aw
	goto d
aJ:
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = eB
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	cv = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(cv) >> 20)
	eC = *(*int32)(unsafe.Add(a, _consts[69]))
	eD = Fn9991(m, eC, 33555012, r)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = r + 32
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70]))) = s + V
	ew = *(*int32)(unsafe.Add(a, _consts[71]))
	ex = -2
	*(*uint8)(unsafe.Add(a, uint32(ew+int32(uint32(s)>>4)))) = uint8(ex)
	if V == 0 {
		aw = s
		goto j
	}
	ey = 0
	ez = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ez+s, ey, V)
	aw = s
	goto j
aH:
	es = 0
	cs = *(*int64)(unsafe.Add(a, _consts[72]))
	ct = *(*int64)(unsafe.Add(a, _consts[73]))
	aQ = cs + ct
	cu = Fn10050(m)
	a = m.M
	if aQ < cu {
		goto aL
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn10051(m, aQ)
	a = m.M
aL:
	if !(uint32(B) < 8193) {
		et = Fn10052(m, B, 0)
		a = m.M
		aw = et
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[74]))))
	eu = Fn10048(m, au)
	a = m.M
	if eu == 0 {
		goto aJ
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[75]))))
	av = au * 12
	s = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
	ev = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[76])))
	if uint32(ev) <= uint32(s) {
		B = V
		goto v
	}
	goto aK
ay:
	W = C
	goto az
W:
	bP = bN
	goto X
g:
	ab = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto s
Y:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto g
	}
aM:
	cw = Fn9997(m, e)
	a = m.M
	ab = cw
	goto s
Z:
	aT = 9221120237041090560
	goto aa
ac:
	bS = -2147483648
	goto ad
ae:
	bT = 0
	goto af
ag:
	if 8 < uint32(d+-40) {
		goto w
	}
	j = *(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(e))))
	if 18444492273895866367 < uint64(j) {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j
x:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a9
	cY = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cY
	if base.I32_wrap_i64(a9) != 0 {
		goto aO
	}
	fR = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(fR) == 0 {
		goto w
	}
aO:
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ba
	bb = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bb
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c2
	Fn9338(m, b+928, b+576, b+560, b+544, 10)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
w:
	if d == 9 {
		goto aP
	}
	if d != 38 {
		goto aQ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c3
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bc
	Fn9961(m, b+928, b+480)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if fe != 6 {
		goto b
	}
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bd
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c5
	be = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	Fn9303(m, b+912, b+464, b+448, 132808088)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if aB&-129 == 67 {
		goto b
	}
	if aB < 6 {
		goto b
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+912))
	b2 = 0
	if base.B2i32(aB != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fS) != b2) == b2 {
		goto b
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c9
	Fn9306(m, b+880, b+432, b+416)
	a = m.M
	fg = m.ExcPending
	if fg == 0 {
		goto b
	}
a:
	return
ah:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	eX = *(*int32)(unsafe.Add(a, _consts[1]))
	fO = *(*float64)(unsafe.Add(a, uint32(X)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+base.I32_trunc_sat_f64_u(fO))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[82]))))
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(int32(uint32(eZ)>>4) & 1)
	goto t
ai:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	goto t
aj:
	e3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+uint32(_consts[82]))))
	if e4&7 != 2 {
		goto b
	}
	e5 = Fn9396(m)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(e5)
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	cO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cQ
	Fn9306(m, b+928, b+240, b+224)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	Fn9120(m, b+928, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 7
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fQ))
	e8 = Fn9397(m)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(e8)
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	cR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cT
	Fn9306(m, b+928, b+208, b+192)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	a7 = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	cU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cX
	Fn9338(m, b+928, b+176, b+160, b+144, 8)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto b
ak:
	b0 = bY
	goto al
aN:
	if j&4398046511104 != 0 {
		b1 = b + 928
		*(*int64)(unsafe.Add(a, uint32(b1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto x
aQ:
	if d != 72 {
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(e))))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_s(fk)
	bi = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bk
	dd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bk
	df = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = df
	Fn9338(m, b+928, b+400, b+384, b+368, 8)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto b
aP:
	b3 = c + base.I32_trunc_sat_f64_u(e)
	fh = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(fh)
	bf = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bg
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bh
	da = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	dc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dc
	Fn9338(m, b+928, b+528, b+512, b+496, 8)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(b3)+20)) = uint8(fj)
	goto b
ao:
	b5 = h
	goto ap
ar:
	v = *(*int64)(unsafe.Add(a, uint32(F)))
	if 18444492273895866367 < uint64(v) {
		goto aR
	}
	aI = aC
	aJ = aD
	aM = base.F64_reinterpret_i64(v)
y:
	cc = base.I32_trunc_sat_f64_u(aM)
	cd = 2147483647
	if uint32(cc) < uint32(cd) {
		goto aS
	}
	aK = cd
aT:
	ce = (int32(uint32(aK)>>16) ^ aK) * 2146121005
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	cf = int32(uint32(ce)>>15) ^ fJ ^ ce
aU:
	cg = cf & (aJ + -1)
	ch = c + aI + cg<<2
	fK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if fK != 0 {
		cf = cg + 1
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = bR
	goto ax
at:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>3))+uint32(_consts[74]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b8<<1)+uint32(_consts[75]))))
	aF = b8 * 12
	t = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[70])))
	fx = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[76])))
	if uint32(fx) <= uint32(t) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[70]))) = t + Z
	fy = 0
	fz = *(*int32)(unsafe.Add(a, _consts[71]))
	fA = 254
	*(*uint8)(unsafe.Add(a, uint32(fz+int32(uint32(t)>>4)))) = uint8(fA)
	if Z == fy {
		J = t
		goto h
	}
	base.MemoryFill(m, Y+t, int32(0), Z)
	J = t
	goto h
aV:
	fB = Fn10019(m, Z, 0)
	a = m.M
	J = fB
	goto h
aR:
	if v&4398046511104 != 0 {
		cb = b + 928
		*(*int64)(unsafe.Add(a, uint32(cb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		fG = 0
		fH = *(*int32)(unsafe.Add(a, _consts[64]))
		fI = *(*int32)(unsafe.Add(a, _consts[65]))
		fT = *(*float64)(unsafe.Add(a, uint32(b)+928))
		aI = fH
		aJ = fI
		aM = fT
		goto y
	}
	aI = aC
	aJ = aD
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto y
aS:
	aK = cc
	goto aT
}
