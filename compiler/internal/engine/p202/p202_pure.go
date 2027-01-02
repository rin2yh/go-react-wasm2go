package p202

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p201"
	"math"
	"unsafe"
)

func Fn982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, v, d, h, az, i, q, aA, w, x, y int32
	var aB, aC, aD, z, A, B, aE, aF, C, aG, aH, aI, aJ, aK, aL, r int32
	var g, D, aM, aN, E, j, aO, k, s, aP, F, G, H, aQ, aR, aS int32
	var I, l, aT, n, t, aU, J, K, L, aV, aW, N, aX, aY, aZ, a0 int32
	var a1, a2, O, u, a3, P, f, a4, a5, Q, a6, a7, R, e, a8, a9 int32
	var S, ba, bb, bc, bd, be, bf int32
	var c, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, T, bw, bx, by, U, V, W, bz, X, Y, Z, aa, bA, bB, bC int64
	var bD, o, bE, bF, bG, bH, ab, bI, bJ, ac, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, ad, ae, b7, b8, af, b9, ag, ah, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, ai, aj int64
	var p, cv, cw, cx, cy, cz, cA, cB, cC, ak, cD, cE, cF, cG, cH, al int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, am int64
	var an, cX, cY, ao int64
	var cZ, c0, c1, c2, ap, aq, c3, c4, c5, c6, c7, c8, ar, c9, as, at float64
	var da, db, dc, dd float64
	au = m.G0
	b = au - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(av-(b+1152)) < 131073 {
		goto b
	}
	Fn8678(m, b+1152)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bj
	Fn971(m, b+1136, b, b+704, b+688)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if ay != 7 {
		goto g
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(cZ) == 0 {
		goto h
	}
g:
	v = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bk == 7 {
		goto i
	}
	h = v
j:
	if h == 0 {
		i = v
		goto k
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = az
k:
	if i == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[2])))
	if int32(uint32(q)>>16) != i {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	w = d + aA
	x = q & 65535
	y = x << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bl
	c1 = *(*float64)(unsafe.Add(a, uint32(w+y+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = c1
l:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	Fn10157(m, b+1088, b+656, 111736, 6066240)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bv
	Fn9900(m, b+1120, b+640, b+624)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = T
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bw
	if base.I32_wrap_i64(T) != 0 {
		goto d
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(c2) != 0 {
		goto d
	}
	z = 0
	A = Fn10106(m, z, 2)
	a = m.M
	B = d + A
	*(*int32)(unsafe.Add(a, uint32(B))) = z
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	Fn10157(m, b+912, b+608, 319032, 6066312)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ap = base.F64_convert_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ap
	U = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = V
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	bz = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bz
	Fn9212(m, b+912, b+592, b+576)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = ap
	C = 0
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = Fn10113(m, aG+8050, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aI == C {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	Fn10157(m, b+1024, b+560, 97256, 6066528)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Z
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bD
	Fn9870(m, b+912, b+544, b+528, b+512)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
n:
	aq = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aq
	r = 2
	Fn9120(m, b+912, r)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bJ
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	g = d + base.I32_trunc_sat_f64_u(c3)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aq
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(r)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if D != 0 {
		goto o
	}
	aM = Fn10115(m, 889368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aM)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bM
	Fn9394(m, b+912, b+448, 2603472, b+432)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
p:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bO
	E = 0
	c4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bP == 7 {
		goto q
	}
	j = E
r:
	if j == 0 {
		k = E
		goto s
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aO
s:
	if k == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[5])))
	if int32(uint32(s)>>16) != k {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	F = d + aP
	G = s & 65535
	H = G << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bQ
	c5 = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = c5
t:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	Fn10157(m, b+1072, b+400, 111736, 6066672)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	Fn9901(m, b+912, b+384, b+368, b+352)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
d:
	I = 0
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b3 == 7 {
		goto u
	}
	l = I
v:
	if l == 0 {
		n = I
		goto w
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = aT
w:
	if n == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[6])))
	if int32(uint32(t)>>16) != n {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	J = d + aU
	K = t & 65535
	L = K << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b4
	c7 = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = c7
x:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b8
	Fn9900(m, b+992, b+320, b+304)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(l1)
	N = d + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(N)+1120)))
	c8 = *(*float64)(unsafe.Add(a, uint32(N)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b9
	Fn10157(m, b+912, b+288, 487464, 6066816)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ag
	ar = float64(1)
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(c9) != 0 {
		goto y
	}
	as = float64(0)
z:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if aY != 0 {
		goto A
	}
	at = as
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = at
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ca&4294967167 != 67 {
		goto C
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cc
D:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	Fn1976(m, b+1008, l1, b+256)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if cj&4294967167 != 67 {
		goto E
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cl
F:
	co = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if cq&4294967167 != 67 {
		goto G
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cs
H:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aj
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 4672772685443366912
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4695887512235671552
	cx = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = 4695887649674625024
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 0
	O = b + 912
	Fn10143(m, O, 7, b+752)
	a = m.M
	cz = *(*int64)(unsafe.Add(a, uint32(b)+920))
	da = *(*float64)(unsafe.Add(a, uint32(b)+912))
	u = Fn10106(m, 0, 2)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cB
	Fn10157(m, O, b+208, 128032, 6066888)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	P = 3
	Fn9120(m, b+944, P)
	a = m.M
	dc = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = d + base.I32_trunc_sat_f64_u(dc)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cC)
	a4 = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(a4)
	a5 = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(a5)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = db
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if Q != 0 {
		goto I
	}
	a6 = Fn10115(m, 889496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(a6)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	cD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cF
	Fn9394(m, b+912, b+192, 2603544, b+176)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
J:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	Fn10112(m, u, 0, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+u))) = 1
	R = 4
	Fn9120(m, b+928, R)
	a = m.M
	dd = *(*float64)(unsafe.Add(a, uint32(b)+928))
	e = d + base.I32_trunc_sat_f64_u(dd)
	a8 = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cz)
	a9 = 1864
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(a9)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = da
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695887099918811136
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(u)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if S != 0 {
		goto K
	}
	ba = Fn10115(m, 889536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(ba)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	cI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cK
	Fn9394(m, b+912, b+144, 2603616, b+128)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
L:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	Fn9876(m, b+912, b+112, b+96, b+80, b+64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cU
	Fn10157(m, b+1104, b+48, 455248, 6066960)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	Fn10157(m, b+912, b+32, 111736, 6067032)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = an
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cY
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn9887(m, b+912, b+16, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
h:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	m.G0 = b + 3200
	return
a:
	return
i:
	h = base.I32_trunc_sat_f64_u(c0)
	goto j
c:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bn
	Fn9162(m, b+912, b+672, 455248, 6066168)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto l
m:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	Fn8733(m, b+912, b+496, b+480, b+464)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(D)
	goto p
q:
	j = base.I32_trunc_sat_f64_u(c4)
	goto r
e:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	Fn9162(m, b+912, b+416, 455248, 6066600)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto t
u:
	l = base.I32_trunc_sat_f64_u(c6)
	goto v
f:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	Fn9162(m, b+912, b+336, 592120, 6066744)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto x
y:
	as = ar
	goto z
A:
	at = ar
	goto B
C:
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce
	Fn9072(m, b+912, b+272)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto D
E:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cn
	Fn9072(m, b+912, b+240)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto F
G:
	ct = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cu
	Fn9072(m, b+912, b+224)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Q)
	goto J
K:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(S)
	goto L
}
func Fn1271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var ab, a, ac, ad, ae, af, d, h, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, n, aw, ax, i, g, ay, o, az int32
	var aA, aB, aC, aD, aE, j, e, aF, p, aG, aH, aI, aJ, aK, aL, aM int32
	var k, f, aN, q, aO, aP, aQ, aR int32
	var c, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, r, a5 int64
	var a6, l, a7, a8, a9, s, t, u, ba, bb, v, w, x, y, z, A int64
	var bc, bd, B, C, D, E, F, be, bf, bg, bh, bi, G, H, bj, bk int64
	var bl, bm, bn, I, bo, J, K, L, bp, bq, br, bs, bt, bu, N, O int64
	var P, bv, Q, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, R, S, T, bP, U, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var V, W, X, cb, Y, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, Z int64
	var aa, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF float64
	ab = m.G0
	a = ab - 3376
	m.G0 = a
	if 33030144 <= uint32(a+1328) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ac-(a+1328)) < 131073 {
		goto d
	}
	Fn8678(m, a+1328)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	c = 0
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
	aS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aT
	Fn10157(m, a+1312, a+704, 593144, 5080704)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aV
	af = Fn10129(m, a+688, 653768, 6)
	b = m.M
	if af == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 37
	aa = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = aa
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	h = d + l1
	aW = int64(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aW
	cr = *(*float64)(unsafe.Add(b, uint32(h)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = cr
	aX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aY
	Fn10157(m, a+1248, a+672, 183536, 5080776)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a0
	Fn10157(m, a+1232, a+656, 111736, 5080848)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a4
	Fn9900(m, a+1296, a+640, a+624)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if r == 0 {
		goto c
	}
	if r != 7 {
		goto e
	}
	cs = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	if base.I32_trunc_sat_f64_u(cs) == 0 {
		goto c
	}
e:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a6
	Fn10157(m, a+1280, a+608, 3152, 5080920)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = l
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = a7
	if l == 0 {
		goto b
	}
	if l != 7 {
		goto f
	}
	ct = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	if base.I32_trunc_sat_f64_u(ct) == 0 {
		goto b
	}
f:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a9
	Fn10157(m, a+960, a+592, 183536, 5080992)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = s
	Fn10157(m, a+1264, a+576, 368, 5081064)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if u == 0 {
		goto b
	}
	if u != 7 {
		goto g
	}
	cu = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	if base.I32_trunc_sat_f64_u(cu) == 0 {
		goto b
	}
g:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bb
	Fn10157(m, a+960, a+560, 183536, 5081136)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = v
	Fn10157(m, a+960, a+544, 368, 5081208)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = x
	Fn10157(m, a+960, a+528, 139696, 5081280)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = z
	ap = Fn10129(m, a+512, 469880, 5)
	b = m.M
	if ap == 0 {
		goto b
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bd
	Fn10157(m, a+960, a+496, 183536, 5081352)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = B
	Fn10157(m, a+960, a+480, 368, 5081424)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = D
	Fn10157(m, a+960, a+464, 3152, 5081496)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = F
	be = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = be
	if F&4294967167 != 67 {
		goto h
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bg
i:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = G
	H = 4681425292198150144
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = H
	bj = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bj
	cv = *(*float64)(unsafe.Add(b, uint32(a)+960))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = H
	Fn10143(m, a+960, 3, a+912)
	b = m.M
	bk = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bl
j:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 37
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = aa
	I = int64(*(*uint8)(unsafe.Add(b, uint32(h)+32)))
	cw = *(*float64)(unsafe.Add(b, uint32(h)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = I
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bo
	Fn10157(m, a+960, a+432, 593312, 5081568)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = J
	av = *(*int32)(unsafe.Add(b, uint32(h)))
	n = d + av
	cx = *(*float64)(unsafe.Add(b, uint32(n)+1096))
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = cx
	L = int64(*(*uint8)(unsafe.Add(b, uint32(n)+1104)))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = L
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bp
	Fn10157(m, a+1168, a+416, 465008, 5081640)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if bq&4294967167 != 67 {
		goto k
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bs
l:
	N = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = 4694024321062928384
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = 4694024870818742272
	i = 3
	Fn10143(m, a+960, i, a+864)
	b = m.M
	cy = *(*float64)(unsafe.Add(b, uint32(a)+960))
	bv = *(*int64)(unsafe.Add(b, uint32(a)+968))
	Fn9120(m, a+1136, i)
	b = m.M
	cz = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	g = d + base.I32_trunc_sat_f64_u(cz)
	ay = 50115
	*(*uint16)(unsafe.Add(b, uint32(g)+16)) = uint16(ay)
	*(*uint8)(unsafe.Add(b, uint32(g)+18)) = uint8(bv)
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = 4693859600477192192
	*(*int64)(unsafe.Add(b, uint32(g)+32)) = 4694023840026591232
	*(*float64)(unsafe.Add(b, uint32(g)+40)) = cy
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(i)
	o = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[9])))
	if o != 0 {
		goto m
	}
	az = Fn10115(m, 672720)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_convert_i32_u(az)
	Q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = Q
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = by
	Fn9394(m, a+960, a+384, 2428080, a+368)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
n:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bE
	Fn9870(m, a+1120, a+352, a+336, a+320)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bG
	Fn10157(m, a+1104, a+304, 593496, 5081712)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bI
	Fn10157(m, a+960, a+288, 128032, 5081784)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+968))
	cA = *(*float64)(unsafe.Add(b, uint32(a)+960))
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if bK&4294967167 != 67 {
		goto o
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bM
p:
	R = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = 4694026176488800256
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = 4694026657525137408
	j = 3
	Fn10143(m, a+960, j, a+800)
	b = m.M
	cB = *(*float64)(unsafe.Add(b, uint32(a)+960))
	bP = *(*int64)(unsafe.Add(b, uint32(a)+968))
	Fn9120(m, a+1072, j)
	b = m.M
	cC = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	e = d + base.I32_trunc_sat_f64_u(cC)
	*(*uint8)(unsafe.Add(b, uint32(e)+17)) = uint8(bJ)
	aF = 195
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(aF)
	*(*uint8)(unsafe.Add(b, uint32(e)+18)) = uint8(bP)
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(e)+32)) = cA
	*(*float64)(unsafe.Add(b, uint32(e)+40)) = cB
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(j)
	p = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[10])))
	if p != 0 {
		goto q
	}
	aG = Fn10115(m, 672840)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(aG)
	U = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = U
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bS
	Fn9394(m, a+960, a+256, 2428152, a+240)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
r:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bY
	Fn9870(m, a+1056, a+224, a+208, a+192)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b0
	Fn10157(m, a+1040, a+176, 593496, 5081856)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = b2
	Fn10157(m, a+1024, a+160, 3152, 5081928)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b4
	Fn10157(m, a+960, a+144, 128032, 5082000)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	cD = *(*float64)(unsafe.Add(b, uint32(a)+960))
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if b6&4294967167 != 67 {
		goto s
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b8
t:
	V = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = 4694027207280951296
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = 0
	k = 3
	Fn10143(m, a+960, k, a+736)
	b = m.M
	cE = *(*float64)(unsafe.Add(b, uint32(a)+960))
	cb = *(*int64)(unsafe.Add(b, uint32(a)+968))
	Fn9120(m, a+992, k)
	b = m.M
	cF = *(*float64)(unsafe.Add(b, uint32(a)+992))
	f = d + base.I32_trunc_sat_f64_u(cF)
	*(*uint8)(unsafe.Add(b, uint32(f)+17)) = uint8(b5)
	aN = 195
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(aN)
	*(*uint8)(unsafe.Add(b, uint32(f)+18)) = uint8(cb)
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(f)+32)) = cD
	*(*float64)(unsafe.Add(b, uint32(f)+40)) = cE
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(k)
	q = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[11])))
	if q != 0 {
		goto u
	}
	aO = Fn10115(m, 672904)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = base.F64_convert_i32_u(aO)
	Y = 72
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Y
	cc = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ce
	Fn9394(m, a+960, a+112, 2428224, a+96)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
v:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ck
	Fn9870(m, a+976, a+80, a+64, a+48)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a))) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cq
	Fn9870(m, a+960, a+32, a+16, a)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
c:
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(b, uint32(l0))) = Z
	m.G0 = a + 3376
	return
a:
	return
b:
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = 4694023633868161024
	goto j
h:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bi
	Fn9072(m, a+960, a+448)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto i
k:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bu
	Fn9072(m, a+960, a+400)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto l
m:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(o)
	goto n
o:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bO
	Fn9072(m, a+960, a+272)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto p
q:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(p)
	goto r
s:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ca
	Fn9072(m, a+960, a+128)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto t
u:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(q)
	goto v
}
func Fn1477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aL, b, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, x, c, h, aW int32
	var i, s, aX, y, z, A, aY, aZ, a0, a1, a2, a3, B, j, a4, k int32
	var t, a5, C, D, E, a6, a7, F, a8, a9, G, l, ba, n, u, bb int32
	var H, I, J, bc, bd, be, bf, bg, bh, K, e, o, bi, p, v, bj int32
	var L, N, O, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, f, P, q int32
	var bu, r, w, bv, Q, R, S, bw, bx, g, T, by, bz, bA, bB int32
	var d, bC, bD, bE, bF, bG, bH, bI, bJ, U, V, bK, bL, W, bM, bN int64
	var bO, bP, bQ, bR, X, Y, bS, bT, Z, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, aa, ab, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, ac, ad, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, ae, af, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, ag, ah, cA, cB, ai, cC, cD int64
	var aj, ak, cE, cF, al, cG, cH, am, an, cI, cJ, ao, cK, cL, ap, aq int64
	var cM, cN, ar, cO, cP, cQ, cR, cS, cT, as, at, cU, cV, cW, cX, au int64
	var cY, cZ, c0, av, aw, c1, c2, c3, c4, ax, ay, c5, c6, c7, c8, c9 int64
	var da, db, dc, dd, de int64
	var az, aA, df, dg, aB, aC, dh, di, dj, dk, dl, dm, aD, aE, aF, aG float64
	var aH, aI, aJ, aK, dn, do, dp float64
	aL = m.G0
	b = aL - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aM-(b+1248)) < 131073 {
		goto h
	}
	Fn8678(m, b+1248)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
