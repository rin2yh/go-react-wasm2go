package p199

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p198"
	"unsafe"
)

func Fn556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aI, b, aJ, aK, x, c, j, aL, k, q, aM, y, z, A, aN, aO int32
	var aP, aQ, aR, B, l, aS, n, r, aT, C, D, E, aU, aV, aW, aX int32
	var aY, aZ, a0, F, o, a1, p, s, a2, G, H, I, a3, a4, a5, a6 int32
	var a7, a8, a9, J, ba, t, bb, bc, K, e, bd, be, L, bf, bg, N int32
	var g, O, bh, bi, bj, P, bk, u, v, Q, w, f, R, bl, bm, S int32
	var bn, bo, bp, bq, T, br, bs, bt, U, bu, bv, bw int32
	var d, bx, by, bz, bA, bB, bC, V, W, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, X, Y, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, Z, aa, b9, ca, cb int64
	var cc, ab, ac, ad, ae, af, ag, ah, ai, cd, ce, aj, cf, cg, ak, al int64
	var am, ch, ci, cj, ck, cl, an, cm, cn, co, cp, cq, ao, ap, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, aq, ar, cC, as, cD, cE, at int64
	var au, h, cF, cG, cH, i, av, aw, cI, cJ, cK, cL, cM, ax, ay, cN int64
	var az, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, aA, aB int64
	var c1, c2, aC int64
	var c3, c4, c5, c6, c7, c8, c9, aD, da, aE, aF, db, dc, dd, de, df float64
	var dg, aG, aH float64
	aI = m.G0
	b = aI - 3056
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aJ-(b+1008)) < 131073 {
		goto i
	}
	Fn8678(m, b+1008)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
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
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = by
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bz == 7 {
		goto m
	}
	j = x
n:
	if j == 0 {
		k = x
		goto o
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aL
o:
	if k == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[2])))
	if int32(uint32(q)>>16) != k {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	y = c + aM
	z = q & 65535
	A = z << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bA
	c4 = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = c4
p:
	V = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = W
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bI
	Fn9876(m, b+800, b+704, b+688, b+672, b+656)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bK
	Fn10157(m, b+992, b+640, 622144, 6081936)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bM
	Fn10157(m, b+976, b+624, 139696, 6082008)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	aR = Fn10129(m, b+608, 5712, 6)
	a = m.M
	if aR == 0 {
		goto c
	}
	B = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bP == 7 {
		goto q
	}
	l = B
r:
	if l == 0 {
		n = B
		goto s
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aS
s:
	if n == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[3])))
	if int32(uint32(r)>>16) != n {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	C = c + aT
	D = r & 65535
	E = D << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bQ
	c6 = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = c6
t:
	X = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = X
	Fn10157(m, b+944, b+576, 692784, 6082152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bU
	Fn10157(m, b+928, b+560, 622144, 6082224)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bW
	Fn10157(m, b+912, b+544, 3152, 6082296)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bY
	Fn10157(m, b+896, b+528, 183536, 6082368)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b0
	Fn10157(m, b+880, b+512, 593888, 6082440)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b4
	Fn9887(m, b+800, b+496, b+480)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	F = 0
	c7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 7 {
		goto u
	}
	o = F
v:
	if o == 0 {
		p = F
		goto w
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a1
w:
	if p == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[4])))
	if int32(uint32(s)>>16) != p {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	G = c + a2
	H = s & 65535
	I = H << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b6
	c8 = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = c8
x:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	Fn10157(m, b+800, b+448, 592120, 6082584)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cc
	Fn10157(m, b+800, b+432, 622144, 6082656)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	Fn10157(m, b+800, b+416, 3152, 6082728)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	Fn10157(m, b+800, b+400, 183536, 6082800)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	Fn10157(m, b+800, b+384, 593888, 6082872)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ai
	cd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	Fn9900(m, b+864, b+368, b+352)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	J = c + l1
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(J)+1120)))
	c9 = *(*float64)(unsafe.Add(a, uint32(J)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	cf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cf
	Fn10157(m, b+800, b+336, 487464, 6082944)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cg
	ak = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ak
	am = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = am
	aD = float64(1)
	da = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(da) != 0 {
		goto y
	}
	aE = float64(0)
z:
	if base.I32_wrap_i64(am) != 0 {
		goto A
	}
	aF = aE
B:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aF
	t = Fn10106(m, 0, 2)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ci
	Fn10157(m, b+848, b+320, 622144, 6083016)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	Fn10157(m, b+800, b+304, 128032, 6083088)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+800))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	K = 3
	Fn9120(m, b+832, K)
	a = m.M
	dc = *(*float64)(unsafe.Add(a, uint32(b)+832))
	e = c + base.I32_trunc_sat_f64_u(dc)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cl)
	bd = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bd)
	be = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(be)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = db
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if L != 0 {
		goto C
	}
	bf = Fn10115(m, 892888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(bf)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	cm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = co
	Fn9394(m, b+800, b+288, 2610600, b+272)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
D:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	Fn10112(m, t, 0, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+t))) = 1
	N = 4
	Fn9120(m, b+816, N)
	a = m.M
	dd = *(*float64)(unsafe.Add(a, uint32(b)+816))
	g = c + base.I32_trunc_sat_f64_u(dd)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 122161091
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4695887099918811136
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(t)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ao
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	if O != 0 {
		goto E
	}
	bh = Fn10115(m, 892928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(bh)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	cr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ct
	Fn9394(m, b+800, b+240, 2610672, b+224)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
F:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cB
	Fn9876(m, b+800, b+208, b+192, b+176, b+160)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ar
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cC
	P = 0
	as = ar & 4294967295
	if as == 72 {
		u = P
		goto G
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cE
	Fn9115(m, b+800, b+144)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	Fn10116(m, b+128)
	a = m.M
	de = *(*float64)(unsafe.Add(a, uint32(b)+944))
	u = base.I32_trunc_sat_f64_u(de)
G:
	v = c + u
	df = *(*float64)(unsafe.Add(a, uint32(b)+960))
	Q = base.I32_trunc_sat_f64_u(df)
	w = c + Q
	f = P
H:
	if as != 72 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if R <= f {
		goto d
	}
	if uint32(R) <= uint32(f) {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bl) <= uint32(f) {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+bm+f<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ay
	cN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cN
	if base.I32_wrap_i64(ay) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(Q)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	cO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	Fn9424(m, b+800, b+64, f)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cQ
K:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cS
	U = f + 1
L:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	Fn10157(m, b+800, b+48, 455248, 6083160)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c0
	Fn10157(m, b+800, b+32, 111736, 6083232)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aB
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c2
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn9887(m, b+800, b+16, b)
	a = m.M
	bw = m.ExcPending
	if bw == 0 {
		f = U
		goto H
	}
a:
	return
m:
	j = base.I32_trunc_sat_f64_u(c3)
	goto n
j:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bC
	Fn9162(m, b+800, b+720, 872136, 6081864)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto p
c:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	m.G0 = b + 3056
	return
q:
	l = base.I32_trunc_sat_f64_u(c5)
	goto r
k:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bS
	Fn9162(m, b+800, b+592, 245536, 6082080)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto t
u:
	o = base.I32_trunc_sat_f64_u(c7)
	goto v
l:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b8
	Fn9162(m, b+800, b+464, 245536, 6082512)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto x
y:
	aE = aD
	goto z
A:
	aF = aD
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(L)
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(O)
	goto F
e:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ax
	goto f
d:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if cK != 0 {
		goto M
	}
	if u == 0 {
		goto c
	}
M:
	Fn10117(m)
	a = m.M
	cL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	Fn9116(m, b+800, b+80)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto c
I:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cG
	Fn9207(m, b+800, b+112)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+808))
	dg = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bo) < 3 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bp) <= 2 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bq)+16))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
h:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(aw+-1) {
		goto O
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		goto b
	}
	goto d
J:
	if h&4398046511104 != 0 {
		S = b + 800
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
g:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = av
	goto h
N:
	if i&4398046511104 != 0 {
		T = b + 736
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
b:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dg
	U = f
	goto L
O:
	if aw == 0 {
		goto b
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cJ
	br = Fn10003(m, b+96)
	a = m.M
	if br != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aK, b, aL, aM, aN, aO, e, L, aP, aQ, aR, r, aS, j, aT, k int32
	var s, aU, N, O, P, aV, aW, t, aX, aY, aZ, a0, u, Q, v, R int32
	var f, a1, a2, a3, S, a4, a5, a6, a7, a8, a9, T, w, ba, bb, bc int32
	var bd, be, bf, U, V, l, bg, n, x, bh, W, X, Y, bi, Z, bj int32
	var bk, y, bl, aa, o, bm, bn, bo, ab, p, ac, ad, z, bp, bq, i int32
	var ae, af, br, bs, bt, ag, ah, ai, aj, ak, bu, al, am, bv int32
	var c, bw, bx, by, bz, an, bA, bB, bC, bD, bE, bF, bG, A, B, ao int64
	var ap, bH, bI, bJ, bK, aq, ar, as, bL, bM, C, bN, at, au, bO, bP int64
	var bQ, bR, g, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var av, D, b5, aw, b6, b7, ax, E, b8, ay, az, F, aA, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, aB, aC, aD, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu, G, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, q, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, H, dn, do, I, d, dp, dq, aE, J, aF, aG, dr float64
	var aH, ds, dt, du, dv, dw, h, dx, dy, aI, K, aJ float64
	aK = m.G0
	b = aK - 3056
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aL-(b+992)) < 131073 {
		goto h
	}
	Fn8678(m, b+992)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
h:
	c = 0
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
	aN = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aN != 0 {
		goto t
	}
	Fn9120(m, b+976, 2)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bx
t:
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bz
	aO = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	L = e + l1
	dj = *(*float64)(unsafe.Add(a, uint32(L)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dj
	an = int64(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = an
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bA
	Fn9164(m, b+3040, b+736, b+720)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.F64_ne(dk, float64(0)) != 0 {
		r = l4
		goto u
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bE
	Fn10157(m, b+928, b+704, 128032, 3070032)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	Fn10157(m, b+912, b+688, 128016, 3070104)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	r = b + 912
u:
	A = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = A
	B = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = A
	Fn10157(m, b+3040, b+672, 45288, 3070176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ao
	dl = *(*float64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bH == 7 {
		goto v
	}
	j = 0
w:
	if j == 0 {
		k = aO
		goto x
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = aT
x:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[7])))
	if int32(uint32(s)>>16) != k {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	N = e + aU
	O = s & 65535
	P = O << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bI
	dm = *(*float64)(unsafe.Add(a, uint32(N+P+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dm
y:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aq
	Fn10157(m, b+3040, b+640, 262976, 3070320)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = as
	H = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = H
	t = base.I32_wrap_i64(as)
	if t != 72 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	aX = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(H))))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aX)
	u = b + 976
j:
	do = *(*float64)(unsafe.Add(a, uint32(u)))
	I = base.F64_add(do, float64(-1))
A:
	if base.F64_ge(I, float64(0)) == 0 {
		goto k
	}
	Q = base.I32_trunc_sat_f64_u(H)
	v = e + Q
	d = I
B:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = d
	if t != 72 {
		goto C
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto l
	}
	f = base.I32_trunc_sat_f64_u(d)
D:
	if 2147483646 < uint32(f) {
		goto m
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(a1) <= uint32(f) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(a2) <= uint32(f) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+a3+f<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = g
e:
	D = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b5
	if base.I32_wrap_i64(D) != 0 {
		ax = D
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(Q)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b6
	Fn9424(m, b+944, b+464, f)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ax = b7
F:
	dq = *(*float64)(unsafe.Add(a, uint32(b)+944))
	E = ax
	aE = dq
G:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b8
	Fn10157(m, b+3040, b+448, 128032, 3070392)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	Fn10157(m, b+3040, b+432, 45288, 3070464)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	F = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = J
	aA = *(*int64)(unsafe.Add(a, uint32(b)+904))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if F != 1 {
		goto H
	}
	if aA != 1 {
		goto b
	}
	if base.F64_eq(J, aF) != 0 {
		goto c
	}
b:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	Fn10157(m, b+3040, b+144, 128032, 3070536)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	Fn10157(m, b+3040, b+128, 45288, 3070608)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = aG
	if aD != 1 {
		goto n
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if cj != 1 {
		goto n
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+896))
	U = base.F64_lt(aG, dr)
I:
	if U != 0 {
		goto k
	}
	aH = base.F64_add(d, float64(-1))
	if base.F64_ge(aH, float64(0)) != 0 {
		d = aH
		goto B
	}
k:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cp
	V = 0
	ds = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cq == 7 {
		goto J
	}
	l = V
K:
	if l == 0 {
		n = V
		goto L
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = bg
L:
	if n == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[8])))
	if int32(uint32(x)>>16) != n {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	W = e + bh
	X = x & 65535
	Y = X << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	Z = W + Y + x&65528 + 8
	G = cr
M:
	dt = *(*float64)(unsafe.Add(a, uint32(Z)))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	cv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cD
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
N:
	m.G0 = b + 3056
	return
a:
	return
v:
	j = base.I32_trunc_sat_f64_u(dl)
	goto w
i:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bK
	Fn9162(m, b+3040, b+656, 245536, 3070248)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto y
z:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	Fn9872(m, b+3040, b+624)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = C
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bN
	if base.I32_wrap_i64(C) != 4 {
		goto O
	}
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = au
	bO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = au
	Fn9070(m, b+3040, 1, b+592, b+576)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	I = dn
	goto A
O:
	if C == 1 {
		u = b + 976
		goto j
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bR
	Fn9067(m, b+3040, b+608)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	u = b + 3040
	goto j
c:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = d
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	cK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cN
	Fn9876(m, b+848, b+352, b+336, b+320, b+304)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if y == 72 {
		goto P
	}
	if y == 81 {
		goto Q
	}
	if y != 0 {
		goto R
	}
	Fn10017(m, 42, 96824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = av
	goto e
f:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	dp = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	E = b4
	aE = dp
	goto G
C:
	if t&-129 != 67 {
		goto S
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bZ
	Fn9060(m, b+3040, b+528, b+512)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto f
l:
	if base.F64_gt(d, float64(0)) != 0 {
		goto T
	}
	R = 0
U:
	f = R
	goto D
T:
	R = -1
	goto U
m:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bV
	Fn9878(m, b+3040, b+496, b+480)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
E:
	if g&4398046511104 != 0 {
		S = b + 3040
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
S:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b3
	Fn9878(m, b+3040, b+560, b+544)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto f
H:
	T = base.I32_wrap_i64(aA)
	w = base.I32_wrap_i64(F)
	if w&-129 != 67 {
		goto V
	}
	if T&-129 == 67 {
		goto W
	}
V:
	if w != T {
		goto b
	}
	if w != 4 {
		goto X
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cc
	ba = Fn10146(m, b+416, b+400)
	a = m.M
	if ba == 0 {
		goto c
	}
	goto b
X:
	if base.I32_trunc_sat_f64_u(J) == base.I32_trunc_sat_f64_u(aF) {
		goto c
	}
	goto b
W:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cg
	bb = Fn10130(m, b+384, b+368)
	a = m.M
	if bb == 0 {
		goto b
	}
	goto c
n:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	be = Fn10149(m, b+112, b+96)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	U = base.B2i32(be == -1)
	goto I
J:
	l = base.I32_trunc_sat_f64_u(ds)
	goto K
o:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ct
	Fn9162(m, b+3040, b+80, 245448, 3070680)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	Z = b + 3040
	G = cu
	goto M
g:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	goto N
R:
	db = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dg
	Fn9292(m, b+832, b+192, b+176, b+160)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto g
Q:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if c0 != 1 {
		goto Y
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+848))
	h = dv
Z:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	p = base.I32_trunc_sat_f64_u(d)
aa:
	if base.F64_ne(d, base.F64_convert_i32_u(p)) != 0 {
		goto q
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ac = e + base.I32_trunc_sat_f64_u(dx)
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != -1 {
		ak = ad
		goto ab
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c6
	z = b + 272
	bp = 0
	bq = m.G0
	i = bq - 16
	m.G0 = i
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	dy = *(*float64)(unsafe.Add(a, uint32(z)))
	af = ae + base.I32_trunc_sat_f64_u(dy)
	br = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(br-bs+ae)))
	if bt&2147483647 == 2147483646 {
		aj = bp
		goto ac
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(i))) = c8
	ag = Fn9061(m, i)
	a = m.M
	ah = 0
	if ah < ag {
		goto ad
	}
	ai = ah
ae:
	aj = ai
ac:
	m.G0 = i + 16
	ak = aj
ab:
	if uint32(ak) <= uint32(p) {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
ag:
	*(*uint8)(unsafe.Add(a, uint32(e+bu+p)+4)) = uint8(am)
q:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = da
	goto g
P:
	du = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto r
	}
	o = base.I32_trunc_sat_f64_u(d)
ah:
	if 2147483646 < uint32(o) {
		goto s
	}
	if base.F64_ne(d, base.F64_convert_i32_u(o)) != 0 {
		goto s
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cP
	Fn10112(m, base.I32_trunc_sat_f64_u(du), o, b+208)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cR
ai:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cZ
	goto g
r:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aj
	}
	aa = 0
ak:
	o = aa
	goto ah
aj:
	aa = -1
	goto ak
s:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cX
	Fn9292(m, b+816, b+256, b+240, b+224)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ai
Y:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bn != 1 {
		goto al
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c2
am:
	dw = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	h = dw
	goto Z
al:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c4
	Fn9062(m, b+3040, b+288)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto am
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto an
	}
	ab = 0
ao:
	p = ab
	goto aa
an:
	ab = -1
	goto ao
ad:
	ai = ag
	goto ae
af:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		al = 0
		goto ap
	}
	aI = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aI)), h)
	if base.F64_lt(K, float64(0)) != 0 {
		goto aq
	}
	aJ = K
ar:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
ap:
	am = al
	goto ag
aq:
	aJ = base.F64_add(K, aI)
	goto ar
}
func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var au, b, av, aw, d, f, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, v, g, aL, h, n, aM, w, x, y, aN, aO, aP int32
	var z, i, aQ, j, o, aR, A, B, C, aS, D, e, aT, E, aU, aV int32
	var aW, aX, F, k, aY, l, p, aZ, G, H, I, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8 int32
	var c, J, a9, ba, bb, K, bc, bd, L, N, be, bf, bg, bh, bi, bj int64
	var bk, bl, O, P, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, Q, bw int64
	var bx, R, by, bz, S, T, U, V, bA, bB, bC, bD, bE, bF, bG, bH int64
	var q, r, bI, bJ, bK, bL, bM, bN, bO, bP, W, X, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, Y, Z, b1, b2, aa, b3, b4, b5, ab int64
	var b6, b7, b8, ac, ad, b9, ca, cb, cc, cd, ce, cf, ae, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, af, ag, ct, cu, cv, cw int64
	var ah, cx, cy, ai, cz, cA, aj, ak, s, t, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, al, am, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var u, c4, an, ao, c5, ap, aq, c6, c7, c8, c9, ar, da, db, dc, dd float64
	var de, df, dg, dh, as, at, di float64
	au = m.G0
	b = au - 3296
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+1248)) < 131073 {
		goto b
	}
	Fn8678(m, b+1248)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = u
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	f = d + l1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	c4 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = J
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a9
	Fn10157(m, b+1200, b+928, 454760, 4079112)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if ay != 6 {
		goto m
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bb
	Fn8778(m, b+1008, b+848)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(K+-1) {
		goto n
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto c
	}
d:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bt
	Fn9881(m, b+992, b+752, b+736)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bv
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = u
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Q
	c5 = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = c5
	if Q != 6 {
		goto o
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bx
	Fn8778(m, b+976, b+640)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(R+-1) {
		goto p
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto f
	}
g:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bT
	Fn9870(m, b+992, b+528, b+512, b+496)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
q:
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = c6
r:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bW
	v = 0
	c7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bX == 7 {
		goto s
	}
	g = v
t:
	if g == 0 {
		h = v
		goto u
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aL
u:
	if h == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[9])))
	if int32(uint32(n)>>16) != h {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	w = d + aM
	x = n & 65535
	y = x << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bY
	c8 = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = c8
v:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b2
	Fn9878(m, b+1120, b+464, b+448)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(f)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = u
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(f)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b3
	Fn10157(m, b+992, b+432, 6328, 4079400)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b5
	z = 0
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ab == 7 {
		goto w
	}
	i = z
x:
	if i == 0 {
		j = z
		goto y
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aQ
y:
	if j == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[10])))
	if int32(uint32(o)>>16) != j {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	A = d + aR
	B = o & 65535
	C = B << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b6
	da = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = da
z:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ac
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ca
	db = *(*float64)(unsafe.Add(a, uint32(l4)))
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	D = 5
	Fn9120(m, b+992, D)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cd
	dc = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	e = d + base.I32_trunc_sat_f64_u(dc)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ar
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = dd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ce)
	de = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = de
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(cf)
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aT)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = db
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if E != 0 {
		goto A
	}
	aU = Fn10115(m, 456408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(aU)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ci
	Fn9394(m, b+992, b+400, 2270328, b+384)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
B:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cm
	Fn9900(m, b+1072, b+368, b+352)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = co
	Fn10157(m, b+1056, b+336, 289144, 4079544)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	F = 0
	df = *(*float64)(unsafe.Add(a, uint32(l3)))
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cp == 7 {
		goto C
	}
	k = F
D:
	if k == 0 {
		l = F
		goto E
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aY
E:
	if l == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[12])))
	if int32(uint32(p)>>16) != l {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	G = d + aZ
	H = p & 65535
	I = H << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cq
	dg = *(*float64)(unsafe.Add(a, uint32(G+I+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dg
F:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ag
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	Fn9870(m, b+1104, b+304, b+288, b+272)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ah
	dh = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dh
	if ah != 6 {
		goto G
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	Fn8778(m, b+944, b+176)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(ai+-1) {
		goto H
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+944))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto k
	}
l:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	Fn9870(m, b+992, b+64, b+48, b+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
I:
	di = *(*float64)(unsafe.Add(a, uint32(b)+992))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = di
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 0 {
		goto K
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	Fn10004(m, l0, b+16, b)
	a = m.M
L:
	m.G0 = b + 3296
	return
a:
	return
m:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bl
	Fn10157(m, b+1088, b+912, 96720, 6231624)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = O
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bp
	Fn9870(m, b+992, b+896, b+880, b+864)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
c:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = L
	Fn10157(m, b+1152, b+816, 96720, 4079184)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bj
	Fn9870(m, b+1184, b+800, b+784, b+768)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
n:
	if K == 0 {
		goto d
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bd
	az = Fn10003(m, b+832)
	a = m.M
	if az == 0 {
		goto d
	}
	goto c
o:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bH
	Fn10157(m, b+992, b+720, 96720, 6231696)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = q
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bN
	Fn9876(m, b+992, b+704, b+688, b+672, b+656)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bP
	goto r
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	Fn10157(m, b+1168, b+608, 96720, 4079256)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bF
	Fn9876(m, b+992, b+592, b+576, b+560, b+544)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto q
p:
	if R == 0 {
		goto g
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bz
	aF = Fn10003(m, b+624)
	a = m.M
	if aF == 0 {
		goto g
	}
	goto f
s:
	g = base.I32_trunc_sat_f64_u(c7)
	goto t
h:
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b0
	Fn9162(m, b+992, b+480, 214592, 4079328)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto v
w:
	i = base.I32_trunc_sat_f64_u(ar)
	goto x
i:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b8
	Fn9162(m, b+992, b+416, 214592, 4079472)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(E)
	goto B
C:
	k = base.I32_trunc_sat_f64_u(df)
	goto D
j:
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cs
	Fn9162(m, b+992, b+320, 263232, 4079616)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto F
G:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cI
	Fn10157(m, b+1024, b+256, 96720, 6231768)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cQ
	Fn9876(m, b+992, b+240, b+224, b+208, b+192)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cS
	goto J
k:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	Fn10157(m, b+992, b+144, 96720, 4079688)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	Fn9876(m, b+992, b+128, b+112, b+96, b+80)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto I
H:
	if ai == 0 {
		goto l
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cA
	a2 = Fn10003(m, b+160)
	a = m.M
	if a2 == 0 {
		goto l
	}
	goto k
K:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
	goto L
}
func Fn1432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aS, b, aT, aU, v, D, c, e, f, aV, aW, aX, aY, g, w, aZ int32
	var E, F, G, a0, a1, a2, a3, h, x, a4, H, I, J, a5, a6, i int32
	var j, K, a7, a8, a9, ba, bb, bc, L, k, bd, l, y, be, N, O int32
	var P, bf, bg, Q, n, bh, o, z, bi, R, S, T, bj, bk, bl, U int32
	var p, bm, q, A, bn, V, W, X, bo, Y, bp, Z, r, bq, s, B int32
	var br, aa, ab, ac, bs, bt, bu, ad, t, bv, u, C, bw, ae, af, ag int32
	var bx, by, bz, bA, ah, bB, bC, bD, bE, bF int32
	var d, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ai, aj, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, ak, al, b1, b2, b3, b4, b5, b6 int64
	var am, b7, b8, b9, ca, cb, an, ao, cc, cd, ap, ce, cf, aq, ar, cg int64
	var ch, as, ci, cj, at, ck, cl, cm, cn, co, cp, au, av, cq, cr, cs int64
	var ct, cu, cv, aw, ax, cw, cx, ay, cy, cz, cA, cB, cC, cD, cE, cF int64
	var az, aA, aB, cG, cH, cI, cJ, cK, cL, cM, aC, aD, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, aE, aF, cZ, c0, aG, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, aH, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, aI, aJ, aK, aL, aM, aN, du, dv, dw, dx, aO, aP float64
	var dy, dz, dA, dB, dC, dD, dE, aQ, aR, dF float64
	aS = m.G0
	b = aS - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aT-(b+1040)) < 131073 {
		goto f
	}
	Fn8678(m, b+1040)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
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
	v = 0
	D = Fn10106(m, v, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(D)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = v
	dq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG == 7 {
		goto s
	}
	e = v
t:
	f = c + e
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
g:
	bH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bI
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aW = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dr))+12))
	if aW == 0 {
		goto u
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bM
	Fn10157(m, b+976, b+752, 111680, 3392304)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e != 0 {
		goto v
	}
	g = 0
w:
	if g == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+3392376+g<<2&28)))
	if int32(uint32(w)>>16) != g {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = c + aZ
	F = w & 65535
	G = F << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bN
	ds = *(*float64)(unsafe.Add(a, uint32(E+G+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ds
x:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ai
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bR
	Fn9881(m, b+944, b+720, b+704)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(l0)))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bU
	Fn9870(m, b+1008, b+688, b+672, b+656)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
y:
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = an
	ao = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ao
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = an
	Fn9906(m, b+864, b+544, b+528)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(ap+-1) {
		goto z
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto g
	}
i:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aq
	ar = 4635470653959438336
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ar
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	Fn9906(m, b+832, b+496, b+480)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(as+-1) {
		goto A
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto j
	}
k:
	ad = 0
	dD = *(*float64)(unsafe.Add(a, uint32(l2)))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cV == 7 {
		goto B
	}
	t = ad
C:
	if t == 0 {
		u = ad
		goto D
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bv
D:
	if u == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[14])))
	if int32(uint32(C)>>16) != u {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ae = c + bw
	af = C & 65535
	ag = af << 3
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cW
	dE = *(*float64)(unsafe.Add(a, uint32(ae+ag+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dE
E:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c0
	Fn9881(m, b+784, b+176, b+160)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(aG+-1) {
		goto F
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto b
	}
c:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c6
	Fn10155(m, b+992, b+128, 245448, 3393024, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c8
	ah = c + l1
	dF = *(*float64)(unsafe.Add(a, uint32(ah)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dF
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	Fn10157(m, b+896, b+112, 237608, 3393096)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dd
	Fn10155(m, b+928, b+96, 245536, 3393168, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	Fn10157(m, b+912, b+80, 262944, 3393240)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	dk = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	Fn9876(m, b+768, b+64, b+48, b+32, b+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	Fn10015(m, b)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	e = base.I32_trunc_sat_f64_u(dq)
	goto t
u:
	if e != 0 {
		goto G
	}
	h = 0
H:
	if h == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+3392448+h<<2&28)))
	if int32(uint32(x)>>16) != h {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = c + a4
	I = x & 65535
	J = I << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bY
	dt = *(*float64)(unsafe.Add(a, uint32(H+J+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dt
I:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ak
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b2
	Fn9881(m, b+896, b+624, b+608)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b4
	i = Fn10049(m, aV, 72)
	a = m.M
	j = c + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	K = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b6
	Fn10109(m, i, K, b+592)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(i)
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b7
	Fn9301(m, b+896, b+576, b+560)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cb
	goto y
v:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	g = aY
	goto w
h:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bP
	Fn9162(m, b+896, b+736, 269808, 3392376)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto x
G:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	h = a3
	goto H
m:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b0
	Fn9162(m, b+896, b+640, 269808, 3392448)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto I
z:
	if ap == 0 {
		goto i
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cf
	a9 = Fn10003(m, b+512)
	a = m.M
	if a9 != 0 {
		goto g
	}
	goto i
b:
	m.G0 = b + 3088
	return
j:
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(at+-1) {
		goto J
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l3)))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		goto d
	}
n:
	Q = 0
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cs == 7 {
		goto K
	}
	n = Q
L:
	if n == 0 {
		o = Q
		goto M
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bh
M:
	if o == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[15])))
	if int32(uint32(z)>>16) != o {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	R = c + bi
	S = z & 65535
	T = S << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ct
	dx = *(*float64)(unsafe.Add(a, uint32(R+T+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dx
N:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cx
	Fn9881(m, b+800, b+368, b+352)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(ay+-1) {
		goto O
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		goto e
	}
	goto b
A:
	if as == 0 {
		goto k
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cj
	bb = Fn10003(m, b+464)
	a = m.M
	if bb == 0 {
		goto k
	}
	goto j
d:
	L = 0
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cm == 7 {
		goto P
	}
	k = L
Q:
	if k == 0 {
		l = L
		goto R
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bd
R:
	if l == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[16])))
	if int32(uint32(y)>>16) != l {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + be
	O = y & 65535
	P = O << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cn
	dv = *(*float64)(unsafe.Add(a, uint32(N+P+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dv
S:
	au = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cr
	Fn9881(m, b+896, b+416, b+400)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto n
J:
	if at == 0 {
		goto d
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	bc = Fn10003(m, b+448)
	a = m.M
	if bc != 0 {
		goto n
	}
	goto d
P:
	k = base.I32_trunc_sat_f64_u(du)
	goto Q
p:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	Fn9162(m, b+896, b+432, 227976, 3392520)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto S
K:
	n = base.I32_trunc_sat_f64_u(dw)
	goto L
o:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cv
	Fn9162(m, b+896, b+384, 294304, 3392592)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto N
e:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cB
	U = 0
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto T
	}
	p = U
U:
	if p == 0 {
		q = U
		goto V
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bm
V:
	if q == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[17])))
	if int32(uint32(A)>>16) != q {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	V = c + bn
	W = A & 65535
	X = W << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cD
	dz = *(*float64)(unsafe.Add(a, uint32(V+X+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dz
W:
	az = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = az
	Y = c + l1
	dA = *(*float64)(unsafe.Add(a, uint32(Y)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dA
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	cG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cG
	Fn10157(m, b+896, b+304, 234536, 3392736)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cI
	Z = 0
	dB = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cJ == 7 {
		goto X
	}
	r = Z
Y:
	if r == 0 {
		s = Z
		goto Z
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bq
Z:
	if s == 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[18])))
	if int32(uint32(B)>>16) != s {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aa = c + br
	ab = B & 65535
	ac = ab << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cK
	dC = *(*float64)(unsafe.Add(a, uint32(aa+ac+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dC
aa:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	Fn10157(m, b+912, b+272, 262944, 3392880)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	Fn9876(m, b+896, b+256, b+240, b+224, b+208)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
O:
	if ay == 0 {
		goto e
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cz
	bl = Fn10003(m, b+336)
	a = m.M
	if bl != 0 {
		goto b
	}
	goto e
T:
	p = base.I32_trunc_sat_f64_u(dy)
	goto U
q:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cF
	Fn9162(m, b+896, b+320, 245448, 3392664)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto W
X:
	r = base.I32_trunc_sat_f64_u(dB)
	goto Y
r:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cM
	Fn9162(m, b+896, b+288, 245536, 3392808)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto aa
B:
	t = base.I32_trunc_sat_f64_u(dD)
	goto C
l:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cY
	Fn9162(m, b+896, b+192, 294400, 3392952)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto E
F:
	if aG == 0 {
		goto c
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	bz = Fn10003(m, b+144)
	a = m.M
	if bz != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1586(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, ap, aq, e, d, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, w, aH, h, aI, aJ, x, f, aK, y, aL int32
	var aM, aN, aO, aP, aQ, i, aR, z, aS, aT, aU, A, j, aV, B, aW int32
	var aX, t, u, g, C, aY, aZ, a0, a1, a2, a3, a4, k, l, D, E int32
	var a5, a6, a7 int32
	var c, F, a8, G, H, a9, ba, I, bb, J, bc, bd, be, K, bf, bg int64
	var L, N, bh, bi, bj, bk, bl, bm, bn, bo, bp, O, P, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, n int64
	var bI, bJ, bK, bL, o, v, bM, bN, Q, bO, R, bP, bQ, bR, S, bS int64
	var T, bT, bU, bV, U, bW, V, bX, bY, W, bZ, b0, b1, b2, X, b3 int64
	var b4, b5, Y, Z, p, b6, b7, b8, b9, ca, cb, aa, cc, ab, cd, ce int64
	var ac, cf, cg, ch, q, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, ad, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, ae int64
	var cJ, cK, af, ag, cL, cM, cN, r, ah, ai, s, cO, cP, cQ, cR, cS float64
	var cT, cU, aj, ak, cV, cW, cX, al, cY, am, an, cZ float64
	ao = m.G0
	b = ao - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ap-(b+1344)) < 131073 {
		goto d
	}
	Fn8678(m, b+1344)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = F
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a8
	Fn10157(m, b+1312, b+848, 137896, 5546976)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if as == 0 {
		goto l
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = H
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = H
	Fn9166(m, b+3392, b+832, 304, b+816, 5547048, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = cK
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bb
	Fn10157(m, b+3392, b+800, 137896, 5547120)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = J
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bc
	if base.I32_wrap_i64(J) != 9 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = be
	Fn8778(m, b+960, b+704)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(K+-1) {
		goto n
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+960))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto e
	}
f:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	Fn10157(m, b+1280, b+592, 3152, 5547336)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	Fn8800(m, b+3392, b+576, b+560)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bG
o:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	n = bH
	r = cN
p:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = n
	if 1 < uint64(n+-1) {
		goto q
	}
	ah = float64(0)
	if base.F64_gt(r, ah)|base.F64_lt(r, ah) != 1 {
		goto c
	}
b:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 3408
	return
a:
	return
l:
	Fn10017(m, 42, 96824)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	Fn10157(m, b+1216, b+784, 97168, 6297576)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = br
	Fn10157(m, b+1200, b+768, 3152, 6297648)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bx
	Fn9870(m, b+3392, b+752, b+736, b+720)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	cM = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	n = by
	r = cM
	goto p
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	Fn10157(m, b+3392, b+672, 97168, 5547192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bh
	cL = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = cL
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bj
	Fn10157(m, b+1248, b+656, 3152, 5547264)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	Fn9870(m, b+1296, b+640, b+624, b+608)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto o
n:
	if K == 0 {
		goto f
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bg
	av = Fn10003(m, b+688)
	a = m.M
	if av == 0 {
		goto f
	}
	goto e
c:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bL
	Fn10157(m, b+3392, b+528, 710344, 5547408)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	ai = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ai
	if o == 0 {
		goto g
	}
	w = base.I32_trunc_sat_f64_u(ai)
	if o != 7 {
		goto r
	}
	if w == 0 {
		goto g
	}
r:
	v = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = v
	s = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = s
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	h = e + aH
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1600)))
	cO = *(*float64)(unsafe.Add(a, uint32(h)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = cO
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bM
	cP = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = cP
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bO
	Fn10157(m, b+3392, b+512, 444352, 5547480)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = R
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bP
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bR
	Fn10157(m, b+3392, b+496, 3152, 5547552)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = S
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bS
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	x = 4
	Fn9120(m, b+1184, x)
	a = m.M
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	f = e + base.I32_trunc_sat_f64_u(cT)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(R)
	aK = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aK)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4658498825491578880
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cR
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cS
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if y != 0 {
		goto s
	}
	aL = Fn10115(m, 750192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aL)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bV
	Fn9394(m, b+3392, b+480, 2494464, b+464)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
t:
	cU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = cU
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bW
	Fn10157(m, b+1152, b+448, 137896, 5547624)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(V+-1) {
		goto u
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto h
	}
i:
	A = b + 1120
	Fn9120(m, A, 2)
	a = m.M
	j = A
j:
	Y = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Z
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Fn9876(m, b+3392, b+352, b+336, b+320, b+304)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cb
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	al = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = base.I64_extend_i32_u(B) & 255
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cc
	Fn10157(m, b+1056, b+288, 721672, 5547768)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(ab+-1) {
		goto v
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	an = float64(0)
	t = base.F64_gt(am, an) | base.F64_lt(am, an) ^ 1
k:
	u = 2
	Fn9120(m, b+1040, u)
	a = m.M
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	g = e + base.I32_trunc_sat_f64_u(cZ)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = al
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(u)
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if C != 0 {
		goto w
	}
	aY = Fn10115(m, 750264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aY)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	Fn9394(m, b+3392, b+256, 2494608, b+240)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
x:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = q
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	Fn9876(m, b+1024, b+224, b+208, b+192, b+176)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if base.I32_wrap_i64(o) != 72 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e+w)+12))
	if a1 == 0 {
		goto z
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	Fn10157(m, b+1008, b+96, 111680, 5547840)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cv
	Fn9870(m, b+3392, b+80, b+64, b+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
q:
	if n == 0 {
		goto c
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bJ
	aF = Fn10003(m, b+544)
	a = m.M
	if aF != 0 {
		goto b
	}
	goto c
g:
	Fn10017(m, 42, 97192)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(y)
	goto t
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	cV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cV
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	Fn10157(m, b+1088, b+416, 137896, 5547696)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b1
	Fn9896(m, b+3392, b+400)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	Fn9120(m, b+1072, 2)
	a = m.M
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	i = e + base.I32_trunc_sat_f64_u(cX)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(b2)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = cW
	aR = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aR)
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	if z != 0 {
		goto A
	}
	aS = Fn10115(m, 750240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aS)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	Fn9394(m, b+3392, b+384, 2494536, b+368)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	j = b + 1072
	goto j
u:
	if V == 0 {
		goto i
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bY
	aO = Fn10003(m, b+432)
	a = m.M
	if aO == 0 {
		goto i
	}
	goto h
A:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(z)
	j = b + 1072
	goto j
v:
	if base.B2i32(ab == 0) != 0 {
		t = 1
		goto k
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce
	aX = Fn10003(m, b+272)
	a = m.M
	t = base.B2i32(aX == 0)
	goto k
w:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(C)
	goto x
y:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cC
	Fn10157(m, b+992, b+160, 111680, 6297720)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cI
	Fn9870(m, b+3392, b+144, b+128, b+112)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
z:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	k = Fn10049(m, a4, 72)
	a = m.M
	l = e + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	D = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + D
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	Fn10109(m, k, E, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(k)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = cA
	Fn9301(m, b+3392, b+D, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var v, al, b, w, d, x, am, an, ao, y, z, ap, aq, A, o, p int32
	var j, B, ar, as, C, at, D, au, E, F, G, av, aw, ax, H, I int32
	var ay, az, aA, aB, aC, aD, aE, J, k, K, e, aF, aG, aH, aI, L int32
	var q, g, i, N, r, aJ, aK, aL, O, aM, aN, aO, aP, f, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, s, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, P, Q, t, R, S, bf, u, bg int32
	var bh, bi, bj, bk, bl int32
	var c, T, U, bm, bn, n, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, V, bM int64
	var bN, bO, bP, bQ, bR, h, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, W, X, cb, Y, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, Z, aa, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, ab, ac, ad int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, ae, af, ag, ah, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, ai, aj, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, ak, dr, ds int64
	var dt, du, dv, l, dw, dx, dy, dz float64
	_, _, _, _, _, _, _ = ao, aq, ar, aw, aW, bi, bk
	v = 0
	al = m.G0
	b = al - 3376
	m.G0 = b
	w = -1
	d = v
	x = v
p:
	if w == 1 {
		G = x
		goto g
	}
	if 33030144 <= uint32(b+1296) {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+1296)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	Fn8678(m, b+1296)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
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
	ao = 0
	y = *(*int32)(unsafe.Add(a, _consts[22]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	ap = *(*int32)(unsafe.Add(a, _consts[23]))
	if y < ap {
		D = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	aq = 0
	A = *(*int32)(unsafe.Add(a, _consts[22]))
	o = *(*int32)(unsafe.Add(a, _consts[23]))
	if A <= o {
		B = o
		goto q
	}
	p = o
r:
	if p != 0 {
		goto s
	}
	j = 8
t:
	if j < A {
		p = j
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = j
	B = j
q:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[24]))
	C = Fn8674(m, as, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[24])) = C
	if C != 0 {
		goto u
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 3376
	return
v:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = bl + -1
	goto b
w:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = bj + -1
	goto b
x:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto b
a:
	be = int32(m.ExcTag)
	dq = int64(m.ExcVals[0])
	m.ExcPending = 0
	if be == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	return
g:
	if G != 0 {
		goto A
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = T
	U = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = T
	Fn9888(m, b+1280, b+520, b+504)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	aw = base.B2i32(n != 72)
	if n != 72 {
		goto B
	}
	ax = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	I = base.I32_trunc_sat_f64_u(dt)
	ay = *(*int32)(unsafe.Add(a, uint32(H+I)+12))
	if ay == ax {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bp
	Fn10157(m, b+1216, b+440, 212672, 3673680)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bt
	Fn9881(m, b+1232, b+424, b+408)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
D:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bz
	J = I
	k = H
E:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bH
	K = k + J
	e = d
F:
	if n != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aF)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 0
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = V
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if bM != V {
		goto I
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.F64_gt(dv, float64(0)) != 0 {
		goto j
	}
J:
	dz = *(*float64)(unsafe.Add(a, uint32(l6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(dz))))
	if uint32(a7) < 3 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	da = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c8
	db = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dd
	Fn9873(m, b+880, b+264, b+248, b+232)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = ba + -1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bb == a9 {
		goto x
	}
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	goto b
i:
	au = *(*int32)(unsafe.Add(a, _consts[24]))
	E = au + D*164 + -164
	F = b + 748
	if F == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	G = 0
	goto g
u:
	at = *(*int32)(unsafe.Add(a, _consts[22]))
	D = at
	goto i
s:
	j = p << 1
	goto t
L:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = aX + -1
	cF = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cF
	ab = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ab
	if base.I32_wrap_i64(ab) != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	Fn10017(m, 42, 96824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bB
	Fn10157(m, b+1200, b+488, 212672, 6212256)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
	Fn9881(m, b+1248, b+472, b+456)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	J = base.I32_trunc_sat_f64_u(du)
	k = aE
	goto E
C:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bv
	Fn8737(m, b+1072, b+392)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bx
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bJ
	Fn9872(m, b+1056, b+376)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bL
	goto H
j:
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L != 72 {
		goto O
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if bR != 1 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto k
	}
	g = base.I32_trunc_sat_f64_u(l)
	i = e
P:
	if 2147483646 < uint32(g) {
		goto l
	}
	if base.F64_ne(l, base.F64_convert_i32_u(g)) != 0 {
		goto l
	}
	dw = *(*float64)(unsafe.Add(a, uint32(l3)))
	N = base.I32_trunc_sat_f64_u(dw)
	r = k + N
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aJ) <= uint32(g) {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aK) <= uint32(g) {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(k+aL+g<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h
e:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = X
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cb
	if base.I32_wrap_i64(X) != 0 {
		goto R
	}
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cc
	Fn9424(m, b+1024, b+120, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ce
R:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cg
	f = i
f:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ci
	if n != 72 {
		goto S
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aQ == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = f
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	Fn10157(m, b+944, b+56, 212672, 3673752)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cm
	Fn9881(m, b+928, b+40, b+24)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = co
U:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cu
V:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cE
	e = f
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bQ
	aH = Fn10149(m, b+360, b+344)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 1 {
		goto J
	}
	goto j
d:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = W
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b8
	Fn9878(m, b+960, b+184, b+168)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ca
	f = e
	goto f
O:
	if L&-129 != 67 {
		goto c
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if bY != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b2
	Fn9060(m, b+976, b+216, b+200)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = b4
	f = e
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	if base.F64_gt(l, float64(0)) != 0 {
		goto W
	}
	q = 0
X:
	g = q
	i = q
	goto P
W:
	q = -1
	goto X
l:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = i
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	Fn9878(m, b+992, b+152, b+136)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bX
	f = i
	goto f
Q:
	if h&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+3372)) = i
		O = b + 1040
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = f
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	Fn10157(m, b+1168, b+104, 212672, 6212328)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = f
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cA
	Fn9881(m, b+896, b+88, b+72)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cC
	goto V
T:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = f
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cq
	Fn8737(m, b+912, b+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cs
	goto U
M:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ac
	ad = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	cG = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cG
	cH = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ac
	Fn8916(m, b+848, b+728, b+712, 1841185875, 3673824)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cK&4294967167 != 67 {
		goto Y
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cM
Z:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 4696017666924609536
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4662254757212061696
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	Fn10143(m, b+1136, 3, b+768)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	s = base.I32_wrap_i64(ah)
	if s == 58 {
		goto m
	}
	if s == 195 {
		goto m
	}
	if s != 67 {
		goto aa
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cS
	Fn9281(m, b+1120, b+680, b+664)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if a3 != 58 {
		goto ab
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ai
	aj = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c1
	Fn9241(m, b+1104, b+584, b+568, 1841185875, b+552, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c7
	Fn10015(m, b+536)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto N
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cO
	Fn9072(m, b+816, b+696)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto Z
aa:
	if ah != 1 {
		goto ad
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if cT == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
		dx = *(*float64)(unsafe.Add(a, uint32(b)+1168))
		dy = *(*float64)(unsafe.Add(a, uint32(b)+1136))
		*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_add(dx, dy)
		goto n
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cX
	Fn9558(m, b+1120, b+648, b+632)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto n
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = d
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c5
	Fn9166(m, b+1104, b+616, 392, b+600, 3673896, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto ac
K:
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dj
	Fn9878(m, b+864, b+328, b+312)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dl
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bd == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dp
	Fn10004(m, l0, b+296, b+280)
	a = m.M
	goto v
y:
	P = int32(dq)
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	R = b + 748
	S = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if S == 0 {
		goto o
	}
	if R == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if bf == R {
		goto ae
	}
	u = 0
af:
	if u != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(b)+3372))
		w = u
		d = bg
		x = Q
		goto p
	}
	Fn66(m, t, Q)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	u = S
	goto af
}
func Fn2953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a3, b, a4, a5, a6, a7, H, c, e, a8, f, y, a9, I, J, K int32
	var ba, bb, L, g, bc, h, z, bd, N, O, P, be, bf, Q, i, bg int32
	var j, A, bh, R, S, T, bi, bj, bk, bl, U, k, bm, l, B, bn int32
	var V, W, X, bo, bp, Y, n, bq, o, C, br, Z, aa, ab, bs, bt int32
	var ac, p, bu, q, D, bv, ad, ae, af, bw, bx, by, ag, r, bz, s int32
	var E, bA, ah, ai, aj, bB, bC, ak, t, bD, u, F, bE, al, am, an int32
	var bF, bG, bH, bI, ao, v, bJ, w, G, bK, ap, aq, ar, bL, bM, bN int32
	var bO int32
	var d, as, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var at, au, av, aw, b3, b4, b5, b6, b7, b8, b9, ca, ax, ay, az, aA int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, aB, ct, cu, cv, cw, cx, cy, cz, cA, aC, aD, aE, aF, cB int64
	var cC, cD, cE, cF, cG, cH, cI, aG, aH, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, aI, aJ, aK, aL, cT, cU, aM, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, aN, aO, aP, aQ, c3, c4, c5, c6, c7, c8, c9, da, aR, aS int64
	var db, dc, dd, de, df, dg, x, aT, dh, di, dj, dk, dl, dm, dn, do int64
	var aU, aV, dp, dq, dr, ds, dt, du, aW int64
	var dv, dw, dx, dy, dz, dA, dB, aX, aY, dC, dD, dE, dF, dG, dH, aZ float64
	var a0, dI, dJ, dK, dL, a1, a2, dM, dN float64
	a3 = m.G0
	b = a3 - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a4-(b+880)) < 131073 {
		goto e
	}
	Fn8678(m, b+880)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if as == d {
		goto f
	}
	if as != 7 {
		goto s
	}
	dv = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dv) == 0 {
		goto f
	}
s:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
	Fn10157(m, b+848, b+672, 175952, 3856920)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bU
	Fn10157(m, b+816, b+656, 149184, 3856992)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bY
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bZ == 7 {
		goto t
	}
	e = H
u:
	if e == 0 {
		f = H
		goto v
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a8
v:
	if f == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[27])))
	if int32(uint32(y)>>16) != f {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	I = c + a9
	J = y & 65535
	K = J << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b0
	dx = *(*float64)(unsafe.Add(a, uint32(I+K+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dx
w:
	at = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = au
	av = 4683249381988630528
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b3
	Fn9870(m, b+768, b+624, b+608, b+592)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b6
	L = 0
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b7 == 7 {
		goto x
	}
	g = L
y:
	if g == 0 {
		h = L
		goto z
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bc
z:
	if h == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[28])))
	if int32(uint32(z)>>16) != h {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	N = c + bd
	O = z & 65535
	P = O << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b8
	dz = *(*float64)(unsafe.Add(a, uint32(N+P+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dz
A:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ay
	az = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cb
	Fn9870(m, b+768, b+560, b+544, b+528)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ce
	Q = 0
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto B
	}
	i = Q
C:
	if i == 0 {
		j = Q
		goto D
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bg
D:
	if j == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[29])))
	if int32(uint32(A)>>16) != j {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	R = c + bh
	S = A & 65535
	T = S << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cg
	dB = *(*float64)(unsafe.Add(a, uint32(R+T+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dB
E:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cm
	Fn10157(m, b+800, b+496, 141216, 3857280)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cp
	Fn9870(m, b+768, b+480, b+464, b+448)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(aB+-1) {
		goto F
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto j
	}
b:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cO
	ac = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l2)))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cP == 7 {
		goto G
	}
	p = ac
H:
	if p == 0 {
		q = ac
		goto I
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bu
I:
	if q == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[30])))
	if int32(uint32(D)>>16) != q {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ad = c + bv
	ae = D & 65535
	af = ae << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cQ
	dH = *(*float64)(unsafe.Add(a, uint32(ad+af+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dH
J:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aJ
	aK = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cT
	Fn9870(m, b+768, b+272, b+256, b+240)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(aM+-1) {
		goto K
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto l
	}
c:
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dg
	Fn10157(m, b+768, b+80, 127936, 3857712)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = x
	aT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	if 1 < uint64(x+-1) {
		goto L
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto m
	}
d:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bN == 0 {
		goto M
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = du
N:
	m.G0 = b + 2928
	return
a:
	return
f:
	Fn10017(m, 42, 96968)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	e = base.I32_trunc_sat_f64_u(dw)
	goto u
g:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b2
	Fn9162(m, b+768, b+640, 444072, 3857064)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto w
x:
	g = base.I32_trunc_sat_f64_u(dy)
	goto y
h:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ca
	Fn9162(m, b+768, b+576, 444056, 3857136)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto A
B:
	i = base.I32_trunc_sat_f64_u(dA)
	goto C
i:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	Fn9162(m, b+768, b+512, 443768, 3857208)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto E
j:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cw
	U = 0
	dC = *(*float64)(unsafe.Add(a, uint32(l2)))
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cx == 7 {
		goto O
	}
	k = U
P:
	if k == 0 {
		l = U
		goto Q
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bm
Q:
	if l == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[31])))
	if int32(uint32(B)>>16) != l {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	V = c + bn
	W = B & 65535
	X = W << 3
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cy
	dD = *(*float64)(unsafe.Add(a, uint32(V+X+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dD
R:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aD
	aE = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aC
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cB
	Fn9870(m, b+768, b+400, b+384, b+368)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cE
	Y = 0
	dE = *(*float64)(unsafe.Add(a, uint32(l2)))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cF == 7 {
		goto S
	}
	n = Y
T:
	if n == 0 {
		o = Y
		goto U
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bq
U:
	if o == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[32])))
	if int32(uint32(C)>>16) != o {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Z = c + br
	aa = C & 65535
	ab = aa << 3
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cG
	dF = *(*float64)(unsafe.Add(a, uint32(Z+ab+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dF
V:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	cL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cJ
	Fn9870(m, b+768, b+336, b+320, b+304)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
F:
	if aB == 0 {
		goto b
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cu
	bl = Fn10003(m, b+432)
	a = m.M
	if bl == 0 {
		goto b
	}
	goto j
O:
	k = base.I32_trunc_sat_f64_u(dC)
	goto P
n:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cA
	Fn9162(m, b+768, b+416, 444056, 3857352)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto R
S:
	n = base.I32_trunc_sat_f64_u(dE)
	goto T
o:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cI
	Fn9162(m, b+768, b+352, 443768, 3857424)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto V
G:
	p = base.I32_trunc_sat_f64_u(dG)
	goto H
k:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cS
	Fn9162(m, b+768, b+288, 444056, 3857496)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto J
l:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cY
	ag = 0
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cZ == 7 {
		goto W
	}
	r = ag
X:
	if r == 0 {
		s = ag
		goto Y
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bz
Y:
	if s == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[33])))
	if int32(uint32(E)>>16) != s {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ah = c + bA
	ai = E & 65535
	aj = ai << 3
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c0
	dJ = *(*float64)(unsafe.Add(a, uint32(ah+aj+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dJ
Z:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aO
	aP = 4631670741773844480
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c3
	Fn9870(m, b+768, b+192, b+176, b+160)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c6
	ak = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l2)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c7 == 7 {
		goto aa
	}
	t = ak
ab:
	if t == 0 {
		u = ak
		goto ac
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bD
ac:
	if u == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[34])))
	if int32(uint32(F)>>16) != u {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	al = c + bE
	am = F & 65535
	an = am << 3
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c8
	dL = *(*float64)(unsafe.Add(a, uint32(al+an+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dL
ad:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = db
	Fn9870(m, b+768, b+128, b+112, b+96)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto c
K:
	if aM == 0 {
		goto c
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cW
	by = Fn10003(m, b+224)
	a = m.M
	if by == 0 {
		goto c
	}
	goto l
W:
	r = base.I32_trunc_sat_f64_u(dI)
	goto X
p:
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c2
	Fn9162(m, b+768, b+208, 444056, 3857568)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto Z
aa:
	t = base.I32_trunc_sat_f64_u(dK)
	goto ab
q:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = da
	Fn9162(m, b+768, b+144, 443768, 3857640)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto ad
m:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dk
	ao = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l2)))
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dl == 7 {
		goto ae
	}
	v = ao
af:
	if v == 0 {
		w = ao
		goto ag
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bJ
ag:
	if w == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[35])))
	if int32(uint32(G)>>16) != w {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ap = c + bK
	aq = G & 65535
	ar = aq << 3
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dm
	dN = *(*float64)(unsafe.Add(a, uint32(ap+ar+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dN
ah:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dp
	Fn9870(m, b+768, b+32, b+16, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto d
L:
	if x == 0 {
		goto d
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	bI = Fn10003(m, b+64)
	a = m.M
	if bI == 0 {
		goto d
	}
	goto m
ae:
	v = base.I32_trunc_sat_f64_u(dM)
	goto af
r:
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = do
	Fn9162(m, b+768, b+48, 443768, 3857784)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ah
M:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto N
}
func Fn3270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aO, b, aP, aQ, c, h, e, aR, aS, aT, aU, aV, aW, K, i, aX int32
	var j, x, aY, L, N, O, aZ, a0, a1, P, k, a2, l, y, a3, Q int32
	var R, S, a4, a5, a6, T, n, a7, o, z, a8, U, V, W, a9, ba int32
	var bb, X, p, bc, q, A, bd, Y, Z, aa, be, bf, bg, bh, ab, r int32
	var bi, s, B, bj, ac, ad, ae, bk, bl, bm, bn, bo, bp, bq, t, br int32
	var u, C, bs, af, ag, ah, bt, D, bu, bv, bw, bx, ai, v, by, w int32
	var E, bz, aj, ak, al, bA, bB, bC, am, bD, bE, bF, bG int32
	var d, an, ao, ap, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, aq, ar int64
	var bR, bS, as, bT, bU, bV, bW, bX, bY, bZ, b0, F, G, at, au, b1 int64
	var b2, av, b3, b4, b5, b6, b7, b8, H, I, aw, ax, b9, ca, f, cb int64
	var cc, cd, ce, cf, cg, ch, ci, ay, az, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, aA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aB int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, aC, aD, c5, c6, c7 int64
	var c8, aE, c9, da, db, aF, aG, dc, dd, de, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, aH, aI, dv, dw, aJ, aK, dx, dy, g, aL, dz float64
	var dA, dB, dC, dD, dE, J, aM, aN, dF, dG, dH float64
	aO = m.G0
	b = aO - 3056
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aP-(b+992)) < 131073 {
		goto f
	}
	Fn8678(m, b+992)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn10114(m, l1, 2)
	a = m.M
	e = c + h
	dq = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dq
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(an)
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto r
	}
	Fn10056(m, h)
	a = m.M
r:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	ao = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ap
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(c+aS)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ap
	Fn3265(m, b+880, aT, b+752)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if bH != 1 {
		goto g
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bI != 1 {
		goto g
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ds = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_gt(dr, ds) != 0 {
		goto h
	}
b:
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	am = c + bC
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	dH = *(*float64)(unsafe.Add(a, uint32(am)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c9
	Fn10157(m, b+960, b+144, 376, 3566832)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = db
	Fn8763(m, b+784, b+128)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aF
	aG = 4688728798185652224
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	dc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = df
	Fn9218(m, b+944, b+112, b+96, b+80)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
s:
	m.G0 = b + 3056
	return
a:
	return
h:
	K = 0
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bN == 7 {
		goto t
	}
	i = K
u:
	if i == 0 {
		j = K
		goto v
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aX
v:
	if j == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[36])))
	if int32(uint32(x)>>16) != j {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	L = c + aY
	N = x & 65535
	O = N << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bO
	du = *(*float64)(unsafe.Add(a, uint32(L+O+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = du
w:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bS
	Fn9881(m, b+848, b+688, b+672)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(as+-1) {
		goto x
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto b
	}
j:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bW
	P = 0
	dv = *(*float64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bX == 7 {
		goto y
	}
	k = P
z:
	if k == 0 {
		l = P
		goto A
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a2
A:
	if l == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[37])))
	if int32(uint32(y)>>16) != l {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Q = c + a3
	R = y & 65535
	S = R << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bY
	dw = *(*float64)(unsafe.Add(a, uint32(Q+S+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dw
B:
	F = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	at = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = F
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b1
	Fn9870(m, b+832, b+624, b+608, b+592)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(av+-1) {
		goto C
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto c
	}
d:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ce
	X = 0
	dz = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto D
	}
	p = X
E:
	if p == 0 {
		q = X
		goto F
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bc
F:
	if q == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[38])))
	if int32(uint32(A)>>16) != q {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	Y = c + bd
	Z = A & 65535
	aa = Z << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cg
	dA = *(*float64)(unsafe.Add(a, uint32(Y+aa+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dA
G:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ay
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cm
	Fn9870(m, b+896, b+464, b+448, b+432)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if bg == 0 {
		goto H
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cq
	Fn9166(m, b+976, b+416, 133880, b+400, 3566040, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cu
	ab = 0
	dB = *(*float64)(unsafe.Add(a, uint32(l2)))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cv == 7 {
		goto I
	}
	r = ab
J:
	if r == 0 {
		s = ab
		goto K
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bi
K:
	if s == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[39])))
	if int32(uint32(B)>>16) != s {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ac = c + bj
	ad = B & 65535
	ae = ad << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cw
	dC = *(*float64)(unsafe.Add(a, uint32(ac+ae+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dC
L:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cA
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[40]))
	bn = Fn10113(m, bm+2355, h)
	a = m.M
	aA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cB
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(bn)
	cC = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	cF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cD
	Fn9870(m, b+912, b+368, b+352, b+336)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if bp == 0 {
		goto M
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cJ
	Fn9166(m, b+3040, b+320, 127912, b+304, 3566616, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cL
	dD = *(*float64)(unsafe.Add(a, uint32(l2)))
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cM == 7 {
		goto N
	}
	t = 0
O:
	if t == 0 {
		u = bl
		goto P
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = br
P:
	if u == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[41])))
	if int32(uint32(C)>>16) != u {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	af = c + bs
	ag = C & 65535
	ah = ag << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cN
	dE = *(*float64)(unsafe.Add(a, uint32(af+ah+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dE
Q:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cR
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	J = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = base.I64_extend_i32_u(D) & 255
	if 1 < uint32((D+-1)&255) {
		goto R
	}
	aM = float64(0)
	if base.F64_gt(J, aM)|base.F64_lt(J, aM) != 1 {
		goto e
	}
S:
	aN = float64(102128)
T:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aN
	cU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cW
	Fn9876(m, b+3040, b+256, b+240, b+224, b+208)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ai = 0
	dF = *(*float64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c1 == 7 {
		goto U
	}
	v = ai
V:
	if v == 0 {
		w = ai
		goto W
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = by
W:
	if w == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[42])))
	if int32(uint32(E)>>16) != w {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aj = c + bz
	ak = E & 65535
	al = ak << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c2
	dG = *(*float64)(unsafe.Add(a, uint32(aj+al+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dG
p:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c6
	Fn9881(m, b+3040, b+176, b+160)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c8
	goto s
g:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bM
	aV = Fn10149(m, b+736, b+720)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 1 {
		goto b
	}
	goto h
t:
	i = base.I32_trunc_sat_f64_u(dt)
	goto u
i:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bQ
	Fn9162(m, b+3040, b+704, 267976, 3565752)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto w
x:
	if as == 0 {
		goto j
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bU
	a1 = Fn10003(m, b+656)
	a = m.M
	if a1 != 0 {
		goto b
	}
	goto j
y:
	k = base.I32_trunc_sat_f64_u(dv)
	goto z
k:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b0
	Fn9162(m, b+3040, b+640, 267832, 3565824)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto B
c:
	T = 0
	dx = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 7 {
		goto X
	}
	n = T
Y:
	if n == 0 {
		o = T
		goto Z
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a7
Z:
	if o == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[43])))
	if int32(uint32(z)>>16) != o {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	U = c + a8
	V = z & 65535
	W = V << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = b6
	dy = *(*float64)(unsafe.Add(a, uint32(U+W+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dy
aa:
	H = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aw
	ax = 4638215034982367232
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = I
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b9
	Fn9870(m, b+3040, b+544, b+528, b+512)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	f = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = g
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto ab
	}
	Fn10056(m, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = g
ac:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cc
	bb = Fn10003(m, b+496)
	a = m.M
	if bb == 0 {
		goto b
	}
	goto d
C:
	if av == 0 {
		goto c
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	a6 = Fn10003(m, b+576)
	a = m.M
	if a6 != 0 {
		goto d
	}
	goto c
X:
	n = base.I32_trunc_sat_f64_u(dx)
	goto Y
q:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b8
	Fn9162(m, b+3040, b+560, 267832, 3565896)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto aa
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = f
	if 1 < uint64(f+-1) {
		goto ad
	}
	aL = float64(0)
	if base.F64_gt(g, aL)|base.F64_lt(g, aL) != 1 {
		goto b
	}
	goto d
ad:
	if f == 0 {
		goto b
	}
	goto ac
D:
	p = base.I32_trunc_sat_f64_u(dz)
	goto E
l:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ci
	Fn9162(m, b+3040, b+480, 269176, 3565968)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto G
M:
	Fn10017(m, 42, 96824)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	r = base.I32_trunc_sat_f64_u(dB)
	goto J
m:
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cy
	Fn9162(m, b+3040, b+384, 307448, 3566112)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto L
N:
	t = base.I32_trunc_sat_f64_u(dD)
	goto O
n:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cP
	Fn9162(m, b+3040, b+288, 245008, 3566688)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto Q
e:
	aN = float64(102104)
	goto T
R:
	if D&255 == 0 {
		goto e
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cT
	bu = Fn10003(m, b+272)
	a = m.M
	if bu != 0 {
		goto S
	}
	goto e
U:
	v = base.I32_trunc_sat_f64_u(dF)
	goto V
o:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c4
	Fn9162(m, b+3040, b+192, 278472, 3566760)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn3319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ay, b, az, aA, x, d, e, aB, f, n, aC, y, z, A, aD, aE int32
	var B, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, C, g, aW, h, o, aX, D, E, F, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, G, ba, bb, bc, bd, be, bf, H, p int32
	var bg, bh, I, i, bi, j, q, bj, J, K, L, bk, bl, bm, bn, bo int32
	var c, bp, bq, br, bs, N, O, P, bt, bu, bv, bw, bx, Q, R, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, S, T, bS, bT, bU, bV, U, bW, bX, bY, r, bZ, b0 int64
	var b1, V, W, X, Y, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, s int64
	var t, Z, aa, cc, cd, ce, cf, cg, ch, ci, cj, ab, ac, ad, ae, af int64
	var ag, ck, cl, cm, cn, ah, ai, co, cp, aj, cq, cr, k, ak, al, cs int64
	var ct, am, an, cu, cv, cw, cx, l, cy, ao, cz, cA, cB, cC, cD, cE int64
	var ap, cF, cG, cH, cI, cJ, cK, cL, aq, ar, cM, cN, u, cO, as, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, v, w, c3 int64
	var c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, at, au, av, dd, de, df, dg, dh, di, aw, ax, dj float64
	var dk float64
	ay = m.G0
	b = ay - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+1136)) < 131073 {
		goto e
	}
	Fn8678(m, b+1136)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	x = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto o
	}
	e = x
p:
	if e == 0 {
		f = x
		goto q
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = aB
q:
	if f == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[44])))
	if int32(uint32(n)>>16) != f {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	y = d + aC
	z = n & 65535
	A = z << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bq
	da = *(*float64)(unsafe.Add(a, uint32(y+A+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = da
r:
	N = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	Fn10157(m, b+1088, b+848, 245552, 2971536)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(l1)
	B = d + l1
	P = int64(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	db = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = db
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = P
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bv
	Fn10157(m, b+1072, b+832, 376, 2971608)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bx
	Fn8763(m, b+976, b+816)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Q
	R = 4687676015802056704
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Q
	by = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bB
	Fn9218(m, b+1056, b+800, b+784, b+768)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bJ
	Fn9876(m, l0, b+752, b+736, b+720, b+704)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bL
	Fn10157(m, b+1104, b+688, 97528, 2971680)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bN
	aK = Fn10129(m, b+672, 99776, 20)
	a = m.M
	if aK != 0 {
		goto s
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bP
	aL = Fn10129(m, b+624, 99912, 22)
	a = m.M
	if aL != 0 {
		goto t
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	aM = Fn10129(m, b+288, 99848, 24)
	a = m.M
	if aM != 0 {
		goto c
	}
b:
	m.G0 = b + 3200
	return
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(c9)
	goto p
f:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bs
	Fn9162(m, b+3184, b+864, 245536, 2971464)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto r
g:
	Fn10017(m, 42, 96968)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aj == 0 {
		goto g
	}
	if aj != 7 {
		goto w
	}
	df = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(df) == 0 {
		goto g
	}
w:
	cq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cr
	Fn10157(m, b+3184, b+272, 146776, 2972328)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ak
	if k == 0 {
		goto x
	}
	if k != 7 {
		goto h
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(dg) != 0 {
		goto h
	}
x:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = al
y:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cv
	a8 = Fn10129(m, b+240, 98992, 16)
	a = m.M
	if a8 == 0 {
		goto b
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cx
	Fn10157(m, b+3184, b+224, 136208, 2972472)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = l
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cy
	if l == 0 {
		goto z
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	G = base.I32_trunc_sat_f64_u(dh)
	if l != 7 {
		goto i
	}
	if G != 0 {
		goto i
	}
z:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ao
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ap
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if cF != ap {
		goto B
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_gt(di, float64(0)) != 0 {
		goto j
	}
	goto b
t:
	bU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	Fn10157(m, b+3184, b+608, 146936, 2971824)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = U
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bW
	if base.I32_wrap_i64(U) != 72 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	dc = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aQ = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dc))))
	at = base.F64_convert_i32_u(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = at
	av = at
D:
	if base.F64_eq(av, float64(1)) != 0 {
		goto k
	}
	goto c
s:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aN == 0 {
		goto v
	}
	S = 7
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = S
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = T
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bS
	Fn9166(m, b+3184, b+656, 136600, b+640, 2971752, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
k:
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b1
	Fn10157(m, b+3184, b+576, 146936, 2971896)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	Fn9878(m, b+1040, b+560, b+544)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b3
	Fn10157(m, b+1024, b+528, 97528, 2971968)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b5
	aV = Fn10129(m, b+512, 101648, 24)
	a = m.M
	if aV == 0 {
		goto c
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b7
	C = 0
	dd = *(*float64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 7 {
		goto E
	}
	g = C
F:
	if g == 0 {
		h = C
		goto G
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aW
G:
	if h == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[45])))
	if int32(uint32(o)>>16) != h {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	D = d + aX
	E = o & 65535
	F = E << 3
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = b9
	de = *(*float64)(unsafe.Add(a, uint32(D+F+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = de
H:
	s = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = s
	Z = 4681592967721385984
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	Fn9876(m, b+3184, b+480, b+464, b+448, b+432)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cj
	Fn10157(m, b+3184, b+416, 146936, 2972112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ac
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	Fn9878(m, b+3184, b+400, b+384)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	Fn10157(m, b+1008, b+368, 136600, 2972184)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if a3 == 0 {
		goto u
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cn
	Fn9166(m, b+3184, b+352, 136600, b+336, 2972256, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ah = 4684288695354785792
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ai
	co = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	Fn8736(m, b+3184, b+320, b+304)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto c
I:
	if base.I32_wrap_i64(r) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(au) != 1 {
		goto c
	}
	goto k
C:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	Fn9872(m, b+3184, b+592)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = r
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bZ
	au = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if r != 1 {
		goto I
	}
	av = au
	goto D
E:
	g = base.I32_trunc_sat_f64_u(dd)
	goto F
l:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cb
	Fn9162(m, b+3184, b+496, 244464, 2972040)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto H
h:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ct
	Fn10157(m, b+3184, b+256, 97528, 2972400)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = am
	goto y
i:
	if base.I32_wrap_i64(l) != 72 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	ba = *(*int32)(unsafe.Add(a, uint32(d+G)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(ba)
K:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cE
	goto A
J:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	Fn9872(m, b+3184, b+208)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cC
	goto K
j:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cL
	Fn10157(m, b+3184, b+160, 128016, 2972544)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aq
	cM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cN
	Fn10157(m, b+3184, b+144, 128016, 2972616)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = u
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cO
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	as = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if as != 1 {
		goto L
	}
	if u != 1 {
		goto b
	}
	if base.F64_eq(aw, ax) != 0 {
		goto d
	}
	goto b
B:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cJ
	bc = Fn10149(m, b+192, b+176)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 1 {
		goto b
	}
	goto j
d:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cY
	I = 0
	dj = *(*float64)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cZ == 7 {
		goto M
	}
	i = I
N:
	if i == 0 {
		j = I
		goto O
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = bi
O:
	if j == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[46])))
	if int32(uint32(q)>>16) != j {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	J = d + bj
	K = q & 65535
	L = K << 3
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c0
	dk = *(*float64)(unsafe.Add(a, uint32(J+L+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = dk
n:
	v = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c8
	Fn9876(m, b+3184, b+48, b+32, b+16, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
L:
	H = base.I32_wrap_i64(u)
	p = base.I32_wrap_i64(as)
	if p&-129 != 67 {
		goto P
	}
	if H&-129 == 67 {
		goto Q
	}
P:
	if p != H {
		goto b
	}
	if p != 4 {
		goto R
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cS
	bg = Fn10146(m, b+128, b+112)
	a = m.M
	if bg == 0 {
		goto d
	}
	goto b
Q:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	bh = Fn10130(m, b+96, b+80)
	a = m.M
	if bh == 0 {
		goto b
	}
	goto d
R:
	if base.I32_trunc_sat_f64_u(aw) == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
	goto b
M:
	i = base.I32_trunc_sat_f64_u(dj)
	goto N
m:
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	Fn9162(m, b+3184, b+64, 245576, 2972688)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn4545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aX, b, aY, aZ, a0, K, c, e, a1, f, x, a2, L, N, O, a3 int32
	var a4, P, g, a5, h, y, a6, Q, R, S, a7, a8, T, i, a9, j int32
	var z, ba, U, V, W, bb, bc, X, k, bd, l, A, be, Y, Z, aa int32
	var bf, bg, bh, bi, bj, bk, ab, n, bl, o, B, bm, ac, ad, ae, bn int32
	var bo, bp, bq, br, bs, af, p, bt, q, C, bu, ag, ah, ai, bv, bw int32
	var aj, r, bx, s, D, by, ak, al, am, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, an, t, bI, u, E, bJ, ao, ap, aq, bK, bL, ar, bM, bN int32
	var as, v, bO, w, F, bP, at, au, av, bQ, bR int32
	var d, bS, bT, bU, bV, aw, ax, bW, bX, bY, bZ, b0, b1, ay, az, b2 int64
	var b3, b4, b5, b6, b7, aA, aB, b8, b9, ca, cb, cc, cd, ce, cf, aC int64
	var aD, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, aE, aF, cw, cx, cy, cz, cA, cB, cC, cD, aG, aH, cE, cF, aI int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, G, H, aJ, aK, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, aL, aM, cW, cX, cY, cZ, c0, c1, c2, c3, aN, c4 int64
	var c5, c6, c7, c8, c9, da, db, aO, aP, aQ, dc, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, dq, I, J, aR, aS, dr, ds, dt int64
	var du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, aT, aU, dF, dG, dH, dI float64
	var aV, aW, dJ, dK, dL, dM, dN float64
	aX = m.G0
	b = aX - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aY-(b+912)) < 131073 {
		goto c
	}
	Fn8678(m, b+912)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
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
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
q:
	K = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dv = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS == 7 {
		goto r
	}
	e = K
s:
	if e == 0 {
		f = K
		goto t
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a1
t:
	if f == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[47])))
	if int32(uint32(x)>>16) != f {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	L = c + a2
	N = x & 65535
	O = N << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bT
	dw = *(*float64)(unsafe.Add(a, uint32(L+O+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dw
u:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aw
	Fn10157(m, b+864, b+672, 262944, 3139728)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bX
	P = 0
	dx = *(*float64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bY == 7 {
		goto v
	}
	g = P
w:
	if g == 0 {
		h = P
		goto x
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a5
x:
	if h == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[48])))
	if int32(uint32(y)>>16) != h {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	Q = c + a6
	R = y & 65535
	S = R << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bZ
	dy = *(*float64)(unsafe.Add(a, uint32(Q+S+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dy
y:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b3
	Fn9881(m, b+848, b+640, b+624)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	T = 0
	dz = *(*float64)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b4 == 7 {
		goto z
	}
	i = T
A:
	if i == 0 {
		j = T
		goto B
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a9
B:
	if j == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[49])))
	if int32(uint32(z)>>16) != j {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	U = c + ba
	V = z & 65535
	W = V << 3
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b5
	dA = *(*float64)(unsafe.Add(a, uint32(U+W+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dA
C:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aA
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b9
	Fn9881(m, b+832, b+592, b+576)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cb
	X = 0
	dB = *(*float64)(unsafe.Add(a, uint32(l2)))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cc == 7 {
		goto D
	}
	k = X
E:
	if k == 0 {
		l = X
		goto F
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bd
F:
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[50])))
	if int32(uint32(A)>>16) != l {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Y = c + be
	Z = A & 65535
	aa = Z << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cd
	dC = *(*float64)(unsafe.Add(a, uint32(Y+aa+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dC
G:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ch
	Fn9881(m, b+816, b+544, b+528)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if bh == 0 {
		goto H
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	Fn9166(m, b+768, b+512, 368, b+496, 3140016, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bj == 0 {
		goto I
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cp
	Fn9166(m, b+880, b+480, 153424, b+464, 3140088, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cr
	ab = 0
	dD = *(*float64)(unsafe.Add(a, uint32(l2)))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cs == 7 {
		goto J
	}
	n = ab
K:
	if n == 0 {
		o = ab
		goto L
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bl
L:
	if o == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[51])))
	if int32(uint32(B)>>16) != o {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ac = c + bm
	ad = B & 65535
	ae = ad << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	dE = *(*float64)(unsafe.Add(a, uint32(ac+ae+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dE
M:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aE
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cx
	Fn9881(m, b+768, b+432, b+416)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cz
	bp = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if bp == 0 {
		goto N
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cD
	Fn9166(m, b+768, b+400, 162144, b+384, 3140232, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aG
	aH = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aH
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	Fn9906(m, b+752, b+368, b+352)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(aI+-1) {
		goto O
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto i
	}
j:
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aN+-1) {
		goto P
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l3)))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto k
	}
b:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dm
	as = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l2)))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dn == 7 {
		goto Q
	}
	v = as
R:
	if v == 0 {
		w = as
		goto S
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bO
S:
	if w == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[52])))
	if int32(uint32(F)>>16) != w {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	at = c + bP
	au = F & 65535
	av = au << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = do
	dN = *(*float64)(unsafe.Add(a, uint32(at+av+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dN
m:
	I = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = J
	aR = 4681819467116707840
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = du
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bR = m.ExcPending
	if bR == 0 {
		m.G0 = b + 2960
		return
	}
a:
	return
r:
	e = base.I32_trunc_sat_f64_u(dv)
	goto s
d:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bV
	Fn9162(m, b+768, b+688, 245536, 3139656)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto u
v:
	g = base.I32_trunc_sat_f64_u(dx)
	goto w
e:
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b1
	Fn9162(m, b+768, b+656, 244960, 3139800)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto y
z:
	i = base.I32_trunc_sat_f64_u(dz)
	goto A
f:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b7
	Fn9162(m, b+768, b+608, 278344, 3139872)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto C
D:
	k = base.I32_trunc_sat_f64_u(dB)
	goto E
g:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cf
	Fn9162(m, b+768, b+560, 278192, 3139944)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto G
T:
	Fn10017(m, 42, 96824)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn10017(m, 42, 96824)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	n = base.I32_trunc_sat_f64_u(dD)
	goto K
h:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cv
	Fn9162(m, b+768, b+448, 278280, 3140160)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto M
i:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cJ
	af = 0
	dF = *(*float64)(unsafe.Add(a, uint32(l2)))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cK == 7 {
		goto U
	}
	p = af
V:
	if p == 0 {
		q = af
		goto W
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bt
W:
	if q == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[53])))
	if int32(uint32(C)>>16) != q {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ag = c + bu
	ah = C & 65535
	ai = ah << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cL
	dG = *(*float64)(unsafe.Add(a, uint32(ag+ai+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dG
X:
	G = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = G
	aJ = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	Fn9870(m, b+768, b+304, b+288, b+272)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cR
	aj = 0
	dH = *(*float64)(unsafe.Add(a, uint32(l2)))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cS == 7 {
		goto Y
	}
	r = aj
Z:
	if r == 0 {
		s = aj
		goto aa
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bx
aa:
	if s == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[54])))
	if int32(uint32(D)>>16) != s {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ak = c + by
	al = D & 65535
	am = al << 3
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cT
	dI = *(*float64)(unsafe.Add(a, uint32(ak+am+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dI
ab:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cX
	Fn9881(m, b+768, b+240, b+224)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cZ
	bB = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if bB == 0 {
		goto T
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	Fn9166(m, b+768, b+208, 6328, b+192, 3140448, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
O:
	if aI == 0 {
		goto j
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cH
	bs = Fn10003(m, b+336)
	a = m.M
	if bs == 0 {
		goto j
	}
	goto i
U:
	p = base.I32_trunc_sat_f64_u(dF)
	goto V
n:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cN
	Fn9162(m, b+768, b+320, 264544, 3140304)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto X
Y:
	r = base.I32_trunc_sat_f64_u(dH)
	goto Z
o:
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cV
	Fn9162(m, b+768, b+256, 277048, 3140376)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto ab
k:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c7
	an = 0
	dJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c8 == 7 {
		goto ac
	}
	t = an
ad:
	if t == 0 {
		u = an
		goto ae
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bI
ae:
	if u == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[55])))
	if int32(uint32(E)>>16) != u {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ao = c + bJ
	ap = E & 65535
	aq = ap << 3
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c9
	dK = *(*float64)(unsafe.Add(a, uint32(ao+aq+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dK
af:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aO
	bL = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	ar = c + bL
	dL = *(*float64)(unsafe.Add(a, uint32(ar)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dL
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aQ
	dc = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dc
	Fn10157(m, b+784, b+144, 275616, 3140592)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	dh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = df
	Fn9876(m, b+768, b+128, b+112, b+96, b+80)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
P:
	if aN == 0 {
		goto b
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c5
	bH = Fn10003(m, b+176)
	a = m.M
	if bH == 0 {
		goto b
	}
	goto k
ac:
	t = base.I32_trunc_sat_f64_u(dJ)
	goto ad
p:
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = db
	Fn9162(m, b+768, b+160, 245448, 3140520)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto af
Q:
	v = base.I32_trunc_sat_f64_u(dM)
	goto R
l:
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dq
	Fn9162(m, b+768, b+64, 245008, 3140664)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn4824(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a9, b, ba, bb, H, c, f, bc, g, w, bd, I, J, K, be, bf int32
	var bg, bh, L, h, bi, i, x, bj, N, O, P, bk, Q, j, bl, k int32
	var y, bm, R, S, T, bn, bo, U, l, bp, n, z, bq, V, W, X int32
	var br, bs, bt, bu, bv, Y, o, bw, p, A, bx, Z, aa, ab, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, ac, q, bM, r int32
	var B, bN, ad, ae, af, bO, bP, bQ, ag, e, bR, s, C, bS, ah, ai int32
	var aj, ak, bT, al, t, bU, u, D, bV, am, an, ao, bW, bX, bY, bZ int32
	var b0 int32
	var d, b1, b2, b3, b4, E, b5, b6, b7, ap, b8, b9, ca, cb, aq, cc int64
	var cd, ce, cf, ar, as, cg, ch, ci, cj, at, au, ck, cl, cm, cn, av int64
	var aw, co, cp, ax, ay, cq, cr, az, cs, ct, cu, cv, cw, cx, aA, aB int64
	var cy, cz, cA, cB, cC, cD, aC, cE, cF, cG, cH, aD, aE, aF, aG, cI int64
	var cJ, aH, cK, cL, cM, cN, aI, cO, cP, F, cQ, cR, cS, cT, cU, aJ int64
	var cV, cW, aK, aL, cX, cY, aM, aN, aO, aP, cZ, c0, c1, c2, aQ, aR int64
	var c3, c4, c5, c6, c7, aS, c8, c9, da, db, dc, dd, de, df, G, dg int64
	var dh, di, aT, aU, dj, dk, dl, dm, aV int64
	var dn, do, dp, aW, aX, dq, dr, ds, dt, du, dv, aY, aZ, dw, dx, a0 float64
	var a1, a2, a3, a4, a5, dy, a6, a7, dz, dA, dB, dC, dD, dE, dF, v float64
	var a8 float64
	a9 = m.G0
	b = a9 - 2768
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ba-(b+704)) < 131073 {
		goto i
	}
	Fn8678(m, b+704)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
i:
	d = 0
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
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dn = *(*float64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 7 {
		goto w
	}
	f = H
x:
	if f == 0 {
		g = H
		goto y
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = bc
y:
	if g == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[56])))
	if int32(uint32(w)>>16) != g {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	I = c + bd
	J = w & 65535
	K = J << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = b2
	do = *(*float64)(unsafe.Add(a, uint32(I+K+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = do
z:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b5
	if E == 0 {
		goto c
	}
	if E != 7 {
		goto A
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(dp) == 0 {
		goto c
	}
A:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b7
	Fn10157(m, b+672, b+544, 429352, 4195392)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ap+-1) {
		goto B
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto k
	}
c:
	L = 0
	dq = *(*float64)(unsafe.Add(a, uint32(l2)))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cc == 7 {
		goto C
	}
	h = L
D:
	if h == 0 {
		i = L
		goto E
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bi
E:
	if i == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[57])))
	if int32(uint32(x)>>16) != i {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	N = c + bj
	O = x & 65535
	P = O << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cd
	dr = *(*float64)(unsafe.Add(a, uint32(N+P+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dr
F:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	Q = 0
	ds = *(*float64)(unsafe.Add(a, uint32(l2)))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cg == 7 {
		goto G
	}
	j = Q
H:
	if j == 0 {
		k = Q
		goto I
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bl
I:
	if k == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[58])))
	if int32(uint32(y)>>16) != k {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	R = c + bm
	S = y & 65535
	T = S << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ch
	dt = *(*float64)(unsafe.Add(a, uint32(R+T+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dt
J:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	bo = Fn10129(m, b+480, 130592, 3)
	a = m.M
	if bo != 0 {
		goto K
	}
	U = 0
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ck == 7 {
		goto L
	}
	l = U
M:
	if l == 0 {
		n = U
		goto N
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bp
N:
	if n == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[59])))
	if int32(uint32(z)>>16) != n {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	V = c + bq
	W = z & 65535
	X = W << 3
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cl
	dv = *(*float64)(unsafe.Add(a, uint32(V+X+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dv
O:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	bs = Fn10129(m, b+448, 136208, 10)
	a = m.M
	if bs == 0 {
		goto d
	}
K:
	co = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	Fn10157(m, b+2752, b+432, 105664, 4195680)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ax
	cq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cr
	Fn9881(m, b+592, b+416, b+400)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(az+-1) {
		goto P
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		goto d
	}
h:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cH
	Fn10157(m, b+2752, b+272, 428544, 4195896)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aD
e:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aF
Q:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(aG+-1) {
		goto R
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto o
	}
f:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aO
	ac = 0
	dz = *(*float64)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cZ == 7 {
		goto S
	}
	q = ac
T:
	if q == 0 {
		r = ac
		goto U
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bM
U:
	if r == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[60])))
	if int32(uint32(B)>>16) != r {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ad = c + bN
	ae = B & 65535
	af = ae << 3
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c0
	dA = *(*float64)(unsafe.Add(a, uint32(ad+af+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dA
V:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c3
	Fn9870(m, b+608, b+128, b+112, b+96)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if bQ == 0 {
		goto W
	}
	ag = 0
	dB = *(*float64)(unsafe.Add(a, uint32(l2)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c7 == 7 {
		goto X
	}
	e = ag
Y:
	if e == 0 {
		s = ag
		goto Z
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	s = bR
Z:
	if s == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[61])))
	if int32(uint32(C)>>16) != s {
		goto q
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bS = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ah = c + bS
	ai = C & 65535
	aj = 3
	ak = ai << (uint(aj) % 32)
	dC = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(ah+ak+C&65528)+8)) = dC
	*(*uint8)(unsafe.Add(a, uint32(ah+ai+ak&524224))) = uint8(aS)
	if uint32(base.I32_wrap_i64(aS)) < uint32(aj) {
		goto r
	}
	Fn10056(m, e)
	a = m.M
r:
	al = 0
	dD = *(*float64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dc == 7 {
		goto aa
	}
	t = al
ab:
	if t == 0 {
		u = al
		goto ac
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bU
ac:
	if u == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[62])))
	if int32(uint32(D)>>16) != u {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	am = c + bV
	an = D & 65535
	ao = an << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dd
	dE = *(*float64)(unsafe.Add(a, uint32(am+ao+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dE
ad:
	G = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dg
	if base.B2i32(G == 0) == 0 {
		goto ae
	}
	v = float64(1)
af:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = v
	a8 = float64(0)
	if base.F64_gt(v, a8)|base.F64_lt(v, a8) != 0 {
		goto ag
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = di
	Fn10157(m, b+2752, b+32, 127168, 4196472)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	dj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dk
	Fn9881(m, b+2752, b+16, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bZ == 0 {
		goto ah
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dm
b:
	m.G0 = b + 2768
	return
a:
	return
w:
	f = base.I32_trunc_sat_f64_u(dn)
	goto x
j:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b4
	Fn9162(m, b+2752, b+560, 455032, 4195320)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto z
W:
	Fn10017(m, 42, 96824)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bh == 0 {
		goto ai
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	goto b
B:
	if ap == 0 {
		goto c
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b9
	bg = Fn10003(m, b+528)
	a = m.M
	if bg == 0 {
		goto c
	}
	goto k
ai:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto b
C:
	h = base.I32_trunc_sat_f64_u(dq)
	goto D
l:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cf
	Fn9162(m, b+2752, b+512, 428544, 4195464)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto F
G:
	j = base.I32_trunc_sat_f64_u(ds)
	goto H
m:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cj
	Fn9162(m, b+2752, b+496, 130592, 4195536)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto J
d:
	Y = 0
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cu == 7 {
		goto aj
	}
	o = Y
ak:
	if o == 0 {
		p = Y
		goto al
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bw
al:
	if p == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[63])))
	if int32(uint32(A)>>16) != p {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Z = c + bx
	aa = A & 65535
	ab = aa << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cv
	dx = *(*float64)(unsafe.Add(a, uint32(Z+ab+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dx
am:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	bz = Fn10129(m, b+352, 142088, 12)
	a = m.M
	if bz == 0 {
		goto e
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cz
	Fn10157(m, b+640, b+336, 107568, 4195824)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cD
	Fn9881(m, b+576, b+320, b+304)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(aC+-1) {
		goto an
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto h
	}
	goto e
L:
	l = base.I32_trunc_sat_f64_u(du)
	goto M
n:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cn
	Fn9162(m, b+2752, b+464, 430920, 4195608)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto O
P:
	if az == 0 {
		goto d
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ct
	bv = Fn10003(m, b+384)
	a = m.M
	if bv != 0 {
		goto h
	}
	goto d
aj:
	o = base.I32_trunc_sat_f64_u(dw)
	goto ak
t:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	Fn9162(m, b+2752, b+368, 130592, 4195752)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto am
an:
	if aC == 0 {
		goto e
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cF
	bC = Fn10003(m, b+288)
	a = m.M
	if bC == 0 {
		goto e
	}
	goto h
o:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(aH+-1) {
		goto ao
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto f
	}
u:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cN
	Fn10157(m, b+688, b+224, 455032, 4195968)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if aI == 0 {
		goto g
	}
	if aI != 7 {
		goto ap
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(dy) == 0 {
		goto g
	}
ap:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cP
	Fn10157(m, b+2752, b+208, 429352, 4196040)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cQ
	if 1 < uint64(F+-1) {
		goto aq
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto v
	}
g:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cW
	Fn10157(m, b+2752, b+176, 268120, 4196112)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aK
	cX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cY
	Fn10157(m, b+2752, b+160, 428544, 4196184)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	goto Q
R:
	if aG == 0 {
		goto f
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cJ
	bE = Fn10003(m, b+256)
	a = m.M
	if bE == 0 {
		goto f
	}
	goto o
ao:
	if aH == 0 {
		goto u
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cL
	bF = Fn10003(m, b+240)
	a = m.M
	if bF != 0 {
		goto f
	}
	goto u
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bJ == 0 {
		goto ar
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cU
	goto b
aq:
	if F == 0 {
		goto g
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cS
	bI = Fn10003(m, b+192)
	a = m.M
	if bI == 0 {
		goto g
	}
	goto v
ar:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	goto b
S:
	q = base.I32_trunc_sat_f64_u(dz)
	goto T
p:
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	Fn9162(m, b+2752, b+144, 463384, 4196256)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto V
X:
	e = base.I32_trunc_sat_f64_u(dB)
	goto Y
q:
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = db
	Fn9166(m, b+2752, b+80, 268120, b+64, 4196328, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto r
aa:
	t = base.I32_trunc_sat_f64_u(dD)
	goto ab
s:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = df
	Fn9162(m, b+2752, b+48, 268120, 4196400)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto ad
ae:
	dF = *(*float64)(unsafe.Add(a, uint32(b)+688))
	v = base.F64_convert_i32_u(base.B2i32(G == 7) & base.B2i32(base.I32_trunc_sat_f64_u(dF) == 0))
	goto af
ah:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	goto b
}
func Fn5684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a0, b, a1, a2, a3, a4, R, a5, v, c, S, w, x, f, T, a6 int32
	var a7, U, a8, a9, ba, bb, V, bc, bd, be, bf, bg, W, y, e, X int32
	var bh, bi, Y, bj, z, bk, bl, bm, Z, bn, bo, aa, q, bp, r, A int32
	var bq, ab, ac, ad, br, bs, bt, l, n, bu, ae, bv, bw, af, B, bx int32
	var by, bz, ag, bA, bB, bC, ah, bD, bE, bF, bG, bH, bI, s, bJ, bK int32
	var bL, bM int32
	var d, bN, bO, bP, bQ, ai, aj, bR, bS, bT, bU, g, bV, bW, bX, bY int64
	var h, ak, al, bZ, b0, b1, b2, b3, b4, b5, b6, am, an, ao, b7, ap int64
	var aq, b8, b9, ar, as, i, ca, cb, C, j, at, au, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, av, aw, cn, co, cp, cq, cr, cs, ax int64
	var ay, D, ct, az, cu, aA, cv, aB, o, E, aC, cw, cx, aD, aE, F int64
	var aF, cy, cz, cA, cB, cC, t, k, cD, G, aG, cE, cF, H, I, aH int64
	var cG, cH, aI, aJ, aK, cI, cJ, cK, cL, J, cM, aL, aM, cN, cO, cP int64
	var cQ, aN, aO, aP, cR, cS, cT, cU, cV, cW, aQ, K, cX, aR, cY, cZ int64
	var aS, u, c0, c1, L, N, O, c2, c3, c4, c5, c6 int64
	var c7, c8, aT, aU, c9, P, da, aV, aW, db, dc, dd, de, p, df, dg float64
	var dh, aX, di, Q, dj, aY, dk, aZ, dl float64
	a0 = m.G0
	b = a0 - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a1-(b+928)) < 131073 {
		goto s
	}
	Fn8678(m, b+928)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
s:
	d = 0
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
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bO
	Fn10157(m, b+912, b+624, 268120, 6025848)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bQ
	Fn10157(m, b+896, b+608, 319032, 6025920)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ai
	R = 0
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+904)))
	if aj == 72 {
		v = R
		goto x
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bS
	Fn9115(m, b+880, b+592)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bU
	Fn10116(m, b+576)
	a = m.M
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	v = base.I32_trunc_sat_f64_u(c8)
x:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	S = base.I32_trunc_sat_f64_u(c7)
	w = c + S
	x = c + v
	f = R
c:
	if aj != 72 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if T <= f {
		goto d
	}
	if uint32(T) <= uint32(f) {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a6) <= uint32(f) {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+a7+f<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	cX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cX
	if base.I32_wrap_i64(K) != 0 {
		aS = K
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(S)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	cY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	Fn9424(m, b+864, b+64, f)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	aS = cZ
A:
	s = f + 1
	u = aS
B:
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = u
	if u == 0 {
		goto t
	}
	if u != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(aZ) == 0 {
		goto t
	}
C:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c1
	Fn10157(m, b+752, b+48, 183536, 6025992)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn10157(m, b+752, b+32, 368, 6026064)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c2
	if O == 0 {
		goto D
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if O != 7 {
		f = s
		goto c
	}
	if base.I32_trunc_sat_f64_u(dl) != 0 {
		f = s
		goto c
	}
D:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c6
	Fn5685(m, b+752, l1, b+16, b)
	a = m.M
	bL = m.ExcPending
	if bL == 0 {
		f = s
		goto c
	}
a:
	return
E:
	Fn10017(m, 42, 96968)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aQ
	goto f
d:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if b2 != 0 {
		goto F
	}
	if v == 0 {
		goto G
	}
F:
	Fn10117(m)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b4
	Fn9116(m, b+752, b+528)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
G:
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b6
	Fn10157(m, b+752, b+512, 268120, 6026136)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	Fn10157(m, b+752, b+496, 143416, 6026208)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ao
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b7
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ap
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aq = ao & 4294967295
	if aq == 72 {
		goto H
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b9
	Fn9115(m, b+752, b+480)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	Fn10116(m, b+464)
	a = m.M
H:
	W = base.I32_trunc_sat_f64_u(c9)
	y = c + W
	e = 0
g:
	if aq != 72 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if X <= e {
		goto h
	}
	if uint32(X) <= uint32(e) {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bh) <= uint32(e) {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bi+e<<3)))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
j:
	D = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = D
	ct = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ct
	if base.I32_wrap_i64(D) != 0 {
		aB = D
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(W)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	cu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cu
	Fn9424(m, b+752, b+320, e)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aA
	cv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cv
	aB = aA
K:
	de = *(*float64)(unsafe.Add(a, uint32(b)+864))
	p = de
	l = e + 1
	o = aB
k:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = p
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = o
	n = base.I32_wrap_i64(o)
	if uint32(n+-80) < 12 {
		I = E
		goto u
	}
	aC = 0
	if n == 72 {
		t = aC
		goto l
	}
	if n == 195 {
		t = aC
		goto l
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cx
	Fn9115(m, b+752, b+304)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	Fn10116(m, b+288)
	a = m.M
	df = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ae = base.I32_trunc_sat_f64_u(df)
	F = *(*int64)(unsafe.Add(a, uint32(b)+872))
	aF = F & 4294967295
	if aF != 0 {
		goto L
	}
	if ae == 0 {
		t = F
		goto l
	}
L:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cz
	Fn8912(m, b+752, b+256)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cB
	Fn9207(m, b+752, b+240)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	dg = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ah = base.B2i32(aF == 0) | base.B2i32(ae != 0)
	aY = dg
	aL = cC
	aM = F
M:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aY
	if aM != 0 {
		goto N
	}
	if ah == 0 {
		goto O
	}
N:
	Fn10117(m)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cO
	Fn9116(m, b+752, b+160)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
O:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cQ
	Fn10157(m, b+752, b+144, 183536, 6026280)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn10157(m, b+752, b+128, 368, 6026352)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if aP == 0 {
		goto P
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if aP != 7 {
		e = l
		goto g
	}
	if base.I32_trunc_sat_f64_u(dk) != 0 {
		e = l
		goto g
	}
P:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cS
	Fn10157(m, b+768, b+112, 183536, 6026424)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	Fn5685(m, b+752, l1, b+96, b+80)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	e = l
	goto g
y:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bW
	Fn9207(m, b+752, b+560)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bY
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(a9) < 3 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(ba) <= 2 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+bb)+16))
	if h == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(h) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
n:
	al = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(al+-1) {
		goto R
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto o
	}
	goto d
z:
	if g&4398046511104 != 0 {
		U = b + 752
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
m:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ak
	goto n
Q:
	if h&4398046511104 != 0 {
		V = b + 720
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto n
o:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	s = f
	u = b1
	goto B
R:
	if al == 0 {
		goto o
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b0
	bc = Fn10003(m, b+544)
	a = m.M
	if bc != 0 {
		goto d
	}
	goto o
i:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ay
	goto j
h:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if ce != 0 {
		goto S
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto T
	}
S:
	Fn10117(m)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cg
	Fn9116(m, b+752, b+416)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
T:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ci
	aa = 0
	dc = *(*float64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cj == 7 {
		goto U
	}
	q = aa
V:
	if q == 0 {
		r = aa
		goto W
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bp
W:
	if r == 0 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[64])))
	if int32(uint32(A)>>16) != r {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ab = c + bq
	ac = A & 65535
	ad = ac << 3
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ck
	dd = *(*float64)(unsafe.Add(a, uint32(ab+ad+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dd
X:
	av = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	Fn9876(m, b+752, b+384, b+368, b+352, b+336)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	m.G0 = b + 2976
	return
I:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cb
	Fn9207(m, b+752, b+448)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+760))
	P = *(*float64)(unsafe.Add(a, uint32(b)+752))
	da = *(*float64)(unsafe.Add(a, uint32(b)+880))
	z = c + base.I32_trunc_sat_f64_u(da)
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bk) < 3 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bl) <= 2 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+bm)+16))
	if j == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(j) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
q:
	au = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(au+-1) {
		goto Z
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) != 1 {
		p = P
		l = e
		o = C
		goto k
	}
	goto h
J:
	if i&4398046511104 != 0 {
		Y = b + 752
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
p:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = at
	goto q
Y:
	if j&4398046511104 != 0 {
		Z = b + 688
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto q
Z:
	if au == 0 {
		p = P
		l = e
		o = C
		goto k
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	bn = Fn10003(m, b+432)
	a = m.M
	if bn == 0 {
		p = P
		l = e
		o = C
		goto k
	}
	goto h
U:
	q = base.I32_trunc_sat_f64_u(dc)
	goto V
v:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cm
	Fn9162(m, b+752, b+400, 872176, 6026496)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto X
r:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ah = 0
	aY = dj
	aL = cM
	aM = J
	goto M
u:
	if n&-129 != 67 {
		goto aa
	}
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aH
	cG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cH
	aI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	Fn9060(m, b+784, b+192, b+176)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	J = I
	goto r
l:
	if n != 72 {
		I = t
		goto u
	}
	af = base.I32_trunc_sat_f64_u(p)
	B = c + af
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bx) < 2 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(by) < 2 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+bz)+8))
	if k == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(k) {
		goto ab
	}
	Q = base.F64_reinterpret_i64(k)
	H = 1
w:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = Q
	J = t
	goto r
b:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(af)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	cE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cE
	Fn9424(m, b+752, b+272, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	di = *(*float64)(unsafe.Add(a, uint32(b)+752))
	Q = di
	H = cF
	goto w
ab:
	if k&4398046511104 == 0 {
		goto ac
	}
	ag = b + 752
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	dh = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aX = dh
	G = cD
ad:
	if base.I32_wrap_i64(G) != 0 {
		Q = aX
		H = G
		goto w
	}
	goto b
ac:
	aX = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	G = int64(uint64(k)>>43) & 255
	goto ad
aa:
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	cI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	Fn9878(m, b+752, b+224, b+208)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cL
	J = I
	goto r
t:
	goto E
}
func Fn5876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var as, b, at, au, h, v, o, p, av, g, w, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, x, q, e, y, aK, aL, z int32
	var aM, r, aN, aO, aP, A, aQ, aR, aS, k, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, B, d, bb, C int32
	var bc, bd, be, bf int32
	var c, D, bg, bh, bi, bj, bk, E, bl, bm, bn, bo, bp, bq, br, bs int64
	var F, G, bt, bu, H, I, l, J, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, s, K, L, N, bG, bH, O, P, i, bI, bJ, bK, bL int64
	var j, Q, R, bM, bN, bO, bP, bQ, S, T, bR, U, bS, bT, t, bU int64
	var V, W, bV, bW, X, bX, bY, Y, Z, aa, ab, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, ac, ad, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ae, af, u, ct, cu int64
	var cv, ag, ah, n, ai, cw, cx, f, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, aj, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, ak, al, cV, cW, cX, am, an, cY, cZ, ao, ap, aq, ar, c0 float64
	var c1, c2, c3, c4 float64
	_ = a9
	as = m.G0
	b = as - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+1344)) < 131073 {
		goto j
	}
	Fn8678(m, b+1344)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
j:
	c = 0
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
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	v = h + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[65]))))
	cT = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = D
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bg
	o = b + 1104
	p = b + 840
	av = m.G0
	g = av - 48
	m.G0 = g
	w = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if w == 6 {
		goto r
	}
	if w != 33 {
		goto s
	}
	bh = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bi
	Fn8721(m, g+32, g+16)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = bk
	Fn8779(m, o, g)
	a = m.M
k:
	m.G0 = g + 48
	E = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(E+-1) {
		goto t
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto l
	}
m:
	Fn10017(m, 42, 243456)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
r:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	cU = *(*float64)(unsafe.Add(a, uint32(p)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(cU))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[67]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(ay)>>4) & 1)
	goto k
s:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto k
l:
	Fn9120(m, b+1296, 4)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bo
	Fn10157(m, b+1280, b+808, 376, 5190288)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bs
	Fn9306(m, b+1088, b+792, b+776)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = -2251799813685248
	F = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = G
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = G
	Fn9895(m, b+1088, b+760, b+744, b+728, 0, b+1080)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	H = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = H
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = I
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	Fn8869(m, b+1264, b+712, b+696, b+680)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bx
	Fn10157(m, b+1328, b+664, 621496, 5190360)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	aF = Fn10129(m, b+648, 637464, 9)
	a = m.M
	if aF != 0 {
		goto u
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bB
	Fn10157(m, b+1312, b+632, 621496, 5190432)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bD
	aH = Fn10129(m, b+616, 682288, 4)
	a = m.M
	if aH == 0 {
		goto b
	}
u:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bF
	Fn10157(m, b+1088, b+600, 135176, 5190504)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = s
	K = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = K
	N = s & 4294967295
	if N == 72 {
		goto v
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bH
	Fn9115(m, b+1088, b+584)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	Fn10116(m, b+568)
	a = m.M
v:
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	x = base.I32_trunc_sat_f64_u(cW)
	q = h + x
	e = 0
c:
	if N != 72 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if y <= e {
		goto d
	}
	if uint32(y) <= uint32(e) {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aK) <= uint32(e) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = *(*int64)(unsafe.Add(a, uint32(h+aL+e<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i
f:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = T
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bR
	if base.I32_wrap_i64(T) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = base.F64_convert_i32_u(x)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = U
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bS
	Fn9424(m, b+1232, b+504, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
y:
	k = e + 1
g:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bT
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = cZ
	t = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = t
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	Fn10157(m, b+1088, b+488, 139696, 5190576)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = V
	aU = Fn10129(m, b+472, 102208, 10)
	a = m.M
	if aU == 0 {
		e = k
		goto c
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bW
	Fn8778(m, b+984, b+456)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+992))
	if 1 < uint64(X+-1) {
		goto z
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+984))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto n
	}
o:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ca
	Fn10157(m, b+1184, b+312, 183536, 5190792)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cc
	Fn10157(m, b+1088, b+296, 111736, 5190864)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ad
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	Fn8871(m, b+1088, b+280, b+264)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cg
	e = k
	goto c
t:
	if E == 0 {
		goto m
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bm
	az = Fn10003(m, b+824)
	a = m.M
	if az == 0 {
		goto m
	}
	goto l
b:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	Fn10157(m, b+1248, b+248, 316048, 5202096)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cs
	Fn10157(m, b+1088, b+232, 482320, 5202168)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	Fn10157(m, b+1088, b+216, 683184, 5202240)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = u
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ct
	if 1 < uint64(u+-1) {
		goto A
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto p
	}
q:
	a8 = *(*int32)(unsafe.Add(a, _consts[40]))
	a9 = Fn10113(m, a8+8185, l1)
	a = m.M
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn5877(m, b+1088, b+136, l1, b+120, b+104, b+88, b+72)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cD
B:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cF
	B = 6
	Fn9120(m, b+1088, B)
	a = m.M
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cH
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	d = h + base.I32_trunc_sat_f64_u(c0)
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = c1
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cI)
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = c2
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(cJ)
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = c3
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cV
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cK)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bv)
	bb = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bb)
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = c4
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(cL)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	if C != 0 {
		goto C
	}
	bc = Fn10115(m, 683272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = base.F64_convert_i32_u(bc)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cO
	Fn9394(m, b+1088, b+56, 2440608, b+40)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
D:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	Fn5878(m, l0, l1, b+24, b+8)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.G0 = b + 3392
	return
e:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = S
	goto f
d:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if bO != 0 {
		goto E
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.I32_trunc_sat_f64_u(cY) == 0 {
		goto b
	}
E:
	Fn10117(m)
	a = m.M
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bQ
	Fn9116(m, b+1088, b+520)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
w:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bJ
	Fn9207(m, b+1088, b+552)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bL
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	r = h + base.I32_trunc_sat_f64_u(cX)
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aN) < 3 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aO) <= 2 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = *(*int64)(unsafe.Add(a, uint32(h+aP)+16))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
i:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	if 1 < uint64(R+-1) {
		goto G
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+1000))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		k = e
		goto g
	}
	goto d
x:
	if i&4398046511104 != 0 {
		z = b + 1088
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
h:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Q
	goto i
F:
	if j&4398046511104 != 0 {
		A = b + 1000
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
G:
	if R == 0 {
		k = e
		goto g
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bN
	aQ = Fn10003(m, b+536)
	a = m.M
	if aQ == 0 {
		k = e
		goto g
	}
	goto d
n:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Z
	aa = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	Fn9303(m, b+1168, b+424, b+408, -130334799)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b0
	Fn10157(m, b+1152, b+392, 183536, 5190648)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b2
	Fn10157(m, b+1136, b+376, 111736, 5190720)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	Fn9870(m, b+1200, b+360, b+344, b+328)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = k
	goto c
z:
	if X == 0 {
		goto o
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bY
	aV = Fn10003(m, b+440)
	a = m.M
	if aV == 0 {
		goto o
	}
	goto n
p:
	ag = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ag
	ah = 6
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ah
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = n
	ai = 7
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	Fn8869(m, b+1088, b+184, b+168, b+152)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cx
	goto B
A:
	if u == 0 {
		goto q
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cv
	a6 = Fn10003(m, b+200)
	a = m.M
	if a6 == 0 {
		goto q
	}
	goto p
C:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto D
}
func Fn6993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aT, b, aU, aV, I, c, e, aW, f, x, aX, J, K, L, aY, N int32
	var g, aZ, h, y, a0, O, P, Q, a1, a2, a3, R, i, a4, j, z int32
	var a5, S, T, U, a6, a7, V, k, a8, l, A, a9, W, X, Y, ba int32
	var bb, Z, n, bc, o, B, bd, aa, ab, ac, be, bf, bg, bh, bi, bj int32
	var ad, p, bk, q, C, bl, ae, af, ag, bm, bn, bo, bp, ah, r, bq int32
	var s, D, br, ai, aj, ak, bs, bt, al, t, bu, u, E, bv, am, an int32
	var ao, bw, bx, ap, v, by, w, F, bz, aq, ar, as, bA, bB, bC, bD int32
	var bE, bF int32
	var d, at, au, bG, bH, bI, bJ, bK, av, aw, bL, bM, bN, bO, ax, ay int64
	var bP, az, bQ, bR, aA, bS, bT, bU, bV, aB, aC, bW, bX, bY, bZ, aD int64
	var aE, b0, b1, b2, b3, aF, aG, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, aH, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, aI, aJ, aK, ct, cu, aL, cv, cw, cx, cy, cz, cA, cB, cC, aM int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, aN, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, G, H, aO, aP, cX, cY, cZ, c0, aQ int64
	var aR, aS, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de float64
	var df, dg, dh, di, dj, dk, dl float64
	aT = m.G0
	b = aT - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU-(b+928)) < 131073 {
		goto c
	}
	Fn8678(m, b+928)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
c:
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
	aR = *(*float64)(unsafe.Add(a, uint32(l3)))
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if at != 1 {
		goto o
	}
	if base.F64_ne(aR, float64(34)) != 0 {
		goto b
	}
p:
	aS = float64(125856)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aS
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = au
	bG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bG
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bH == 7 {
		goto r
	}
	e = I
s:
	if e == 0 {
		f = I
		goto t
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aW
t:
	if f == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[69])))
	if int32(uint32(x)>>16) != f {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	J = c + aX
	K = x & 65535
	L = K << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bI
	c2 = *(*float64)(unsafe.Add(a, uint32(J+L+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = c2
u:
	av = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = av
	N = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bL == 7 {
		goto v
	}
	g = N
w:
	if g == 0 {
		h = N
		goto x
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aZ
x:
	if h == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[70])))
	if int32(uint32(y)>>16) != h {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	O = c + a0
	P = y & 65535
	Q = P << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	c4 = *(*float64)(unsafe.Add(a, uint32(O+Q+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = c4
y:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ax
	Fn10157(m, b+816, b+528, 125312, 3060528)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if bP != 1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_add(c5, float64(1))
A:
	R = 0
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS == 7 {
		goto B
	}
	i = R
C:
	if i == 0 {
		j = R
		goto D
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a4
D:
	if j == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[71])))
	if int32(uint32(z)>>16) != j {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	S = c + a5
	T = z & 65535
	U = T << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bT
	c7 = *(*float64)(unsafe.Add(a, uint32(S+U+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = c7
E:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aB
	Fn10157(m, b+768, b+464, 125880, 3060672)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	V = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bW == 7 {
		goto F
	}
	k = V
G:
	if k == 0 {
		l = V
		goto H
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a8
H:
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[72])))
	if int32(uint32(A)>>16) != l {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	W = c + a9
	X = A & 65535
	Y = X << 3
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bX
	c9 = *(*float64)(unsafe.Add(a, uint32(W+Y+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = c9
I:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	Fn10157(m, b+736, b+432, 125896, 3060816)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Z = 0
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto J
	}
	n = Z
K:
	if n == 0 {
		o = Z
		goto L
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bc
L:
	if o == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[73])))
	if int32(uint32(B)>>16) != o {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aa = c + bd
	ab = B & 65535
	ac = ab << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b1
	db = *(*float64)(unsafe.Add(a, uint32(aa+ac+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = db
M:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aG
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	Fn6984(m, b+912, l1, b+400, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if aH == 0 {
		goto i
	}
	if aH != 7 {
		goto N
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(dc) == 0 {
		goto i
	}
N:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	Fn10157(m, b+688, b+304, 126080, 3060960)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cj
	Fn10157(m, b+672, b+288, 125312, 3061032)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	dd = *(*float64)(unsafe.Add(a, uint32(b)+672))
	Fn10157(m, b+656, b+272, 125896, 3061104)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = co
	Fn10157(m, b+640, b+256, 125880, 3061176)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ad = 0
	de = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cp == 7 {
		goto O
	}
	p = ad
P:
	if p == 0 {
		q = ad
		goto Q
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bk
Q:
	if q == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[74])))
	if int32(uint32(C)>>16) != q {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ae = c + bl
	af = C & 65535
	ag = af << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cq
	df = *(*float64)(unsafe.Add(a, uint32(ae+ag+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = df
R:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aI
	if cm != 1 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_add(dd, float64(1))
T:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if bo == 0 {
		goto U
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	Fn9166(m, b+848, b+192, 125312, b+176, 3061320, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ah = 0
	dg = *(*float64)(unsafe.Add(a, uint32(l2)))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cz == 7 {
		goto V
	}
	r = ah
W:
	if r == 0 {
		s = ah
		goto X
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bq
X:
	if s == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[75])))
	if int32(uint32(D)>>16) != s {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ai = c + br
	aj = D & 65535
	ak = aj << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cA
	dh = *(*float64)(unsafe.Add(a, uint32(ai+ak+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = dh
Y:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aM
	cD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cD
	if base.I32_wrap_i64(aM) == 0 {
		goto Z
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cH
	Fn9166(m, b+880, b+144, 125880, b+128, 3061464, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	al = 0
	di = *(*float64)(unsafe.Add(a, uint32(l2)))
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cI == 7 {
		goto aa
	}
	t = al
ab:
	if t == 0 {
		u = al
		goto ac
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bu
ac:
	if u == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[76])))
	if int32(uint32(E)>>16) != u {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	am = c + bv
	an = E & 65535
	ao = an << 3
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cJ
	dj = *(*float64)(unsafe.Add(a, uint32(am+ao+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = dj
ad:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aN
	cM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cM
	if base.I32_wrap_i64(aN) == 0 {
		goto ae
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	Fn9166(m, b+624, b+96, 125896, b+80, 3061608, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cS
	ap = 0
	dk = *(*float64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cT == 7 {
		goto af
	}
	v = ap
ag:
	if v == 0 {
		w = ap
		goto ah
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = by
ah:
	if w == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[77])))
	if int32(uint32(F)>>16) != w {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aq = c + bz
	ar = F & 65535
	as = ar << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cU
	dl = *(*float64)(unsafe.Add(a, uint32(aq+as+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = dl
n:
	G = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	aO = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	Fn9876(m, b+624, b+48, b+32, b+16, b)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		aQ = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
		*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
		m.G0 = b + 2976
		return
	}
a:
	return
b:
	aS = float64(266488)
	goto q
o:
	if base.I32_wrap_i64(at) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aR) == 34 {
		goto p
	}
	goto b
r:
	e = base.I32_trunc_sat_f64_u(c1)
	goto s
d:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bK
	Fn9162(m, b+624, b+560, 45304, 3060384)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto u
v:
	g = base.I32_trunc_sat_f64_u(c3)
	goto w
e:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bO
	Fn9162(m, b+624, b+544, 245536, 3060456)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto y
z:
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bR
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = az
	Fn9558(m, b+800, b+512, b+496)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto A
B:
	i = base.I32_trunc_sat_f64_u(c6)
	goto C
f:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bV
	Fn9162(m, b+624, b+480, 245536, 3060600)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto E
F:
	k = base.I32_trunc_sat_f64_u(c8)
	goto G
g:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bZ
	Fn9162(m, b+624, b+448, 245536, 3060744)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto I
J:
	n = base.I32_trunc_sat_f64_u(da)
	goto K
h:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	Fn9162(m, b+624, b+416, 264296, 3060888)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto M
ae:
	Fn10017(m, 42, 96824)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn10017(m, 42, 96824)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 42, 96824)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96968)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	p = base.I32_trunc_sat_f64_u(de)
	goto P
j:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cs
	Fn9162(m, b+624, b+240, 245536, 3061248)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto R
S:
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	ct = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cu
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	Fn9558(m, b+864, b+224, b+208)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto T
V:
	r = base.I32_trunc_sat_f64_u(dg)
	goto W
k:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cC
	Fn9162(m, b+624, b+160, 245536, 3061392)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto Y
aa:
	t = base.I32_trunc_sat_f64_u(di)
	goto ab
l:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	Fn9162(m, b+624, b+112, 245536, 3061536)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto ad
af:
	v = base.I32_trunc_sat_f64_u(dk)
	goto ag
m:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	Fn9162(m, b+624, b+64, 264992, 3061680)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn9181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, aM, cr, cs, ct, cu, cv, cw, cx, k, aN, aO, aP, cy, cz, cA int64
	var cB, cC, am, cD, aQ, cE, cF, aR, aS, cG, cH, C, D, aT, aU, cI int64
	var cJ, cK, aV, aW, aX, aY, cL, cM, cN, cO, cP, cQ, aZ, a0, E, cR int64
	var a1, a2, cS, a3, cT, a4, a5, a6, cU, F, a7, cV, cW, cX, a8, a9 int64
	var ba, cY, bb, cZ, c0, c1, c2, c3, c4, c5, bc, c6, c7, c8, c9, da int64
	var db, dc, l, bd, be, bf, dd, de, df, dg, dh, an, di, bg, bh, dj int64
	var dk, dl, dm, bi, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, bj int64
	var dF, b, d, c, n, ao, dG, dH, ap, bk, bl, dI, bm, G, dJ, H int32
	var I, bn, s, bo, bp, t, aq, dK, ar, as, dL, bq, br, dM, dN, bs int32
	var dO, dP, dQ, bt, bu, dR, bv, bw, bx, dS, by, J, dT, K, L, bz int32
	var u, bA, bB, v, at, dU, au, av, dV, bC, bD, dW, dX, dY, dZ, N int32
	var d0, d1, O, bE, d2, d3, d4, bF, d5, bG, P, d6, Q, R, bH, w int32
	var bI, bJ, x, aw, d7, ax, ay, d8, bK, az, d9, bL, bM, ea, bN, bO int32
	var bP, bQ, eb, aA, aB, bR, bS, bT, ec, ed, ee, ef, o, aC, eg, eh int32
	var aD, bU, bV, ei, bW, S, ej, T, U, bX, y, bY, bZ, z, aE, ek int32
	var aF, aG, el, b0, b1, em, en, b2, eo, ep, eq, b3, b4, er, b5, b6 int32
	var b7, es, b8, V, et, W, X, b9, A, ca, cb, B, aH, eu, aI, aJ int32
	var ev, cc, cd, ew, ex, ey, ce, cf, Y, ez, eA, cg, ch, ci, eB int32
	var Z, aa, eC, ab, f, ac, eD, ad, g, cj, ck, cl, aK, q, ae, eE float64
	var af, h, cm, aL, cn, ag, eF, eG, eH, co, eI, cp, ah, ai, eJ, aj float64
	var i, ak, eK, al, j, cq, r, eL, eM, p float64
	e = 0
	dF = m.G0
	b = dF - 896
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = base.I64_extend_i32_u(n)
	if 80 < n {
		goto S
	}
	if n == 67 {
		goto t
	}
	if n != 72 {
		goto u
	}
	ao = d + base.I32_trunc_sat_f64_u(Z)
	dG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dG == 0 {
		goto T
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if dH != 0 {
		goto U
	}
T:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aM
b:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aO
i:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(aS+-1) {
		goto V
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+832))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) != 1 {
		goto j
	}
v:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	m.G0 = b + 896
	return
u:
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aQ
	cE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cF
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aQ
	Fn9290(m, b+832, b+576, b+560)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto i
W:
	bv = d + base.I32_trunc_sat_f64_u(Z)
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw != -1 {
		bD = bw
		goto X
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cB
	bx = b + 640
	ac = float64(0)
	dS = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	eD = *(*float64)(unsafe.Add(a, uint32(bx)))
	J = by + base.I32_trunc_sat_f64_u(eD)
	dT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	L = *(*int32)(unsafe.Add(a, uint32(by+(dT-K)+-4)))
	if L < dS {
		g = ac
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if -1 < bz {
		av = bz
		goto w
	}
	cC = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	u = base.I32_wrap_i64(cC)
	if 83 <= u {
		goto Y
	}
	v = 1
k:
	at = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if -1 < at {
		goto Z
	}
	if L < K {
		g = ac
		goto c
	}
	ad = base.F64_floor(base.F64_div(base.F64_convert_i32_s(L-K), base.F64_convert_i32_u(v)))
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto x
	}
	au = base.I32_trunc_sat_f64_s(ad)
aa:
	if au < 0 {
		g = ac
		goto c
	}
	av = au
w:
	g = base.F64_convert_i32_u(av)
c:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto y
	}
	bC = base.I32_trunc_sat_f64_s(g)
ab:
	bD = bC
X:
	if bD != 0 {
		goto ac
	}
	cj = float64(0)
	am = 0
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = am
	cD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cD
	goto i
l:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cz
	goto i
ae:
	if n != 195 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 195
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(dO<<3 + 704)
	goto l
U:
	dN = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+dN)))
	if k != 0 {
		goto ag
	}
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aN
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 0
	ap = d + base.I32_trunc_sat_f64_u(Z)
	bk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bk != -1 {
		br = bk
		goto ah
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cs
	bl = b + 624
	aa = float64(0)
	dI = 0
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	eC = *(*float64)(unsafe.Add(a, uint32(bl)))
	G = bm + base.I32_trunc_sat_f64_u(eC)
	dJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = *(*int32)(unsafe.Add(a, uint32(bm+(dJ-H)+-4)))
	if I < dI {
		f = aa
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if -1 < bn {
		as = bn
		goto z
	}
	ct = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	s = base.I32_wrap_i64(ct)
	if 83 <= s {
		goto ai
	}
	t = 1
m:
	aq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if -1 < aq {
		goto aj
	}
	if I < H {
		f = aa
		goto d
	}
	ab = base.F64_floor(base.F64_div(base.F64_convert_i32_s(I-H), base.F64_convert_i32_u(t)))
	if base.F64_gt(ab, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(ab, float64(2.147483648e+09)) == 0 {
		goto A
	}
	ar = base.I32_trunc_sat_f64_s(ab)
ak:
	if ar < 0 {
		f = aa
		goto d
	}
	as = ar
z:
	f = base.F64_convert_i32_u(as)
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto B
	}
	bq = base.I32_trunc_sat_f64_s(f)
al:
	br = bq
ah:
	if 0 < br {
		goto ae
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cx
	Fn9290(m, b+864, b+608, b+592)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto l
S:
	if n == 81 {
		goto W
	}
	if n != 195 {
		goto u
	}
	goto t
ai:
	if !(85 <= uint32(s)) {
		t = 2
		goto m
	}
	if !(87 <= uint32(s)) {
		t = 4
		goto m
	}
	if s == 90 {
		goto am
	}
	bo = 8
an:
	if s == 89 {
		goto ao
	}
	bp = bo
ap:
	t = bp
	goto m
am:
	bo = 4
	goto an
ao:
	bp = 2
	goto ap
A:
	dK = Fn10005(m, ab)
	a = m.M
	ar = dK
	goto ak
aj:
	if aq*t+H <= I {
		as = aq
		goto z
	}
	f = aa
	goto d
B:
	dL = Fn10005(m, f)
	a = m.M
	bq = dL
	goto al
a:
	return
ag:
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = k
		goto b
	}
	if k&4398046511104 != 0 {
		bs = b + 880
		*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bs))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto b
af:
	dP = 1
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	bt = Fn10049(m, dQ, 67)
	a = m.M
	bu = d + bt
	*(*int32)(unsafe.Add(a, uint32(bu))) = dP
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+4)))
	*(*uint16)(unsafe.Add(a, uint32(bu)+4)) = uint16(dR)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(bt)
	goto l
Y:
	if !(85 <= uint32(u)) {
		v = 2
		goto k
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto k
	}
	if u == 90 {
		goto aq
	}
	bA = 8
ar:
	if u == 89 {
		goto as
	}
	bB = bA
at:
	v = bB
	goto k
aq:
	bA = 4
	goto ar
as:
	bB = 2
	goto at
x:
	dU = Fn10005(m, ad)
	a = m.M
	au = dU
	goto aa
Z:
	if at*v+K <= L {
		av = at
		goto w
	}
	g = ac
	goto c
y:
	dV = Fn10005(m, g)
	a = m.M
	bC = dV
	goto ab
ac:
	dW = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d+dW)+4)))
	cj = base.F64_convert_i32_u(dX)
	am = 1
	goto ad
j:
	aK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aK
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = base.I64_extend_i32_u(N)
	if N == 72 {
		goto au
	}
	if N == 81 {
		goto av
	}
	if N != 0 {
		goto aw
	}
	Fn10017(m, 42, 66968)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if aS == 0 {
		goto j
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cH
	dZ = Fn10003(m, b+544)
	a = m.M
	if dZ != 0 {
		goto v
	}
	goto j
n:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	ag = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ag
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cQ
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	eF = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aZ
	a0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a0
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a0
	cR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cR
	bN = Fn10151(m, b+432, b+416)
	a = m.M
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	eG = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a1
	a2 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a2
	cS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cS
	bO = Fn10151(m, b+400, b+384)
	a = m.M
	if bO == 2 {
		goto ax
	}
	bP = bO
ay:
	if bN == 2 {
		goto az
	}
	bQ = bN
aA:
	if bP|bQ == 0 {
		goto aB
	}
	eb = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	aA = Fn10049(m, eb, 7)
	a = m.M
	aB = d + aA
	*(*int64)(unsafe.Add(a, uint32(aB))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 0
	bR = aA + 16
	bS = 2147483647
	if uint32(bR) < uint32(bS) {
		goto aC
	}
	bT = bS
aD:
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bT
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aA)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ag
	a3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a3
	cT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	eH = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eH
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	a6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a6
	cU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cU
	ec = Fn10151(m, b+368, b+352)
	a = m.M
	if ec&-3 != 0 {
		goto aE
	}
	co = float64(58880)
aF:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = co
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	a7 = 4678327418186891264
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	cV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cX
	Fn9183(m, b+880, b+336, b+320, b+304, 1807609438)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ag
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	eI = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	a9 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a9
	cY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cY
	ee = Fn10151(m, b+288, b+272)
	a = m.M
	if ee&-3 != 0 {
		goto aG
	}
	cp = float64(58912)
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cp
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c3
	Fn9292(m, b+768, b+256, b+240, b+224)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c5
aB:
	ah = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ah
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = base.I64_extend_i32_u(o)
	if 80 < o {
		goto aI
	}
	if o == 67 {
		goto C
	}
	if o != 72 {
		goto D
	}
	aC = d + base.I32_trunc_sat_f64_u(ah)
	eg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(eg) < 2 {
		goto aJ
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if 1 < uint32(eh) {
		goto aK
	}
aJ:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bc
e:
	be = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = be
o:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 72
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bi
	r = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = r
	eL = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ce = base.I32_trunc_sat_f64_u(eL)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ce)
	if bi != 1 {
		goto aL
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto E
	}
	Y = base.I32_trunc_sat_f64_u(r)
aM:
	if 2147483646 < uint32(Y) {
		goto F
	}
	if base.F64_ne(r, base.F64_convert_i32_u(Y)) != 0 {
		goto F
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = do
	Fn10112(m, ce, Y, b+16)
	a = m.M
G:
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	eM = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dB
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = eM
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dC
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto H
	}
	ci = base.I32_trunc_sat_f64_s(p)
aN:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dE
	Fn9184(m, b+880, b, ci)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto v
aw:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aW
	aX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aX
	aY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aY
	cL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aY
	Fn9292(m, b+880, b+480, b+464, b+448)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cO
	goto n
av:
	aT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	aU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aT
	Fn9062(m, b+864, b+528)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+864))
	O = d + base.I32_trunc_sat_f64_u(aK)
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if bE != -1 {
		az = bE
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2-d3+d)))
	if d4&2147483647 == 2147483646 {
		az = 0
		goto I
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cJ
	bF = b + 512
	ae = float64(0)
	d5 = 0
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	eE = *(*float64)(unsafe.Add(a, uint32(bF)))
	P = bG + base.I32_trunc_sat_f64_u(eE)
	d6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	R = *(*int32)(unsafe.Add(a, uint32(bG+(d6-Q)+-4)))
	if R < d5 {
		h = ae
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if -1 < bH {
		ay = bH
		goto J
	}
	cK = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	w = base.I32_wrap_i64(cK)
	if 83 <= w {
		goto aO
	}
	x = 1
p:
	aw = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if -1 < aw {
		goto aP
	}
	if R < Q {
		h = ae
		goto f
	}
	af = base.F64_floor(base.F64_div(base.F64_convert_i32_s(R-Q), base.F64_convert_i32_u(x)))
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto K
	}
	ax = base.I32_trunc_sat_f64_s(af)
aQ:
	if ax < 0 {
		h = ae
		goto f
	}
	ay = ax
J:
	h = base.F64_convert_i32_u(ay)
f:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto L
	}
	bK = base.I32_trunc_sat_f64_s(h)
aR:
	az = bK
I:
	if az == 0 {
		goto aS
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aT
	}
	bM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aU:
	*(*uint8)(unsafe.Add(a, uint32(d+d9)+4)) = uint8(bM)
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4607182418800017408
	goto n
au:
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	Fn10112(m, base.I32_trunc_sat_f64_u(aK), 0, b+496)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	goto n
aO:
	if !(85 <= uint32(w)) {
		x = 2
		goto p
	}
	if !(87 <= uint32(w)) {
		x = 4
		goto p
	}
	if w == 90 {
		goto aV
	}
	bI = 8
aW:
	if w == 89 {
		goto aX
	}
	bJ = bI
aY:
	x = bJ
	goto p
aV:
	bI = 4
	goto aW
aX:
	bJ = 2
	goto aY
K:
	d7 = Fn10005(m, af)
	a = m.M
	ax = d7
	goto aQ
aP:
	if aw*x+Q <= R {
		ay = aw
		goto J
	}
	h = ae
	goto f
L:
	d8 = Fn10005(m, h)
	a = m.M
	bK = d8
	goto aR
aT:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bL = 0
		goto aZ
	}
	cm = float64(4.294967296e+09)
	aL = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cm)), q)
	if base.F64_lt(aL, float64(0)) != 0 {
		goto a0
	}
	cn = aL
a1:
	bL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
aZ:
	bM = bL
	goto aU
a0:
	cn = base.F64_add(aL, cm)
	goto a1
ax:
	bP = 0
	goto ay
az:
	bQ = 0
	goto aA
aC:
	bT = bR
	goto aD
aE:
	co = float64(58864)
	goto aF
aG:
	cp = float64(3152)
	goto aH
D:
	bg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bg
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bh
	dj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	Fn9290(m, b+880, b+144, b+128)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dm
	goto o
a2:
	b5 = d + base.I32_trunc_sat_f64_u(ah)
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if b6 != -1 {
		cd = b6
		goto a3
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dg
	b7 = b + 208
	ak = float64(0)
	es = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	eK = *(*float64)(unsafe.Add(a, uint32(b7)))
	V = b8 + base.I32_trunc_sat_f64_u(eK)
	et = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b8+(et-W)+-4)))
	if X < es {
		j = ak
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if -1 < b9 {
		aJ = b9
		goto M
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	A = base.I32_wrap_i64(dh)
	if 83 <= A {
		goto a4
	}
	B = 1
q:
	aH = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if -1 < aH {
		goto a5
	}
	if X < W {
		j = ak
		goto g
	}
	al = base.F64_floor(base.F64_div(base.F64_convert_i32_s(X-W), base.F64_convert_i32_u(B)))
	if base.F64_gt(al, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(al, float64(2.147483648e+09)) == 0 {
		goto N
	}
	aI = base.I32_trunc_sat_f64_s(al)
a6:
	if aI < 0 {
		j = ak
		goto g
	}
	aJ = aI
M:
	j = base.F64_convert_i32_u(aJ)
g:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto O
	}
	cc = base.I32_trunc_sat_f64_s(j)
a7:
	cd = cc
a3:
	if 2 <= uint32(cd) {
		goto a8
	}
	an = 0
	cq = float64(0)
a9:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	di = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = di
	goto o
r:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = de
	goto o
ba:
	if o != 195 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 195
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aD+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(eo<<3 + 704)
	goto r
aK:
	en = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+en)+8))
	if l != 0 {
		goto bc
	}
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bd
	goto e
C:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4607182418800017408
	aD = d + base.I32_trunc_sat_f64_u(ah)
	bU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bU != -1 {
		b1 = bU
		goto bd
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c7
	bV = b + 192
	ai = float64(0)
	ei = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	eJ = *(*float64)(unsafe.Add(a, uint32(bV)))
	S = bW + base.I32_trunc_sat_f64_u(eJ)
	ej = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	U = *(*int32)(unsafe.Add(a, uint32(bW+(ej-T)+-4)))
	if U < ei {
		i = ai
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if -1 < bX {
		aG = bX
		goto P
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	y = base.I32_wrap_i64(c8)
	if 83 <= y {
		goto be
	}
	z = 1
s:
	aE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if -1 < aE {
		goto bf
	}
	if U < T {
		i = ai
		goto h
	}
	aj = base.F64_floor(base.F64_div(base.F64_convert_i32_s(U-T), base.F64_convert_i32_u(z)))
	if base.F64_gt(aj, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(aj, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	aF = base.I32_trunc_sat_f64_s(aj)
bg:
	if aF < 0 {
		i = ai
		goto h
	}
	aG = aF
P:
	i = base.F64_convert_i32_u(aG)
h:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto R
	}
	b0 = base.I32_trunc_sat_f64_s(i)
bh:
	b1 = b0
bd:
	if 1 < b1 {
		goto ba
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dc
	Fn9290(m, b+864, b+176, b+160)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto r
aI:
	if o == 81 {
		goto a2
	}
	if o != 195 {
		goto D
	}
	goto C
be:
	if !(85 <= uint32(y)) {
		z = 2
		goto s
	}
	if !(87 <= uint32(y)) {
		z = 4
		goto s
	}
	if y == 90 {
		goto bi
	}
	bY = 8
bj:
	if y == 89 {
		goto bk
	}
	bZ = bY
bl:
	z = bZ
	goto s
bi:
	bY = 4
	goto bj
bk:
	bZ = 2
	goto bl
Q:
	ek = Fn10005(m, aj)
	a = m.M
	aF = ek
	goto bg
bf:
	if aE*z+T <= U {
		aG = aE
		goto P
	}
	i = ai
	goto h
R:
	el = Fn10005(m, i)
	a = m.M
	b0 = el
	goto bh
bc:
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = l
		goto e
	}
	if l&4398046511104 != 0 {
		b2 = b + 880
		*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
bb:
	ep = 1
	eq = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	b3 = Fn10049(m, eq, 67)
	a = m.M
	b4 = d + b3
	*(*int32)(unsafe.Add(a, uint32(b4))) = ep
	er = int32(*(*uint16)(unsafe.Add(a, uint32(aD+6))))
	*(*uint16)(unsafe.Add(a, uint32(b4)+4)) = uint16(er)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(b3)
	goto r
a4:
	if !(85 <= uint32(A)) {
		B = 2
		goto q
	}
	if !(87 <= uint32(A)) {
		B = 4
		goto q
	}
	if A == 90 {
		goto bm
	}
	ca = 8
bn:
	if A == 89 {
		goto bo
	}
	cb = ca
bp:
	B = cb
	goto q
bm:
	ca = 4
	goto bn
bo:
	cb = 2
	goto bp
N:
	eu = Fn10005(m, al)
	a = m.M
	aI = eu
	goto a6
a5:
	if aH*B+W <= X {
		aJ = aH
		goto M
	}
	j = ak
	goto g
O:
	ev = Fn10005(m, j)
	a = m.M
	cc = ev
	goto a7
a8:
	ew = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d+ew)+5)))
	an = 1
	cq = base.F64_convert_i32_u(ex)
	goto a9
aL:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dA
	Fn9292(m, b+880, b+112, b+96, b+80)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto G
E:
	if base.F64_gt(r, float64(0)) != 0 {
		goto bq
	}
	cf = 0
br:
	Y = cf
	goto aM
bq:
	cf = -1
	goto br
F:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = du
	Fn9292(m, b+816, b+64, b+48, b+32)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto G
H:
	if base.F64_lt(p, float64(0)) != 0 {
		goto bs
	}
	cg = 2147483647
bt:
	if base.F64_ne(p, p) != 0 {
		goto bu
	}
	ch = cg
bv:
	ci = ch
	goto aN
bs:
	cg = -2147483648
	goto bt
bu:
	ch = 0
	goto bv
}
func Fn9194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, af, T, g, a7, a8, a9, ba, ag, ah, z, ai, bb, bc, bd, A int64
	var aj, be, B, bf, bg, ak, bh, bi, bj, bk, al, bl, bm, bn, am, an int64
	var bo, bp, bq, br, bs, bt, bu, bv, ao, bw, bx, by, bz, bA, j, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, ap, bN, bO, bP, C int64
	var bQ, bR, bS, bT, bU, aq, bV, bW, bX, bY, ar, D, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, k, cd, ce, cf, cg, as int64
	var ch, ci, cj, at, ck, cl, cm, cn, co, au, E, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, av, cA, cB, aw, F, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM int64
	var cN, b, cO, U, cP, cQ, cR, f, ax, cS, cT, cU, cV, cW, V, cX int32
	var cY, cZ, s, c0, W, ay, az, c1, aA, G, c2, H, I, aB, t, aC int32
	var aD, u, X, c3, Y, Z, c4, aE, aF, aG, n, aa, c5, c6, c7, aH int32
	var c8, c9, da, db, aI, aJ, dc, aK, J, aL, aM, aN, dd, aO, K, de int32
	var L, N, aP, v, aQ, aR, w, ab, df, ac, ad, dg, aS, aT, dh, di int32
	var dj, dk, dl, dm, dn, do, aU, o, aV, aW, O, dp, dq, dr, aX, p int32
	var ds, dt, du, aY, dv, dw, dx, dy, dz int32
	var dA, q, dB, aZ, a0, r, x, a1, a2, y, e, dC, l, dD, P, dE float64
	var Q, h, dF, dG, a3, a4, dH, R, dI, S, i, ae, a5, dJ, d, dK float64
	var a6 float64
	c = 0
	cN = m.G0
	b = cN - 1056
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cO != 0 {
		goto K
	}
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l3))) = af
K:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		goto m
	}
	if T != 7 {
		goto L
	}
	dA = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dA) == 0 {
		goto m
	}
L:
	U = base.I32_wrap_i64(T)
	if uint32(U+-1) < 2 {
		goto n
	}
	if U == 195 {
		goto n
	}
	if U != 67 {
		goto M
	}
n:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a8
	Fn8968(m, b+880, b+752, b+736, b+720)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
N:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ah
	Fn9188(m, b+1040, b+704)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cR != 6 {
		goto O
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	dB = *(*float64)(unsafe.Add(a, uint32(l4)))
	ax = f + base.I32_trunc_sat_f64_u(dB)
	cS = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(cS)
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	ai = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	bb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bb
	aZ = float64(0)
	cT = Fn10148(m, b+688, b+672)
	a = m.M
	if base.F64_ne(q, aZ) != 0 {
		goto P
	}
	if cT == -1 {
		goto Q
	}
P:
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	cU = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(cU)
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = A
	aj = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = A
	be = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = be
	cV = Fn10148(m, b+656, b+640)
	a = m.M
	if cV != -1 {
		y = aZ
		goto o
	}
	a0 = float64(0)
	B = 2
	r = a0
	x = a0
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = B
	if 1 < uint64(B+-1) {
		goto S
	}
	a1 = float64(0)
	V = base.F64_gt(x, a1) | base.F64_lt(x, a1) ^ 1
p:
	if base.F64_lt(r, q) == 0 {
		goto q
	}
	if V == 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = r
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ak
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	bj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	Fn9189(m, b+1040, b+48, b+32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_eq(a2, float64(0)) != 0 {
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = r
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = al
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	bn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	Fn9193(m, l0, b+16, b)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
T:
	B = bk
	r = base.F64_add(r, float64(1))
	x = a2
	goto R
b:
	m.G0 = b + 1056
	return
U:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 72
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aU = base.I32_trunc_sat_f64_u(dJ)
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aU)
	if base.F64_lt(y, q) == 0 {
		goto b
	}
	o = f + aU
	d = y
V:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto r
	}
	O = base.I32_trunc_sat_f64_s(d)
W:
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(dp) <= uint32(O) {
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(dq) <= uint32(O) {
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ca = *(*int64)(unsafe.Add(a, uint32(f+dr+O<<3)))
	if ca == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cc
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto s
	}
	p = base.I32_trunc_sat_f64_u(d)
X:
	if 2147483646 < uint32(p) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(p)) != 0 {
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ds) <= uint32(p) {
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(dt) <= uint32(p) {
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(o)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+du+p<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = k
g:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cB
Z:
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = d
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = F
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	cE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	cI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cK
	Fn9924(m, b+1040, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cM
u:
	a6 = base.F64_add(d, float64(1))
	if base.F64_lt(a6, q) != 0 {
		d = a6
		goto V
	}
	goto b
m:
	Fn10017(m, 42, 4816)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ba
	goto N
a:
	return
O:
	Fn10017(m, 42, 50328)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn10017(m, 42, 50360)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn10017(m, 42, 50360)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1016)))
	if am == 72 {
		goto U
	}
	if base.F64_lt(y, q) == 0 {
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	s = base.I32_wrap_i64(am)
	e = y
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = e
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = an
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = an
	bq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bq
	Fn9189(m, b+1040, b+608, b+592)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_eq(dC, float64(0)) != 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = e
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bu
	if 80 < s {
		goto ad
	}
	if s == 67 {
		goto v
	}
	if base.B2i32(s == 72) == 0 {
		goto w
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto x
	}
	n = base.I32_trunc_sat_f64_u(e)
ae:
	if 2147483646 < uint32(n) {
		goto y
	}
	if base.F64_ne(e, base.F64_convert_i32_u(n)) != 0 {
		goto y
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aa = f + base.I32_trunc_sat_f64_u(dF)
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(c5) <= uint32(n) {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(c6) <= uint32(n) {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+c7+n<<3)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = j
i:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bW
ag:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bY
j:
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = e
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b7
	Fn9924(m, b+1040, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
ac:
	a5 = base.F64_add(e, float64(1))
	if base.F64_lt(a5, q) != 0 {
		e = a5
		goto ab
	}
	goto b
ah:
	if base.F64_eq(x, float64(0)) != 0 {
		goto aa
	}
	y = r
	goto o
S:
	if base.B2i32(B == 0) != 0 {
		V = 1
		goto p
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	cW = Fn10003(m, b+624)
	a = m.M
	V = base.B2i32(cW == 0)
	goto p
q:
	goto ah
h:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aq
	goto i
w:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	Fn9290(m, b+912, b+464, b+448)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto j
ai:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto z
	}
	J = base.I32_trunc_sat_f64_u(e)
aj:
	ap = 0
	a4 = float64(0)
	if base.F64_ne(e, base.F64_convert_i32_u(J)) != 0 {
		C = ap
		ae = a4
		goto A
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aL = f + base.I32_trunc_sat_f64_u(dH)
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM != -1 {
		aT = aM
		goto ak
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bO
	aN = b + 576
	R = float64(0)
	dd = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	dI = *(*float64)(unsafe.Add(a, uint32(aN)))
	K = aO + base.I32_trunc_sat_f64_u(dI)
	de = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	N = *(*int32)(unsafe.Add(a, uint32(aO+(de-L)+-4)))
	if N < dd {
		i = R
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K)))
	if -1 < aP {
		ad = aP
		goto B
	}
	bP = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	v = base.I32_wrap_i64(bP)
	if 83 <= v {
		goto al
	}
	w = 1
k:
	ab = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if -1 < ab {
		goto am
	}
	if N < L {
		i = R
		goto c
	}
	S = base.F64_floor(base.F64_div(base.F64_convert_i32_s(N-L), base.F64_convert_i32_u(w)))
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto C
	}
	ac = base.I32_trunc_sat_f64_s(S)
an:
	if ac < 0 {
		i = R
		goto c
	}
	ad = ac
B:
	i = base.F64_convert_i32_u(ad)
c:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto D
	}
	aS = base.I32_trunc_sat_f64_s(i)
ao:
	aT = aS
ak:
	if uint32(aT) <= uint32(J) {
		C = ap
		ae = a4
		goto A
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(f+dh+J)+4)))
	C = 1
	ae = base.F64_convert_i32_u(di)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = C
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bQ
	goto j
E:
	if (base.F64_lt(l, float64(0))|base.F64_ge(l, base.F64_convert_i32_s(aF))^-1)&base.F64_eq(base.F64_trunc(a3), l) != 0 {
		goto ap
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	Fn9290(m, b+1040, b+528, b+512)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
F:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bM
	goto j
G:
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	a3 = dG
	goto E
aq:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bG
	Fn9062(m, b+1040, b+544)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto G
x:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ar
	}
	aG = 0
as:
	n = aG
	goto ae
v:
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1016)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+936))
	l = *(*float64)(unsafe.Add(a, uint32(b)+928))
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	W = base.I32_trunc_sat_f64_u(dD)
	ay = *(*int32)(unsafe.Add(a, uint32(f+W)))
	if ay != -1 {
		aF = ay
		goto at
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bx
	az = b + 560
	P = float64(0)
	c1 = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	dE = *(*float64)(unsafe.Add(a, uint32(az)))
	G = aA + base.I32_trunc_sat_f64_u(dE)
	c2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = *(*int32)(unsafe.Add(a, uint32(aA+(c2-H)+-4)))
	if I < c1 {
		h = P
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if -1 < aB {
		Z = aB
		goto H
	}
	by = *(*int64)(unsafe.Add(a, uint32(az)+8))
	t = base.I32_wrap_i64(by)
	if 83 <= t {
		goto au
	}
	u = 1
l:
	X = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if -1 < X {
		goto av
	}
	if I < H {
		h = P
		goto d
	}
	Q = base.F64_floor(base.F64_div(base.F64_convert_i32_s(I-H), base.F64_convert_i32_u(u)))
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto I
	}
	Y = base.I32_trunc_sat_f64_s(Q)
aw:
	if Y < 0 {
		h = P
		goto d
	}
	Z = Y
H:
	h = base.F64_convert_i32_u(Z)
d:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aE = base.I32_trunc_sat_f64_s(h)
ax:
	aF = aE
at:
	if ao == 1 {
		a3 = l
		goto E
	}
	if base.I32_wrap_i64(ao) != 1 {
		goto aq
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bA
	goto G
ad:
	if s == 81 {
		goto ai
	}
	if base.B2i32(s == 195) == 0 {
		goto w
	}
	goto v
au:
	if !(85 <= uint32(t)) {
		u = 2
		goto l
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto l
	}
	if t == 90 {
		goto ay
	}
	aC = 8
az:
	if t == 89 {
		goto aA
	}
	aD = aC
aB:
	u = aD
	goto l
ay:
	aC = 4
	goto az
aA:
	aD = 2
	goto aB
I:
	c3 = Fn10005(m, Q)
	a = m.M
	Y = c3
	goto aw
av:
	if X*u+H <= I {
		Z = X
		goto H
	}
	h = P
	goto d
J:
	c4 = Fn10005(m, h)
	a = m.M
	aE = c4
	goto ax
ar:
	aG = -1
	goto as
y:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	Fn9290(m, b+896, b+496, b+480)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto ag
af:
	if j&4398046511104 != 0 {
		aH = b + 1040
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
ap:
	if bv == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 195
		db = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(base.F64_add(l, base.F64_convert_i32_u(W))))+4)))
		*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(db<<3 + 704)
		goto F
	}
	aI = Fn10049(m, cZ, 67)
	a = m.M
	aJ = f + aI
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 1
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(l, l), base.F64_convert_i32_u(W))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(aJ)+4)) = uint16(dc)
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aI)
	goto F
z:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aC
	}
	aK = 0
aD:
	J = aK
	goto aj
aC:
	aK = -1
	goto aD
al:
	if !(85 <= uint32(v)) {
		w = 2
		goto k
	}
	if !(87 <= uint32(v)) {
		w = 4
		goto k
	}
	if v == 90 {
		goto aE
	}
	aQ = 8
aF:
	if v == 89 {
		goto aG
	}
	aR = aQ
aH:
	w = aR
	goto k
aE:
	aQ = 4
	goto aF
aG:
	aR = 2
	goto aH
C:
	df = Fn10005(m, S)
	a = m.M
	ac = df
	goto an
am:
	if ab*w+L <= N {
		ad = ab
		goto B
	}
	i = R
	goto c
D:
	dg = Fn10005(m, i)
	a = m.M
	aS = dg
	goto ao
r:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aI
	}
	aV = 2147483647
aJ:
	if base.F64_ne(d, d) != 0 {
		goto aK
	}
	aW = aV
aL:
	O = aW
	goto W
aI:
	aV = -2147483648
	goto aJ
aK:
	aW = 0
	goto aL
f:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = av
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = as
	ch = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	cj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cj
	Fn9189(m, b+1040, b+208, b+192)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_eq(dK, float64(0)) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = d
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = at
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	co = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = co
	Fn9290(m, b+912, b+176, b+160)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = E
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cp
	cr = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	cv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	Fn9924(m, b+1040, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
	goto u
s:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aM
	}
	aX = 0
aN:
	p = aX
	goto X
aM:
	aX = -1
	goto aN
t:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cg
	Fn9290(m, b+928, b+336, b+320)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto Z
Y:
	if k&4398046511104 != 0 {
		aY = b + 1040
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
}