h:
	d = 0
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
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bD
	Fn10157(m, b+1232, b+912, 97528, 3183072)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bF
	aP = Fn10129(m, b+896, 102208, 10)
	a = m.M
	if aP != 0 {
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	g = aQ
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(l1)
	T = g + l1
	au = int64(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	dp = *(*float64)(unsafe.Add(a, uint32(T)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cY
	Fn10157(m, b+1200, b+160, 376, 3184008)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	Fn8763(m, b+944, b+144)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = av
	aw = 4688547791083929600
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	Fn9218(m, b+3296, b+128, b+112, b+96)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = de
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
d:
	m.G0 = b + 3312
	return
a:
	return
q:
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bH
	Fn10157(m, b+1216, b+880, 368, 3183144)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bJ
	aS = Fn10129(m, b+864, 135424, 7)
	a = m.M
	if aS == 0 {
		goto r
	}
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = U
	V = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = V
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	Fn9906(m, b+1088, b+848, b+832)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(W+-1) {
		goto s
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto i
	}
j:
	K = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = *(*float64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cw == 7 {
		goto t
	}
	o = K
u:
	if o == 0 {
		p = K
		goto v
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(e+o)+6)))
	p = bi
v:
	if p == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+p<<2&28)+uint32(_consts[12])))
	if int32(uint32(v)>>16) != p {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e+o)+12))
	L = e + bj
	N = v & 65535
	O = N << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cx
	dm = *(*float64)(unsafe.Add(a, uint32(L+O+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = dm
w:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ag
	Fn10157(m, b+1184, b+784, 97528, 3183288)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cB
	Fn1472(m, b+3296, b+768)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if 1 < uint64(ai+-1) {
		goto x
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) != 1 {
		goto e
	}
	f = e
b:
	P = 0
	dn = *(*float64)(unsafe.Add(a, uint32(l2)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cQ == 7 {
		goto y
	}
	q = P
z:
	if q == 0 {
		r = P
		goto A
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(f+q)+6)))
	r = bu
A:
	if r == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+r<<2&28)+uint32(_consts[13])))
	if int32(uint32(w)>>16) != r {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f+q)+12))
	Q = f + bv
	R = w & 65535
	S = R << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cR
	do = *(*float64)(unsafe.Add(a, uint32(Q+S+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = do
m:
	as = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cX
	Fn9870(m, l0, b+576, b+560, b+544)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
r:
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	df = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO == 7 {
		goto B
	}
	h = x
C:
	if h == 0 {
		i = x
		goto D
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aW
D:
	if i == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[14])))
	if int32(uint32(s)>>16) != i {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	y = c + aX
	z = s & 65535
	A = z << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bP
	dg = *(*float64)(unsafe.Add(a, uint32(y+A+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = dg
E:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	Fn10157(m, b+1184, b+512, 97528, 3183504)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bT
	Fn1472(m, b+3296, b+496)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if 1 < uint64(Z+-1) {
		goto F
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		g = c
		goto c
	}
G:
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bX
	Fn10157(m, b+1168, b+464, 368, 3183576)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bZ
	a3 = Fn10129(m, b+448, 124272, 9)
	a = m.M
	if a3 == 0 {
		goto H
	}
	B = 0
	dh = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto I
	}
	j = B
J:
	if j == 0 {
		k = B
		goto K
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a4
K:
	if k == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[15])))
	if int32(uint32(t)>>16) != k {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	C = c + a5
	D = t & 65535
	E = D << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = b1
	di = *(*float64)(unsafe.Add(a, uint32(C+E+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = di
L:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b7
	Fn9870(m, l0, b+416, b+400, b+384)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
i:
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	f = aV
	goto b
s:
	if W == 0 {
		goto j
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bN
	aU = Fn10003(m, b+816)
	a = m.M
	if aU == 0 {
		goto j
	}
	goto i
B:
	h = base.I32_trunc_sat_f64_u(df)
	goto C
n:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bR
	Fn9162(m, b+3296, b+528, 245536, 3183432)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto E
F:
	if Z == 0 {
		g = c
		goto c
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bV
	a1 = Fn10003(m, b+480)
	a = m.M
	if a1 == 0 {
		g = c
		goto c
	}
	goto G
H:
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b9
	F = 368
	Fn10157(m, b+1152, b+F, F, 3183720)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cb
	a9 = Fn10129(m, b+352, 97528, 4)
	a = m.M
	if a9 == 0 {
		goto M
	}
	G = 0
	dj = *(*float64)(unsafe.Add(a, uint32(l2)))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cc == 7 {
		goto N
	}
	l = G
O:
	if l == 0 {
		n = G
		goto P
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = ba
P:
	if n == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[16])))
	if int32(uint32(u)>>16) != n {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	H = c + bb
	I = u & 65535
	J = I << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cd
	dk = *(*float64)(unsafe.Add(a, uint32(H+J+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = dk
Q:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cj
	Fn9870(m, l0, b+320, b+304, b+288)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto d
I:
	j = base.I32_trunc_sat_f64_u(dh)
	goto J
o:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b3
	Fn9162(m, b+3296, b+432, 278096, 3183648)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto L
M:
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cl
	Fn10157(m, b+1136, b+272, 368, 3183864)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cn
	bf = Fn10129(m, b+256, 249272, 6)
	a = m.M
	if bf == 0 {
		g = c
		goto c
	}
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cp
	Fn10155(m, b+1104, b+240, 277760, 3183936, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ae = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = af
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto d
N:
	l = base.I32_trunc_sat_f64_u(dj)
	goto O
p:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cf
	Fn9162(m, b+3296, b+336, 277736, 3183792)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto Q
t:
	o = base.I32_trunc_sat_f64_u(dl)
	goto u
k:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cz
	Fn9162(m, b+3296, b+800, 245536, 3183216)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto w
e:
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aj
	ak = 4634485491540951040
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ak
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aj
	Fn9906(m, b+1056, b+736, b+720)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(al+-1) {
		goto R
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) != 1 {
		goto f
	}
	f = e
	goto b
x:
	if ai == 0 {
		goto e
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cD
	bn = Fn10003(m, b+752)
	a = m.M
	if bn != 0 {
		f = e
		goto b
	}
	goto e
f:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = am
	an = 4634907704006017024
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = an
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	Fn9906(m, b+1024, b+688, b+672)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(ao+-1) {
		goto S
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) != 1 {
		goto g
	}
	f = e
	goto b
R:
	if al == 0 {
		goto f
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cH
	bp = Fn10003(m, b+704)
	a = m.M
	if bp != 0 {
		f = e
		goto b
	}
	goto f
g:
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ap
	aq = 4635470653959438336
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aq
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ap
	Fn9906(m, b+992, b+640, b+624)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(ar+-1) {
		goto T
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		f = e
		goto b
	}
	g = e
	goto c
S:
	if ao == 0 {
		goto g
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cL
	br = Fn10003(m, b+656)
	a = m.M
	if br != 0 {
		f = e
		goto b
	}
	goto g
T:
	if ar == 0 {
		g = e
		goto c
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cP
	bt = Fn10003(m, b+608)
	a = m.M
	if bt == 0 {
		g = e
		goto c
	}
	f = e
	goto b
y:
	q = base.I32_trunc_sat_f64_u(dn)
	goto z
l:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cT
	Fn9162(m, b+3296, b+592, 277328, 3183360)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, b, F, G, aI, aJ, aK, H, I, aL, aM, J, t, u, j, K int32
	var aN, aO, L, aP, N, aQ, O, P, Q, aR, aS, aT, k, n, aU, e int32
	var R, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, i, a5, a6, a7, o int32
	var a8, a9, ba, v, S, f, bb, bc, T, bd, be, bf, bg, p, U, bh int32
	var bi, w, V, g, bj, bk, W, bl, bm, bn, q, r, X, bo, bp, bq int32
	var x, s, br, bs, bt, y, Y, h, bu, bv, Z, bw, bx, by, bz, bA int32
	var bB, bC, aa, ab, z, ac, ad, bD, A, bE, bF, bG int32
	var c, d, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ae, af, ag, ah, bQ int64
	var bR, bS, bT, bU, bV, ai, bW, bX, bY, bZ, b0, b1, b2, b3, b4, aj int64
	var b5, b6, ak, b7, b8, al, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, am, ck, cl, B, cm, cn, an, co, cp, cq, cr, cs, ao, ct, cu int64
	var cv, cw, cx, cy, cz, cA, ap, cB, aq, cC, cD, ar, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, as, at, au, av, C int64
	var D, aw, ax, cT, cU, cV, cW, ay int64
	var l, cX, az, aA, cY, cZ, c0, c1, c2, aB, aC, c3, aD, c4, c5, E float64
	var aE, c6, c7, c8, c9, aF, aG, da float64
	_, _, _, _, _ = aK, aM, aN, a0, bF
	aH = m.G0
	b = aH - 3200
	m.G0 = b
	F = -1
	c = 0
	G = 0
n:
	if F == 1 {
		Q = G
		goto e
	}
	if 33030144 <= uint32(b+1120) {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aI-(b+1120)) < 131073 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	Fn8678(m, b+1120)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	d = 0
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
	aK = 0
	H = *(*int32)(unsafe.Add(a, _consts[17]))
	I = H + 1
	*(*int32)(unsafe.Add(a, _consts[17])) = I
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	aL = *(*int32)(unsafe.Add(a, _consts[18]))
	if H < aL {
		N = I
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	aM = 0
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	if J <= t {
		K = t
		goto o
	}
	u = t
p:
	if u != 0 {
		goto q
	}
	j = 8
r:
	if j < J {
		u = j
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = j
	K = j
o:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[19]))
	L = Fn8674(m, aO, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[19])) = L
	if L != 0 {
		goto s
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	m.G0 = b + 3200
	return
t:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = bG + -1
	goto b
a:
	bC = int32(m.ExcTag)
	cV = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bC == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
e:
	if Q != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	bH = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bI
	Fn10157(m, b+1104, b+160, 751616, 5574696)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	Fn10157(m, b+1072, b+144, 3152, 5574768)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if bL&4294967167 != 67 {
		goto x
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bN
y:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4694707530100637696
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	Fn10143(m, b+880, 3, b+832)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(b)+888))
	l = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	k = b + 816
	n = b + 112
	aU = m.G0
	e = aU - 48
	m.G0 = e
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if R == 6 {
		goto z
	}
	if R != 33 {
		goto A
	}
	bS = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bT
	Fn8721(m, e+32, e+16)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bV
	Fn8779(m, k, e)
	a = m.M
h:
	m.G0 = e + 48
	ai = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(ai+-1) {
		goto B
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) != 1 {
		goto c
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	Fn9120(m, b+1040, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	Fn10157(m, b+1024, b+80, 376, 5574840)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	Fn9306(m, b+800, b+64, b+48)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	as = ah + -1
	if 3 < uint64(as) {
		goto d
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	at = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(at) {
		goto E
	}
	au = at
F:
	C = c
	D = au
i:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = C
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn9895(m, b+776, b+32, b+16, b, 1, b+792)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto t
g:
	aQ = *(*int32)(unsafe.Add(a, _consts[19]))
	O = aQ + N*164 + -164
	P = b + 612
	if P == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	Q = 0
	goto e
s:
	aP = *(*int32)(unsafe.Add(a, _consts[17]))
	N = aP
	goto g
q:
	j = u << 1
	goto r
G:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = a1 + -1
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bZ
	Fn10157(m, b+1104, b+592, 710344, 5574912)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if a3 != 72 {
		goto H
	}
	a4 = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	a5 = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(cY))+12))
	if a5 == a4 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b1
	Fn10157(m, b+760, b+432, 111680, 5574984)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b2
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+760))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b4
	Fn10157(m, b+1024, b+416, 3152, 5575056)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	o = i + l1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aj
	c0 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	c1 = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = c1
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b6
	Fn10157(m, b+976, b+400, 721672, 5575128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(ak+-1) {
		goto J
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aC = float64(0)
	v = base.F64_gt(aB, aC) | base.F64_lt(aB, aC) ^ 1
j:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	S = 5
	Fn9120(m, b+960, S)
	a = m.M
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = i + base.I32_trunc_sat_f64_u(c3)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(a8)
	bb = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bb)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(b5)
	bc = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694467149371015168
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = c2
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = c0
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(v)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if T != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	bd = Fn10115(m, 752096)
	a = m.M
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = base.F64_convert_i32_u(bd)
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = al
	Fn9394(m, b+728, b+368, 2496768, b+352)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	Fn9870(m, b+1072, b+336, b+320, b+304)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	Fn9072(m, b+896, b+128)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = *(*float64)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(cX))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(int32(uint32(aX)>>4) & 1)
	goto h
A:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto h
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	Fn10017(m, 42, 243456)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if ai == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	bW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	aY = Fn10003(m, b+96)
	a = m.M
	if aY != 0 {
		goto C
	}
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cx
	Fn10157(m, b+960, b+576, 111680, 6301896)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cz
	Fn10157(m, b+648, b+560, 3152, 6301968)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	cA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+648))
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	s = x + l1
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(s)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ap
	c8 = *(*float64)(unsafe.Add(a, uint32(s)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = c8
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	c9 = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	cB = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cB
	Fn10157(m, b+928, b+544, 721672, 6302040)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(aq+-1) {
		goto M
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aG = float64(0)
	y = base.F64_gt(aF, aG) | base.F64_lt(aF, aG) ^ 1
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	Y = 5
	Fn9120(m, b+912, Y)
	a = m.M
	da = *(*float64)(unsafe.Add(a, uint32(b)+912))
	h = x + base.I32_trunc_sat_f64_u(da)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(br)
	bu = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(bu)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cA)
	bv = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bv)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4694467149371015168
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = c7
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = c9
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = base.F64_convert_i32_u(y)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	if Z != 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	bw = Fn10115(m, 907608)
	a = m.M
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+632)) = base.F64_convert_i32_u(bw)
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	cE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	Fn9394(m, b+616, b+512, 5575344, b+496)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	cH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cM
	Fn9870(m, b+1088, b+480, b+464, b+448)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cj
	Fn10157(m, b+1056, b+288, 3152, 5575200)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	p = i + l1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	aD = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = base.I64_extend_i32_u(U) & 255
	c4 = *(*float64)(unsafe.Add(a, uint32(p)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = c4
	am = int64(*(*uint8)(unsafe.Add(a, uint32(p)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cl
	Fn10157(m, b+712, b+272, 721672, 5575272)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+712))
	B = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3176)) = E
	if 1 < uint64(B+-1) {
		goto P
	}
	aE = float64(0)
	w = base.F64_gt(E, aE) | base.F64_lt(E, aE) ^ 1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	V = 5
	Fn9120(m, b+992, V)
	a = m.M
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	g = i + base.I32_trunc_sat_f64_u(c6)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(U)
	bj = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bj)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(ck)
	bk = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(bk)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694467149371015168
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = c5
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = aD
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = base.F64_convert_i32_u(w)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	if W != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	bl = Fn10115(m, 752152)
	a = m.M
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+696)) = base.F64_convert_i32_u(bl)
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	co = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	Fn9394(m, b+680, b+240, 2496840, b+224)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	q = Fn10049(m, bn, 72)
	a = m.M
	r = i + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	X = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cs
	Fn10109(m, q, X, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+664)) = base.F64_convert_i32_u(q)
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	Fn9301(m, b+1072, b+192, b+176)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
J:
	if base.B2i32(ak == 0) != 0 {
		v = 1
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b8
	ba = Fn10003(m, b+384)
	a = m.M
	v = base.B2i32(ba == 0)
	goto j
K:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(T)
	goto L
P:
	if base.B2i32(B == 0) != 0 {
		w = 1
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cn
	bi = Fn10003(m, b+256)
	a = m.M
	w = base.B2i32(bi == 0)
	goto l
Q:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(W)
	goto R
M:
	if base.B2i32(aq == 0) != 0 {
		y = 1
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	cC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cD
	bt = Fn10003(m, b+528)
	a = m.M
	y = base.B2i32(bt == 0)
	goto k
N:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(Z)
	goto O
d:
	C = c
	D = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto i
D:
	if base.F64_ge(l, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto d
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	av = Fn9997(m, l)
	a = m.M
	C = av
	D = av
	goto i
E:
	au = 9221120237041090560
	goto F
u:
	aa = int32(cV)
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	z = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = b + 612
	ad = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ad == 0 {
		goto m
	}
	if ac == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if bD == ac {
		goto T
	}
	A = 0
U:
	if A != 0 {
		cW = *(*int64)(unsafe.Add(a, uint32(b)+3192))
		F = A
		c = cW
		G = ab
		goto n
	}
	Fn66(m, z, ab)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	A = ad
	goto U
}
func Fn2379(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aJ, b, aK, aL, aM, q, w, g, x, f, aN, aO, y, r, z, c int32
	var A, aP, aQ, B, aR, s, aS, aT, aU, C, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, d, D, a4, a5, a6, E, F, h, a7, a8, a9, G, ba int32
	var bb, bc, bd, n, o, H, I, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, t, p, bo int32
	var e, J, bp, bq, br, bs, K, L, bt, bu, N, O, bv, bw, bx, by int64
	var i, bz, bA, bB, bC, j, P, Q, bD, bE, bF, bG, bH, R, bI, bJ int64
	var bK, S, T, bL, bM, U, V, W, X, bN, bO, Y, bP, bQ, Z, bR int64
	var bS, bT, bU, bV, bW, aa, bX, bY, bZ, ab, ac, b0, ad, b1, u, v int64
	var b2, b3, b4, b5, k, b6, b7, b8, b9, ae, af, ag, ah, ai, aj, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ak, ci, cj, ck, cl, cm, al, am, cn int64
	var an, co, cp, cq, cr, cs, ao, ap, ct, cu, aq, ar, cv, cw, cx, cy int64
	var cz, cA, cB, cC, as, at, au, av, aw, ax, ay, az, cD, cE, cF, cG int64
	var aA, cH, cI, cJ, cK, cL int64
	var aB, cM, cN, aC, aD, cO, aE, cP, cQ, aF, aG, aH, aI, l float64
	aJ = m.G0
	b = aJ - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aK-(b+1136)) < 131073 {
		goto l
	}
	Fn8678(m, b+1136)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
l:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	Fn9878(m, b+1008, b+752, b+736)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bs
	q = Fn10129(m, b+720, 127592, 1)
	a = m.M
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	x = Fn10106(m, w, 2)
	a = m.M
	f = g + x
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = K
	L = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = L
	aB = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 72
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = L
	Fn9888(m, b+1104, b+704, b+688)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = N
	O = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1112)))
	if O == 72 {
		goto r
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bw
	Fn9115(m, b+1088, b+672)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = by
	Fn10116(m, b+656)
	a = m.M
r:
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	y = base.I32_trunc_sat_f64_u(cM)
	r = g + y
	z = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	c = 0
b:
	if O != 72 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A <= c {
		goto c
	}
	if uint32(A) <= uint32(c) {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aP) <= uint32(c) {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+aQ+c<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = i
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ac
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b0
	if base.I32_wrap_i64(ac) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(y)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b1
	Fn9424(m, b+1056, b+432, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
u:
	d = c + 1
f:
	u = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	D = 0
	a4 = Fn10129(m, b+416, D, D)
	a = m.M
	if a4 != 0 {
		c = d
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b3
	a5 = Fn10129(m, b+400, 111648, 1)
	a = m.M
	if a5 != 0 {
		c = d
		goto b
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b5
	a6 = Fn10129(m, b+384, 437256, 2)
	a = m.M
	if a6 == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	aI = float64(-1)
	l = base.F64_add(base.F64_convert_i32_u(E), aI)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = l
	if base.F64_gt(l, aI) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto n
	}
	h = base.I32_trunc_sat_f64_u(l)
w:
	if 2147483646 < uint32(h) {
		goto o
	}
	if base.F64_ne(l, base.F64_convert_i32_u(h)) != 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(a7) <= uint32(h) {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(a8) <= uint32(h) {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+a9+h<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = k
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = am
	cn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cn
	if base.I32_wrap_i64(am) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aB
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	co = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = co
	Fn9424(m, b+1024, b+336, h)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
y:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cq
z:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cs
	bg = Fn10129(m, b+320, 437256, 2)
	a = m.M
	if bg != 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bh == 0 {
		goto A
	}
	ao = 4686542969069633536
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	Fn9303(m, b+960, b+304, b+288, 394662465)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cw
	Fn9881(m, b+960, b+272, b+256)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		cx = *(*int64)(unsafe.Add(a, uint32(b)+968))
		*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cx
		cy = *(*int64)(unsafe.Add(a, uint32(b)+960))
		*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cy
		c = d
		goto b
	}
a:
	return
d:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ab
	goto e
c:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if bF != 0 {
		goto B
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(cO) == 0 {
		goto C
	}
B:
	Fn10117(m)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bH
	Fn9116(m, b+960, b+608)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
C:
	if q != 0 {
		goto D
	}
	aE = float64(0)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aE
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = R
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = R
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aX == 0 {
		goto F
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	S = 4681420344395825152
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bM
	Fn9303(m, b+960, b+592, b+576, -2121884290)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = V
	W = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bO
	Fn9870(m, b+1072, b+560, b+544, b+528)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
G:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if bR != 1 {
		goto p
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if bS != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(cP, cQ)
H:
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(aa+-1) {
		goto I
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l0)))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) != 1 {
		goto i
	}
q:
	m.G0 = b + 3184
	return
s:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bA
	Fn9207(m, b+960, b+640)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bC
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	s = g + base.I32_trunc_sat_f64_u(cN)
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aS) < 3 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aT) <= 2 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+aU)+16))
	if j == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(j) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j
k:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(Q+-1) {
		goto K
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		d = c
		goto f
	}
	goto c
t:
	if i&4398046511104 != 0 {
		B = b + 960
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
j:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = P
	goto k
J:
	if j&4398046511104 != 0 {
		C = b + 928
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto k
K:
	if Q == 0 {
		d = c
		goto f
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bE
	aV = Fn10003(m, b+624)
	a = m.M
	if aV == 0 {
		d = c
		goto f
	}
	goto c
D:
	aE = float64(127592)
	goto E
F:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Y
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bQ
	Z = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	Fn9192(m, b+1072, b+512, b+496)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto G
p:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	Fn9558(m, l0, b+480, b+464)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto H
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if q != 0 {
		goto L
	}
	aH = float64(111648)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aH
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 195
	goto q
I:
	if aa == 0 {
		goto i
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	a2 = Fn10003(m, b+448)
	a = m.M
	if a2 != 0 {
		goto q
	}
	goto i
L:
	aH = float64(127592)
	goto M
m:
	if q != 0 {
		c = d
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bl == 0 {
		goto N
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = at
	au = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	Fn9303(m, b+960, b+224, b+208, -378767545)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ax
	ay = 4691255613345234944
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cE
	Fn9870(m, b+960, b+192, b+176, b+160)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cG
	c = d
	goto b
g:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = al
	goto h
v:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bb == 0 {
		goto O
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = af
	ag = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	Fn9303(m, b+960, b+112, b+96, -378767545)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	Fn9870(m, b+960, b+80, b+64, b+48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cf
	c = d
	goto b
n:
	if base.F64_gt(l, float64(0)) != 0 {
		goto P
	}
	F = 0
Q:
	h = F
	goto w
P:
	F = -1
	goto Q
o:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b9
	Fn9290(m, b+1040, b+368, b+352)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto z
x:
	if k&4398046511104 != 0 {
		G = b + 960
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
O:
	n = Fn10049(m, z, 72)
	a = m.M
	o = g + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	H = 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	cg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	Fn10109(m, n, I, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(n)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	Fn9301(m, b+960, b+H, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cm
	c = d
	goto b
A:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cA
	Fn8734(m, b+960, b+240)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cC
	c = d
	goto b
N:
	t = Fn10049(m, z, 72)
	a = m.M
	p = g + t
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = -536561673917432
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(t)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	Fn9301(m, b+960, b+144, b+128)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cL
	c = d
	goto b
}
func Fn2851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aI, a, aJ, aK, aL, h, aM, i, c, aN, j, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, e, aX, aY, aZ, a0, a1, a2, a3, a4, a5, f, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var d, k, bn, bo, bp, l, bq, br, bs, bt, bu, n, o, bv, bw, p int64
	var bx, by, q, r, bz, bA, bB, bC, s, t, bD, bE, g, bF, bG, bH int64
	var u, v, bI, bJ, bK, bL, w, bM, bN, x, bO, bP, bQ, y, z, bR int64
	var bS, A, bT, bU, B, C, bV, bW, D, E, bX, bY, F, bZ, b0, G int64
	var H, b1, b2, I, J, b3, b4, b5, b6, K, b7, b8, L, b9, ca, cb int64
	var N, O, cc, cd, P, ce, cf, Q, R, cg, ch, S, T, ci, cj, U int64
	var ck, cl, V, W, cm, cn, X, Y, co, cp, Z, cq, cr, aa, ab, cs int64
	var ct, ac, ad, cu, cv, ae, cw, cx, af, ag, cy, cz, ah, ai, cA, cB int64
	var aj, cC, cD, ak, al, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, cN, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az float64
	var aA, aB, aC, aD, aE, aF, aG, aH float64
	aI = m.G0
	a = aI - 3552
	m.G0 = a
	if 33030144 <= uint32(a+1504) {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aJ-(a+1504)) < 131073 {
		goto d
	}
	Fn8678(m, a+1504)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = d
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = d
	bn = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = k
	Fn9878(m, a+1472, a+928, a+912)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = 3
	Fn9120(m, a+1456, h)
	b = m.M
	aM = 0
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	cM = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	c = i + base.I32_trunc_sat_f64_u(cM)
	aN = 195
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(aN)
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 4688584212406599680
	cN = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	*(*float64)(unsafe.Add(b, uint32(c)+32)) = cN
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*uint8)(unsafe.Add(b, uint32(c)+17)) = uint8(bp)
	*(*uint8)(unsafe.Add(b, uint32(c)+18)) = uint8(aM)
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(h)
	j = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[27])))
	if j != 0 {
		goto w
	}
	aO = Fn10115(m, 315448)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(aO)
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = l
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bs
	Fn9394(m, a+1392, a+896, 2225688, a+880)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
x:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bu
	n = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = n
	o = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = o
	bv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	bw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bv
	Fn9878(m, a+1376, a+864, a+848)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	if 1 < uint64(p+-1) {
		goto y
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto e
	}
f:
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = y
	z = 4617315517961601024
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = z
	bR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = y
	Fn9878(m, a+1296, a+656, a+640)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if 1 < uint64(A+-1) {
		goto z
	}
	as = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto g
	}
h:
	D = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = D
	E = 4618441417868443648
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = E
	bX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = D
	Fn9878(m, a+1248, a+576, a+560)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(F+-1) {
		goto A
	}
	au = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto i
	}
j:
	N = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = N
	O = 4620693217682128896
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = O
	cc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = N
	Fn9878(m, a+1168, a+416, a+400)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if 1 < uint64(P+-1) {
		goto B
	}
	ay = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto k
	}
l:
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = S
	T = 4621256167635550208
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = T
	ci = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = S
	Fn9878(m, a+1120, a+336, a+320)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if 1 < uint64(U+-1) {
		goto C
	}
	aA = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto m
	}
n:
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = X
	Y = 4621819117588971520
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = Y
	co = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = X
	Fn9878(m, a+1072, a+256, a+240)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	if 1 < uint64(Z+-1) {
		goto D
	}
	aC = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto o
	}
p:
	ac = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ac
	ad = 4622382067542392832
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ad
	cu = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ac
	Fn9878(m, a+1024, a+176, a+160)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if 1 < uint64(ae+-1) {
		goto E
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto q
	}
r:
	ah = 1
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ah
	ai = 4622945017495814144
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ai
	cA = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ah
	Fn9878(m, a+976, a+96, a+80)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if 1 < uint64(aj+-1) {
		goto F
	}
	aG = *(*float64)(unsafe.Add(b, uint32(a)+976))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto s
	}
b:
	bm = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if bm == 0 {
		goto G
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cJ
	Fn10004(m, l0, a+16, a)
	b = m.M
H:
	m.G0 = a + 3552
	return
a:
	return
w:
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(j)
	goto x
e:
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = q
	r = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = r
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = q
	Fn9166(m, a+1392, a+816, 97528, a+800, 2225760, 1)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = bC
	s = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = s
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = t
	bD = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = t
	Fn9878(m, a+1392, a+784, a+768)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = g
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bF
	if 1 < uint64(g+-1) {
		goto I
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto c
	}
t:
	w = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	if 1 < uint64(w+-1) {
		goto J
	}
	aq = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	ar = float64(0)
	e = base.F64_gt(aq, ar) | base.F64_lt(aq, ar)
u:
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_s(e)
	x = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = x
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = x
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bQ
	Fn9166(m, a+1392, a+688, 315432, a+672, 2225832, 1)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
y:
	if p == 0 {
		goto f
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = by
	aR = Fn10003(m, a+832)
	b = m.M
	if aR == 0 {
		goto f
	}
	goto e
c:
	u = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = u
	v = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = v
	bI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	bJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bI
	Fn9878(m, a+1392, a+736, a+720)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bL
	goto t
I:
	if g == 0 {
		goto c
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bH
	aU = Fn10003(m, a+752)
	b = m.M
	if aU != 0 {
		goto t
	}
	goto c
J:
	if base.B2i32(w == 0) != 0 {
		e = 0
		goto u
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bN
	aW = Fn10003(m, a+704)
	b = m.M
	e = aW
	goto u
g:
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = B
	C = 4689163655034437632
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = C
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = B
	Fn9166(m, a+1392, a+608, 97528, a+592, 2225904, 1)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
z:
	if A == 0 {
		goto h
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bU
	aZ = Fn10003(m, a+624)
	b = m.M
	if aZ == 0 {
		goto h
	}
	goto g
i:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = G
	H = 4689163655034437632
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = H
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = G
	Fn9166(m, a+1392, a+528, 97528, a+512, 2225976, 1)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	I = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = I
	J = 4619567317775286272
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = J
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	b6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = b5
	Fn9878(m, a+1200, a+496, a+480)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if 1 < uint64(K+-1) {
		goto K
	}
	aw = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	ax = float64(0)
	f = base.F64_gt(aw, ax) | base.F64_lt(aw, ax)
v:
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_s(f)
	L = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = L
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = L
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cb
	Fn9166(m, a+1392, a+448, 315432, a+432, 2226048, 1)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
A:
	if F == 0 {
		goto j
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = b0
	a2 = Fn10003(m, a+544)
	b = m.M
	if a2 == 0 {
		goto j
	}
	goto i
K:
	if base.B2i32(K == 0) != 0 {
		f = 0
		goto v
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b8
	a5 = Fn10003(m, a+464)
	b = m.M
	f = a5
	goto v
k:
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = Q
	R = 4687627912168341504
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = R
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Q
	Fn9166(m, a+1392, a+368, 97528, a+352, 2226120, 1)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
B:
	if P == 0 {
		goto l
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cf
	a8 = Fn10003(m, a+384)
	b = m.M
	if a8 == 0 {
		goto l
	}
	goto k
m:
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = V
	W = 4641803840935428096
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = W
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = V
	Fn9166(m, a+1392, a+288, 97528, a+272, 2226192, 1)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
C:
	if U == 0 {
		goto n
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cl
	bb = Fn10003(m, a+304)
	b = m.M
	if bb == 0 {
		goto n
	}
	goto m
o:
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aa
	ab = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ab
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aa
	Fn9166(m, a+1392, a+208, 97528, a+192, 2226264, 1)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
D:
	if Z == 0 {
		goto p
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cr
	be = Fn10003(m, a+224)
	b = m.M
	if be == 0 {
		goto p
	}
	goto o
q:
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = af
	ag = 4689163929912344576
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ag
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = af
	Fn9166(m, a+1392, a+128, 97528, a+112, 2226336, 1)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
E:
	if ae == 0 {
		goto r
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cx
	bh = Fn10003(m, a+144)
	b = m.M
	if bh == 0 {
		goto r
	}
	goto q
s:
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ak
	al = 4689164204790251520
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = al
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ak
	Fn9166(m, a+1392, a+48, 97528, a+32, 2226408, 1)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
F:
	if aj == 0 {
		goto b
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cD
	bk = Fn10003(m, a+64)
	b = m.M
	if bk == 0 {
		goto b
	}
	goto s
G:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cL
	goto H
}
func Fn3283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, h, e, d, i, j, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, k, l, P, Q, R, S int32
	var c, n, o, p, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, q, aj, ak, al, am, f, an, g, ao, ap, aq, ar int64
	var as, at, au, av, r, s, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, t, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, u, v, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, w, x, a9, ba float64
	y = m.G0
	b = y - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+560)) < 131073 {
		goto d
	}
	Fn8678(m, b+560)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = h + e
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a6
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(o)
	a7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = a7
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(i)
	j = h + i
	p = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	a8 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a8
	if p != 6 {
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Fn8974(m, b+512, b+368, b+352, b+336)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	q = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(q+-1) {
		goto k
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+512))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(k)
	l = h + k
	t = int64(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	ba = *(*float64)(unsafe.Add(a, uint32(l)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ba
	if t != 6 {
		goto l
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn8974(m, b+480, b+64, b+48, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
m:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto n
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2608
	return
a:
	return
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	Fn10157(m, b+496, b+448, 26152, 6251208)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	Fn9876(m, b+512, b+432, b+416, b+400, b+384)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
e:
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	Fn10157(m, b+544, b+304, 54560, 4436736)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if G != 6 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	an = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	if f == 0 {
		goto f
	}
	if f != 7 {
		goto o
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(a9) == 0 {
		goto f
	}
o:
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = Fn10113(m, H+4607, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(I)
	if base.I32_wrap_i64(f) != 32 {
		goto p
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn8768(m, b+480, b+224, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = at
q:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto r
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	Fn10004(m, l0, b+176, b+160)
	a = m.M
	goto c
k:
	if q == 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	E = Fn10003(m, b+320)
	a = m.M
	if E == 0 {
		goto b
	}
	goto e
f:
	Fn10017(m, 42, 97192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn10157(m, b+480, b+288, 54560, 6251352)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	Fn9870(m, b+480, b+272, b+256, b+240)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aB
	goto q
r:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto c
l:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	Fn10157(m, b+480, b+144, 26152, 6251424)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = v
	aS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	Fn9876(m, b+480, b+128, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aZ
	goto m
n:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto c
}
func Fn3820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a3, b, a4, a5, S, c, e, a6, f, C, a7, T, U, V, a8, W int32
	var g, a9, h, D, ba, X, Y, Z, bb, bc, bd, be, aa, bf, bg, bh int32
	var ab, ac, i, bi, j, E, bj, ad, ae, af, bk, ag, k, bl, l, F int32
	var bm, ah, ai, aj, bn, ak, n, bo, o, G, bp, al, am, an, bq, br int32
	var bs, bt, ao, bu, bv, bw, bx, H, ap, p, by, q, I, bz, aq, ar int32
	var as, bA, bB, bC, bD, at, r, bE, s, J, bF, au, av, aw, bG, bH int32
	var bI, ax, t, bJ, u, K, bK, ay, az, aA, bL, bM int32
	var d, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, aB, aC, bX, aD, bY int64
	var bZ, aE, b0, b1, b2, b3, b4, v, b5, b6, b7, b8, aF, aG, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, aH, aI, cj, aJ, ck, cl, aK, cm int64
	var cn, co, cp, cq, aL, w, aM, cr, cs, ct, cu, cv, L, x, cw, cx int64
	var cy, cz, aN, cA, aO, cB, cC, aP, cD, aQ, cE, cF, aR, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, N, O, aS, aT, cO, cP, cQ, cR, cS, cT, aU int64
	var aV, y, aW, cU, cV, cW, cX, cY, aX int64
	var cZ, c0, c1, c2, c3, P, c4, aY, z, Q, c5, c6, c7, c8, c9, da float64
	var db, R, dc, aZ, a0, a1, A, B, dd, de, df, dg, dh, di, dj, a2 float64
	a3 = m.G0
	b = a3 - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a4-(b+832)) < 131073 {
		goto g
	}
	Fn8678(m, b+832)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
g:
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
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	S = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bN == 7 {
		goto t
	}
	e = S
u:
	if e == 0 {
		f = S
		goto v
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a6
v:
	if f == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[28])))
	if int32(uint32(C)>>16) != f {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	T = c + a7
	U = C & 65535
	V = U << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bO
	c0 = *(*float64)(unsafe.Add(a, uint32(T+V+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = c0
w:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bS
	W = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bT == 7 {
		goto x
	}
	g = W
y:
	if g == 0 {
		h = W
		goto z
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a9
z:
	if h == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[29])))
	if int32(uint32(D)>>16) != h {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	X = c + ba
	Y = D & 65535
	Z = Y << 3
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bU
	c2 = *(*float64)(unsafe.Add(a, uint32(X+Z+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = c2
A:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	Fn10157(m, b+784, b+512, 125312, 3037632)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if bX != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_add(c3, float64(1))
C:
	be = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if be != 195 {
		goto c
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if b0 != 1 {
		goto c
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_ge(P, float64(0)) == 0 {
		goto c
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aa = c + base.I32_trunc_sat_f64_u(c4)
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if base.F64_lt(P, base.F64_convert_i32_s(bf)) == 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aa+base.I32_trunc_sat_f64_u(P))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	aY = base.F64_convert_i32_u(bg)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aY
	Q = aY
D:
	if base.F64_eq(Q, float64(61)) != 0 {
		goto j
	}
	H = 1
	L = 1
	A = Q
k:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if x != 1 {
		goto E
	}
	if base.F64_eq(B, float64(61)) != 0 {
		goto l
	}
b:
	ax = 0
	di = *(*float64)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cQ == 7 {
		goto F
	}
	t = ax
G:
	if t == 0 {
		u = ax
		goto H
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bJ
H:
	if u == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[30])))
	if int32(uint32(K)>>16) != u {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ay = c + bK
	az = K & 65535
	aA = az << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cR
	dj = *(*float64)(unsafe.Add(a, uint32(ay+aA+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dj
I:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aU
	if x != 1 {
		goto J
	}
	if base.F64_ne(B, float64(61)) != 0 {
		goto d
	}
K:
	a2 = float64(29)
L:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = a2
	aW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	cU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cW
	Fn9876(m, b+688, b+416, b+400, b+384, b+368)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
n:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	m.G0 = b + 2880
	return
a:
	return
t:
	e = base.I32_trunc_sat_f64_u(cZ)
	goto u
h:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	Fn9162(m, b+688, b+544, 45304, 3037488)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto w
x:
	g = base.I32_trunc_sat_f64_u(c1)
	goto y
i:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bW
	Fn9162(m, b+688, b+528, 245536, 3037560)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto A
B:
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aD
	bY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bZ
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aD
	Fn9558(m, b+768, b+496, b+480)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto C
j:
	ac = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b5 == 7 {
		goto M
	}
	i = ac
N:
	if i == 0 {
		j = ac
		goto O
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bi
O:
	if j == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[31])))
	if int32(uint32(E)>>16) != j {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ad = c + bj
	ae = E & 65535
	af = ae << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b6
	c6 = *(*float64)(unsafe.Add(a, uint32(ad+af+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = c6
P:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aF
	ag = 0
	c7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b9 == 7 {
		goto Q
	}
	k = ag
R:
	if k == 0 {
		l = ag
		goto S
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bl
S:
	if l == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[32])))
	if int32(uint32(F)>>16) != l {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ah = c + bm
	ai = F & 65535
	aj = ai << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ca
	c8 = *(*float64)(unsafe.Add(a, uint32(ah+aj+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = c8
T:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ce
	ak = 0
	c9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cf == 7 {
		goto U
	}
	n = ak
V:
	if n == 0 {
		o = ak
		goto W
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bo
W:
	if o == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[33])))
	if int32(uint32(G)>>16) != o {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	al = c + bp
	am = G & 65535
	an = am << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cg
	da = *(*float64)(unsafe.Add(a, uint32(al+an+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = da
X:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	Fn10157(m, b+736, b+128, 125312, 3037920)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if cj != 1 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	db = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_add(db, float64(2))
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if bt != 195 {
		goto e
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if cm != 1 {
		goto e
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_ge(R, float64(0)) == 0 {
		goto e
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ao = c + base.I32_trunc_sat_f64_u(dc)
	bu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if base.F64_lt(R, base.F64_convert_i32_s(bu)) == 0 {
		goto e
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(R))+4)))
	a0 = base.F64_convert_i32_u(bv)
aa:
	if base.F64_ne(a0, float64(61)) != 0 {
		goto f
	}
ab:
	a1 = float64(3)
ac:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = a1
	aM = 4631670741773844480
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = w
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	cv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ct
	Fn9876(m, b+688, b+48, b+32, b+16, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto n
ad:
	ab = 0
	if base.I32_wrap_i64(v) != 1 {
		H = ab
		L = v
		A = z
		goto k
	}
	if base.I32_trunc_sat_f64_u(z) != 61 {
		H = ab
		L = v
		A = z
		goto k
	}
	goto j
c:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b4
	Fn9869(m, b+752, b+464, b+448)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+752))
	v = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if v != 1 {
		goto ad
	}
	Q = z
	goto D
M:
	i = base.I32_trunc_sat_f64_u(c5)
	goto N
o:
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b8
	Fn9162(m, b+688, b+176, 265416, 3037704)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto P
Q:
	k = base.I32_trunc_sat_f64_u(c7)
	goto R
p:
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	Fn9162(m, b+688, b+160, 45304, 3037776)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto T
U:
	n = base.I32_trunc_sat_f64_u(c9)
	goto V
q:
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ci
	Fn9162(m, b+688, b+144, 245536, 3037848)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto X
Y:
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aJ
	ck = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cl
	aK = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	Fn9558(m, b+720, b+112, b+96)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto Z
f:
	a1 = float64(2)
	goto ac
ae:
	if base.I32_wrap_i64(aL) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aZ) == 61 {
		goto ab
	}
	goto f
e:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	Fn9869(m, b+688, b+80, b+64)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if aL != 1 {
		goto ae
	}
	a0 = aZ
	goto aa
l:
	if H == 0 {
		goto af
	}
	if base.F64_ne(A, float64(62)) != 0 {
		goto b
	}
ag:
	ap = 0
	dd = *(*float64)(unsafe.Add(a, uint32(l1)))
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cw == 7 {
		goto ah
	}
	p = ap
ai:
	if p == 0 {
		q = ap
		goto aj
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = by
aj:
	if q == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[34])))
	if int32(uint32(I)>>16) != q {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aq = c + bz
	ar = I & 65535
	as = ar << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cx
	de = *(*float64)(unsafe.Add(a, uint32(aq+as+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = de
ak:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aN
	cA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cA
	if base.I32_wrap_i64(aN) == 0 {
		goto al
	}
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aO
	cB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cC
	aP = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	Fn9303(m, b+720, b+336, b+320, 1558171334)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if cD != 1 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	df = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_add(df, float64(2))
an:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cJ
	Fn9166(m, b+800, b+272, 125312, b+256, 3038064, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	at = 0
	dg = *(*float64)(unsafe.Add(a, uint32(l1)))
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cK == 7 {
		goto ao
	}
	r = at
ap:
	if r == 0 {
		s = at
		goto aq
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bE
aq:
	if s == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[35])))
	if int32(uint32(J)>>16) != s {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	au = c + bF
	av = J & 65535
	aw = av << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cL
	dh = *(*float64)(unsafe.Add(a, uint32(au+aw+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dh
ar:
	N = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	aS = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	Fn9870(m, b+688, b+224, b+208, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto n
E:
	if base.I32_wrap_i64(x) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(B) != 61 {
		goto b
	}
	goto l
af:
	if base.I32_wrap_i64(L) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(A) != 62 {
		goto b
	}
	goto ag
ah:
	p = base.I32_trunc_sat_f64_u(dd)
	goto ai
r:
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cz
	Fn9162(m, b+688, b+352, 245536, 3037992)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto ak
al:
	Fn10017(m, 42, 96824)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	cE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cF
	aR = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	Fn9558(m, b+608, b+304, b+288)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto an
ao:
	r = base.I32_trunc_sat_f64_u(dg)
	goto ap
s:
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cN
	Fn9162(m, b+688, b+240, 264992, 3038136)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ar
F:
	t = base.I32_trunc_sat_f64_u(di)
	goto G
m:
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cT
	Fn9162(m, b+688, b+432, 265416, 3038208)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto I
d:
	a2 = float64(35)
	goto L
J:
	if base.I32_wrap_i64(x) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(B) == 61 {
		goto K
	}
	goto d
	goto d
}
func Fn5187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, b, ar, as, at, e, c, au, g, d, f, av, aw, ax, ay, o int32
	var h, az, p, aA, aB, aC, aD, aE, q, aF, aG, aH, aI, aJ, r, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, s, ba, bb, bc, bd, t, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var i, u, br, bs, bt, v, w, bu, bv, bw, bx, x, by, j, bz, bA int64
	var y, k, bB, z, A, l, bC, B, bD, bE, n, bF, bG, bH, C, bI int64
	var bJ, D, E, bK, F, G, bL, bM, bN, bO, H, I, J, bP, bQ, bR int64
	var K, L, N, bS, bT, bU, O, P, Q, bV, bW, bX, R, S, T, bY int64
	var bZ, b0, U, V, W, b1, b2, b3, X, Y, Z, b4, b5, b6, aa, ab int64
	var ac, b7, b8, b9, ad, ae, af, ca, cb, cc, ag, ah, ai, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, aj, ak, cm, cn, co, cp, cq, cr, cs, ct int64
	var al, am, cu, cv, cw, cx, cy, cz, cA, cB, an, ao, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, ap int64
	var cK, cL, cM, cN, cO, cP, cQ, cR float64
	_ = at
	aq = m.G0
	b = aq - 3504
	m.G0 = b
	if 33030144 <= uint32(b+1456) {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ar-(b+1456)) < 131073 {
		goto b
	}
	Fn8678(m, b+1456)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i
	at = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	c = Fn10114(m, l1, 9)
	a = m.M
	au = Fn10113(m, e+4002, c)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + g
	f = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_convert_i32_u(au)
	Fn10056(m, c)
	a = m.M
	av = Fn10113(m, e+4004, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(av)
	Fn10056(m, c)
	a = m.M
	aw = Fn10113(m, e+4006, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(aw)
	Fn10056(m, c)
	a = m.M
	ax = Fn10113(m, e+4008, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = base.F64_convert_i32_u(ax)
	Fn10056(m, c)
	a = m.M
	ay = Fn10113(m, e+4010, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = base.F64_convert_i32_u(ay)
	Fn10056(m, c)
	a = m.M
	o = 2
	Fn9120(m, b+1424, o)
	a = m.M
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	h = g + base.I32_trunc_sat_f64_u(cK)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(az)
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	if p != 0 {
		goto d
	}
	aA = Fn10115(m, 479912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(aA)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = u
	br = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bt
	Fn9394(m, b+1440, b+928, 2293296, b+912)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = v
	w = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = w
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bx
	Fn9304(m, b+1440, b+896, b+880, b+864)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = x
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = by
	if base.I32_wrap_i64(x) == 0 {
		goto f
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = j
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j
	Fn9166(m, b+1344, b+848, 6328, b+832, 4322760, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	q = g + aE
	y = int64(*(*uint8)(unsafe.Add(a, uint32(q)+2944)))
	cL = *(*float64)(unsafe.Add(a, uint32(q)+2936))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = y
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bB
	Fn9881(m, b+1344, b+816, b+800)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	z = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = cM
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto g
	}
	Fn10056(m, c)
	a = m.M
g:
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	cN = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cN
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bC
	Fn9881(m, b+1408, b+784, b+768)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if B == 0 {
		goto c
	}
	if B != 7 {
		goto h
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.I32_trunc_sat_f64_u(cO) == 0 {
		goto c
	}
h:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bE
	Fn10157(m, b+1344, b+752, 216848, 4322832)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = n
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bF
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = cP
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto i
	}
	Fn10056(m, c)
	a = m.M
i:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bH
	Fn10157(m, b+1344, b+736, 184392, 4322904)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	C = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = cQ
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto j
	}
	Fn10056(m, c)
	a = m.M
j:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bJ
	Fn10157(m, b+1344, b+720, 217552, 4322976)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	D = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = cR
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto k
	}
	Fn10056(m, c)
	a = m.M
k:
	r = e + 4012
	aK = Fn10113(m, r, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(aK)
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = E
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bK
	Fn10157(m, b+1440, b+704, 376, 4325352)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = F
	G = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bO
	Fn9136(m, b+1344, b+688, b+672, b+656, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn10113(m, e+4015, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aN)
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = H
	I = 4691991049185263616
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = I
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bR
	Fn9216(m, b+1344, b+640, b+624, b+608)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn10113(m, e+4016, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(aP)
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = K
	L = 4691991049185263616
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = L
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bU
	Fn9431(m, b+1344, b+592, b+576, b+560)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn10113(m, e+4017, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(aR)
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = O
	P = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = P
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bX
	Fn9430(m, b+1344, b+544, b+528, b+512)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn10113(m, e+4018, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aT)
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = R
	S = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = S
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b0
	Fn9430(m, b+1344, b+496, b+480, b+464)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn10113(m, e+4019, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aV)
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = U
	V = 4686342583075471360
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = V
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	Fn9430(m, b+1344, b+448, b+432, b+416)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn10113(m, e+4020, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(aX)
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = X
	Y = 4691997371377123328
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Y
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b6
	Fn9430(m, b+1344, b+400, b+384, b+368)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn10113(m, e+4021, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aZ)
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aa
	ab = 4691225926531284992
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ab
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b9
	Fn9430(m, b+1344, b+352, b+336, b+320)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn10113(m, e+4022, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(a1)
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ad
	ae = 4691998608327704576
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ae
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cc
	Fn9430(m, b+1344, b+304, b+288, b+272)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn10113(m, e+4026, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(a3)
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ag
	ah = 4691557016970199040
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ah
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cf
	Fn9430(m, b+1344, b+256, b+240, b+224)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+1400))
	if a5 == 6 {
		goto l
	}
	a6 = Fn10113(m, r, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(a6)
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 == 0 {
		goto m
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cj
	Fn9166(m, b+1344, b+208, 6328, b+192, 4330104, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cl
	aj = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	Fn9303(m, b+1344, b+176, b+160, 132808088)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cp
	s = 0
	ba = Fn10113(m, e+4028, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bb == s {
		goto n
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ct
	Fn9166(m, b+1344, b+144, 480824, b+128, 4330176, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	al = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cv
	Fn9303(m, b+1344, b+112, b+96, 132808088)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cx
	t = 0
	be = Fn10113(m, e+4029, t)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(be)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bf == t {
		goto o
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	Fn9166(m, b+1344, b+80, 481072, b+64, 4330248, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	an = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	Fn9303(m, b+1344, b+48, b+32, 132808088)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cF
	bi = Fn10113(m, e+4030, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bj == 0 {
		goto p
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cJ
	Fn9166(m, b+1344, b+16, 477824, b, 4330536, 1)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		ap = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
		*(*int64)(unsafe.Add(a, uint32(l0))) = ap
		m.G0 = b + 3504
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(p)
	goto e
p:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ah, b, ai, aj, h, f, ak, al, am, an, ao, ap, aq, q, ar, r int32
	var i, as, at, au, s, j, av, aw, ax, ay, az, t, k, aA, aB, aC int32
	var aD, aE, aF, aG, aH, u, aI, v, aJ, aK, aL, l, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, w, n, aU, aV, aW, aX, aY int32
	var c, x, y, z, aZ, a0, A, B, a1, a2, d, a3, a4, a5, a6, C int64
	var a7, a8, D, E, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, F, G int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, H, I, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, e, cd, ce, cf, cg, J int64
	var ch, ci, o, cj, ck, cl, cm, cn, K, L, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, N, O int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var P, Q, cY, cZ int64
	var g, p, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae float64
	var af, ag float64
	_, _, _ = ak, al, ap
	ah = m.G0
	b = ah - 3296
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ai-(b+1248)) < 131073 {
		goto l
	}
	Fn8678(m, b+1248)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
l:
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
	g = *(*float64)(unsafe.Add(a, uint32(l6)))
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if x != 1 {
		goto r
	}
	if base.F64_eq(g, float64(10)) != 0 {
		goto m
	}
	if base.F64_eq(g, float64(112)) != 0 {
		goto n
	}
	if base.F64_eq(g, float64(222)) != 0 {
		goto o
	}
	if base.F64_ne(g, float64(17)) != 0 {
		goto h
	}
s:
	cG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cH
	Fn10157(m, b+1232, b+560, 129200, 3984864)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	af = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	O = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if O != 1 {
		goto t
	}
	if N != 1 {
		goto a
	}
	if base.F64_eq(ag, af) != 0 {
		goto d
	}
a:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto u
	}
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cZ
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 3296
	return
b:
	return
e:
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	Fn10157(m, b+1200, b+96, 131160, 3984144)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	Fn5376(m, b+1184, l1, b+80, b+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aS == 0 {
		goto v
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cD
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto c
w:
	if base.I32_trunc_sat_f64_u(U) != base.I32_trunc_sat_f64_u(T) {
		goto a
	}
	goto e
i:
	o = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = o
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cj
	if 1 < uint64(o+-1) {
		goto x
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto p
	}
j:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aP == 0 {
		goto y
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cr
	Fn10004(m, l0, b+592, b+576)
	a = m.M
	goto c
k:
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b8
	Fn10157(m, b+1216, b+768, 97528, 3985368)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ca
	v = Fn10129(m, b+752, 98904, 14)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_s(v)
	if v == 0 {
		goto z
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cc
	Fn10157(m, b+1184, b+736, 129200, 3985440)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cg
	Fn5378(m, b+1200, b+720, l1, b+704, b+688, b+672)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
z:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(J+-1) {
		goto A
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ab = float64(0)
	l = base.F64_gt(aa, ab) | base.F64_lt(aa, ab) ^ 1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(l)
	goto i
B:
	if C != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 4607182418800017408
	goto k
D:
	bR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bS
	Fn10157(m, b+1232, b+976, 111656, 3984936)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bW
	aF = Fn10154(m, b+960, b+944)
	a = m.M
	if aF == 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bY
	Fn5373(m, b+1216, b+928)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto E
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b2
	Fn10004(m, l0, b+912, b+896)
	a = m.M
	goto c
o:
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bA
	Fn10157(m, b+1232, b+432, 150880, 3984792)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	I = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if I != 1 {
		goto F
	}
	if H != 1 {
		goto a
	}
	if base.F64_eq(Y, X) != 0 {
		goto f
	}
	goto a
n:
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	Fn10157(m, b+1232, b+304, 129200, 3984216)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	V = *(*float64)(unsafe.Add(a, uint32(l4)))
	W = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	G = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if G != 1 {
		goto G
	}
	if F != 1 {
		goto a
	}
	if base.F64_eq(W, V) != 0 {
		goto g
	}
	goto a
m:
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	Fn10157(m, b+1232, b+176, 127160, 3983496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	T = *(*float64)(unsafe.Add(a, uint32(l4)))
	U = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	E = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if E != 1 {
		goto H
	}
	if D != 1 {
		goto a
	}
	if base.F64_eq(U, T) != 0 {
		goto e
	}
	goto a
h:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y
	z = 4637300241308057600
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = z
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = y
	am = Fn10154(m, b+1008, b+992)
	a = m.M
	if am != 0 {
		goto D
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = A
	B = 4631107791820423168
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = B
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = A
	an = Fn10154(m, b+880, b+864)
	a = m.M
	if an == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = Fn10113(m, ao+3346, l1)
	a = m.M
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a6
	Fn5378(m, b+1120, b+848, l1, b+832, b+816, b+800)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(C+-1) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	p = float64(0)
	R = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	q = base.F64_gt(R, p) | base.F64_lt(R, p)
	if q != 0 {
		goto I
	}
	S = float64(1)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = S
	if q == 0 {
		goto k
	}
	goto i
r:
	h = base.I32_trunc_sat_f64_u(g)
	f = base.I32_wrap_i64(x)
	ak = base.B2i32(f != 1)
	if f != 1 {
		goto K
	}
	if h == 10 {
		goto m
	}
K:
	if f != 1 {
		goto L
	}
	if h == 112 {
		goto n
	}
L:
	al = base.B2i32(f != 1)
	if f != 1 {
		goto M
	}
	if h == 222 {
		goto o
	}
M:
	if f != 1 {
		goto h
	}
	if h == 17 {
		goto s
	}
	goto h
I:
	S = p
	goto J
H:
	r = base.I32_wrap_i64(D)
	i = base.I32_wrap_i64(E)
	if i&-129 != 67 {
		goto N
	}
	if r&-129 == 67 {
		goto O
	}
N:
	if i != r {
		goto a
	}
	if i != 4 {
		goto w
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	as = Fn10146(m, b+160, b+144)
	a = m.M
	if as == 0 {
		goto e
	}
	goto a
O:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	at = Fn10130(m, b+128, b+112)
	a = m.M
	if at == 0 {
		goto a
	}
	goto e
g:
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	Fn5372(m, b+1216, b, b+224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto P
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bw
	Fn10004(m, l0, b+208, b+192)
	a = m.M
	goto c
G:
	s = base.I32_wrap_i64(F)
	j = base.I32_wrap_i64(G)
	if j&-129 != 67 {
		goto Q
	}
	if s&-129 == 67 {
		goto R
	}
Q:
	if j != s {
		goto a
	}
	if j != 4 {
		goto S
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bm
	av = Fn10146(m, b+288, b+272)
	a = m.M
	if av == 0 {
		goto g
	}
	goto a
R:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	aw = Fn10130(m, b+256, b+240)
	a = m.M
	if aw == 0 {
		goto a
	}
	goto g
S:
	if base.I32_trunc_sat_f64_u(W) == base.I32_trunc_sat_f64_u(V) {
		goto g
	}
	goto a
P:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto c
f:
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bK
	Fn5373(m, b+1216, b+352)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto T
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bO
	Fn10004(m, l0, b+336, b+320)
	a = m.M
	goto c
F:
	t = base.I32_wrap_i64(H)
	k = base.I32_wrap_i64(I)
	if k&-129 != 67 {
		goto U
	}
	if t&-129 == 67 {
		goto V
	}
U:
	if k != t {
		goto a
	}
	if k != 4 {
		goto W
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	aA = Fn10146(m, b+416, b+400)
	a = m.M
	if aA == 0 {
		goto f
	}
	goto a
V:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bI
	aB = Fn10130(m, b+384, b+368)
	a = m.M
	if aB == 0 {
		goto a
	}
	goto f
W:
	if base.I32_trunc_sat_f64_u(Y) == base.I32_trunc_sat_f64_u(X) {
		goto f
	}
	goto a
T:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto c
E:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
	goto c
C:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b6
	u = Fn10003(m, b+784)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	if u != 0 {
		goto X
	}
	Z = float64(1)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = Z
	if u != 0 {
		goto i
	}
	goto k
X:
	Z = float64(0)
	goto Y
A:
	if base.B2i32(J == 0) != 0 {
		l = 1
		goto q
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ci
	aL = Fn10003(m, b+656)
	a = m.M
	l = base.B2i32(aL == 0)
	goto q
p:
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cn
	Fn10157(m, b+1040, b+624, 97528, 3985512)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	aO = Fn10129(m, b+608, 102344, 23)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	if aO != 0 {
		goto Z
	}
	ae = float64(1)
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ae
	goto j
x:
	if o == 0 {
		goto j
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cl
	aM = Fn10003(m, b+640)
	a = m.M
	if aM == 0 {
		goto j
	}
	goto p
Z:
	ae = float64(0)
	goto aa
y:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	goto c
v:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
	goto c
d:
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cR
	Fn5373(m, b+1216, b+480)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX == 0 {
		goto ab
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cV
	Fn10004(m, l0, b+464, b+448)
	a = m.M
	goto c
t:
	w = base.I32_wrap_i64(N)
	n = base.I32_wrap_i64(O)
	if n&-129 != 67 {
		goto ac
	}
	if w&-129 == 67 {
		goto ad
	}
ac:
	if n != w {
		goto a
	}
	if n != 4 {
		goto ae
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cL
	aU = Fn10146(m, b+544, b+528)
	a = m.M
	if aU == 0 {
		goto d
	}
	goto a
ad:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cP
	aV = Fn10130(m, b+512, b+496)
	a = m.M
	if aV == 0 {
		goto a
	}
	goto d
ae:
	if base.I32_trunc_sat_f64_u(ag) == base.I32_trunc_sat_f64_u(af) {
		goto d
	}
	goto a
ab:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
	goto c
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn5464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, aV, aW, N, c, e, aX, f, v, aY, O, P, Q, aZ, a0 int32
	var a1, R, g, a2, h, w, a3, S, T, U, a4, a5, V, i, a6, j int32
	var x, a7, W, X, Y, a8, a9, Z, k, ba, l, y, bb, aa, ab, ac int32
	var bc, bd, be, ad, z, bf, bg, ae, n, bh, o, A, bi, af, ag, ah int32
	var bj, ai, bk, bl, bm, bn, bo, B, aj, p, bp, q, C, bq, ak, al int32
	var am, br, bs, bt, bu, bv, r, s, an, bw, bx, by, ao, t, bz, u int32
	var D, bA, ap, aq, ar, bB, bC, bD, bE, bF, bG, bH, bI int32
	var d, bJ, bK, bL, bM, E, bN, bO, bP, bQ, bR, as, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, F, b6, b7, b8, b9, ca int64
	var cb, cc, cd, at, ce, cf, cg, ch, G, au, av, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, H, aw, cu, cv, cw, cx, ax, ay, az int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, aA, cH, aB, aC, I, J, cI int64
	var cJ, cK, cL, cM, cN, aD, cO, cP, cQ, aE, aF, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, aG, aH, aI, aJ, c1, c2, K, aK, aL, c3, c4 int64
	var aM, c5, c6, c7, c8, c9, da, db, dc, aN int64
	var dd, de, aO, aP, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, L float64
	var aQ, aR, aS, dq, dr, ds, dt, du, dv, dw, dx, aT float64
	aU = m.G0
	b = aU - 2896
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aV-(b+832)) < 131073 {
		goto e
	}
	Fn8678(m, b+832)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	N = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dd = *(*float64)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bJ == 7 {
		goto q
	}
	e = N
r:
	if e == 0 {
		f = N
		goto s
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aX
s:
	if f == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[37])))
	if int32(uint32(v)>>16) != f {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	O = c + aY
	P = v & 65535
	Q = P << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bK
	de = *(*float64)(unsafe.Add(a, uint32(O+Q+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = de
t:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = E
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bN
	if 1 < uint64(E+-1) {
		goto u
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto g
	}
d:
	V = 0
	di = *(*float64)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b2 == 7 {
		goto v
	}
	i = V
w:
	if i == 0 {
		j = V
		goto x
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a6
x:
	if j == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[38])))
	if int32(uint32(x)>>16) != j {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	W = c + a7
	X = x & 65535
	Y = X << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = b3
	dj = *(*float64)(unsafe.Add(a, uint32(W+Y+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = dj
y:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b6
	if F == 0 {
		goto i
	}
	if F != 7 {
		goto z
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(dk) == 0 {
		goto i
	}
z:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b8
	Fn10157(m, b+2880, b+512, 262416, 2989896)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b9
	dl = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dl
	Z = 0
	dm = *(*float64)(unsafe.Add(a, uint32(l1)))
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ca == 7 {
		goto A
	}
	k = Z
B:
	if k == 0 {
		l = Z
		goto C
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ba
C:
	if l == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[39])))
	if int32(uint32(y)>>16) != l {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aa = c + bb
	ab = y & 65535
	ac = ab << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cb
	dn = *(*float64)(unsafe.Add(a, uint32(aa+ac+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = dn
D:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = at
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ce
	if base.I32_wrap_i64(at) != 72 {
		goto E
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bd = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(do))))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	dp = *(*float64)(unsafe.Add(a, uint32(b)+752))
	av = cf
	aR = base.F64_convert_i32_u(bd)
	aS = dp
F:
	if av != 1 {
		goto b
	}
	if base.F64_ne(aR, aS) != 0 {
		goto b
	}
c:
	aj = 0
	dt = *(*float64)(unsafe.Add(a, uint32(l1)))
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cD == 7 {
		goto G
	}
	p = aj
H:
	if p == 0 {
		q = aj
		goto I
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bp
I:
	if q == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[40])))
	if int32(uint32(C)>>16) != q {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ak = c + bq
	al = C & 65535
	am = al << 3
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cE
	du = *(*float64)(unsafe.Add(a, uint32(ak+am+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = du
J:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aA
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cH
	if base.I32_wrap_i64(aA) != 72 {
		goto K
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bs = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dv))+12))
	if bs == 0 {
		goto L
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	Fn10157(m, b+2880, b+224, 111680, 2990256)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = J
	cI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
	Fn9870(m, b+800, b+208, b+192, b+176)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
l:
	ao = 0
	dw = *(*float64)(unsafe.Add(a, uint32(l1)))
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cX == 7 {
		goto M
	}
	t = ao
N:
	if t == 0 {
		u = ao
		goto O
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bz
O:
	if u == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[41])))
	if int32(uint32(D)>>16) != u {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ap = c + bA
	aq = D & 65535
	ar = aq << 3
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cY
	dx = *(*float64)(unsafe.Add(a, uint32(ap+ar+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = dx
P:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn10157(m, b+2880, b+96, 262416, 2990400)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn9067(m, b+2880, b+80)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c2
	K = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = K
	aT = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aT
	if base.I32_wrap_i64(K) != 4 {
		goto Q
	}
	aK = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	Fn9085(m, b+2880, b+64)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c4
R:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	Fn9558(m, b+720, b+48, b+32)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
S:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if bG == 0 {
		goto T
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	Fn9166(m, b+2880, b+16, 262416, b, 2990472, 1)
	a = m.M
	bH = m.ExcPending
	if bH == 0 {
		aN = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
		*(*int64)(unsafe.Add(a, uint32(l0))) = aN
		m.G0 = b + 2896
		return
	}
a:
	return
q:
	e = base.I32_trunc_sat_f64_u(dd)
	goto r
f:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bM
	Fn9162(m, b+2880, b+624, 222304, 2989536)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto t
n:
	cB = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cC
	goto c
U:
	Fn10017(m, 42, 96824)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ds = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ds))
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ax
	ay = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ay
	az = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	cy = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	cA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	Fn9083(m, b+2880, b+384, b+368, b+352)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	B = b + 752
	goto n
i:
	Fn10017(m, 42, 96968)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn10017(m, 42, 96824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	Fn10157(m, b+2880, b+592, 128032, 2989608)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = as
	df = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = df
	R = 0
	dg = *(*float64)(unsafe.Add(a, uint32(l1)))
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bS == 7 {
		goto X
	}
	g = R
Y:
	if g == 0 {
		h = R
		goto Z
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a2
Z:
	if h == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[42])))
	if int32(uint32(w)>>16) != h {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	S = c + a3
	T = w & 65535
	U = T << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bT
	dh = *(*float64)(unsafe.Add(a, uint32(S+U+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = dh
aa:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bX
	if base.I32_wrap_i64(as) == 0 {
		goto W
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b1
	Fn9166(m, b+768, b+560, 222304, b+544, 2989752, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto d
u:
	if E == 0 {
		goto d
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	a0 = Fn10003(m, b+608)
	a = m.M
	if a0 == 0 {
		goto d
	}
	goto g
X:
	g = base.I32_trunc_sat_f64_u(dg)
	goto Y
o:
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bV
	Fn9162(m, b+2880, b+576, 222304, 2989680)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto aa
v:
	i = base.I32_trunc_sat_f64_u(di)
	goto w
h:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b5
	Fn9162(m, b+2880, b+528, 245536, 2989824)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto y
A:
	k = base.I32_trunc_sat_f64_u(dm)
	goto B
j:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	Fn9162(m, b+2880, b+496, 134080, 2989968)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto D
b:
	ae = 0
	dq = *(*float64)(unsafe.Add(a, uint32(l1)))
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cq == 7 {
		goto ab
	}
	n = ae
ac:
	if n == 0 {
		o = ae
		goto ad
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bh
ad:
	if o == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[43])))
	if int32(uint32(A)>>16) != o {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	af = c + bi
	ag = A & 65535
	ah = ag << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cr
	dr = *(*float64)(unsafe.Add(a, uint32(af+ah+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = dr
ae:
	H = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = H
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = H
	ai = base.I32_wrap_i64(H)
	if ai == 72 {
		goto V
	}
	if ai == 0 {
		goto U
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cx
	Fn9166(m, b+736, b+336, 352, b+320, 2990112, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	B = b + 736
	goto n
af:
	ad = base.I32_wrap_i64(au)
	z = base.I32_wrap_i64(G)
	if z&-129 != 67 {
		goto ag
	}
	if ad&-129 == 67 {
		goto ah
	}
ag:
	if z != ad {
		goto b
	}
	if z != 4 {
		goto ai
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cl
	bf = Fn10146(m, b+464, b+448)
	a = m.M
	if bf != 0 {
		goto b
	}
	goto c
E:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	Fn9872(m, b+2880, b+480)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	G = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = L
	au = *(*int64)(unsafe.Add(a, uint32(b)+760))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if G != 1 {
		goto af
	}
	av = au
	aR = L
	aS = aQ
	goto F
ah:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cp
	bg = Fn10130(m, b+432, b+416)
	a = m.M
	if bg != 0 {
		goto c
	}
	goto b
ai:
	if base.I32_trunc_sat_f64_u(L) != base.I32_trunc_sat_f64_u(aQ) {
		goto b
	}
	goto c
ab:
	n = base.I32_trunc_sat_f64_u(dq)
	goto ac
p:
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ct
	Fn9162(m, b+2880, b+400, 134080, 2990040)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto ae
G:
	p = base.I32_trunc_sat_f64_u(dt)
	goto H
k:
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cG
	Fn9162(m, b+2880, b+304, 134080, 2990184)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto J
K:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	Fn10157(m, b+704, b+288, 111680, 6198576)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cW
	Fn9870(m, b+2880, b+272, b+256, b+240)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto l
L:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	r = Fn10049(m, bv, 72)
	a = m.M
	s = c + r
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r + 16
	an = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cN
	Fn10109(m, r, an, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(r)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	cO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cQ
	Fn9301(m, b+800, b+144, b+128)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto l
M:
	t = base.I32_trunc_sat_f64_u(dw)
	goto N
m:
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	Fn9162(m, b+2880, b+112, 245536, 2990328)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4607182418800017408
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aM
	if K != aM {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_add(aT, float64(1))
	goto S
T:
	Fn10017(m, 42, 96824)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ap, b, aq, ar, f, c, as, at, au, w, k, av, l, s, aw, x int32
	var y, z, ax, ay, A, B, az, aA, C, i, aB, D, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, E, g, aN, F, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ int32
	var d, G, H, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, I int64
	var J, n, t, j, K, L, bc, bd, N, be, O, P, bf, bg, bh, Q int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, o, br, bs, bt, R, S, bu int64
	var T, U, bv, bw, bx, by, bz, bA, V, bB, bC, W, bD, X, Y, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, Z, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, aa, ab, ac, ad, ae, bX, p, bY, bZ, b0, af, q, ag int64
	var b1, b2, b3, b4, h, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, ah, ai, aj, r, cj, ck, cl, cm, ak, al, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw int64
	var cx, e, cy, cz, cA, cB, u, v, am, cC, cD, cE, cF, cG, an, ao float64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ float64
	_ = aV
	ap = m.G0
	b = ap - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aq-(b+1344)) < 131073 {
		goto e
	}
	Fn8678(m, b+1344)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	cx = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = cx
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	cy = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a1
	Fn9876(m, b+1264, b+928, b+912, b+896, b+880)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a7
	Fn9900(m, b+1328, b+864, b+848)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if au != 0 {
		goto b
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(cz) != 0 {
		goto b
	}
	w = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l3)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a8 == 7 {
		goto k
	}
	k = w
l:
	if k == 0 {
		l = w
		goto m
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(f+k)+6)))
	l = av
m:
	if l == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+l<<2&28)+uint32(_consts[46])))
	if int32(uint32(s)>>16) != l {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+k)+12))
	x = f + aw
	y = s & 65535
	z = y << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a9
	cB = *(*float64)(unsafe.Add(a, uint32(x+z+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cB
n:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	Fn10157(m, b+1296, b+816, 865520, 5906184)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if n == 0 {
		goto g
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	A = base.I32_trunc_sat_f64_u(u)
	if n != 7 {
		goto o
	}
	if A == 0 {
		goto g
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = u
	j = n
	B = A
	am = u
p:
	if j != 7 {
		goto h
	}
	if B != 0 {
		goto h
	}
q:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az == 0 {
		goto r
	}
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 3392
	return
a:
	return
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 0 {
		goto s
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cu
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto c
k:
	k = base.I32_trunc_sat_f64_u(cA)
	goto l
f:
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bb
	Fn9162(m, b+1088, b+832, 482320, 5906112)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto n
h:
	if base.I32_wrap_i64(j) == 6 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = e
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1120)))
	cC = *(*float64)(unsafe.Add(a, uint32(c)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	be = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = be
	Fn10157(m, b+1088, b+800, 710904, 5906256)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = O
	bf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bg
	C = 2
	Fn9120(m, b+1216, C)
	a = m.M
	cD = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	i = f + base.I32_trunc_sat_f64_u(cD)
	aB = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695719286956621824
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = cE
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(bh)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	if D != 0 {
		goto u
	}
	aC = Fn10115(m, 869912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aC)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bk
	Fn9394(m, b+1088, b+784, 2582520, b+768)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
v:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bq
	Fn9870(m, b+1088, b+752, b+736, b+720)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
t:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	br = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bt
	Fn9870(m, b+1200, b+704, b+688, b+672)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if R == 0 {
		goto i
	}
	if R != 7 {
		goto w
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.I32_trunc_sat_f64_u(cF) == 0 {
		goto i
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	cG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = S
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bu
	Fn10157(m, b+1280, b+656, 710216, 5906328)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	Fn9870(m, b+1184, b+640, b+624, b+608)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	Fn10157(m, b+1312, b+592, 710232, 5906400)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(V+-1) {
		goto x
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto d
	}
j:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bW
	Fn10157(m, b+1088, b+432, 433376, 5906616)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ab
	ac = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ad
	cL = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aa
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	cM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bX
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b0
	Fn9876(m, b+1248, b+416, b+400, b+384, b+368)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = e
	af = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	cN = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = af
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = q
	cO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b2
	Fn9876(m, b+1136, b+352, b+336, b+320, b+304)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = Fn10113(m, aU+7576, l1)
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cg
	Fn6734(m, b+1088, b+288, l1, b+272, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ci
y:
	ah = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ai
	cP = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = cP
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = e
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aj
	cQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = cQ
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	Fn9876(m, b+1088, b+160, b+144, b+128, b+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	Fn9901(m, b+1088, b+96, b+80, b+64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = e
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = t
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = v
	if t == 0 {
		goto q
	}
	j = t
	B = base.I32_trunc_sat_f64_u(v)
	am = v
	goto p
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
u:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(D)
	goto v
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = 0
	goto y
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = e
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1120)))
	cH = *(*float64)(unsafe.Add(a, uint32(c)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	Fn10157(m, b+1088, b+560, 710904, 5906472)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = X
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bF
	Fn10157(m, b+1232, b+544, 268376, 5906544)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bH
	Fn9896(m, b+1088, b+528)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bJ
	cI = *(*float64)(unsafe.Add(a, uint32(l5)))
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	E = 3
	Fn9120(m, b+1168, E)
	a = m.M
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	g = f + base.I32_trunc_sat_f64_u(cJ)
	aN = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4695719974151389184
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bK)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = cI
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	if F != 0 {
		goto z
	}
	aO = Fn10115(m, 870064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(aO)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	Fn9394(m, b+1088, b+512, 2582592, b+496)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
A:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	Fn9870(m, b+1088, b+480, b+464, b+448)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto j
x:
	if V == 0 {
		goto d
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	aJ = Fn10003(m, b+576)
	a = m.M
	if aJ != 0 {
		goto j
	}
	goto d
z:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(F)
	goto A
s:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	goto c
}
func Fn7729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a3, b, a4, a5, S, c, h, a6, i, A, a7, T, U, V, a8, W int32
	var a9, ba, X, j, bb, k, B, bc, Y, Z, aa, bd, be, ab, l, bf int32
	var n, C, bg, ac, ad, ae, bh, bi, af, o, bj, p, D, bk, ag, ah int32
	var ai, bl, aj, bm, ak, q, bn, r, E, bo, al, am, an, bp, bq, br int32
	var bs, F, ao, s, bt, t, G, bu, ap, aq, ar, bv, bw, bx, H, e int32
	var as, u, by, v, I, bz, at, au, av, bA, aw, bB, bC, bD, ax, w int32
	var bE, x, J, bF, ay, az, aA, bG, aB, bH, aC, y, bI, z, K, bJ int32
	var aD, aE, aF, bK, aG, bL int32
	var d, bM, bN, bO, bP, bQ, bR, bS, L, bT, bU, bV, bW, bX, aH, bY int64
	var bZ, b0, b1, b2, b3, aI, aJ, aK, aL, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, aM, aN, ce, cf, cg, ch, ci, cj, ck, cl, cm, N, aO int64
	var aP, cn, co, cp, cq, cr, cs, ct, O, cu, cv, cw, f, cx, aQ, cy int64
	var cz, cA, cB, cC, cD, aR, aS, cE, cF, aT, cG, cH, cI, cJ, cK, aU int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, P, aV, c6, aW, c7, c8, c9, da, db, dc, dd int64
	var de, df, dg, dh, Q, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, aX, aY, dr, ds, dt, du, dv, dw, dx, dy, dz, g, aZ, a0 float64
	var dA, dB, a1, R, a2, dC, dD, dE, dF, dG, dH float64
	a3 = m.G0
	b = a3 - 2992
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a4-(b+928)) < 131073 {
		goto d
	}
	Fn8678(m, b+928)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
d:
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
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bN
	S = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO == 7 {
		goto t
	}
	h = S
u:
	if h == 0 {
		i = S
		goto v
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a6
v:
	if i == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[57])))
	if int32(uint32(A)>>16) != i {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	T = c + a7
	U = A & 65535
	V = U << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	W = T + V + A&65528 + 8
	L = bP
w:
	dq = *(*float64)(unsafe.Add(a, uint32(W)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	bT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bX
	Fn9870(m, b+784, b+688, b+672, b+656)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(aH+-1) {
		goto x
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) != 1 {
		goto c
	}
y:
	ab = 0
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ca == 7 {
		goto z
	}
	l = ab
A:
	if l == 0 {
		n = ab
		goto B
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bf
B:
	if n == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[58])))
	if int32(uint32(C)>>16) != n {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ac = c + bg
	ad = C & 65535
	ae = ad << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cb
	du = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = du
C:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aM
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cf
	Fn9881(m, b+864, b+608, b+592)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ch
	af = 0
	dv = *(*float64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ci == 7 {
		goto D
	}
	o = af
E:
	if o == 0 {
		p = af
		goto F
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bj
F:
	if p == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[59])))
	if int32(uint32(D)>>16) != p {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ag = c + bk
	ah = D & 65535
	ai = ah << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	aj = ag + ai + D&65528 + 8
	N = cj
G:
	dw = *(*float64)(unsafe.Add(a, uint32(aj)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = N
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aO
	aP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	cn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = co
	Fn9870(m, b+848, b+560, b+544, b+528)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ak = 0
	dx = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cq == 7 {
		goto H
	}
	q = ak
I:
	if q == 0 {
		r = ak
		goto J
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bn
J:
	if r == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[60])))
	if int32(uint32(E)>>16) != r {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	al = c + bo
	am = E & 65535
	an = am << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cr
	dy = *(*float64)(unsafe.Add(a, uint32(al+an+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = dy
K:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cu
	if O == 0 {
		goto i
	}
	if O != 7 {
		goto L
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(dz) == 0 {
		goto i
	}
L:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cw
	Fn10157(m, b+2976, b+496, 97528, 3471144)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = g
	f = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	cx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cx
	Fn7715(m, b+2976, b+480)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(aQ+-1) {
		goto M
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto j
	}
k:
	if f != 1 {
		goto N
	}
	H = base.F64_eq(g, float64(12))
l:
	e = H ^ 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	R = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = R
	a2 = float64(0)
	if base.F64_gt(R, a2)|base.F64_lt(R, a2) != 1 {
		goto O
	}
	as = 0
	dC = *(*float64)(unsafe.Add(a, uint32(l2)))
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cG == 7 {
		goto P
	}
	u = as
Q:
	if u == 0 {
		v = as
		goto R
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = by
R:
	if v == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[61])))
	if int32(uint32(I)>>16) != v {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	at = c + bz
	au = I & 65535
	av = au << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	aw = at + av + I&65528 + 8
	aU = cH
S:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aU
	dD = *(*float64)(unsafe.Add(a, uint32(aw)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dD
	cL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cM
	Fn10157(m, b+816, b+384, 128032, 3471360)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cO
	Fn10157(m, b+800, b+368, 128016, 3471432)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c0
	Fn9924(m, b+2976, b+352, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
n:
	m.G0 = b + 2992
	return
a:
	return
t:
	h = base.I32_trunc_sat_f64_u(dp)
	goto u
e:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bR
	Fn9162(m, b+2976, b+704, 280704, 3470784)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	W = b + 2976
	L = bS
	goto w
c:
	X = 0
	dr = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto T
	}
	j = X
U:
	if j == 0 {
		k = X
		goto V
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bb
V:
	if k == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[62])))
	if int32(uint32(B)>>16) != k {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	Y = c + bc
	Z = B & 65535
	aa = Z << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = b1
	ds = *(*float64)(unsafe.Add(a, uint32(Y+aa+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ds
W:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aJ
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn9933(m, b+2976, b+64, b+48, b+32, b+16, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto n
x:
	if aH == 0 {
		goto c
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bZ
	ba = Fn10003(m, b+640)
	a = m.M
	if ba != 0 {
		goto y
	}
	goto c
T:
	j = base.I32_trunc_sat_f64_u(dr)
	goto U
o:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	Fn9162(m, b+2976, b+80, 280736, 3470856)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto W
z:
	l = base.I32_trunc_sat_f64_u(dt)
	goto A
f:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cd
	Fn9162(m, b+2976, b+624, 244960, 3470928)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto C
D:
	o = base.I32_trunc_sat_f64_u(dv)
	goto E
g:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cl
	Fn9162(m, b+2976, b+576, 278232, 3471000)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	aj = b + 2976
	N = cm
	goto G
H:
	q = base.I32_trunc_sat_f64_u(dx)
	goto I
h:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ct
	Fn9162(m, b+2976, b+512, 245536, 3471072)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto K
i:
	Fn10017(m, 42, 96968)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if f != 1 {
		goto X
	}
	if base.F64_eq(g, float64(99)) != 0 {
		goto p
	}
	e = 1
	goto b
M:
	if aQ == 0 {
		goto k
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cz
	bs = Fn10003(m, b+464)
	a = m.M
	if bs == 0 {
		goto k
	}
	goto j
p:
	ao = 0
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cA == 7 {
		goto Y
	}
	s = ao
Z:
	if s == 0 {
		t = ao
		goto aa
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bt
aa:
	if t == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[63])))
	if int32(uint32(G)>>16) != t {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ap = c + bu
	aq = G & 65535
	ar = aq << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cB
	dB = *(*float64)(unsafe.Add(a, uint32(ap+ar+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = dB
ab:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cF
	Fn9881(m, b+736, b+432, b+416)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if aT != 1 {
		goto ac
	}
	e = base.F64_eq(a1, float64(102))
	goto b
X:
	F = 1
	if base.I32_wrap_i64(f) != F {
		e = F
		goto b
	}
	if base.I32_trunc_sat_f64_u(g) != 99 {
		e = F
		goto b
	}
	goto p
Y:
	s = base.I32_trunc_sat_f64_u(dA)
	goto Z
q:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cD
	Fn9162(m, b+2976, b+448, 264792, 3471216)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto ab
ac:
	if base.I32_wrap_i64(aT) != 1 {
		e = 0
		goto b
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(a1) == 102)
	goto b
N:
	if base.I32_wrap_i64(f) != 1 {
		H = 0
		goto l
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(g) == 12)
	goto l
O:
	ax = 0
	dE = *(*float64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c1 == 7 {
		goto ad
	}
	w = ax
ae:
	if w == 0 {
		x = ax
		goto af
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bE
af:
	if x == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[64])))
	if int32(uint32(J)>>16) != x {
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	ay = c + bF
	az = J & 65535
	aA = az << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	aB = ay + aA + J&65528 + 8
	P = c2
ag:
	dF = *(*float64)(unsafe.Add(a, uint32(aB)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c6
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aW
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	Fn9933(m, b+2976, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aC = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dd == 7 {
		goto ah
	}
	y = aC
ai:
	if y == 0 {
		z = aC
		goto aj
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = bI
aj:
	if z == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[65])))
	if int32(uint32(K)>>16) != z {
		goto s
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aD = c + bJ
	aE = K & 65535
	aF = aE << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	aG = aD + aF + K&65528 + 8
	Q = de
ak:
	dH = *(*float64)(unsafe.Add(a, uint32(aG)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	di = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dj
	Fn9876(m, l0, b+144, b+128, b+112, b+96)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto n
P:
	u = base.I32_trunc_sat_f64_u(dC)
	goto Q
m:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cJ
	Fn9162(m, b+2976, b+400, 280736, 3471288)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	aw = b + 2976
	aU = cK
	goto S
ad:
	w = base.I32_trunc_sat_f64_u(dE)
	goto ae
r:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c4
	Fn9162(m, b+2976, b+256, 280736, 3471504)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	aB = b + 2976
	P = c5
	goto ag
ah:
	y = base.I32_trunc_sat_f64_u(dG)
	goto ai
s:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dg
	Fn9162(m, b+2976, b+160, 278256, 3471576)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	aG = b + 2976
	Q = dh
	goto ak
}
func Fn7928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aI, a, aJ, aK, aL, h, aM, i, c, aN, j, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, e, aX, aY, aZ, a0, a1, a2, a3, a4, a5, f, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var d, k, bn, bo, bp, l, bq, br, bs, bt, bu, n, o, bv, bw, p int64
	var bx, by, q, r, bz, bA, bB, bC, s, t, bD, bE, g, bF, bG, bH int64
	var u, v, bI, bJ, bK, bL, w, bM, bN, x, bO, bP, bQ, y, z, bR int64
	var bS, A, bT, bU, B, C, bV, bW, D, E, bX, bY, F, bZ, b0, G int64
	var H, b1, b2, I, J, b3, b4, b5, b6, K, b7, b8, L, b9, ca, cb int64
	var N, O, cc, cd, P, ce, cf, Q, R, cg, ch, S, T, ci, cj, U int64
	var ck, cl, V, W, cm, cn, X, Y, co, cp, Z, cq, cr, aa, ab, cs int64
	var ct, ac, ad, cu, cv, ae, cw, cx, af, ag, cy, cz, ah, ai, cA, cB int64
	var aj, cC, cD, ak, al, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, cN, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az float64
	var aA, aB, aC, aD, aE, aF, aG, aH float64
	aI = m.G0
	a = aI - 3552
	m.G0 = a
	if 33030144 <= uint32(a+1504) {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aJ-(a+1504)) < 131073 {
		goto d
	}
	Fn8678(m, a+1504)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = d
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = d
	bn = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = k
	Fn9878(m, a+1472, a+928, a+912)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = 3
	Fn9120(m, a+1456, h)
	b = m.M
	aM = 0
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	cM = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	c = i + base.I32_trunc_sat_f64_u(cM)
	aN = 195
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(aN)
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 4688584212406599680
	cN = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	*(*float64)(unsafe.Add(b, uint32(c)+32)) = cN
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*uint8)(unsafe.Add(b, uint32(c)+17)) = uint8(bp)
	*(*uint8)(unsafe.Add(b, uint32(c)+18)) = uint8(aM)
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(h)
	j = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[66])))
	if j != 0 {
		goto w
	}
	aO = Fn10115(m, 541736)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(aO)
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = l
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bs
	Fn9394(m, a+1392, a+896, 2331456, a+880)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
x:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bu
	n = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = n
	o = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = o
	bv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	bw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bv
	Fn9878(m, a+1376, a+864, a+848)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	if 1 < uint64(p+-1) {
		goto y
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto e
	}
f:
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = y
	z = 4617315517961601024
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = z
	bR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = y
	Fn9878(m, a+1296, a+656, a+640)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if 1 < uint64(A+-1) {
		goto z
	}
	as = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto g
	}
h:
	D = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = D
	E = 4618441417868443648
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = E
	bX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = D
	Fn9878(m, a+1248, a+576, a+560)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(F+-1) {
		goto A
	}
	au = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto i
	}
j:
	N = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = N
	O = 4620693217682128896
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = O
	cc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = N
	Fn9878(m, a+1168, a+416, a+400)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if 1 < uint64(P+-1) {
		goto B
	}
	ay = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto k
	}
l:
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = S
	T = 4621256167635550208
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = T
	ci = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = S
	Fn9878(m, a+1120, a+336, a+320)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if 1 < uint64(U+-1) {
		goto C
	}
	aA = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto m
	}
n:
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = X
	Y = 4621819117588971520
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = Y
	co = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = X
	Fn9878(m, a+1072, a+256, a+240)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	if 1 < uint64(Z+-1) {
		goto D
	}
	aC = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto o
	}
p:
	ac = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ac
	ad = 4622382067542392832
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ad
	cu = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ac
	Fn9878(m, a+1024, a+176, a+160)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if 1 < uint64(ae+-1) {
		goto E
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto q
	}
r:
	ah = 1
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ah
	ai = 4622945017495814144
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ai
	cA = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ah
	Fn9878(m, a+976, a+96, a+80)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if 1 < uint64(aj+-1) {
		goto F
	}
	aG = *(*float64)(unsafe.Add(b, uint32(a)+976))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto s
	}
b:
	bm = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if bm == 0 {
		goto G
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cJ
	Fn10004(m, l0, a+16, a)
	b = m.M
H:
	m.G0 = a + 3552
	return
a:
	return
w:
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(j)
	goto x
e:
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = q
	r = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = r
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = q
	Fn9166(m, a+1392, a+816, 97528, a+800, 2331528, 1)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = bC
	s = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = s
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = t
	bD = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = t
	Fn9878(m, a+1392, a+784, a+768)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = g
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bF
	if 1 < uint64(g+-1) {
		goto I
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto c
	}
t:
	w = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	if 1 < uint64(w+-1) {
		goto J
	}
	aq = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	ar = float64(0)
	e = base.F64_gt(aq, ar) | base.F64_lt(aq, ar)
u:
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_s(e)
	x = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = x
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = x
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bQ
	Fn9166(m, a+1392, a+688, 315432, a+672, 2331600, 1)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
y:
	if p == 0 {
		goto f
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = by
	aR = Fn10003(m, a+832)
	b = m.M
	if aR == 0 {
		goto f
	}
	goto e
c:
	u = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = u
	v = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = v
	bI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	bJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bI
	Fn9878(m, a+1392, a+736, a+720)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bL
	goto t
I:
	if g == 0 {
		goto c
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bH
	aU = Fn10003(m, a+752)
	b = m.M
	if aU != 0 {
		goto t
	}
	goto c
J:
	if base.B2i32(w == 0) != 0 {
		e = 0
		goto u
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bN
	aW = Fn10003(m, a+704)
	b = m.M
	e = aW
	goto u
g:
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = B
	C = 4689163655034437632
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = C
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = B
	Fn9166(m, a+1392, a+608, 97528, a+592, 2331672, 1)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
z:
	if A == 0 {
		goto h
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bU
	aZ = Fn10003(m, a+624)
	b = m.M
	if aZ == 0 {
		goto h
	}
	goto g
i:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = G
	H = 4689163655034437632
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = H
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = G
	Fn9166(m, a+1392, a+528, 97528, a+512, 2331744, 1)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	I = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = I
	J = 4619567317775286272
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = J
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	b6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = b5
	Fn9878(m, a+1200, a+496, a+480)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if 1 < uint64(K+-1) {
		goto K
	}
	aw = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	ax = float64(0)
	f = base.F64_gt(aw, ax) | base.F64_lt(aw, ax)
v:
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_s(f)
	L = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = L
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = L
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cb
	Fn9166(m, a+1392, a+448, 315432, a+432, 2331816, 1)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
A:
	if F == 0 {
		goto j
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = b0
	a2 = Fn10003(m, a+544)
	b = m.M
	if a2 == 0 {
		goto j
	}
	goto i
K:
	if base.B2i32(K == 0) != 0 {
		f = 0
		goto v
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b8
	a5 = Fn10003(m, a+464)
	b = m.M
	f = a5
	goto v
k:
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = Q
	R = 4687627912168341504
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = R
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Q
	Fn9166(m, a+1392, a+368, 97528, a+352, 2331888, 1)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
B:
	if P == 0 {
		goto l
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cf
	a8 = Fn10003(m, a+384)
	b = m.M
	if a8 == 0 {
		goto l
	}
	goto k
m:
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = V
	W = 4641803840935428096
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = W
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = V
	Fn9166(m, a+1392, a+288, 97528, a+272, 2331960, 1)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
C:
	if U == 0 {
		goto n
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cl
	bb = Fn10003(m, a+304)
	b = m.M
	if bb == 0 {
		goto n
	}
	goto m
o:
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aa
	ab = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ab
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aa
	Fn9166(m, a+1392, a+208, 97528, a+192, 2332032, 1)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
D:
	if Z == 0 {
		goto p
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cr
	be = Fn10003(m, a+224)
	b = m.M
	if be == 0 {
		goto p
	}
	goto o
q:
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = af
	ag = 4689163929912344576
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ag
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = af
	Fn9166(m, a+1392, a+128, 97528, a+112, 2332104, 1)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
E:
	if ae == 0 {
		goto r
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cx
	bh = Fn10003(m, a+144)
	b = m.M
	if bh == 0 {
		goto r
	}
	goto q
s:
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ak
	al = 4689164204790251520
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = al
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ak
	Fn9166(m, a+1392, a+48, 97528, a+32, 2332176, 1)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
F:
	if aj == 0 {
		goto b
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cD
	bk = Fn10003(m, a+64)
	b = m.M
	if bk == 0 {
		goto b
	}
	goto s
G:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cL
	goto H
}
func Fn8110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, az, e, c, aA, aB, aC, aD, aE, aF, p, aG, y, z int32
	var g, A, q, aH, aI, aJ, B, aK, aL, aM, aN, aO, C, r, aP, aQ int32
	var aR, aS, aT, s, D, h, aU, aV, E, aW, aX, F, i, G, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, t, a8, H, k, a9, I, ba, bb int32
	var d, J, K, bc, bd, be, bf, bg, bh, L, N, bi, bj, O, bk, bl int64
	var P, Q, n, bm, bn, bo, bp, R, bq, j, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, S, T, bJ, U int64
	var bK, bL, bM, V, W, u, X, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, Y, bZ, b0, b1, b2, Z, aa, b3, b4, b5, b6, b7, b8 int64
	var b9, ab, ac, ca, cb, cc, ad, ae, cd, ce, cf, cg, ch, ci, af, cj int64
	var ck, cl, cm, ag, ah, o, cn, co, cp, cq, ai, cr, cs, ct, aj, ak int64
	var al, cu, cv, cw, cx, cy, cz, am, cA, cB, cC, an, cD, cE, cF, cG int64
	var cH int64
	var cI, cJ, cK, cL, cM, ao, v, f, l, cN, cO, cP, w, ap, aq, ar float64
	var as, cQ, cR, cS, at, cT, au, cU, cV, cW, cX, cY, av, aw, x, cZ float64
	var c0 float64
	ax = m.G0
	b = ax - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ay-(b+1072)) < 131073 {
		goto g
	}
	Fn8678(m, b+1072)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	d = 0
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	cI = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = J
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bd
	Fn9876(m, b+1024, b+768, b+752, b+736, b+720)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if aB != 72 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aC = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cK))))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aC)
	p = b + 1008
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	cM = *(*float64)(unsafe.Add(a, uint32(p)))
	ao = base.F64_add(cM, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ao
	v = ao
n:
	if base.F64_ge(v, float64(0)) == 0 {
		goto o
	}
	f = v
	l = float64(0)
p:
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = P
	cN = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cN
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Q
	cO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cO
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Q
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bp
	Fn9876(m, b+3120, b+640, b+624, b+608, b+592)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = R
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = f
	y = base.I32_wrap_i64(R)
	if y != 72 {
		goto q
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto i
	}
	g = base.I32_trunc_sat_f64_u(f)
r:
	if 2147483646 < uint32(g) {
		goto j
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto j
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	A = base.I32_trunc_sat_f64_u(cP)
	q = e + A
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aH) <= uint32(g) {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aI) <= uint32(g) {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aJ+g<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = j
e:
	T = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = T
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bJ
	if base.I32_wrap_i64(T) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(A)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	bK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	Fn9424(m, b+960, b+480, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
t:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bM
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	Fn10157(m, b+3120, b+464, 142488, 5999712)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	u = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	if u != 1 {
		goto u
	}
	if X != 1 {
		goto b
	}
	if base.F64_eq(w, ap) != 0 {
		goto c
	}
b:
	aq = float64(0)
	if base.F64_gt(l, aq)|base.F64_lt(l, aq) != 0 {
		ar = l
		goto v
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bW
	Fn10157(m, b+1056, b+176, 97528, 5999928)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bY
	aS = Fn10129(m, b+160, 615224, 4)
	a = m.M
	ar = base.F64_convert_i32_s(aS)
v:
	as = base.F64_add(f, float64(-1))
	if base.F64_ge(as, float64(0)) != 0 {
		f = as
		l = ar
		goto p
	}
o:
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1120)))
	cQ = *(*float64)(unsafe.Add(a, uint32(c)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	Fn10157(m, b+3120, b+144, 487464, 6000000)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b0
	cR = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cR
	s = Fn10106(m, 0, 2)
	a = m.M
	D = 3
	Fn9120(m, b+3120, D)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b2
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	h = e + base.I32_trunc_sat_f64_u(cS)
	aU = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aU)
	aV = 1799
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(aV)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = Z
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	if E != 0 {
		goto w
	}
	aW = Fn10115(m, 882752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aW)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	Fn9394(m, b+3120, b+128, 2597064, b+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
x:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	Fn10112(m, s, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+s))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 72
	at = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = at
	F = 4
	Fn9120(m, b+3120, F)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b9
	cT = *(*float64)(unsafe.Add(a, uint32(b)+992))
	i = e + base.I32_trunc_sat_f64_u(cT)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 122161091
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695817968125214720
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = ab
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	if G != 0 {
		goto y
	}
	aY = Fn10115(m, 882792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aY)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ca = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	Fn9394(m, b+3120, b+80, 2597136, b+64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
z:
	ad = 2
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ae
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ch = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ci
	Fn9876(m, b+3120, b+48, b+32, b+16, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
A:
	m.G0 = b + 3136
	return
a:
	return
m:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bh
	Fn9872(m, b+1008, b+704)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if base.I32_wrap_i64(L) != 4 {
		goto B
	}
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = N
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bj
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	Fn9070(m, b+992, 1, b+672, b+656)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+992))
	v = cL
	goto n
B:
	if L == 1 {
		p = b + 1008
		goto h
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bl
	Fn9067(m, b+3120, b+688)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = b + 3120
	goto h
c:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ck
	Fn10157(m, b+1056, b+384, 97528, 5999784)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cm
	a2 = Fn10129(m, b+368, 615224, 4)
	a = m.M
	if a2 == 0 {
		goto C
	}
	au = float64(0)
	if base.F64_gt(l, au)|base.F64_lt(l, au) != 0 {
		x = float64(700768)
		goto k
	}
	x = float64(882704)
k:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cz
	Fn10157(m, b+3120, b+224, 142488, 5999856)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = am
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cA
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	H = 2
	Fn9120(m, b+3120, H)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cC
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	k = e + base.I32_trunc_sat_f64_u(c0)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(am)
	a9 = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(a9)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = x
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = cZ
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	if I != 0 {
		goto D
	}
	ba = Fn10115(m, 882720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(ba)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	Fn9394(m, b+3120, b+208, 2596992, b+192)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
E:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	goto A
d:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = S
	goto e
q:
	if y&-129 != 67 {
		goto F
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bA
	Fn9060(m, b+3120, b+544, b+528)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bC
	goto f
i:
	if base.F64_gt(f, float64(0)) != 0 {
		goto G
	}
	z = 0
H:
	g = z
	goto r
G:
	z = -1
	goto H
j:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bu
	Fn9878(m, b+3120, b+512, b+496)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bw
	goto f
s:
	if j&4398046511104 != 0 {
		B = b + 3120
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
F:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bG
	Fn9878(m, b+3120, b+576, b+560)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bI
	goto f
u:
	C = base.I32_wrap_i64(X)
	r = base.I32_wrap_i64(u)
	if r&-129 != 67 {
		goto I
	}
	if C&-129 == 67 {
		goto J
	}
I:
	if r != C {
		goto b
	}
	if r != 4 {
		goto K
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bQ
	aP = Fn10146(m, b+448, b+432)
	a = m.M
	if aP == 0 {
		goto c
	}
	goto b
K:
	if base.I32_trunc_sat_f64_u(w) == base.I32_trunc_sat_f64_u(ap) {
		goto c
	}
	goto b
J:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bU
	aQ = Fn10130(m, b+416, b+400)
	a = m.M
	if aQ == 0 {
		goto b
	}
	goto c
w:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(E)
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(G)
	goto z
C:
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ag
	cU = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cU
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(l1)
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ah
	cV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cV
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	cq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cq
	Fn9876(m, b+3120, b+352, b+336, b+320, b+304)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ai
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cr
	if base.I32_wrap_i64(ai) != 72 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	cW = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a4 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cW))))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(a4)
	t = b + 944
l:
	cY = *(*float64)(unsafe.Add(a, uint32(t)))
	av = base.F64_add(cY, float64(-1))
M:
	if base.F64_eq(f, av) != 0 {
		goto N
	}
	aw = float64(700768)
O:
	x = aw
	goto k
L:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ct
	Fn9872(m, b+944, b+288)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if base.I32_wrap_i64(aj) != 4 {
		goto P
	}
	ak = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = al
	cu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	Fn9070(m, b+3120, 1, b+256, b+240)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	av = cX
	goto M
P:
	if aj == 1 {
		t = b + 944
		goto l
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cx
	Fn9067(m, b+3120, b+272)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	t = b + 3120
	goto l
N:
	aw = float64(700752)
	goto O
D:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(I)
	goto E
}
func Fn8815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, b2, b3, b4, b5, j, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, X, aV, cj, ck, cl, cm, cn, co, cp, aW, aX, aY, aZ int64
	var cq, Y, cr, cs, ct, cu, B, cv, cw, cx, cy, a0, cz, cA, cB, cC int64
	var cD, cE, cF, cG, cH, a1, cI, cJ, cK, C, cL, cM, cN, cO, a2, cP int64
	var D, cQ, cR, cS, cT, a3, cU, cV, cW, a4, a5, cX, cY, cZ, c0, k int64
	var a6, c1, c2, a7, c3, c4, c5, E, c6, c7, c8, c9, a8, da, F, db int64
	var dc, dd, de, a9, df int64
	var dg, b, l, ba, dh, bb, di, bc, dj, c, bd, dk, G, H, Z, aa int32
	var ab, be, bf, dl, bg, dm, ac, I, J, ad, ae, af, bh, bi, dn, do int32
	var ag, bj, dp, dq, K, L, ah, ai, aj, bk, bl, dr, bm, ds, ak, N int32
	var al, g, h, bn, dt, O, P, t, bo, bp, u, am, bq, br, an, bs int32
	var bt, bu, e, bv, bw, ao, ap, aq, du, bx, ar, by, dv, dw, dx, dy int32
	var dz, bz, bA, bB, as, v, at, w, dA, dB, bC, n, Q, au, av, aw int32
	var bD, bE, dC, dD, ax, dE, ay, az, bF, aA, dF, aB, aC, bG, bH, bI int32
	var bJ, bK, x, y, z, o, dG, dH, dI, dJ, bL, bM, bN, dK, bO, bP int32
	var aD, dL, bQ, p, R, aE, aF, aG, bR, bS, dM, dN, aH, dO, bT, aI int32
	var bU, aJ, S, aK, dP, f, bV, q, T, aL, aM, aN, bW, bX, dQ, dR int32
	var aO, dS int32
	var dT, aP, aQ, aR, bY, aS, bZ, aT, b0, U, r, A, dU, dV, V, s float64
	var d, dW, dX, dY, i, dZ, d0, b1, d1, d2, d3, d4, W, d5, d6, d7 float64
	var d8 float64
	aU = 0
	dg = m.G0
	b = dg - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aU
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	dT = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dT) != ba) == ba {
		goto c
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b3
	b4 = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b4
	b5 = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b5
	Fn8791(m, b+944, b+688, b+672)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+944))
	j = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if j == 1 {
		goto g
	}
	if base.I32_wrap_i64(j) != 6 {
		goto E
	}
	bb = base.I32_trunc_sat_f64_u(aP)
	if bb != 94656 {
		bc = bb
		goto m
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	Fn9284(m, l0, b+96, b+80, b+64)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
h:
	m.G0 = b + 960
	return
F:
	Fn10017(m, 42, 46032)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = Fn10106(m, 0, 4)
	a = m.M
	aQ = base.F64_convert_i32_u(c)
	aR = *(*float64)(unsafe.Add(a, uint32(l3)))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aV = X & 4294967295
	if aV != 0 {
		goto G
	}
	bd = base.I32_trunc_sat_f64_u(aR)
	if bd == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aR
	if bd == 0 {
		goto I
	}
J:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cm
	Fn9062(m, b+944, b+656)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
K:
	bY = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if 9218868437227405311 < base.I64_reinterpret_f64(bY)&9223372036854775807 {
		U = float64(0)
		goto L
	}
	aS = base.F64_trunc(bY)
	bZ = float64(4.294967296e+09)
	aT = base.F64_copysign(base.F64_sub(aS, base.F64_mul(base.F64_trunc(base.F64_mul(aS, float64(2.3283064365386963e-10))), bZ)), aS)
	if base.F64_lt(aT, float64(0)) != 0 {
		goto M
	}
	b0 = aT
N:
	U = b0
L:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = U
	if l != 0 {
		r = U
		goto n
	}
	if base.F64_ne(U, float64(0)) != 0 {
		goto i
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = H + c
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aa) <= uint32(G) {
		ac = H
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(ab) <= uint32(G) {
		ac = H
		goto o
	}
	if uint32(aa) < uint32(ab) {
		goto O
	}
	be = ab
P:
	bf = (be - G) << 3
	if bf == 0 {
		goto Q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bg = 0
	base.MemoryFill(m, H+dl+bg, bg, bf)
Q:
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = dm
o:
	*(*int32)(unsafe.Add(a, uint32(ac+c))) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = aQ
	goto h
a:
	return
g:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j
	cc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ci
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto h
m:
	if j != 7 {
		goto g
	}
	if bc == 0 {
		goto c
	}
	goto g
E:
	if j == 0 {
		goto c
	}
	bc = base.I32_trunc_sat_f64_u(aP)
	goto m
p:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cu
	if base.F64_ne(r, float64(0)) != 0 {
		goto R
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = L + c
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(ai) <= uint32(K) {
		ak = L
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(aj) <= uint32(K) {
		ak = L
		goto q
	}
	if uint32(ai) < uint32(aj) {
		goto S
	}
	bk = aj
T:
	bl = (bk - K) << 3
	if bl == 0 {
		goto U
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bm = 0
	base.MemoryFill(m, L+dr+bm, bm, bl)
U:
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = ds
q:
	*(*int32)(unsafe.Add(a, uint32(ak+c))) = K
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
V:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cs
	Fn9072(m, b+944, b+640)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto p
i:
	I = 1
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = J + c
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(ae) <= uint32(I) {
		ag = J
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(af) <= uint32(I) {
		ag = J
		goto r
	}
	if uint32(ae) < uint32(af) {
		goto W
	}
	bh = af
X:
	bi = (bh - I) << 3
	if bi == 0 {
		goto Y
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryFill(m, J+dn+8, int32(0), bi)
Y:
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = do
r:
	*(*int32)(unsafe.Add(a, uint32(ag+c))) = I
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aX = aW + -1
	if 3 < uint64(aX) {
		goto j
	}
	switch base.I32_wrap_i64(aX) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Z
	}
	aY = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(aY) {
		goto aa
	}
	aZ = aY
ab:
	Y = aZ
s:
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = *(*int32)(unsafe.Add(a, uint32(bj+c)+4))
	*(*int64)(unsafe.Add(a, uint32(bj+dp))) = Y
	*(*float64)(unsafe.Add(a, uint32(l0))) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto h
n:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cn&4294967167 != 67 {
		goto V
	}
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cp
	goto p
t:
	r = float64(4.294967295e+09)
	goto n
H:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if l == 0 {
		goto i
	}
	goto t
I:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if l == 0 {
		goto i
	}
	goto t
G:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aR
	if aV != 1 {
		goto J
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ck
	goto K
M:
	b0 = base.F64_add(aT, bZ)
	goto N
O:
	be = aa
	goto P
W:
	bh = ae
	goto X
j:
	Y = aW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto s
Z:
	if base.F64_ge(A, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto j
	}
ac:
	cq = Fn9997(m, A)
	a = m.M
	Y = cq
	goto s
aa:
	aZ = 9221120237041090560
	goto ab
R:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = N + base.I32_trunc_sat_f64_u(dU)
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	dV = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = N + base.I32_trunc_sat_f64_u(dV)
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if bn != -1 {
		e = bn
		goto u
	}
	V = float64(0)
	dt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = *(*int32)(unsafe.Add(a, uint32(N+(dt-O)+-4)))
	if P < 0 {
		d = V
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= t {
		goto ad
	}
	u = 1
k:
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < am {
		goto ae
	}
	if P < O {
		d = V
		goto e
	}
	s = base.F64_floor(base.F64_div(base.F64_convert_i32_s(P-O), base.F64_convert_i32_u(u)))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto v
	}
	an = base.I32_trunc_sat_f64_s(s)
af:
	if an < 0 {
		d = V
		goto e
	}
	bs = an
ag:
	d = base.F64_convert_i32_u(bs)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto w
	}
	e = base.I32_trunc_sat_f64_s(d)
u:
	switch e {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	if e <= g {
		goto aj
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cW
	Fn10120(m, b+944, c, b+112)
	a = m.M
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(d3)
b:
	bV = 0
	if bV < f {
		goto ak
	}
	q = bV
al:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = T + c
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(aM) <= uint32(q) {
		aO = T
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(aN) <= uint32(q) {
		aO = T
		goto x
	}
	if uint32(aM) < uint32(aN) {
		goto am
	}
	bW = aN
an:
	bX = (bW - q) << 3
	if bX == 0 {
		goto ao
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	base.MemoryFill(m, T+dQ+q<<3, int32(0), bX)
ao:
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = dR
x:
	*(*int32)(unsafe.Add(a, uint32(aO+c))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
S:
	bk = ai
	goto T
ad:
	if !(85 <= uint32(t)) {
		u = 2
		goto k
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto k
	}
	if t == 90 {
		goto ap
	}
	bo = 8
aq:
	if t == 89 {
		goto ar
	}
	bp = bo
as:
	u = bp
	goto k
ap:
	bo = 4
	goto aq
ar:
	bp = 2
	goto as
v:
	if base.F64_lt(s, float64(0)) != 0 {
		goto at
	}
	bq = 2147483647
au:
	if base.F64_ne(s, s) != 0 {
		goto av
	}
	br = bq
aw:
	an = br
	goto af
ae:
	if am*u+O <= P {
		bs = am
		goto ag
	}
	d = V
	goto e
at:
	bq = -2147483648
	goto au
av:
	br = 0
	goto aw
w:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ax
	}
	bt = 2147483647
ay:
	if base.F64_ne(d, d) != 0 {
		goto az
	}
	bu = bt
aA:
	e = bu
	goto u
ax:
	bt = -2147483648
	goto ay
az:
	bu = 0
	goto aA
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if by == 67 {
		goto aB
	}
	if by != 195 {
		goto aC
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	if dv < 1 {
		goto aD
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	i = base.F64_convert_i32_u(dw)
aE:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto y
	}
	bB = base.I32_trunc_sat_f64_s(i)
aF:
	if 1 <= g {
		goto aG
	}
	b1 = float64(0)
	aA = 0
aH:
	if base.F64_gt(r, base.F64_convert_i32_s(aA)) == 0 {
		f = aA
		goto b
	}
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(g)
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	cT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cQ
	Fn9531(m, b+944, b+400, b+384, b+368)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a3
	cU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cU
	Fn10120(m, b+944, c, b+352)
	a = m.M
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(d2)
	goto b
ah:
	bv = 0
	if g < 1 {
		f = bv
		goto b
	}
	if base.F64_gt(r, float64(0)) == 0 {
		f = bv
		goto b
	}
	bw = 0
	ao = bw
	ap = bw
aI:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ap)
	aq = ap + 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aq)
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	cy = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	Fn9531(m, b+944, b+624, b+608, b+592)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	dW = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a0
	cz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cz
	Fn10120(m, b+944, c, b+576)
	a = m.M
	if g <= aq {
		goto aJ
	}
	bx = ao + 1
	if bx < ao {
		goto aK
	}
	ar = bx
aL:
	if base.F64_gt(r, base.F64_convert_i32_s(ar)) != 0 {
		ao = ar
		ap = aq
		goto aI
	}
aJ:
	dX = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(dX)
	goto b
aK:
	ar = 2147483647
	goto aL
z:
	dY = *(*float64)(unsafe.Add(a, uint32(b)+944))
	i = dY
	goto aE
aB:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cH
	Fn8877(m, b+944, b+560, b+544)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto z
aC:
	Fn10017(m, 42, 46032)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cD
	Fn8876(m, b+944, b+528, b+512)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto z
y:
	if base.F64_lt(i, float64(0)) != 0 {
		goto aM
	}
	bz = 2147483647
aN:
	if base.F64_ne(i, i) != 0 {
		goto aO
	}
	bA = bz
aP:
	bB = bA
	goto aF
aM:
	bz = -2147483648
	goto aN
aO:
	bA = 0
	goto aP
aG:
	as = 0
	v = as
	at = as
	w = as
aQ:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(al+4+v))))
	if bB != dA {
		ay = at
		az = w
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(w)
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	cI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cK
	dB = Fn10148(m, b+496, b+480)
	a = m.M
	if 1 < uint32(dB) {
		goto aR
	}
	bC = 0
	if bC < w {
		goto aS
	}
	n = bC
aT:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	au = Q + c
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(av) <= uint32(n) {
		ax = Q
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(aw) <= uint32(n) {
		ax = Q
		goto B
	}
	if uint32(av) < uint32(aw) {
		goto aU
	}
	bD = aw
aV:
	bE = (bD - n) << 3
	if bE == 0 {
		goto aW
	}
	dC = *(*int32)(unsafe.Add(a, uint32(au)+4))
	base.MemoryFill(m, Q+dC+n<<3, int32(0), bE)
aW:
	dD = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = dD
B:
	*(*int32)(unsafe.Add(a, uint32(ax+c))) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
aX:
	b1 = base.F64_convert_i32_s(ay)
	aA = az
	goto aH
A:
	bF = v + 1
	if bF < g {
		v = bF
		at = ay
		w = az
		goto aQ
	}
	goto aX
aR:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(at)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(v)
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	cN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	cO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cL
	Fn9531(m, b+944, b+464, b+448, b+432)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	cP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cP
	Fn10120(m, b+944, c, b+416)
	a = m.M
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ay = v + 1
	az = base.I32_trunc_sat_f64_s(d0)
	goto A
aS:
	n = w
	goto aT
aU:
	bD = av
	goto aV
aj:
	aB = 0
	aC = g - e
	if aC < aB {
		S = aB
		aK = aB
		goto l
	}
	bG = 1
	if bG < e {
		goto aY
	}
	bH = bG
aZ:
	bI = 4
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = bJ
	y = bJ
a0:
	z = y
a1:
	if 1 <= e {
		goto a2
	}
	aD = y
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(x)
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c5
	dL = Fn10148(m, b+272, b+256)
	a = m.M
	if 1 < uint32(dL) {
		goto a4
	}
	bQ = 0
	if bQ < x {
		goto a5
	}
	p = bQ
a6:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = R + c
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(aF) <= uint32(p) {
		aH = R
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(aG) <= uint32(p) {
		aH = R
		goto C
	}
	if uint32(aF) < uint32(aG) {
		goto a7
	}
	bR = aG
a8:
	bS = (bR - p) << 3
	if bS == 0 {
		goto a9
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	base.MemoryFill(m, R+dM+p<<3, int32(0), bS)
a9:
	dN = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = dN
C:
	*(*int32)(unsafe.Add(a, uint32(aH+c))) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
l:
	if base.F64_gt(r, base.F64_convert_i32_s(S)) == 0 {
		f = S
		goto b
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(aK)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_s(g)
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	dd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	de = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = db
	Fn9531(m, b+944, b+176, b+160, b+144)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	df = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = df
	Fn10120(m, b+944, c, b+128)
	a = m.M
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(d8)
	goto b
aY:
	bH = e
	goto aZ
ba:
	S = x
	aK = y
	goto l
f:
	bU = z + 1
	if bU < z {
		goto bb
	}
	aJ = bU
bc:
	if aJ <= aC {
		z = aJ
		goto a1
	}
	goto ba
a2:
	if base.B2i32(bK|128 == 195) == 0 {
		goto F
	}
	o = 0
bd:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(al+bI+z+o))))
	if bK != 195 {
		goto be
	}
	a4 = 1
	dH = *(*int32)(unsafe.Add(a, uint32(h)))
	if dH <= o {
		W = math.Float64frombits(uint64(0x7ff8000000000000))
		k = a4
		goto D
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(h+bI+o))))
	W = base.F64_convert_i32_u(dI)
	k = a4
D:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = W
	bL = dG & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bL)
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a6
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c2
	bM = Fn10151(m, b+304, b+288)
	a = m.M
	if bM != 2 {
		bO = bM
		goto bf
	}
	if base.I32_wrap_i64(k) == 2 {
		goto f
	}
	if k&4294967167 != 67 {
		goto f
	}
	if bL != 0 {
		goto f
	}
	bN = base.I32_trunc_sat_f64_u(W)
	if bN == 0 {
		goto bg
	}
	dK = *(*int32)(unsafe.Add(a, uint32(N+bN)))
	bO = base.B2i32(dK == 0)
bf:
	if bO == 0 {
		goto f
	}
bg:
	bP = o + 1
	if bH != bP {
		o = bP
		goto bd
	}
	aD = z
	goto a3
be:
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(o)
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cX
	Fn8877(m, b+944, b+336, b+320)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	W = d4
	k = c0
	goto D
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aQ
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(y)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(aD)
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	Fn9531(m, b+944, b+240, b+224, b+208)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	da = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = da
	Fn10120(m, b+944, c, b+192)
	a = m.M
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bT = base.I32_trunc_sat_f64_s(d6)
	aI = aD + e
	if aI <= aC {
		x = bT
		y = aI
		goto a0
	}
	S = bT
	aK = aI
	goto l
a5:
	p = x
	goto a6
a7:
	bR = aF
	goto a8
bb:
	aJ = 2147483647
	goto bc
ak:
	q = f
	goto al
am:
	bW = aM
	goto an
}
func Fn9328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, S, bt, bu, o, am, an, ao, bv, bw, ap, bx, by, aq, ar, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var as, y, bQ, bR, bS, p, at, bT, bU, bV, au, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, q, av, T, aw, b6, b7, b8, b9, ca, cb, U int64
	var r, cc, cd, ce, cf, ax, cg, ch, ci, cj, ck, cl, cm, cn, co, g int64
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, ay, cD int64
	var cE, cF, cG, x, az, cH, cI, aA, cJ, cK, cL, aB, aC, cM, cN, cO int64
	var cP int64
	var cQ, b, z, d, cR, cS, aD, A, aE, B, V, aF, cT, cU, aG, cV int32
	var cW, cX, cY, cZ, c0, aH, aI, c1, W, s, aJ, j, c2, c3, c4, c5 int32
	var aK, t, c6, c7, c8, aL, c9, da, aM, X, db, u, C, aN, l, D int32
	var Y, aO, dc, dd, aP, de, aQ, v, df, dg, dh, aR, di, aS, E, aT int32
	var dj, F, G, Z, aU, aV, aW, aX, aa, dk, dl, dm, dn, do, aY, aZ int32
	var dp, dq, e, n, dr, ds, dt, ab, H, ac, I, J, w, ad, K, a0 int32
	var du, a1, dv, dw, dx, ae, dy, a2, a3, dz, a4, af, dA, a5, dB, dC int32
	var dD, dE, dF, a6, a7, a8, dG, a9, dH, ag, f, ba, ah, dI, ai, dJ int32
	var L, bb, N, bc, dK, bd, be, aj, O, dL, dM, dN, P, dO, ak, bf int32
	var dP, dQ, dR, dS, bg, bh, dT, bi, bj, dU, dV, dW, bk, dX, dY, bl int32
	var dZ, bm, bn int32
	var d0, d1, d2, bo, bp, bq, Q, d3, h, al, br, R, i, d4, k, d5 float64
	var bs, d6, d7, d8 float64
	c = 0
	cQ = m.G0
	b = cQ - 816
	m.G0 = b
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
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == c {
		goto b
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = base.I32_trunc_sat_f64_u(d0)
	if S != 7 {
		goto E
	}
	if z == 0 {
		goto b
	}
E:
	d = base.I32_wrap_i64(S)
	if 71 < d {
		goto F
	}
	switch d + -33 {
	case 0:
		goto G
	case 1, 2:
		goto f
	case 3:
		goto j
	default:
	}
	if d != 67 {
		goto f
	}
j:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b5
	Fn9310(m, b+768, b+176, 7)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	C = u + base.I32_trunc_sat_f64_u(d3)
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN < 1 {
		goto b
	}
	l = u + z
	D = 0
	Y = u
	aO = aN
H:
	if uint32(aO) <= uint32(D) {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(dc) <= uint32(D) {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	q = *(*int64)(unsafe.Add(a, uint32(Y+dd)))
	if q == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(q) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q
l:
	T = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	aw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b7
	if base.I32_wrap_i64(T) != 1 {
		goto J
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if 80 < d {
		goto K
	}
	if d == 67 {
		goto r
	}
	if base.B2i32(d == 72) == 0 {
		goto s
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto t
	}
	v = base.I32_trunc_sat_f64_u(h)
L:
	if 2147483646 < uint32(v) {
		goto u
	}
	if base.F64_ne(h, base.F64_convert_i32_u(v)) != 0 {
		goto u
	}
	al = float64(0)
	U = 0
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(df) <= uint32(v) {
		g = U
		k = al
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(dg) <= uint32(v) {
		g = U
		k = al
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	r = *(*int64)(unsafe.Add(a, uint32(u+dh+v<<3)))
	if r == 0 {
		g = U
		k = al
		goto c
	}
	if 18444492273895866367 < uint64(r) {
		goto M
	}
	g = 1
	k = base.F64_reinterpret_i64(r)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = k
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9432(m, b+800, b+32, b+16, b)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	aY = D + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aY < aZ {
		D = aY
		Y = Y + 8
		aO = aZ
		goto H
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	d8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d8))
	m.G0 = b + 816
	return
v:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cv
	Fn9295(m, b+800, b+288)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cx
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dq != 7 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = e + base.I32_trunc_sat_f64_u(d5)
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if dr != 0 {
		goto N
	}
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = ds
O:
	if ab < 1 {
		goto b
	}
	H = 0
	ac = 8
	I = H
	J = H
	w = H
	ad = H
P:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if K != 0 {
		goto Q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(e+(J+a0)+16))))
	if du&4 == 0 {
		goto w
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cz
	a1 = e + a0 + w*20
	a2 = a1 + 18
	a3 = a1
R:
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(a2))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cC
	dz = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(dz)
	if K != 0 {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	af = e + (J + a4)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(af+16))))
	if dA&1 == 0 {
		goto T
	}
	a6 = a4
	a7 = w*20 + 8
U:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	a8 = *(*int32)(unsafe.Add(a, uint32(e+a7+a6)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a8)
	if a8 != 0 {
		goto V
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ay
g:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aC
	cM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	Fn9432(m, b+800, b+224, b+208, b+192)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
w:
	bm = 8
	bn = w + 1
	if ab != bn {
		ac = ac + bm
		I = I + 12
		J = J + 20
		w = bn
		ad = ad + bm
		goto P
	}
	goto b
f:
	if 11 < uint32(d+-80) {
		goto v
	}
	goto j
W:
	bq = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bq
	c1 = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	s = W + z
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if aJ < 1 {
		goto v
	}
	j = c1
X:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(c2) <= uint32(j) {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(c3) <= uint32(j) {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bP = *(*int64)(unsafe.Add(a, uint32(W+c4+j<<3)))
	if bP == 0 {
		goto m
	}
	Q = base.F64_convert_i32_s(j)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = Q
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = as
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	bS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bS
	Fn9422(m, b+752, b+592, b+576)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bq
	if -1 < j {
		t = j
		goto Y
	}
	if base.F64_gt(Q, float64(0)) != 0 {
		goto Z
	}
	aK = 0
aa:
	t = aK
Y:
	if 2147483646 < uint32(t) {
		goto x
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(t)) != 0 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(c6) <= uint32(t) {
		goto n
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(c7) <= uint32(t) {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	p = *(*int64)(unsafe.Add(a, uint32(W+c8+t<<3)))
	if p == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(p) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = p
o:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bX
ac:
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b3
	Fn9432(m, b+800, b+528, b+512, b+496)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
m:
	aM = j + 1
	if aM < j {
		goto ad
	}
	X = aM
ae:
	if X < aJ {
		j = X
		goto X
	}
	goto f
G:
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bu
	Fn8828(m, b+768, b+480)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	A = aD + base.I32_trunc_sat_f64_u(d1)
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if aE < 1 {
		goto b
	}
	B = cS
	V = aD
	aF = aE
af:
	if uint32(aF) <= uint32(B) {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(cT) <= uint32(B) {
		goto p
	}
	cU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	o = *(*int64)(unsafe.Add(a, uint32(V+cU)))
	if o == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(o) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = o
q:
	an = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ao
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	Fn8789(m, b+720, b+464, b+448)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if cW != 0 {
		goto ah
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(d2) == 0 {
		goto h
	}
ah:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ap
	bx = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = by
	aq = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	Fn9303(m, b+704, b+432, b+416, -2091850227)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(ar+-1) {
		goto ai
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+704))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto y
	}
h:
	aH = B + 1
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aH < aI {
		B = aH
		V = V + 8
		aF = aI
		goto af
	}
	goto b
F:
	if d == 72 {
		goto W
	}
	if d != 195 {
		goto f
	}
	goto j
a:
	return
p:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = am
	goto q
ag:
	if o&4398046511104 != 0 {
		aG = b + 800
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto q
y:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bI
	Fn9294(m, b+688, b+384, b+368, b+352)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	Fn9432(m, b+800, b+336, b+320, b+304)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto h
ai:
	if ar == 0 {
		goto h
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bA
	cY = Fn10003(m, b+400)
	a = m.M
	if cY == 0 {
		goto h
	}
	goto y
Z:
	aK = -1
	goto aa
n:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = au
	goto o
x:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = Q
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = at
	bV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bV
	Fn9290(m, b+704, b+560, b+544)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto ac
ab:
	if p&4398046511104 != 0 {
		aL = b + 800
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto o
ad:
	X = 2147483647
	goto ae
k:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = av
	goto l
I:
	if q&4398046511104 != 0 {
		aP = b + 800
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto l
d:
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	g = co
	k = d4
	goto c
J:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cn
	Fn9290(m, b+800, b+160, b+144)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto d
s:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	Fn9290(m, b+800, b+64, b+48)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto d
aj:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto z
	}
	E = base.I32_trunc_sat_f64_u(h)
ak:
	ax = 0
	br = float64(0)
	if base.F64_ne(h, base.F64_convert_i32_u(E)) != 0 {
		g = ax
		k = br
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if aT != -1 {
		aa = aT
		goto A
	}
	R = float64(0)
	dj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u+(dj-F)+-4)))
	if G < 0 {
		i = R
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if -1 < Z {
		goto al
	}
	if G < F {
		i = R
		goto i
	}
	aU = G - F
	if 0 <= aU {
		aV = aU
		goto B
	}
	i = R
i:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto C
	}
	aa = base.I32_trunc_sat_f64_s(i)
A:
	if uint32(aa) <= uint32(E) {
		g = ax
		k = br
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(u+dk+E)+4)))
	g = 1
	k = base.F64_convert_i32_u(dl)
	goto c
t:
	if base.F64_gt(h, float64(0)) != 0 {
		goto am
	}
	aQ = 0
an:
	v = aQ
	goto L
r:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cb
	Fn9060(m, b+800, b+128, b+112)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto d
K:
	if d == 81 {
		goto aj
	}
	if base.B2i32(d == 195) == 0 {
		goto s
	}
	goto r
am:
	aQ = -1
	goto an
u:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	Fn9290(m, b+800, b+96, b+80)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto d
M:
	if r&4398046511104 != 0 {
		aR = b + 800
		*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto d
	}
	g = int64(uint64(r)>>43) & 255
	k = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto c
z:
	if base.F64_gt(h, float64(0)) != 0 {
		goto ao
	}
	aS = 0
ap:
	E = aS
	goto ak
ao:
	aS = -1
	goto ap
B:
	i = base.F64_convert_i32_u(aV)
	goto i
al:
	if G < Z+F {
		i = R
		goto i
	}
	aV = Z
	goto B
C:
	if base.F64_lt(i, float64(0)) != 0 {
		goto aq
	}
	aW = 2147483647
ar:
	if base.F64_ne(i, i) != 0 {
		goto as
	}
	aX = aW
at:
	aa = aX
	goto A
aq:
	aW = -2147483648
	goto ar
as:
	aX = 0
	goto at
N:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	ab = dt
	goto O
Q:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[74]))
	dx = *(*int32)(unsafe.Add(a, uint32(e+dw+K*24)+8))
	ae = e + (I + dx)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if dy&4 == dv {
		goto w
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cB
	a2 = ae + 17
	a3 = ae + 8
	goto R
au:
	bl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(e+(w+bl+ad&-64)))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cL
	d7 = *(*float64)(unsafe.Add(a, uint32(e+(bl+a5))))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = d7
	goto g
T:
	bs = *(*float64)(unsafe.Add(a, uint32(af+8)))
	x = int64(*(*uint8)(unsafe.Add(a, uint32(af+17))))
	if x != 58 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = x
	az = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	a9 = b + 800
	dH = m.G0
	ag = dH - 16
	m.G0 = ag
	d6 = *(*float64)(unsafe.Add(a, uint32(b+240)))
	f = base.I32_trunc_sat_f64_u(d6)
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = f
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = ba + f
	dI = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ba+dI)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if dJ != 0 {
		goto e
	}
	if ai != 0 {
		goto aw
	}
	L = 195
ax:
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	N = bb << (uint(ai) % 32)
	bc = int32(int64(N) + int64(int32(4)))
	if uint32(bc) < 8193 {
		goto ay
	}
	dK = Fn10019(m, bc, L)
	a = m.M
	P = dK
D:
	dO = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = ak + P
	*(*int32)(unsafe.Add(a, uint32(bf))) = bb
	if N == dO {
		goto az
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ak+f)+4))
	base.MemoryCopy(m, bf+4, ak+dP+12, N)
az:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dR+f)+8)) = P
	if f == dQ {
		goto e
	}
	dS = 0
	bg = *(*int32)(unsafe.Add(a, _consts[75]))
	if bg == dS {
		goto e
	}
	bh = int32(uint32(f) >> 4)
	if uint32(f) < uint32(bg) {
		goto aA
	}
	dT = *(*int32)(unsafe.Add(a, _consts[76]))
	bi = int32(uint32(f) >> 5)
	bj = dT + bi&134217472 + bi&224
	cH = *(*int64)(unsafe.Add(a, uint32(bj)))
	cI = *(*int64)(unsafe.Add(a, uint32(bj)+16))
	if cH&(int64(1)<<(uint(base.I64_extend_i32_u(bh))%64))&(cI^-1) == 0 {
		goto aB
	}
aA:
	dU = *(*int32)(unsafe.Add(a, _consts[77]))
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(dU+int32(uint32(f)>>9)))) = uint8(dV)
aB:
	dW = *(*int32)(unsafe.Add(a, _consts[78]))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dW+bh))))
	if bk == 58 {
		goto e
	}
	if bk == 246 {
		goto e
	}
	Fn10053(m, f, 58)
	a = m.M
e:
	if ai != 0 {
		goto aC
	}
	aA = 195
aD:
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = aA
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+f)+8))
	*(*float64)(unsafe.Add(a, uint32(a9))) = base.F64_convert_i32_u(dY)
	m.G0 = ag + 16
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cK
	goto g
S:
	a5 = ac + w&-8
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[74]))
	dD = *(*int32)(unsafe.Add(a, uint32(e+dC+K*24)+8))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e+(I+dD)+16))))
	if dE&1 == dB {
		goto au
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a6 = dF
	a7 = a5
	goto U
V:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cG
	Fn9881(m, b+608, b+272, b+256)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto g
av:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bs
	goto g
aw:
	L = 67
	goto ax
ay:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(N)+int64(int32(11))))>>3))+uint32(_consts[79]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[80]))))
	aj = bd * 12
	O = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[81])))
	dL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[82])))
	if !(uint32(dL) <= uint32(O)) {
		*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[81]))) = O + be
		dM = *(*int32)(unsafe.Add(a, _consts[78]))
		*(*uint8)(unsafe.Add(a, uint32(dM+int32(uint32(O)>>4)))) = uint8(L)
		P = O
		goto D
	}
	dN = Fn10019(m, be, L)
	a = m.M
	P = dN
	goto D
aC:
	aA = 67
	goto aD
}
