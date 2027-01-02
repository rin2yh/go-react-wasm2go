package p221

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p220"
	"unsafe"
)

func Fn27(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aH, b, aI, aJ, G, c, e, aK, f, v, aL, H, I, J, aM, aN int32
	var K, g, aO, h, w, aP, L, N, O, aQ, aR, P, i, aS, j, x int32
	var aT, Q, R, S, aU, aV, T, k, aW, l, y, aX, U, V, W, aY int32
	var aZ, a0, a1, X, n, a2, o, z, a3, Y, Z, aa, a4, a5, ab, p int32
	var a6, q, A, a7, ac, ad, ae, a8, a9, ba, bb, bc, af, r, bd, s int32
	var B, be, ag, ah, ai, bf, bg, bh, aj, t, bi, u, C, bj, ak, al int32
	var am, bk, bl, bm, bn, bo, bp, bq int32
	var d, br, bs, bt, bu, an, ao, bv, bw, bx, by, bz, bA, ap, aq, bB int64
	var bC, bD, bE, bF, bG, ar, as, bH, bI, bJ, bK, bL, bM, at, au, bN int64
	var bO, av, bP, bQ, aw, bR, bS, bT, bU, bV, bW, D, E, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, ax, ay, b9, ca, cb, cc, cd int64
	var ce, F, az, cf, cg, ch, ci, aA, aB, aC, aD, aE, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, aF, aG, cs, ct, cu, cv int64
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL float64
	var cM float64
	aH = m.G0
	b = aH - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aI-(b+736)) < 131073 {
		goto b
	}
	Fn8678(m, b+736)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	G = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*float64)(unsafe.Add(a, uint32(l1)))
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if br == 7 {
		goto l
	}
	e = G
m:
	if e == 0 {
		f = G
		goto n
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aK
n:
	if f == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(v)>>16) != f {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	H = c + aL
	I = v & 65535
	J = I << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bs
	cx = *(*float64)(unsafe.Add(a, uint32(H+J+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cx
o:
	an = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bw
	Fn9881(m, b+576, b+496, b+480)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	K = 0
	cy = *(*float64)(unsafe.Add(a, uint32(l1)))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bx == 7 {
		goto p
	}
	g = K
q:
	if g == 0 {
		h = K
		goto r
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aO
r:
	if h == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(w)>>16) != h {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	L = c + aP
	N = w & 65535
	O = N << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = by
	cz = *(*float64)(unsafe.Add(a, uint32(L+O+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cz
s:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bC
	Fn9881(m, b+704, b+448, b+432)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	P = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l1)))
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bD == 7 {
		goto t
	}
	i = P
u:
	if i == 0 {
		j = P
		goto v
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aS
v:
	if j == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[4])))
	if int32(uint32(x)>>16) != j {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Q = c + aT
	R = x & 65535
	S = R << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	cB = *(*float64)(unsafe.Add(a, uint32(Q+S+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cB
w:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ar
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	Fn9881(m, b+688, b+400, b+384)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	T = 0
	cC = *(*float64)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bJ == 7 {
		goto x
	}
	k = T
y:
	if k == 0 {
		l = T
		goto z
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aW
z:
	if l == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[5])))
	if int32(uint32(y)>>16) != l {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	U = c + aX
	V = y & 65535
	W = V << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bK
	cD = *(*float64)(unsafe.Add(a, uint32(U+W+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cD
A:
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bO
	Fn9881(m, b+576, b+352, b+336)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if a0 == 0 {
		goto B
	}
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	bP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bQ
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	Fn9166(m, b+720, b+320, 262976, b+304, 3649992, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bS
	X = 0
	cE = *(*float64)(unsafe.Add(a, uint32(l1)))
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bT == 7 {
		goto C
	}
	n = X
D:
	if n == 0 {
		o = X
		goto E
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a2
E:
	if o == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[6])))
	if int32(uint32(z)>>16) != o {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Y = c + a3
	Z = z & 65535
	aa = Z << 3
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bU
	cF = *(*float64)(unsafe.Add(a, uint32(Y+aa+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cF
F:
	D = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b2
	Fn9876(m, l0, b+272, b+256, b+240, b+224)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b4
	ab = 0
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b5 == 7 {
		goto G
	}
	p = ab
H:
	if p == 0 {
		q = ab
		goto I
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a6
I:
	if q == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[7])))
	if int32(uint32(A)>>16) != q {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ac = c + a7
	ad = A & 65535
	ae = ad << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b6
	cH = *(*float64)(unsafe.Add(a, uint32(ac+ae+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cH
J:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	Fn10157(m, b+656, b+192, 262976, 3650208)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if ba == 0 {
		goto K
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cc
	Fn9166(m, b+640, b+176, 262976, b+160, 3650280, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	Fn10157(m, b+576, b+144, 134080, 3650352)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	az = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = az
	if base.I32_wrap_i64(F) != 72 {
		goto L
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+672))
	af = 0
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cf == 7 {
		goto M
	}
	r = af
N:
	if r == 0 {
		s = af
		goto O
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bd
O:
	if s == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[8])))
	if int32(uint32(B)>>16) != s {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ag = c + be
	ah = B & 65535
	ai = ah << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cg
	cK = *(*float64)(unsafe.Add(a, uint32(ag+ai+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cK
P:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	Fn10157(m, b+624, b+48, 262416, 3650496)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cI))
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	aE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	cj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	Fn9083(m, b+576, b+32, b+16, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
Q:
	m.G0 = b + 2784
	return
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(cw)
	goto m
c:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bu
	Fn9162(m, b+576, b+512, 268928, 3649704)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto o
p:
	g = base.I32_trunc_sat_f64_u(cy)
	goto q
d:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bA
	Fn9162(m, b+576, b+464, 244960, 3649776)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto s
t:
	i = base.I32_trunc_sat_f64_u(cA)
	goto u
e:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bG
	Fn9162(m, b+576, b+416, 244960, 3649848)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto w
x:
	k = base.I32_trunc_sat_f64_u(cC)
	goto y
f:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bM
	Fn9162(m, b+576, b+368, 264528, 3649920)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto A
R:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = base.I32_trunc_sat_f64_u(cE)
	goto D
g:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	Fn9162(m, b+576, b+288, 281312, 3650064)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto F
G:
	p = base.I32_trunc_sat_f64_u(cG)
	goto H
h:
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b8
	Fn9162(m, b+576, b+208, 245536, 3650136)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto J
L:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	aj = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if co == 7 {
		goto S
	}
	t = aj
T:
	if t == 0 {
		u = aj
		goto U
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bi
U:
	if u == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[9])))
	if int32(uint32(C)>>16) != u {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ak = c + bj
	al = C & 65535
	am = al << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cp
	cM = *(*float64)(unsafe.Add(a, uint32(ak+am+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cM
k:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	Fn10157(m, b+608, b+112, 262416, 3650640)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if bm == 0 {
		goto R
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	Fn9166(m, b+592, b+96, 352, b+80, 3650712, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto Q
M:
	r = base.I32_trunc_sat_f64_u(cJ)
	goto N
i:
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	Fn9162(m, b+576, b+64, 245536, 3650424)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto P
S:
	t = base.I32_trunc_sat_f64_u(cL)
	goto T
j:
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cr
	Fn9162(m, b+576, b+128, 245536, 3650568)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn95(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var am, b, an, ao, ap, g, f, c, k, aq, u, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, h, l, aC, e, v, aD, aE, aF, aG, aH int32
	var w, x, aI, aJ, aK, aL, n, aM, y, aN, aO, aP, z, o, aQ, A int32
	var aR, aS, aT, aU, p, aV, aW, B, aX, aY, aZ, q, a0, C, a1, a2 int32
	var a3, a4, a5, a6 int32
	var d, D, E, r, F, a7, a8, i, a9, G, j, ba, H, bb, I, bc int64
	var bd, J, K, be, bf, bg, bh, bi, bj, bk, bl, L, bm, bn, bo, bp int64
	var N, O, P, bq, br, bs, bt, bu, bv, bw, bx, by, bz, Q, R, bA int64
	var bB, bC, bD, bE, bF, bG, bH, S, bI, bJ, bK, T, U, bL, bM, bN int64
	var bO, bP, bQ, bR, V, bS, bT, bU, W, X, bV, bW, bX, bY, bZ, b0 int64
	var b1, Y, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, Z, ch, ci, cj, aa, ab, ck, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu int64
	var cv, cw, ac, t, s, ad, ae, af, cx, ag, ah, ai, aj, cy, cz, cA float64
	var cB, ak, cC, cD, al, cE, cF, cG, cH, cI float64
	am = m.G0
	b = am - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+912)) < 131073 {
		goto e
	}
	Fn8678(m, b+912)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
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
	ap = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, ap, 6)
	a = m.M
	c = g + f
	cv = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cv
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto n
	}
	Fn10056(m, f)
	a = m.M
n:
	cw = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = cw
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto o
	}
	Fn10056(m, f)
	a = m.M
o:
	ac = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ac
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto p
	}
	Fn10056(m, f)
	a = m.M
p:
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	aq = Fn10113(m, k+5813, f)
	a = m.M
	u = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(aq)
	Fn10056(m, f)
	a = m.M
	ar = Fn10113(m, k+5812, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(ar)
	Fn10056(m, f)
	a = m.M
	if r == 0 {
		goto q
	}
	if r != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		goto f
	}
q:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = F
g:
	G = 6
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	if at != 0 {
		j = G
		s = float64(87824)
		goto b
	}
	au = Fn9363(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	j = G
	s = base.F64_convert_i32_u(au)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j
	ba = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ba
	aw = Fn10113(m, k+8617, 0)
	a = m.M
	ad = base.F64_convert_i32_u(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ad
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	bb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bb
	Fn10157(m, b+880, b+592, 376, 5502624)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ad
	Fn10056(m, f)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if az != 7 {
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(I+-1) {
		goto r
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+864))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto c
	}
h:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bh
	h = b + 768
	l = b + 560
	aC = m.G0
	e = aC - 48
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if v == 6 {
		goto s
	}
	if v != 33 {
		goto t
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bj
	Fn8721(m, e+32, e+16)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bl
	Fn8779(m, h, e)
	a = m.M
i:
	m.G0 = e + 48
	L = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(L+-1) {
		goto u
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243928)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a8
	Fn10157(m, b+864, b+608, 731528, 5502480)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a9
	if i == 0 {
		goto g
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if i != 7 {
		j = i
		s = t
		goto b
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		j = i
		s = t
		goto b
	}
	goto g
d:
	Fn10017(m, 42, 243984)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	R = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = R
	bA = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	bC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	Fn9136(m, b+784, b+384, b+368, b+352, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bE
	cy = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cy
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bG
	Fn9120(m, b+832, 2)
	a = m.M
	cz = *(*float64)(unsafe.Add(a, uint32(b)+832))
	n = g + base.I32_trunc_sat_f64_u(cz)
	cA = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = cA
	bH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bH)
	aM = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aM)
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if y != 0 {
		goto v
	}
	aN = Fn10115(m, 731592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aN)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	bI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bK
	Fn9394(m, b+784, b+336, 2485536, b+320)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
w:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	U = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	bL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	bN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bO
	Fn9304(m, b+784, b+304, b+288, b+272)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bP
	cB = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cB
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	ak = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = base.I64_extend_i32_u(z) & 255
	Fn9120(m, b+784, 2)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bR
	cC = *(*float64)(unsafe.Add(a, uint32(b)+832))
	o = g + base.I32_trunc_sat_f64_u(cC)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = ak
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aQ)
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if A != 0 {
		goto x
	}
	aR = Fn10115(m, 731704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aR)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	bS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bU
	Fn9394(m, b+784, b+256, 2485752, b+240)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
y:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = W
	X = 4683475331628138496
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = X
	bV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	bX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bY
	Fn9304(m, b+784, b+224, b+208, b+192)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bZ
	cD = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cD
	b0 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b1
	aU = Fn10113(m, k+5814, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 6
	al = base.F64_convert_i32_u(aU)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = al
	Fn9120(m, b+816, 2)
	a = m.M
	cE = *(*float64)(unsafe.Add(a, uint32(b)+816))
	p = g + base.I32_trunc_sat_f64_u(cE)
	aV = 6
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = al
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aW)
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	if B != 0 {
		goto z
	}
	aX = Fn10115(m, 731728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aX)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	Fn9394(m, b+784, b+176, 2485824, b+160)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
A:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	Fn9304(m, b+784, b+144, b+128, b+112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cb
	cF = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cF
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cd
	Fn9120(m, b+784, 2)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cf
	cG = *(*float64)(unsafe.Add(a, uint32(b)+832))
	q = g + base.I32_trunc_sat_f64_u(cG)
	cH = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = cH
	cg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(cg)
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(a0)
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	if C != 0 {
		goto B
	}
	a1 = Fn10115(m, 731752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(a1)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	ch = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	Fn9394(m, b+784, b+96, 2485896, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
C:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	ab = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ab
	ck = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	cm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	Fn9304(m, b+784, b+64, b+48, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	co = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = co
	cI = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cI
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto D
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cs
	Fn10004(m, l0, b+16, b)
	a = m.M
E:
	m.G0 = b + 2960
	return
c:
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = K
	be = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	Fn9306(m, b+784, b+416, b+400)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto l
r:
	if I == 0 {
		goto c
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bd
	aA = Fn10003(m, b+576)
	a = m.M
	if aA != 0 {
		goto h
	}
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = *(*float64)(unsafe.Add(a, uint32(l)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+base.I32_trunc_sat_f64_u(cx))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(aF)>>4) & 1)
	goto i
t:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto i
j:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bp
	Fn10157(m, b+784, b+528, 376, 5502696)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	w = b + 752
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	x = *(*int32)(unsafe.Add(a, uint32(b+512)+8))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.B2i32(5 < x) & base.B2i32(x&-129 != 67))
	P = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(P+-1) {
		goto F
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto m
	}
	goto d
u:
	if L == 0 {
		goto k
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bn
	aG = Fn10003(m, b+544)
	a = m.M
	if aG == 0 {
		goto k
	}
	goto j
m:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bv
	Fn9306(m, b+784, b+480, b+464)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	Fn9306(m, b+784, b+448, b+432)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto l
F:
	if P == 0 {
		goto d
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = br
	aI = Fn10003(m, b+496)
	a = m.M
	if aI == 0 {
		goto d
	}
	goto m
v:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(y)
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(A)
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(B)
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(C)
	goto C
D:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	goto E
}
func Fn1718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aY, b, aZ, a0, a1, L, c, d, a2, n, z, a3, N, O, P, a4 int32
	var a5, a6, o, A, a7, Q, R, S, a8, a9, ba, p, B, bb, T, U int32
	var V, bc, bd, be, q, C, bf, W, X, Y, bg, bh, bi, r, D, bj int32
	var Z, aa, ab, bk, bl, bm, s, E, bn, ac, ad, ae, bo, bp, af, g int32
	var bq, t, F, br, ag, ah, ai, aj, bs, ak, h, bt, u, G, bu, al int32
	var am, an, ao, bv, ap, i, bw, v, H, bx, aq, ar, as, at, by, au int32
	var j, bz, w, I, bA, av, aw, ax, ay, bB, az, k, bC, x, J, bD int32
	var aA, aB, aC, aD, bE, aE, l, bF, y, K, bG, aF, aG, aH, aI, bH int32
	var bI, bJ, bK int32
	var aJ, bL, bM, e, aK, bN, bO, bP, bQ, aL, bR, bS, bT, bU, aM, bV int64
	var bW, bX, bY, aN, bZ, b0, b1, b2, aO, b3, b4, b5, b6, aP, b7, b8 int64
	var b9, ca, cb, aQ, cc, cd, ce, cf, cg, aR, ch, ci, cj, ck, cl, aS int64
	var cm, cn, co, cp, cq, aT, cr, cs, ct, cu, cv, aU, cw, cx, cy, cz int64
	var cA, aV, cB, cC, cD, cE, cF, cG, cH, cI int64
	var aW, aX, f, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU float64
	aY = m.G0
	b = aY - 2512
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aZ-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
c:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aJ+-1) {
		goto w
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 517832)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(e) == 0 {
		goto x
	}
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if e == 7 {
		goto y
	}
	d = L
z:
	if d == 0 {
		n = L
		goto A
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	n = a2
A:
	if n == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[19])))
	if int32(uint32(z)>>16) != n {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	N = c + a3
	O = z & 65535
	P = O << 3
	*(*int64)(unsafe.Add(a, uint32(N+P+z&65528)+8)) = 0
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))) = uint8(a4)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aL
	if d != 0 {
		goto C
	}
	o = 0
D:
	if o == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[20])))
	if int32(uint32(A)>>16) != o {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	Q = c + a7
	R = A & 65535
	S = R << 3
	*(*int64)(unsafe.Add(a, uint32(Q+S+A&65528)+8)) = 0
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))) = uint8(a8)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aM
	if d != 0 {
		goto F
	}
	p = 0
G:
	if p == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[21])))
	if int32(uint32(B)>>16) != p {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	T = c + bb
	U = B & 65535
	V = U << 3
	*(*int64)(unsafe.Add(a, uint32(T+V+B&65528)+8)) = 0
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))) = uint8(bc)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aN
	if d != 0 {
		goto I
	}
	q = 0
J:
	if q == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[22])))
	if int32(uint32(C)>>16) != q {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	W = c + bf
	X = C & 65535
	Y = X << 3
	*(*int64)(unsafe.Add(a, uint32(W+Y+C&65528)+8)) = 0
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))) = uint8(bg)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aO
	if d != 0 {
		goto L
	}
	r = 0
M:
	if r == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[23])))
	if int32(uint32(D)>>16) != r {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	Z = c + bj
	aa = D & 65535
	ab = aa << 3
	*(*int64)(unsafe.Add(a, uint32(Z+ab+D&65528)+8)) = 0
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))) = uint8(bk)
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aP
	if d != 0 {
		goto O
	}
	s = 0
P:
	if s == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[24])))
	if int32(uint32(E)>>16) != s {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ac = c + bn
	ad = E & 65535
	ae = ad << 3
	*(*int64)(unsafe.Add(a, uint32(ac+ae+E&65528)+8)) = 0
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))) = uint8(bo)
Q:
	af = 0
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cb == 7 {
		goto R
	}
	g = af
S:
	if g == 0 {
		t = af
		goto T
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	t = bq
T:
	if t == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[25])))
	if int32(uint32(F)>>16) != t {
		goto l
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	br = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ag = c + br
	ah = F & 65535
	ai = 3
	aj = ah << (uint(ai) % 32)
	cK = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(ag+aj+F&65528)+8)) = cK
	*(*uint8)(unsafe.Add(a, uint32(ag+ah+aj&524224))) = uint8(aQ)
	if uint32(base.I32_wrap_i64(aQ)) < uint32(ai) {
		goto m
	}
	Fn10056(m, g)
	a = m.M
m:
	ak = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cg == 7 {
		goto U
	}
	h = ak
V:
	if h == 0 {
		u = ak
		goto W
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	u = bt
W:
	if u == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[26])))
	if int32(uint32(G)>>16) != u {
		goto n
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	al = c + bu
	am = G & 65535
	an = 3
	ao = am << (uint(an) % 32)
	cM = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(al+ao+G&65528)+8)) = cM
	*(*uint8)(unsafe.Add(a, uint32(al+am+ao&524224))) = uint8(aR)
	if uint32(base.I32_wrap_i64(aR)) < uint32(an) {
		goto o
	}
	Fn10056(m, h)
	a = m.M
o:
	ap = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l2)))
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cl == 7 {
		goto X
	}
	i = ap
Y:
	if i == 0 {
		v = ap
		goto Z
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	v = bw
Z:
	if v == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[27])))
	if int32(uint32(H)>>16) != v {
		goto p
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aq = c + bx
	ar = H & 65535
	as = 3
	at = ar << (uint(as) % 32)
	cO = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(aq+at+H&65528)+8)) = cO
	*(*uint8)(unsafe.Add(a, uint32(aq+ar+at&524224))) = uint8(aS)
	if uint32(base.I32_wrap_i64(aS)) < uint32(as) {
		goto q
	}
	Fn10056(m, i)
	a = m.M
q:
	au = 0
	cP = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cq == 7 {
		goto aa
	}
	j = au
ab:
	if j == 0 {
		w = au
		goto ac
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	w = bz
ac:
	if w == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[28])))
	if int32(uint32(I)>>16) != w {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	av = c + bA
	aw = I & 65535
	ax = 3
	ay = aw << (uint(ax) % 32)
	cQ = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(av+ay+I&65528)+8)) = cQ
	*(*uint8)(unsafe.Add(a, uint32(av+aw+ay&524224))) = uint8(aT)
	if uint32(base.I32_wrap_i64(aT)) < uint32(ax) {
		goto s
	}
	Fn10056(m, j)
	a = m.M
s:
	az = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cv == 7 {
		goto ad
	}
	k = az
ae:
	if k == 0 {
		x = az
		goto af
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	x = bC
af:
	if x == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[29])))
	if int32(uint32(J)>>16) != x {
		goto t
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aA = c + bD
	aB = J & 65535
	aC = 3
	aD = aB << (uint(aC) % 32)
	cS = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(aA+aD+J&65528)+8)) = cS
	*(*uint8)(unsafe.Add(a, uint32(aA+aB+aD&524224))) = uint8(aU)
	if uint32(base.I32_wrap_i64(aU)) < uint32(aC) {
		goto u
	}
	Fn10056(m, k)
	a = m.M
u:
	aE = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cA == 7 {
		goto ag
	}
	l = aE
ah:
	if l == 0 {
		y = aE
		goto ai
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	y = bF
ai:
	if y == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[30])))
	if int32(uint32(K)>>16) != y {
		goto v
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aF = c + bG
	aG = K & 65535
	aH = 3
	aI = aG << (uint(aH) % 32)
	cU = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(aF+aI+K&65528)+8)) = cU
	*(*uint8)(unsafe.Add(a, uint32(aF+aG+aI&524224))) = uint8(aV)
	if uint32(base.I32_wrap_i64(aV)) < uint32(aH) {
		goto b
	}
	Fn10056(m, l)
	a = m.M
b:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cG
	Fn9552(m, b+2496, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cI
	m.G0 = b + 2512
	return
w:
	if aJ == 0 {
		goto e
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bM
	a1 = Fn10003(m, b+400)
	a = m.M
	if a1 == 0 {
		goto e
	}
	goto d
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	d = base.I32_trunc_sat_f64_u(f)
	goto z
f:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bQ
	Fn9166(m, b+2496, b+384, 149184, b+368, 4429248, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto B
C:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	o = a6
	goto D
g:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bU
	Fn9166(m, b+2496, b+352, 511360, b+336, 4429320, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto E
F:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	p = ba
	goto G
h:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bY
	Fn9166(m, b+2496, b+320, 517792, b+304, 4429392, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto H
I:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	q = be
	goto J
i:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	Fn9166(m, b+2496, b+288, 482320, b+272, 4429464, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto K
L:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	r = bi
	goto M
j:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	Fn9166(m, b+2496, b+256, 514464, b+240, 4429536, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto N
O:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	s = bm
	goto P
k:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ca
	Fn9166(m, b+2496, b+224, 513840, b+208, 4429608, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto Q
R:
	g = base.I32_trunc_sat_f64_u(cJ)
	goto S
l:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cf
	Fn9166(m, b+2496, b+192, 149184, b+176, 4429680, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto m
U:
	h = base.I32_trunc_sat_f64_u(cL)
	goto V
n:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck
	Fn9166(m, b+2496, b+160, 517792, b+144, 4429752, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto o
X:
	i = base.I32_trunc_sat_f64_u(cN)
	goto Y
p:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cp
	Fn9166(m, b+2496, b+128, 511360, b+112, 4429824, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto q
aa:
	j = base.I32_trunc_sat_f64_u(cP)
	goto ab
r:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cu
	Fn9166(m, b+2496, b+96, 482320, b+80, 4429896, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto s
ad:
	k = base.I32_trunc_sat_f64_u(cR)
	goto ae
t:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cz
	Fn9166(m, b+2496, b+64, 514464, b+48, 4429968, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto u
ag:
	l = base.I32_trunc_sat_f64_u(cT)
	goto ah
v:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	Fn9166(m, b+2496, b+32, 513840, b+16, 4430040, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var ao, b, ap, aq, ar, as, at, au, av, aw, ax, k, ay, az, aA, d int32
	var aB, y, aC, q, aD, aE, aF, aG, aH, aI, r, aJ, aK int32
	var c, z, aL, aM, aN, aO, aP, A, B, C, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, D, a6, l, a7, a8, a9 int64
	var n, ba, bb, bc, bd, o, E, be, bf, bg, bh, bi, bj, bk, bl, F int64
	var bm, bn, G, bo, bp, H, bq, br, I, J, bs, bt, bu, p, K, L int64
	var N, O, bv, s, P, Q, R, S, bw, t, T, U, V, W, bx, u int64
	var X, Y, Z, aa, by, v, ab, ac, ad, ae, bz, w, af, ag, ah, ai int64
	var bA, x, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, aj, bN int64
	var bO, ak, bP, bQ, al, bR, bS, am int64
	var bT, bU, bV, bW, bX, bY, an, bZ, b0, b1, e, f, g, h, i, j float64
	var b2, b3, b4 float64
	ao = m.G0
	b = ao - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ap-(b+976)) < 131073 {
		goto j
	}
	Fn8678(m, b+976)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if z == 1 {
		A = z
		goto v
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aM
	Fn9067(m, b+752, b+512)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aO
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	A = aP
v:
	if base.I32_wrap_i64(A) != 4 {
		goto w
	}
	B = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	Fn9085(m, b+736, b+496)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aT
	Fn9070(m, b+752, 0, b+480, b+464)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aV
x:
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	Fn10157(m, b+944, b+448, 585704, 4522560)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if a0 != 1 {
		goto k
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if a1 != 1 {
		goto k
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_gt(bU, bV) != 0 {
		goto l
	}
y:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	d = aA + l1
	bY = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bY
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	be = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	Fn9870(m, b+912, b+400, b+384, b+368)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	an = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = base.I64_extend_i32_u(y) & 255
	bh = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if bh != 1 {
		goto m
	}
	if y&255 != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(an, bZ)
b:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bp
z:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	bq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	I = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	Fn9233(m, b+848, b+288, b+272)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = b1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	bs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	Fn10157(m, b+816, b+256, 585392, 4522632)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	Fn9920(m, b+752, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = p
	e = *(*float64)(unsafe.Add(a, uint32(b)+752))
	K = *(*int64)(unsafe.Add(a, uint32(b)+760))
	L = K + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto A
	}
	N = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(N) {
		goto B
	}
	O = N
C:
	s = O
n:
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = s
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Q = P + -1
	if 3 < uint64(Q) {
		goto d
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	R = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(R) {
		goto E
	}
	S = R
F:
	t = S
o:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	U = T + -1
	if 3 < uint64(U) {
		goto e
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto G
	}
	V = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(V) {
		goto H
	}
	W = V
I:
	u = W
p:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	h = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto f
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto J
	}
	Z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(Z) {
		goto K
	}
	aa = Z
L:
	v = aa
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	ab = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto g
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto M
	}
	ad = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ad) {
		goto N
	}
	ae = ad
O:
	w = ae
r:
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = w
	j = *(*float64)(unsafe.Add(a, uint32(l7)))
	af = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ag = af + -1
	if 3 < uint64(ag) {
		goto h
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto P
	}
	ah = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ah) {
		goto Q
	}
	ai = ah
R:
	x = ai
s:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	bB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	Fn9895(m, b+800, b+224, b+208, b+192, 6, b+560)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if bH != 1 {
		goto t
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if bI != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(b2, b3)
i:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bQ
u:
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	bR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	am = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn9233(m, l0, b+112, b+96)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
S:
	m.G0 = b + 3024
	return
a:
	return
w:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	bT = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(bT, float64(1))
	goto x
l:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ax + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	bW = *(*float64)(unsafe.Add(a, uint32(k)+8))
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	bX = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bX
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = D
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	Fn9870(m, b+896, b+80, b+64, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	ba = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto S
k:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	av = Fn10149(m, b+432, b+416)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 1 {
		goto y
	}
	goto l
m:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bl
	Fn9558(m, b+880, b+352, b+336)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if q < 6 {
		goto b
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(b0) == 0) != 0 {
		goto b
	}
	if q|128 == 195 {
		goto b
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	bm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	G = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	Fn9293(m, b+864, b+320, b+304)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto z
c:
	s = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto n
A:
	if base.F64_ge(e, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
T:
	bv = Fn9997(m, e)
	a = m.M
	s = bv
	goto n
B:
	O = 9221120237041090560
	goto C
d:
	t = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto o
D:
	if base.F64_ge(f, float64(0)) == 0 {
		goto U
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
U:
	bw = Fn9997(m, f)
	a = m.M
	t = bw
	goto o
E:
	S = 9221120237041090560
	goto F
e:
	u = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto p
G:
	if base.F64_ge(g, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
V:
	bx = Fn9997(m, g)
	a = m.M
	u = bx
	goto p
H:
	W = 9221120237041090560
	goto I
f:
	v = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
J:
	if base.F64_ge(h, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
W:
	by = Fn9997(m, h)
	a = m.M
	v = by
	goto q
K:
	aa = 9221120237041090560
	goto L
g:
	w = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto r
M:
	if base.F64_ge(i, float64(0)) == 0 {
		goto X
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
X:
	bz = Fn9997(m, i)
	a = m.M
	w = bz
	goto r
N:
	ae = 9221120237041090560
	goto O
h:
	x = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto s
P:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto h
	}
Y:
	bA = Fn9997(m, j)
	a = m.M
	x = bA
	goto s
Q:
	ai = 9221120237041090560
	goto R
t:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	Fn9558(m, b+784, b+176, b+160)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if r < 6 {
		goto i
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(b4) == 0) != 0 {
		goto i
	}
	if r|128 == 195 {
		goto i
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	bN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	ak = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	Fn9293(m, b+768, b+144, b+128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn2039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, aI, aJ, aK, aL, aM, aN, t, aO, aP, k, u, aQ, aR, l int64
	var v, aS, aT, H, aU, p, aV, aW, aX, aY, aZ, a0, I, a1, a2, a3 int64
	var a4, a5, a6, a7, J, d, K, L, a8, a9, ba, bb, N, bc, bd, O int64
	var be, P, Q, q, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, R, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, S, e, T, U, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, V, W, g, X, Y, Z int64
	var aa, bM, bN int64
	var bO, b, ab, w, x, bP, ac, bQ, ad, bR, r, bS, bT, n, bU, ae int32
	var bV, y, bW, af, bX, bY, ag, bZ, b0, b1, b2, ah, z, ai, b3, aj int32
	var ak, al, b4, A, b5, b6, B, f, b7, C, D, b8, b9, ca, am, an int32
	var ao, cb, cc, cd, ap, ce, cf, cg, ch, aq, E, ar, ci, as, at, au int32
	var cj, F, ck, cl, av, s, cm, aw, G, cn, co, cp, ax, ay, cq, h int32
	var i, o, cr, az, cs, aA, aB, ct, cu, cv, cw int32
	var cx, cy, cz, aC, aD, cA, aE, aF, cB, cC, cD, aG, aH float64
	_ = bT
	c = 0
	bO = m.G0
	b = bO - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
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
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ab != 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= x {
		goto r
	}
	t = -2251799813685248
s:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	n = x
i:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aP
	if n < 2 {
		u = -2251799813685248
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	k = *(*int64)(unsafe.Add(a, uint32(l1+bU)+176))
	if 18444492273895866367 < uint64(k) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
	y = n
k:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aR
	if y < 3 {
		v = -2251799813685248
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	l = *(*int64)(unsafe.Add(a, uint32(l1+bW)+184))
	if 18444492273895866367 < uint64(l) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
m:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aT
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = bY + w
	cx = *(*float64)(unsafe.Add(a, uint32(ag)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cx
	H = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	Fn10157(m, b+624, b+368, 6328, 4472016)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	Fn9870(m, b+544, b+352, b+336, b+320)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	Fn9115(m, b+608, b+304)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if b2 != 1 {
		B = bX
		f = w
		goto v
	}
	ah = w
w:
	z = l1 + 64
x:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ai
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if b3 == ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if a1 == 38 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
A:
	A = z
B:
	a2 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a3
	b5 = *(*int32)(unsafe.Add(a, _consts[31]))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if b6 == 1 {
		goto x
	}
	B = b5
	f = ah
v:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	Fn9150(m, b+576, b+288, b+272, B)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+608))
	D = C + base.I32_trunc_sat_f64_u(cz)
	b8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(b8) < 3 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 2 < uint32(b9) {
		goto D
	}
C:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = J
c:
	L = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(L+-1) {
		goto E
	}
	an = 1
	aC = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == an {
		goto n
	}
	h = f
	i = an
b:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = bD
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = i
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if o == 0 {
		goto e
	}
	cr = 0
	az = *(*int32)(unsafe.Add(a, _consts[32]))
	if az == cr {
		goto e
	}
	if uint32(o) < uint32(az) {
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, _consts[33]))
	aA = int32(uint32(o) >> 5)
	aB = cs + aA&134217472 + aA&224
	bK = *(*int64)(unsafe.Add(a, uint32(aB)))
	bL = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	if bK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(bL^-1) == 0 {
		goto e
	}
F:
	ct = *(*int32)(unsafe.Add(a, _consts[34]))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(o)>>9)))) = uint8(cu)
e:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
f:
	m.G0 = b + 704
	return
g:
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	Y = 4692869971292717056
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	aa = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	Fn9118(m, b+496, b+64, b+48, b+32, b+16)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn10015(m, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	Fn9150(m, b+560, b+112, b+96, av)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+608))
	G = aw + base.I32_trunc_sat_f64_u(cD)
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(cn) < 3 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if 2 < uint32(co) {
		goto H
	}
G:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(U+-1) {
		goto I
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+384))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto h
	}
	h = s
	i = 2
	goto b
p:
	E = l1 + 64
J:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ar
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if ci == ar {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if bp == 38 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
M:
	F = E
N:
	bq = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = br
	ck = *(*int32)(unsafe.Add(a, _consts[31]))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cl == 2 {
		goto J
	}
	av = ck
	s = aq
	goto o
q:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aN
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	switch ab + -1 {
	case 0:
		ah = ad
		goto w
	case 1:
		aq = ad
		goto p
	default:
	}
	bR = m.G0
	r = bR - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(r))) = 33554836
	bS = *(*int32)(unsafe.Add(a, _consts[35]))
	bT = Fn9991(m, bS, 33554854, r)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	j = *(*int64)(unsafe.Add(a, uint32(l1+bP)+168))
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
		n = x
		goto i
	}
	if j&4398046511104 == 0 {
		t = j
		goto s
	}
	ac = b + 672
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	n = bQ
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	y = n
	goto k
t:
	if k&4398046511104 == 0 {
		u = k
		goto j
	}
	ae = b + 560
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	y = bV
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto m
u:
	if l&4398046511104 == 0 {
		v = l
		goto l
	}
	af = b + 560
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	goto m
a:
	return
y:
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = b4
	goto A
z:
	cy = *(*float64)(unsafe.Add(a, uint32(z)))
	aj = base.I32_trunc_sat_f64_u(cy)
	if aj != 0 {
		goto O
	}
	ak = 2
P:
	*(*int32)(unsafe.Add(a, _consts[31])) = ak
	if aj != 0 {
		goto Q
	}
	al = l1 + 48
R:
	A = al
	goto B
O:
	ak = 1
	goto P
Q:
	al = z
	goto R
D:
	ca = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = *(*int64)(unsafe.Add(a, uint32(C+ca)+16))
	if d == 0 {
		K = 0
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		am = b + 512
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
n:
	if B != 2 {
		goto S
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	goto f
E:
	ao = 1
	if L == 0 {
		h = f
		i = ao
		goto b
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	cb = Fn10003(m, b+256)
	a = m.M
	if cb == 0 {
		h = f
		i = ao
		goto b
	}
	goto n
S:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if cc != 7 {
		goto T
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(cA) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto f
	}
T:
	N = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(N+-1) {
		goto U
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto g
	}
V:
	ap = C + f
	cB = *(*float64)(unsafe.Add(a, uint32(ap)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cB
	O = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	be = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	Fn10157(m, b+560, b+224, 455464, 4472088)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Q
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	bf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	Fn9933(m, b+416, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	Fn9115(m, b+560, b+128)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bo
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ch != 2 {
		av = 0
		s = f
		goto o
	}
	aq = f
	goto p
U:
	if N == 0 {
		goto g
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	cd = Fn10003(m, b+240)
	a = m.M
	if cd == 0 {
		goto g
	}
	goto V
K:
	cj = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = cj
	goto M
L:
	cC = *(*float64)(unsafe.Add(a, uint32(E)))
	as = base.I32_trunc_sat_f64_u(cC)
	if as != 0 {
		goto W
	}
	at = 2
X:
	*(*int32)(unsafe.Add(a, _consts[31])) = at
	if as != 0 {
		goto Y
	}
	au = l1 + 48
Z:
	F = au
	goto N
W:
	at = 1
	goto X
Y:
	au = E
	goto Z
H:
	cp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e = *(*int64)(unsafe.Add(a, uint32(aw+cp)+16))
	if e == 0 {
		T = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = T
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		ax = b + 384
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
h:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	goto f
I:
	ay = 2
	if U == 0 {
		h = s
		i = ay
		goto b
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	cq = Fn10003(m, b+80)
	a = m.M
	if cq == 0 {
		h = s
		i = ay
		goto b
	}
	goto h
	goto h
}
func Fn2147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var ao, b, ap, aq, ar, as, at, au, av, aw, ax, k, ay, az, aA, d int32
	var aB, y, aC, q, aD, aE, aF, aG, aH, aI, r, aJ, aK int32
	var c, z, aL, aM, aN, aO, aP, A, B, C, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, D, a6, l, a7, a8, a9 int64
	var n, ba, bb, bc, bd, o, E, be, bf, bg, bh, bi, bj, bk, bl, F int64
	var bm, bn, G, bo, bp, H, bq, br, I, J, bs, bt, bu, p, K, L int64
	var N, O, bv, s, P, Q, R, S, bw, t, T, U, V, W, bx, u int64
	var X, Y, Z, aa, by, v, ab, ac, ad, ae, bz, w, af, ag, ah, ai int64
	var bA, x, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, aj, bN int64
	var bO, ak, bP, bQ, al, bR, bS, am int64
	var bT, bU, bV, bW, bX, bY, an, bZ, b0, b1, e, f, g, h, i, j float64
	var b2, b3, b4 float64
	ao = m.G0
	b = ao - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ap-(b+976)) < 131073 {
		goto j
	}
	Fn8678(m, b+976)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if z == 1 {
		A = z
		goto v
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aM
	Fn9067(m, b+752, b+512)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aO
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	A = aP
v:
	if base.I32_wrap_i64(A) != 4 {
		goto w
	}
	B = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	Fn9085(m, b+736, b+496)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aT
	Fn9070(m, b+752, 0, b+480, b+464)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aV
x:
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	Fn10157(m, b+944, b+448, 585704, 4521408)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if a0 != 1 {
		goto k
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if a1 != 1 {
		goto k
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_gt(bU, bV) != 0 {
		goto l
	}
y:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	d = aA + l1
	bY = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bY
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	be = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	Fn9870(m, b+912, b+400, b+384, b+368)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	an = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = base.I64_extend_i32_u(y) & 255
	bh = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if bh != 1 {
		goto m
	}
	if y&255 != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(an, bZ)
b:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bp
z:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	bq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	I = 4687689759697403904
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	Fn9233(m, b+848, b+288, b+272)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = b1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	bs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	Fn10157(m, b+816, b+256, 585336, 4521480)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	Fn9934(m, b+752, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = p
	e = *(*float64)(unsafe.Add(a, uint32(b)+752))
	K = *(*int64)(unsafe.Add(a, uint32(b)+760))
	L = K + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto A
	}
	N = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(N) {
		goto B
	}
	O = N
C:
	s = O
n:
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = s
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Q = P + -1
	if 3 < uint64(Q) {
		goto d
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	R = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(R) {
		goto E
	}
	S = R
F:
	t = S
o:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	U = T + -1
	if 3 < uint64(U) {
		goto e
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto G
	}
	V = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(V) {
		goto H
	}
	W = V
I:
	u = W
p:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	h = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto f
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto J
	}
	Z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(Z) {
		goto K
	}
	aa = Z
L:
	v = aa
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	ab = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto g
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto M
	}
	ad = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ad) {
		goto N
	}
	ae = ad
O:
	w = ae
r:
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = w
	j = *(*float64)(unsafe.Add(a, uint32(l7)))
	af = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ag = af + -1
	if 3 < uint64(ag) {
		goto h
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto P
	}
	ah = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ah) {
		goto Q
	}
	ai = ah
R:
	x = ai
s:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	bB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	Fn9895(m, b+800, b+224, b+208, b+192, 6, b+560)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if bH != 1 {
		goto t
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if bI != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(b2, b3)
i:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bQ
u:
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	bR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	am = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn9233(m, l0, b+112, b+96)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
S:
	m.G0 = b + 3024
	return
a:
	return
w:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	bT = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(bT, float64(1))
	goto x
l:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ax + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	bW = *(*float64)(unsafe.Add(a, uint32(k)+8))
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	bX = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bX
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = D
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	Fn9870(m, b+896, b+80, b+64, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	ba = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto S
k:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	av = Fn10149(m, b+432, b+416)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 1 {
		goto y
	}
	goto l
m:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bl
	Fn9558(m, b+880, b+352, b+336)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if q < 6 {
		goto b
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(b0) == 0) != 0 {
		goto b
	}
	if q|128 == 195 {
		goto b
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	bm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	G = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	Fn9293(m, b+864, b+320, b+304)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto z
c:
	s = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto n
A:
	if base.F64_ge(e, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
T:
	bv = Fn9997(m, e)
	a = m.M
	s = bv
	goto n
B:
	O = 9221120237041090560
	goto C
d:
	t = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto o
D:
	if base.F64_ge(f, float64(0)) == 0 {
		goto U
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
U:
	bw = Fn9997(m, f)
	a = m.M
	t = bw
	goto o
E:
	S = 9221120237041090560
	goto F
e:
	u = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto p
G:
	if base.F64_ge(g, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
V:
	bx = Fn9997(m, g)
	a = m.M
	u = bx
	goto p
H:
	W = 9221120237041090560
	goto I
f:
	v = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
J:
	if base.F64_ge(h, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
W:
	by = Fn9997(m, h)
	a = m.M
	v = by
	goto q
K:
	aa = 9221120237041090560
	goto L
g:
	w = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto r
M:
	if base.F64_ge(i, float64(0)) == 0 {
		goto X
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
X:
	bz = Fn9997(m, i)
	a = m.M
	w = bz
	goto r
N:
	ae = 9221120237041090560
	goto O
h:
	x = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto s
P:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto h
	}
Y:
	bA = Fn9997(m, j)
	a = m.M
	x = bA
	goto s
Q:
	ai = 9221120237041090560
	goto R
t:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	Fn9558(m, b+784, b+176, b+160)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if r < 6 {
		goto i
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(b4) == 0) != 0 {
		goto i
	}
	if r|128 == 195 {
		goto i
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	bN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	ak = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	Fn9293(m, b+768, b+144, b+128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn2805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aJ, b, aK, aL, aM, aN, aO, aP, aQ, aR, K, aS, L, c, d, aT int32
	var r, A, aU, N, O, P, aV, aW, Q, j, aX, s, B, aY, R, S int32
	var T, U, aZ, V, k, a0, t, C, a1, W, X, Y, Z, a2, a3, a4 int32
	var a5, a6, u, D, a7, aa, ab, ac, ad, a8, a9, ae, l, v, ba, f int32
	var af, bb, bc, bd, be, bf, bg, bh, bi, w, E, bj, ag, ah, ai, aj int32
	var bk, bl, x, F, bm, ak, al, am, an, bn, bo, bp, bq int32
	var e, ao, br, bs, bt, bu, bv, bw, n, bx, by, o, bz, bA, i, ap int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, y, bU, bV, bW, bX, aq, bY, bZ, b0, b1, b2, ar, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, as, at, au, cb, G, av, aw, ax, cc int64
	var H, ay, az, aA, cd, I, aB, aC, ce, cf, aD, cg, ch, ci, cj, aE int64
	var ck, cl, cm, cn, aF int64
	var co, cp, g, h, p, q, z, cq, cr, aG, cs, J, ct, cu, aH, aI float64
	var cv, cw float64
	aJ = m.G0
	b = aJ - 2672
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aK-(b+576)) < 131073 {
		goto f
	}
	Fn8678(m, b+576)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ao == e {
		goto g
	}
	if ao != 7 {
		goto z
	}
	co = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(co) == 0 {
		goto g
	}
z:
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bs
	Fn10157(m, b+2656, b+424, 263320, 2997456)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+2664))
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	Fn10157(m, b+560, b+408, 139232, 2997528)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	Fn10157(m, b+2656, b+392, 262312, 2997600)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	g = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = by
	Fn10157(m, b+2656, b+376, 263336, 2997672)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	h = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	Fn10157(m, b+544, b+360, 263352, 2997744)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	q = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if aN != 2 {
		goto h
	}
	K = base.I32_trunc_sat_f64_u(cp)
	if K != 0 {
		goto A
	}
	z = float64(0)
i:
	if base.I32_wrap_i64(i) == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = p
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if i == 7 {
		goto C
	}
	d = L
D:
	if d == 0 {
		r = L
		goto E
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	r = aT
E:
	if r == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[36])))
	if int32(uint32(A)>>16) != r {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	N = c + aU
	O = A & 65535
	P = O << 3
	*(*float64)(unsafe.Add(a, uint32(N+P+A&65528)+8)) = z
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))) = uint8(aV)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = g
	Q = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bH == 7 {
		goto G
	}
	j = Q
H:
	if j == 0 {
		s = Q
		goto I
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	s = aX
I:
	if s == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[37])))
	if int32(uint32(B)>>16) != s {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	R = c + aY
	S = B & 65535
	T = 3
	U = S << (uint(T) % 32)
	*(*float64)(unsafe.Add(a, uint32(R+U+B&65528)+8)) = g
	*(*uint8)(unsafe.Add(a, uint32(R+S+U&524224))) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < uint32(T) {
		goto l
	}
	Fn10056(m, j)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = h
	V = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bM == 7 {
		goto J
	}
	k = V
K:
	if k == 0 {
		t = V
		goto L
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	t = a0
L:
	if t == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[38])))
	if int32(uint32(C)>>16) != t {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	W = c + a1
	X = C & 65535
	Y = 3
	Z = X << (uint(Y) % 32)
	*(*float64)(unsafe.Add(a, uint32(W+Z+C&65528)+8)) = h
	*(*uint8)(unsafe.Add(a, uint32(W+X+Z&524224))) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < uint32(Y) {
		goto n
	}
	Fn10056(m, k)
	a = m.M
n:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bS
	Fn9067(m, b+2656, b+232)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+2664))
	if a4 != 4 {
		goto M
	}
	Fn9010(m, b+2656, 1, float64(0), aG)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	J = cs
	y = bT
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = J
	if d != 0 {
		goto O
	}
	u = 0
P:
	if u == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[39])))
	if int32(uint32(D)>>16) != u {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aa = c + a7
	ab = D & 65535
	ac = 3
	ad = ab << (uint(ac) % 32)
	*(*float64)(unsafe.Add(a, uint32(aa+ad+D&65528)+8)) = J
	*(*uint8)(unsafe.Add(a, uint32(aa+ab+ad&524224))) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < uint32(ac) {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	ae = c + a9
	ct = *(*float64)(unsafe.Add(a, uint32(ae)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ct
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	bY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bY
	l = b + 464
	v = b + 184
	ba = m.G0
	f = ba - 48
	m.G0 = f
	af = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if af == 6 {
		goto Q
	}
	if af != 33 {
		goto R
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b0
	Fn8721(m, f+32, f+16)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = b2
	Fn8779(m, l, f)
	a = m.M
q:
	m.G0 = f + 48
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(ar+-1) {
		goto S
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto r
	}
s:
	Fn10017(m, 42, 243456)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
B:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
h:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	aS = Fn10129(m, b+344, 139328, 6)
	a = m.M
	z = base.F64_convert_i32_s(aS)
	goto i
A:
	if K != 1 {
		goto h
	}
	z = float64(1)
	goto i
C:
	d = base.I32_trunc_sat_f64_u(p)
	goto D
j:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bG
	Fn9166(m, b+2656, b+328, 124552, b+312, 2997816, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto F
G:
	j = base.I32_trunc_sat_f64_u(cq)
	goto H
k:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bL
	Fn9166(m, b+2656, b+296, 262312, b+280, 2997888, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto l
J:
	k = base.I32_trunc_sat_f64_u(cr)
	goto K
m:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	Fn9166(m, b+2656, b+264, 125896, b+248, 2997960, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto n
M:
	J = base.F64_neg(aG)
	y = 1
	goto N
O:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	u = a6
	goto P
o:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bX
	Fn9166(m, b+2656, b+216, 125880, b+200, 2998032, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto p
Q:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = *(*float64)(unsafe.Add(a, uint32(v)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+base.I32_trunc_sat_f64_u(cu))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(bd)>>4) & 1)
	goto q
R:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto q
r:
	Fn9120(m, b+512, 3)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	Fn10157(m, b+496, b+152, 376, 2998104)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	Fn9306(m, b+2656, b+136, b+120)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	as = o + -1
	if 3 < uint64(as) {
		goto b
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto T
	}
	at = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(at) {
		goto U
	}
	au = at
V:
	G = au
t:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	av = ap + -1
	if 3 < uint64(av) {
		goto c
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto W
	}
	aw = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(aw) {
		goto X
	}
	ax = aw
Y:
	H = ax
u:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = H
	ay = n + -1
	if 3 < uint64(ay) {
		goto d
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto Z
	}
	az = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(az) {
		goto aa
	}
	aA = az
ab:
	I = aA
v:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	ce = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	Fn9895(m, b+480, b+104, b+88, b+72, 3, b+440)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = p
	if d != 0 {
		goto ac
	}
	w = 0
ad:
	if w == 0 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[40])))
	if int32(uint32(E)>>16) != w {
		goto w
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	bj = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ag = c + bj
	ah = E & 65535
	ai = 3
	aj = ah << (uint(ai) % 32)
	cv = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(ag+aj+E&65528)+8)) = cv
	*(*uint8)(unsafe.Add(a, uint32(ag+ah+aj&524224))) = uint8(aD)
	if uint32(base.I32_wrap_i64(aD)) < uint32(ai) {
		goto x
	}
	Fn10056(m, d)
	a = m.M
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = p
	if d != 0 {
		goto ae
	}
	x = 0
af:
	if x == 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[41])))
	if int32(uint32(F)>>16) != x {
		goto y
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	bm = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ak = c + bm
	al = F & 65535
	am = 3
	an = al << (uint(am) % 32)
	cw = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(ak+an+F&65528)+8)) = cw
	*(*uint8)(unsafe.Add(a, uint32(ak+al+an&524224))) = uint8(aE)
	if uint32(base.I32_wrap_i64(aE)) < uint32(am) {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	m.G0 = b + 2672
	return
S:
	if ar == 0 {
		goto s
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b4
	be = Fn10003(m, b+168)
	a = m.M
	if be == 0 {
		goto s
	}
	goto r
b:
	G = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto t
T:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
ag:
	cb = Fn9997(m, h)
	a = m.M
	G = cb
	goto t
U:
	au = 9221120237041090560
	goto V
c:
	H = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto u
W:
	if base.F64_ge(q, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto c
	}
ah:
	cc = Fn9997(m, q)
	a = m.M
	H = cc
	goto u
X:
	ax = 9221120237041090560
	goto Y
d:
	I = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto v
Z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
ai:
	cd = Fn9997(m, g)
	a = m.M
	I = cd
	goto v
aa:
	aA = 9221120237041090560
	goto ab
ac:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = bi
	goto ad
w:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	Fn9166(m, b+2656, b+56, 262960, b+40, 2998176, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto x
ae:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	x = bl
	goto af
y:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cn
	Fn9166(m, b+2656, b+24, 262944, b+8, 2998248, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, Y, Z, h, d, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, k, q, e, ao, ap, r, aq, ar, as, at, au, av int32
	var aw, ax, ay, l, s, f, az, aA, t, aB, aC, aD, i, j, u, v int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, n, w, g, aM, aN, x, aO, aP int32
	var aQ int32
	var c, aR, aS, aT, aU, aV, aW, aX, aY, aZ, y, a0, a1, a2, a3, z int64
	var A, B, a4, a5, a6, a7, a8, a9, ba, C, bb, D, bc, bd, E, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, F, bn, bo, bp, bq, br, bs, bt int64
	var G, bu, o, bv, bw, H, bx, by, bz, bA, bB, I, bC, bD, bE, bF int64
	var bG, J, bH, bI, bJ, bK, bL, bM, bN, K, bO, L, bP, bQ, N, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, O int64
	var P, b0, Q, R, b1, b2, b3, b4, b5, b6, S, T, b7, b8, b9, ca float64
	var cb, cc, p, U, cd, ce, cf, cg, ch, ci, V, W, cj float64
	X = m.G0
	b = X - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+960)) < 131073 {
		goto d
	}
	Fn8678(m, b+960)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	P = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	b0 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = b0
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aT
	Fn10157(m, b+912, b+592, 3152, 5556840)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aV
	Fn10157(m, b+896, b+576, 97528, 5556912)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	Fn9886(m, b+672, b+560, b+544)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(y+-1) {
		goto h
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+672))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto c
	}
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 3024
	return
a:
	return
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	Fn10157(m, b+944, b+512, 710344, 5556984)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if af != 72 {
		goto i
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ag = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(b1))+12))
	if ag == 0 {
		goto j
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	Fn10157(m, b+880, b+320, 111680, 5557056)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	b2 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	Fn10157(m, b+3008, b+304, 725056, 5557128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	Fn10157(m, b+832, b+288, 3152, 5557200)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	Fn10157(m, b+3008, b+272, 97528, 5557272)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	b5 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	b6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	bb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	Fn10157(m, b+784, b+256, 721672, 5557344)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(D+-1) {
		goto k
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+784))
	T = float64(0)
	k = base.F64_gt(S, T) | base.F64_lt(S, T) ^ 1
e:
	q = 5
	Fn9120(m, b+768, q)
	a = m.M
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	e = h + base.I32_trunc_sat_f64_u(b7)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(al)
	ao = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ba)
	ap = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = b3
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694544596221296640
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = b4
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = b5
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = base.F64_convert_i32_u(k)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	if r != 0 {
		goto l
	}
	aq = Fn10115(m, 750864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aq)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	be = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	Fn9394(m, b+3008, b+224, 2495256, b+208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
m:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	Fn9870(m, b+3008, b+192, b+176, b+160)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
h:
	if y == 0 {
		goto c
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a1
	ad = Fn10003(m, b+528)
	a = m.M
	if ad != 0 {
		goto b
	}
	goto c
i:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	Fn10157(m, b+768, b+496, 111680, 6299232)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ce
	J = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	bH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	Fn10157(m, b+3008, b+480, 725056, 6299304)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cf = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	Fn10157(m, b+736, b+464, 3152, 6299376)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	Fn10157(m, b+3008, b+448, 97528, 6299448)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cg = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	ch = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ch
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	ci = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	Fn10157(m, b+704, b+432, 721672, 6299520)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(L+-1) {
		goto n
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+704))
	W = float64(0)
	n = base.F64_gt(V, W) | base.F64_lt(V, W) ^ 1
f:
	w = 5
	Fn9120(m, b+688, w)
	a = m.M
	cj = *(*float64)(unsafe.Add(a, uint32(b)+688))
	g = h + base.I32_trunc_sat_f64_u(cj)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(aJ)
	aM = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bN)
	aN = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cf
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694544596221296640
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = cg
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = ci
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = base.F64_convert_i32_u(n)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	if x != 0 {
		goto o
	}
	aO = Fn10115(m, 907296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aO)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	bR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bT
	Fn9394(m, b+3008, b+400, 5557704, b+384)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
p:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bZ
	Fn9870(m, b+928, b+368, b+352, b+336)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = P
	F = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	b8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	bn = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bn
	Fn10157(m, b+864, b+144, 725056, 5557416)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	Fn10157(m, b+848, b+128, 3152, 5557488)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	Fn10157(m, b+3008, b+112, 97528, 5557560)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	cb = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cb
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = G
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	cc = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	bu = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	Fn10157(m, b+3008, b+96, 721672, 5557632)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	o = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = p
	if 1 < uint64(o+-1) {
		goto q
	}
	U = float64(0)
	l = base.F64_gt(p, U) | base.F64_lt(p, U) ^ 1
g:
	s = 5
	Fn9120(m, b+800, s)
	a = m.M
	cd = *(*float64)(unsafe.Add(a, uint32(b)+800))
	f = h + base.I32_trunc_sat_f64_u(cd)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aw)
	az = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bt)
	aA = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = b9
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694544596221296640
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = ca
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cc
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(l)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	if t != 0 {
		goto r
	}
	aB = Fn10115(m, 750920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aB)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	bx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	Fn9394(m, b+3008, b+64, 2495328, b+48)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
s:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	i = Fn10049(m, aD, 72)
	a = m.M
	j = h + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	u = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	bA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	Fn10109(m, i, v, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(i)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	bC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	Fn9301(m, b+3008, b+u, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
k:
	if base.B2i32(D == 0) != 0 {
		k = 1
		goto e
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	an = Fn10003(m, b+240)
	a = m.M
	k = base.B2i32(an == 0)
	goto e
l:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto m
q:
	if base.B2i32(o == 0) != 0 {
		l = 1
		goto g
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	ay = Fn10003(m, b+80)
	a = m.M
	l = base.B2i32(ay == 0)
	goto g
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto s
n:
	if base.B2i32(L == 0) != 0 {
		n = 1
		goto f
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	aL = Fn10003(m, b+416)
	a = m.M
	n = base.B2i32(aL == 0)
	goto f
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(x)
	goto p
}
func Fn2844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, az, aA, d, B, q, e, C, aB, aC, D int32
	var aD, r, aE, aF, aG, E, aH, aI, F, l, aJ, n, s, aK, G, H int32
	var I, aL, aM, aN, o, k, aO, J, t, j, aP, aQ, aR, K, L, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, N, a2, O, a3, a4, a5, a6 int32
	var c, a7, a8, a9, ba, P, Q, bb, bc, bd, be, f, bf, bg, bh, bi int64
	var g, R, S, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, T, U int64
	var bu, bv, bw, bx, by, bz, V, W, X, bA, Y, bB, bC, u, Z, aa int64
	var bD, bE, ab, ac, v, ad, p, h, w, ae, bF, bG, af, bH, bI, bJ int64
	var bK, bL, bM, ag, ah, bN, bO, bP, bQ, ai, aj, bR, bS, bT, bU, ak int64
	var al, bV, bW, bX, bY, am, an, bZ, ao, b0, b1, b2, i, b3, x, ap int64
	var b4, b5, y, z, b6, b7, aq, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, cm int64
	var cn, co, ar, as, cp, cq, cr, cs, ct, cu, at, cv, A, cw float64
	au = m.G0
	b = au - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(av-(b+816)) < 131073 {
		goto k
	}
	Fn8678(m, b+816)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
k:
	c = 0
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
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a8
	Fn10157(m, b+800, b+512, 268120, 6101304)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ba
	Fn10157(m, b+784, b+496, 143416, 6101376)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	cn = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+792)))
	if Q == 72 {
		goto s
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bc
	Fn9115(m, b+768, b+480)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = be
	Fn10116(m, b+464)
	a = m.M
s:
	aA = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	B = base.I32_trunc_sat_f64_u(cn)
	q = d + B
	e = aA
t:
	if Q != 72 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C <= e {
		goto c
	}
	if uint32(C) <= uint32(e) {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aB) <= uint32(e) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+aC+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
e:
	X = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = X
	bA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bA
	if base.I32_wrap_i64(X) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(B)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	Fn9424(m, b+736, b+320, e)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
w:
	o = e + 1
f:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bC
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = u
	Z = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	k = base.I32_wrap_i64(Z)
	if uint32(k+-80) < 12 {
		w = u
		goto l
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aa = 0
	if k == 72 {
		p = aa
		goto m
	}
	if k == 195 {
		p = aa
		goto m
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bE
	Fn9115(m, b+656, b+304)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	Fn10116(m, b+288)
	a = m.M
	ct = *(*float64)(unsafe.Add(a, uint32(b)+736))
	J = base.I32_trunc_sat_f64_u(ct)
	v = *(*int64)(unsafe.Add(a, uint32(b)+744))
	ad = v & 4294967295
	if ad != 0 {
		goto n
	}
	if J != 0 {
		goto n
	}
	p = v
m:
	if k != 72 {
		w = p
		goto l
	}
	t = base.I32_trunc_sat_f64_u(cs)
	j = d + t
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if aP == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aQ == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+aR)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
h:
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = an
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bZ
	if base.I32_wrap_i64(an) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(t)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b0
	Fn9424(m, b+704, b+272, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
y:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b2
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aZ) < 2 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(a0) < 2 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+a1)+8))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto z
	}
	A = base.F64_reinterpret_i64(i)
	y = 1
o:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = A
	z = p
p:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b7
	O = 0
	aq = z
A:
	if aq != 0 {
		goto B
	}
	if O == 0 {
		goto C
	}
B:
	Fn10117(m)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	Fn9116(m, b+656, b+80)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
C:
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn10157(m, b+656, b+64, 463512, 6101448)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ce
	cw = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cw
	cf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	Fn10157(m, b+672, b+48, 183536, 6101520)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	Fn9870(m, b+656, b+32, b+16, b)
	a = m.M
	a6 = m.ExcPending
	if a6 == 0 {
		e = o
		goto t
	}
a:
	return
d:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = W
	goto e
c:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if bl != 0 {
		goto D
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(cp) == 0 {
		goto E
	}
D:
	Fn10117(m)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bn
	Fn9116(m, b+656, b+416)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
E:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bp
	F = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bq == 7 {
		goto F
	}
	l = F
G:
	if l == 0 {
		n = F
		goto H
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = aJ
H:
	if n == 0 {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[46])))
	if int32(uint32(s)>>16) != n {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	G = d + aK
	H = s & 65535
	I = H << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	cr = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cr
I:
	T = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bz
	Fn9876(m, b+656, b+384, b+368, b+352, b+336)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2864
	return
u:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	Fn9207(m, b+656, b+448)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bi
	co = *(*float64)(unsafe.Add(a, uint32(b)+768))
	r = d + base.I32_trunc_sat_f64_u(co)
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aE) < 3 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aF) <= 2 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+aG)+16))
	if g == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(g) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
j:
	S = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(S+-1) {
		goto K
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+624))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) != 1 {
		o = e
		goto f
	}
	goto c
v:
	if f&4398046511104 != 0 {
		D = b + 656
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
i:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	goto j
J:
	if g&4398046511104 != 0 {
		E = b + 624
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto j
K:
	if S == 0 {
		o = e
		goto f
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	aH = Fn10003(m, b+432)
	a = m.M
	if aH == 0 {
		o = e
		goto f
	}
	goto c
F:
	l = base.I32_trunc_sat_f64_u(cq)
	goto G
q:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bt
	Fn9162(m, b+656, b+400, 872176, 6101592)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto I
g:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = am
	goto h
r:
	if L != 67 {
		goto L
	}
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	bR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn9060(m, b+656, b+112, b+96)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bU
	z = w
	goto p
M:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	bN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	Fn9060(m, b+656, b+176, b+160)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bQ
	goto r
n:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bI
	Fn9207(m, b+656, b+240)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	Fn9207(m, b+656, b+224)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bM
	O = base.B2i32(ad == 0) | base.B2i32(J != 0)
	aq = v
	goto A
l:
	L = k & -129
	if L == 67 {
		goto M
	}
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ae
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	Fn9878(m, b+720, b+208, b+192)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto r
x:
	if h&4398046511104 != 0 {
		K = b + 656
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
L:
	ak = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	bV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	Fn9878(m, b+656, b+144, b+128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bY
	z = w
	goto p
b:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(t)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b4
	Fn9424(m, b+656, b+256, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+656))
	A = cv
	y = b5
	goto o
z:
	if i&4398046511104 == 0 {
		goto N
	}
	N = b + 656
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	cu = *(*float64)(unsafe.Add(a, uint32(b)+656))
	at = cu
	x = b3
O:
	if base.I32_wrap_i64(x) != 0 {
		A = at
		y = x
		goto o
	}
	goto b
N:
	at = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	x = int64(uint64(i)>>43) & 255
	goto O
}
func Fn3804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var V, a, W, X, g, d, Y, Z, i, aa, ab, j, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, k, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var c, l, aF, n, o, aG, aH, aI, aJ, h, p, q, r, s, aK, aL int64
	var aM, aN, e, aO, aP, aQ, aR, aS, aT, aU, aV, t, aW, aX, u, v int64
	var w, x, aY, aZ, a0, a1, y, z, a2, a3, a4, a5, a6, a7, f, a8 int64
	var a9, ba, bb, bc, bd, A, B, be, bf, C, bg, bh, bi, bj, bk, bl int64
	var bm, D, bn, E, F, bo, bp, bq, br, bs, bt, G, bu, bv, H, I int64
	var bw, bx, J, by, bz, bA, bB, bC, bD, bE, bF, bG, K, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, L, bQ, N, O, bR, bS, bT, bU, P, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, Q, R, S, b6, b7, b8, T, U, b9, ca, cb, cc float64
	V = m.G0
	a = V - 3200
	m.G0 = a
	if 33030144 <= uint32(a+1152) {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(W-(a+1152)) < 131073 {
		goto d
	}
	Fn8678(m, a+1152)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	d = g + l1
	l = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	b4 = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = l
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aF
	Fn10157(m, a+1120, a+800, 710496, 5434224)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = n
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = o
	aG = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = n
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aJ
	Fn9874(m, a+1104, a+784, a+768, a+752)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if h == 0 {
		goto e
	}
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	i = base.I32_trunc_sat_f64_u(b5)
	if h != 7 {
		goto l
	}
	if i == 0 {
		goto e
	}
l:
	aa = *(*int32)(unsafe.Add(b, _consts[10]))
	ab = Fn10113(m, aa+7565, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_convert_i32_u(ab)
	j = base.I32_wrap_i64(h)
	if j == 81 {
		goto m
	}
	if j != 72 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(b, uint32(g+i)+12))
	if ac == 0 {
		goto o
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = p
	Fn10157(m, a+1024, a+592, 97256, 5437104)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = r
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aN
	Fn9870(m, a+1056, a+576, a+560, a+544)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
p:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aT
f:
	S = base.F64_convert_i32_u(l1)
	k = *(*int32)(unsafe.Add(b, uint32(a)+1080))
	if k == 81 {
		goto q
	}
	if k != 72 {
		goto r
	}
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	an = *(*int32)(unsafe.Add(b, uint32(g+base.I32_trunc_sat_f64_u(b6))+12))
	if an == 0 {
		goto s
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = A
	Fn10157(m, a+1008, a+256, 97264, 5437248)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bf
	b7 = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = b7
	C = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = C
	bg = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bg
	Fn10157(m, a+960, a+240, 710568, 5437320)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bm
	Fn9870(m, a+1040, a+224, a+208, a+192)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
t:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = br
g:
	P = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	cc = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = P
	aC = *(*int32)(unsafe.Add(b, uint32(d)))
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bX
	Fn3805(m, a+1104, aC, a+48, a+32)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aE == 0 {
		goto u
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b1
	Fn10004(m, l0, a+16, a)
	b = m.M
v:
	m.G0 = a + 3200
	return
a:
	return
h:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bd
	goto f
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = f
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f
	Fn9106(m, a+1056, a+640, a+624, a+608)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto h
e:
	Fn10017(m, 42, 97192)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	y = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = y
	Fn10157(m, a+992, a+480, 97256, 6289944)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a7
	Fn9870(m, a+1072, a+464, a+448, a+432)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
m:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aV
	Fn8778(m, a+864, a+736)
	b = m.M
	t = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if 1 < uint64(t+-1) {
		goto w
	}
	Q = *(*float64)(unsafe.Add(b, uint32(a)+864))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto i
	}
	goto b
o:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = e
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = e
	Fn8733(m, a+1056, a+528, a+512, a+496)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto p
i:
	u = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = u
	Fn10157(m, a+1024, a+704, 97256, 5437176)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = w
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a1
	Fn9870(m, a+1056, a+688, a+672, a+656)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
w:
	if t == 0 {
		goto b
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aX
	ag = Fn10003(m, a+720)
	b = m.M
	if ag == 0 {
		goto b
	}
	goto i
j:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bU
	goto g
c:
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = S
	L = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	cb = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = L
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bQ
	Fn10157(m, a+832, a+304, 710568, 5437608)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = O
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = N
	Fn9179(m, a+1040, a+288, a+272)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
r:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bG
	Fn10157(m, a+944, a+128, 97264, 6290016)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = ca
	K = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = K
	bH = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bH
	Fn10157(m, a+912, a+112, 710568, 6290088)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bN
	Fn9870(m, a+832, a+96, a+80, a+64)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bP
	goto g
q:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bt
	Fn8778(m, a+816, a+416)
	b = m.M
	G = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if 1 < uint64(G+-1) {
		goto x
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+816))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto k
	}
	goto c
s:
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = S
	D = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	b8 = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = D
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bn
	Fn10157(m, a+832, a+176, 710568, 5437392)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = F
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = E
	Fn9192(m, a+1040, a+160, a+144)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto t
k:
	H = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = H
	Fn10157(m, a+1008, a+384, 97264, 5437464)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bx
	b9 = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = b9
	J = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = J
	by = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = by
	Fn10157(m, a+960, a+368, 710568, 5437536)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bE
	Fn9870(m, a+1040, a+352, a+336, a+320)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto j
x:
	if G == 0 {
		goto c
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bv
	at = Fn10003(m, a+400)
	b = m.M
	if at == 0 {
		goto c
	}
	goto k
u:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b3
	goto v
}
func Fn4069(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ak, b, al, am, w, d, o, e, an, x, g, ao, h, p, ap, y int32
	var z, A, aq, B, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, q, aR int32
	var aS, C, D, i, aT, j, r, aU, E, F, G, aV, aW, aX, aY, H int32
	var aZ, a0, a1, a2 int32
	var c, I, a3, a4, a5, J, a6, K, L, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, k, bl, bm, bn, bo, N, bp, bq, O int64
	var br, bs, P, Q, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, l int64
	var bU, bV, bW, bX, R, f, bY, bZ, S, T, U, b0, n, b1, b2, s int64
	var V, b3, b4, b5, b6, b7, W, b8, b9, ca, X, Y, Z, cb, cc, cd int64
	var aa, ce, cf, cg, ab, ac, ch, ci, ad int64
	var ae, cj, ck, cl, af, ag, cm, t, cn, u, ah, v, ai, aj, co, cp float64
	var cq float64
	ak = m.G0
	b = ak - 3008
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(al-(b+944)) < 131073 {
		goto d
	}
	Fn8678(m, b+944)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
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
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	o = Fn10114(m, l1, 1)
	a = m.M
	e = d + o
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	x = d + an
	I = int64(*(*uint8)(unsafe.Add(a, uint32(x)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = I
	ae = *(*float64)(unsafe.Add(a, uint32(x)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ae
	if I == 7 {
		goto n
	}
	g = w
o:
	if g == 0 {
		h = w
		goto p
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ao
p:
	if h == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[47])))
	if int32(uint32(p)>>16) != h {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	y = d + ap
	z = p & 65535
	A = z << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = a3
	cj = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = cj
q:
	J = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = J
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a6
	B = base.I32_wrap_i64(J)
	if B == 81 {
		goto r
	}
	if B != 72 {
		goto s
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ar = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ck))+12))
	if ar == 0 {
		goto t
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	Fn10157(m, b+864, b+480, 296120, 6143496)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	Fn10157(m, b+848, b+464, 183536, 6143568)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ba
	Fn10157(m, b+832, b+448, 111736, 6143640)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bg
	Fn9870(m, b+2992, b+432, b+416, b+400)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
u:
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	N = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cl
	f = N
f:
	if f == 0 {
		goto v
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if f != 7 {
		n = f
		u = t
		goto g
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		n = f
		u = t
		goto g
	}
v:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bZ
	Fn10157(m, b+2992, b+208, 183536, 6144216)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn10157(m, b+2992, b+192, 111736, 6144288)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = U
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b0
	cn = *(*float64)(unsafe.Add(a, uint32(b)+864))
	n = U
	u = cn
g:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = u
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto w
	}
	Fn10056(m, o)
	a = m.M
w:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	Fn10157(m, b+2992, b+176, 430584, 6144360)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = s
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ah
	if s == 0 {
		goto h
	}
	if s != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto h
	}
x:
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	aP = Fn10113(m, aO+8313, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(aP)
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	Fn9892(m, b+2992, b+160, b+144)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	v = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = base.I64_extend_i32_u(q) & 255
	if 1 < uint32((q+-1)&255) {
		goto y
	}
	ai = float64(0)
	if base.F64_gt(v, ai)|base.F64_lt(v, ai) == 1 {
		goto i
	}
b:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	m.G0 = b + 3008
	return
a:
	return
n:
	g = base.I32_trunc_sat_f64_u(ae)
	goto o
e:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a5
	Fn9162(m, b+2992, b+704, 129680, 6143424)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto q
j:
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	R = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cm
	f = R
	goto f
c:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bR
	Fn10157(m, b+880, b+560, 183536, 6144072)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bT
	Fn10157(m, b+864, b+544, 111736, 6144144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	bU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bX
	Fn9626(m, b+2992, b+528, b+512, b+496)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto j
s:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bE
	Fn10157(m, b+816, b+304, 296120, 6326160)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bG
	Fn10157(m, b+800, b+288, 183536, 6326232)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bI
	Fn10157(m, b+784, b+272, 111736, 6326304)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	Fn9870(m, b+896, b+256, b+240, b+224)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	f = bP
	goto f
r:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bq
	Fn8778(m, b+752, b+688)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(O+-1) {
		goto z
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto k
	}
	goto c
t:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	Fn10157(m, b+880, b+384, 183536, 6143712)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	Fn10157(m, b+864, b+368, 111736, 6143784)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	bl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bo
	Fn8725(m, b+2992, b+352, b+336, b+320)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto u
k:
	P = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	Fn10157(m, b+864, b+656, 296120, 6143856)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bu
	Fn10157(m, b+848, b+640, 183536, 6143928)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bw
	Fn10157(m, b+832, b+624, 111736, 6144000)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	Fn9870(m, b+2992, b+608, b+592, b+576)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
z:
	if O == 0 {
		goto c
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	az = Fn10003(m, b+672)
	a = m.M
	if az == 0 {
		goto c
	}
	goto k
h:
	Fn10017(m, 42, 97192)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	C = d + aS
	W = int64(*(*uint8)(unsafe.Add(a, uint32(C)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = W
	aj = *(*float64)(unsafe.Add(a, uint32(C)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aj
	D = 0
	if W == 7 {
		goto A
	}
	i = D
B:
	if i == 0 {
		j = D
		goto C
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aT
C:
	if j == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[48])))
	if int32(uint32(r)>>16) != j {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	E = d + aU
	F = r & 65535
	G = F << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = b8
	co = *(*float64)(unsafe.Add(a, uint32(E+G+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = co
m:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Y
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	cp = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	cb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	Fn9900(m, b+720, b+96, b+80)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	aX = Fn10129(m, b+64, 623968, 6)
	a = m.M
	if aX == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	H = d + aY
	cq = *(*float64)(unsafe.Add(a, uint32(H)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cq
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ce = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	Fn10157(m, b+912, b+48, 268120, 6144648)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	Fn10157(m, b+2992, b+32, 319032, 6144720)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ci
	Fn9905(m, b+2992, b+16, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
y:
	if q&255 == 0 {
		goto b
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b7
	aR = Fn10003(m, b+128)
	a = m.M
	if aR == 0 {
		goto b
	}
	goto i
A:
	i = base.I32_trunc_sat_f64_u(aj)
	goto B
l:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	Fn9162(m, b+2992, b+112, 97256, 6144576)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn4780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, b, af, ag, ah, f, e, ai, g, c, aj, r, h, ak, s, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, t, u, aI, v, w, aJ, x, y, aK, z int32
	var A, aL, B, C, aM, D, E, aN, aO, aP, aQ, aR, aS int32
	var d, aT, aU, F, aV, aW, aX, G, H, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, I, a6, a7, a8, a9, ba, J, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, K, bk, bl, bm, bn, bo, L, bp, bq, br, bs, bt, N, bu, bv int64
	var bw, bx, by, O, bz, bA, bB, bC, bD, P, bE, bF, bG, Q, bH, bI int64
	var bJ, R, i, bK, S, j, bL, T, U, k, bM, V, W, l, bN, X int64
	var Y, n, bO, Z, aa, o, bP, ab, ac, bQ, bR, p, bS, bT, bU, q int64
	var bV, ad int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb float64
	_ = ah
	ae = m.G0
	b = ae - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(af-(b+944)) < 131073 {
		goto b
	}
	Fn8678(m, b+944)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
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
	ah = 0
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	e = Fn10114(m, l1, 8)
	a = m.M
	ai = Fn10113(m, f+3280, e)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + g
	aj = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(ai)
	Fn10056(m, e)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aU
	r = 2
	Fn9120(m, b+912, r)
	a = m.M
	bW = *(*float64)(unsafe.Add(a, uint32(b)+912))
	h = g + base.I32_trunc_sat_f64_u(bW)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ak)
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	if s != 0 {
		goto d
	}
	al = Fn10115(m, 448248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(al)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	aV = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aX
	Fn9394(m, b+736, b+608, 2263704, b+592)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	H = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	Fn9304(m, b+736, b+576, b+560, b+544)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn10113(m, f+3276, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap == 0 {
		goto f
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a5
	Fn9166(m, b+928, b+528, 97536, b+512, 3955776, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn10113(m, f+3271, e)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(ar)
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	Fn9166(m, b+736, b+496, 99064, b+480, 3957720, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ba
	at = Fn10113(m, f+3270, e)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(at)
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	Fn9166(m, b+736, b+464, 98992, b+448, 3960312, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bf
	av = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if av == 0 {
		goto g
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	Fn9166(m, b+736, b+432, 98968, b+416, 3960384, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn10113(m, f+3278, e)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ax)
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	Fn9166(m, b+736, b+400, 98440, b+384, 3961680, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bo
	az = Fn10113(m, f+3279, e)
	a = m.M
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(az)
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	Fn9166(m, b+736, b+368, 98576, b+352, 3962040, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bt
	aB = Fn10113(m, f+3277, e)
	a = m.M
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aB)
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	Fn9166(m, b+736, b+336, 99256, b+320, 3963624, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = by
	aD = Fn10113(m, f+3275, e)
	a = m.M
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aD)
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	Fn9166(m, b+736, b+304, 99304, b+288, 3966144, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bD
	aF = Fn10113(m, f+3281, 0)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aF)
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Fn9166(m, b+736, b+272, 98456, b+256, 3966864, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Q
	bX = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bX
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	Fn9166(m, b+736, b+240, 445376, b+224, 3966936, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(t)
	u = g + t
	R = int64(*(*uint8)(unsafe.Add(a, uint32(u)+576)))
	bY = *(*float64)(unsafe.Add(a, uint32(u)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bY
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	bK = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bK
	Fn9881(m, b+768, b+208, b+192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(v)
	w = g + v
	S = int64(*(*uint8)(unsafe.Add(a, uint32(w)+2080)))
	bZ = *(*float64)(unsafe.Add(a, uint32(w)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = S
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	bL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	Fn9881(m, b+736, b+176, b+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	T = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = b0
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(x)
	y = g + x
	U = int64(*(*uint8)(unsafe.Add(a, uint32(y)+2160)))
	b1 = *(*float64)(unsafe.Add(a, uint32(y)+2152))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = U
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	bM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	Fn9881(m, b+736, b+144, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	V = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = b2
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(z)
	A = g + z
	W = int64(*(*uint8)(unsafe.Add(a, uint32(A)+2176)))
	b3 = *(*float64)(unsafe.Add(a, uint32(A)+2168))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = W
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	bN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	Fn9881(m, b+736, b+112, b+96)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	X = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = b4
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(B)
	C = g + B
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(C)+2016)))
	b5 = *(*float64)(unsafe.Add(a, uint32(C)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Y
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	bO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	Fn9881(m, b+736, b+80, b+64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = b6
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(D)
	E = g + D
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(E)+2000)))
	b7 = *(*float64)(unsafe.Add(a, uint32(E)+1992))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aa
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	Fn9881(m, b+736, b+48, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = b8
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if ac == 0 {
		goto c
	}
	if ac != 7 {
		goto m
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(b9) == 0 {
		goto c
	}
m:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	Fn10157(m, b+736, b+16, 101488, 3967008)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = p
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bS
	ca = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ca
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	Fn10157(m, b+736, b, 101584, 3967080)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q
	bV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bV
	cb = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = cb
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto o
	}
	Fn10056(m, e)
	a = m.M
o:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	m.G0 = b + 2992
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(s)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5468(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, ax, b, A, l, n, r, s, B, ay, az, aA, i, o, j, aB int32
	var u, v, aC, C, D, aD, aE, E, w, x, p, F, aF, aG, G, aH int32
	var H, aI, I, J, d, e, f, c, K, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, L, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, N, O, y, P, Q, a6, z, a7, a8, a9, ba, bb int32
	var g, R, S, T, U, h, bc, bd, be, bf, bg, bh, V, bi, bj, bk int64
	var bl, W, X, bm, bn, Y, Z, bo, bp, bq, br, aa, ab, ac, ad, bs int64
	var bt, bu, ae, af, bv, bw, bx, by, bz, ag, bA, bB, ah, ai, aj, ak int64
	var bC, bD, bE, bF, al, am, an, ao, ap, aq, bG, bH, bI, ar, as, bJ int64
	var bK, bL, q, bM int64
	var bN, at, au, bO, bP, bQ, av, aw, bR, bS, t float64
	_, _, _, _, _ = aC, aE, aF, aL, aN
	k = 0
	ax = m.G0
	b = ax - 2960
	m.G0 = b
	A = -1
	l = k
	n = k
	r = k
	s = k
	B = k
l:
	if A == 1 {
		d = l
		e = n
		f = r
		c = s
		K = B
		goto e
	}
	if 33030144 <= uint32(b+896) {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ay-(b+896)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = s
	Fn8678(m, b+896)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g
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
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = s
	aA = 0
	i = Fn10114(m, aA, 2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	j = o + i
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = bN
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = i
	Fn10056(m, i)
	a = m.M
m:
	aB = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = i
	u = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = u
	v = j + 24
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = v
	Fn10056(m, i)
	a = m.M
	aC = 0
	C = *(*int32)(unsafe.Add(a, _consts[50]))
	D = C + 1
	*(*int32)(unsafe.Add(a, _consts[50])) = D
	aD = *(*int32)(unsafe.Add(a, _consts[51]))
	if C < aD {
		H = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = i
	aE = 0
	E = *(*int32)(unsafe.Add(a, _consts[50]))
	w = *(*int32)(unsafe.Add(a, _consts[51]))
	if E <= w {
		F = w
		goto n
	}
	x = w
o:
	if x != 0 {
		goto p
	}
	p = 8
q:
	if p < E {
		x = p
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = p
	F = p
n:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[52]))
	G = Fn8674(m, aG, F*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = G
	if G != 0 {
		goto r
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(a4)
	m.G0 = b + 2960
	return
a:
	a5 = int32(m.ExcTag)
	bM = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a5 == 0 {
		goto t
	}
	m.ExcPending = 1
u:
	return
e:
	if K != 0 {
		goto v
	}
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	T = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = T
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = U
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	Fn9118(m, b+736, b+72, b+56, b+40, b+24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	bc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn10015(m, b+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = *(*int32)(unsafe.Add(a, _consts[52]))
	I = aI + H*164 + -164
	J = b + 492
	if J == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	d = v
	e = u
	f = o
	c = i
	K = 0
	goto e
r:
	aH = *(*int32)(unsafe.Add(a, _consts[50]))
	H = aH
	goto g
p:
	p = x << 1
	goto q
w:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = aM + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	be = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = be
	aN = 8
	bf = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bh
	Fn10157(m, b+864, b+472, 97064, 3669432)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(V+-1) {
		goto x
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+864))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	a3 = *(*int32)(unsafe.Add(a, _consts[10]))
	a4 = Fn10113(m, a3+2553, c)
	a = m.M
	goto s
h:
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	bk = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	Fn10157(m, b+848, b+440, 97064, 3669504)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	X = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	bm = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	Fn9888(m, b+832, b+424, b+408)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	Z = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	bo = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	Fn9877(m, b+816, b+392, b+376)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if L == 81 {
		goto y
	}
	if L != 72 {
		goto z
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aT = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(bO))+12))
	if aT == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	bq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	Fn10157(m, b+800, b+232, 97264, 3669576)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	ad = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	bs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	Fn9870(m, b+624, b+216, b+200, b+184)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+624))
	q = bu
	t = bP
c:
	*(*float64)(unsafe.Add(a, uint32(d))) = t
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	Fn10056(m, c)
	a = m.M
	goto b
x:
	if V == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	bi = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	aP = Fn10003(m, b+456)
	a = m.M
	if aP == 0 {
		goto b
	}
	goto h
i:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+784))
	q = bL
	t = bS
	goto c
d:
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ar
	as = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	Fn9179(m, b+784, b+264, b+248)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto i
z:
	al = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	Fn10157(m, b+768, b+136, 97264, 6212112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	aq = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	bG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn9870(m, b+512, b+120, b+104, b+88)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+512))
	q = bI
	t = bR
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	by = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bz
	Fn8778(m, b+560, b+360)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(ag+-1) {
		goto B
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto j
	}
	goto d
A:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ae
	af = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	bv = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	Fn9192(m, b+592, b+168, b+152)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	q = bx
	t = bQ
	goto c
j:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	Fn10157(m, b+752, b+328, 97264, 6212040)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	ak = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	bC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	Fn9870(m, b+784, b+312, b+296, b+280)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto i
B:
	if ag == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	bA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	aX = Fn10003(m, b+344)
	a = m.M
	if aX == 0 {
		goto d
	}
	goto j
t:
	N = int32(bM)
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(N+4)))
	y = *(*int32)(unsafe.Add(a, uint32(N)))
	P = b + 492
	Q = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if Q == 0 {
		goto k
	}
	if P == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a6 == P {
		goto C
	}
	z = 0
D:
	if z != 0 {
		a7 = *(*int32)(unsafe.Add(a, uint32(b)+2956))
		a8 = *(*int32)(unsafe.Add(a, uint32(b)+2952))
		a9 = *(*int32)(unsafe.Add(a, uint32(b)+2948))
		ba = *(*int32)(unsafe.Add(a, uint32(b)+2944))
		A = z
		l = a9
		n = ba
		r = a8
		s = a7
		B = O
		goto l
	}
	Fn66(m, y, O)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	z = Q
	goto D
}
func Fn5771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, b, aa, ab, e, o, h, d, ac, ad, ae, p, af, q, ag, r int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var s, t, u, ax, ay, az, aA, aB, v, aC, aD, l, aE, w, f, aF int32
	var aG, x, aH, aI, y, g, z, aJ, aK, aL, aM, A, aN, aO, aP int32
	var c, B, aQ, aR, aS, aT, aU, aV, aW, aX, i, aY, C, D, aZ, a0 int64
	var a1, a2, a3, a4, j, a5, a6, a7, a8, a9, ba, bb, bc, E, bd, be int64
	var F, G, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, k, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, H int64
	var I, n, bH, J, bI, bJ, bK, K, bL, bM, bN, L, N, bO, bP, bQ int64
	var O, bR, bS, bT, bU, bV, bW, bX, P, Q, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, R, b9, S, T, U, ca, cb, cc, cd, ce int64
	var cf, cg, V, W, X, ch, ci, Y, cj, ck, cl, cm, cn float64
	Z = m.G0
	b = Z - 3056
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+1008)) < 131073 {
		goto c
	}
	Fn8678(m, b+1008)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	c = 0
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	o = 3
	h = Fn10114(m, l1, o)
	a = m.M
	d = e + h
	cf = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cf
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < uint32(o) {
		goto i
	}
	Fn10056(m, h)
	a = m.M
i:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aR
	Fn10157(m, b+992, b+720, 139696, 5350848)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aT
	ad = Fn10129(m, b+704, 102160, 18)
	a = m.M
	if ad == 0 {
		goto j
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aX
	Fn10157(m, b+960, b+688, 622176, 5350920)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i
	aY = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aY
	if i == 0 {
		goto d
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+944))
	p = base.I32_trunc_sat_f64_u(cg)
	if i != 7 {
		goto k
	}
	if p == 0 {
		goto d
	}
k:
	af = 0
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = Fn10113(m, q+7863, af)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(ag)
	r = base.I32_wrap_i64(i)
	if r == 81 {
		goto l
	}
	if r != 72 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+p)+12))
	if ah == 0 {
		goto n
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	Fn10157(m, b+864, b+528, 97256, 5350992)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	Fn9870(m, b+896, b+512, b+496, b+480)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
o:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ba
e:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	Fn207(m, b+768, au, b+352, b+336)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	Fn10157(m, b+880, b+320, 127048, 5351136)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	s = 0
	t = Fn10106(m, s, 2)
	a = m.M
	u = e + t
	*(*int32)(unsafe.Add(a, uint32(u))) = s
	X = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = X
	ax = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = X
	Fn10056(m, h)
	a = m.M
	ay = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4683242784918863872
	Fn10056(m, h)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = n
	bH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bH
	if n == 0 {
		goto f
	}
	if n != 7 {
		goto p
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(ch) == 0 {
		goto f
	}
p:
	az = Fn10113(m, q+7864, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(az)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	bI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bK
	Fn9892(m, b+768, b+304, b+288)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	v = e + aB
	K = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1120)))
	ci = *(*float64)(unsafe.Add(a, uint32(v)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	bL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	Fn10157(m, b+944, b+272, 487464, 5353152)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if aD != 0 {
		goto q
	}
	Y = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = Y
	l = Fn10106(m, 0, 2)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	Fn10157(m, b+768, b+256, 128032, 5353224)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	w = 3
	Fn9120(m, b+768, w)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bP
	cj = *(*float64)(unsafe.Add(a, uint32(b)+864))
	f = e + base.I32_trunc_sat_f64_u(cj)
	aF = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	ck = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ck
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bQ)
	aG = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	if x != 0 {
		goto s
	}
	aH = Fn10115(m, 700944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aH)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	bR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bT
	Fn9394(m, b+768, b+240, 2461848, b+224)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
t:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	Fn10112(m, l, 0, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+l))) = 1
	y = 4
	Fn9120(m, b+768, y)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bX
	cl = *(*float64)(unsafe.Add(a, uint32(b)+832))
	g = e + base.I32_trunc_sat_f64_u(cl)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 117917891
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694267175693713408
	P = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = P
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	if z != 0 {
		goto u
	}
	aJ = Fn10115(m, 700984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aJ)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	bY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b0
	Fn9394(m, b+768, b+192, 2461920, b+176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
v:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	Fn9876(m, b+768, b+160, b+144, b+128, b+112)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	A = e + aM
	R = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[57]))))
	cm = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	Fn10157(m, b+768, b+96, 195976, 5353296)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = T
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	cn = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	ca = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	cc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	Fn9876(m, l0, b+80, b+64, b+48, b+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
w:
	m.G0 = b + 3056
	return
a:
	return
f:
	Fn10017(m, 42, 97192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bC
	goto e
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = k
	bx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	Fn9106(m, b+896, b+576, b+560, b+544)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto g
d:
	Fn10017(m, 42, 97192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	Fn5772(m, l0, aq, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto w
m:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	Fn10157(m, b+832, b+416, 97256, 6286632)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bs
	Fn9870(m, b+912, b+400, b+384, b+368)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
l:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bc
	Fn8778(m, b+800, b+672)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(E+-1) {
		goto x
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+800))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto h
	}
	goto b
n:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	Fn8733(m, b+896, b+464, b+448, b+432)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto o
h:
	F = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = F
	Fn10157(m, b+864, b+640, 97256, 5351064)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	Fn9870(m, b+896, b+624, b+608, b+592)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
x:
	if E == 0 {
		goto b
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = be
	al = Fn10003(m, b+656)
	a = m.M
	if al == 0 {
		goto b
	}
	goto h
q:
	Y = float64(1)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(x)
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(z)
	goto v
}
func Fn5801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, b, ar, as, at, au, av, s, g, l, aw, n, o, ax, t, u int32
	var v, ay, az, aA, j, c, p, aB, aC, aD, w, aE, aF, x, aG, aH int32
	var aI, aJ, y, aK, aL, aM, z, aN, k, d, aO, aP, aQ, A, B, aR int32
	var aS, aT, aU, C, aV, aW, aX, D, aY, aZ, a0, a1, E, a2, a3, a4 int32
	var a5, a6, a7, a8, a9 int32
	var h, ba, bb, bc, bd, F, be, bf, bg, bh, bi, bj, q, r, bk, bl int64
	var bm, bn, bo, bp, G, H, bq, br, I, J, bs, bt, bu, bv, K, L int64
	var bw, bx, N, O, by, bz, P, bA, bB, Q, R, bC, bD, S, T, bE int64
	var bF, U, V, bG, bH, W, X, bI, bJ, Y, Z, bK, bL, aa, bM, bN int64
	var bO, bP, bQ, ab, ac, ad, e, ae, af, ag, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, ah, ai, aj, f, ak, al, am, b2, b3, b4, b5 int64
	var an, ao, b6, b7, b8, b9, ap, i float64
	aq = m.G0
	b = aq - 3104
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ar-(b+992)) < 131073 {
		goto f
	}
	Fn8678(m, b+992)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bb
	Fn10157(m, b+976, b+656, 183536, 6064368)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bd
	Fn5792(m, b+3088, b, b+640)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(F+-1) {
		goto l
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto e
	}
m:
	i = float64(658968)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 3104
	return
a:
	return
e:
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bg == 7 {
		goto n
	}
	l = s
o:
	if l == 0 {
		n = s
		goto p
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(g+l)+6)))
	n = aw
p:
	if n == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g+n<<2&28)+uint32(_consts[59])))
	if int32(uint32(o)>>16) != n {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+l)+12))
	t = g + ax
	u = o & 65535
	v = u << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bh
	b7 = *(*float64)(unsafe.Add(a, uint32(t+v+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = b7
q:
	q = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	Fn9870(m, b+944, b+592, b+576, b+560)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bp
	Fn10157(m, b+928, b+544, 139696, 6064512)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j|128 != 195 {
		goto b
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = g + base.I32_trunc_sat_f64_u(b8)
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	switch p + -16 {
	case 0:
		goto r
	case 1, 2:
		goto b
	case 3:
		goto s
	default:
	}
	if p == 6 {
		goto t
	}
	if p != 29 {
		goto b
	}
	if j != 195 {
		goto u
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = aB
v:
	if x != 77 {
		goto b
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = I
	J = 4693609255423442944
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = J
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	aG = Fn10130(m, b+176, b+160)
	a = m.M
	if aG == 0 {
		goto b
	}
w:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	aH = Fn10129(m, b+112, 645296, 7)
	a = m.M
	if aH == 0 {
		goto x
	}
h:
	i = float64(657752)
	goto d
l:
	if F == 0 {
		goto e
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bf
	av = Fn10003(m, b+624)
	a = m.M
	if av != 0 {
		goto m
	}
	goto e
n:
	l = base.I32_trunc_sat_f64_u(b6)
	goto o
g:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	Fn9162(m, b+3088, b+608, 139696, 6064440)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto q
b:
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bX&4294967167 != 67 {
		goto y
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bZ
i:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4695884488578695168
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aj
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	Fn10143(m, b+960, 3, b+672)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = f
	ak = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	Fn9118(m, b+3088, b+64, b+48, b+32, b+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	Fn10015(m, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = float64(659032)
	goto d
x:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bW
	a6 = Fn10129(m, b+96, 263232, 7)
	a = m.M
	if a6 != 0 {
		goto z
	}
	ap = float64(282008)
A:
	i = ap
	goto d
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if k|128 != 195 {
		goto c
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	d = g + base.I32_trunc_sat_f64_u(b9)
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aO + -6 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	case 3:
		goto D
	case 5:
		goto E
	}
c:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if bM&4294967167 != 67 {
		goto F
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bO
G:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4695884282420264960
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ad
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	Fn10143(m, b+960, 3, b+720)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = e
	ae = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	bR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	Fn9118(m, b+3088, b+256, b+240, b+224, b+208)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	Fn10015(m, b+192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if j != 195 {
		goto H
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = aL
I:
	if z != 77 {
		goto b
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	O = 4693608636948152320
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = O
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	aN = Fn10130(m, b+528, b+512)
	a = m.M
	if aN == 0 {
		goto b
	}
	goto k
t:
	if j != 195 {
		goto J
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	y = aI
K:
	if y != 77 {
		goto b
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = K
	L = 4693607331278094336
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = L
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	aK = Fn10130(m, b+496, b+480)
	a = m.M
	if aK != 0 {
		goto k
	}
	goto b
u:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = aF
	goto v
s:
	if j != 195 {
		goto L
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	w = aC
M:
	if w != 77 {
		goto b
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = G
	H = 4693609049265012736
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = H
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	aE = Fn10130(m, b+144, b+128)
	a = m.M
	if aE != 0 {
		goto w
	}
	goto b
L:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	w = aD
	goto M
J:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	y = aJ
	goto K
H:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	z = aM
	goto I
E:
	if k != 195 {
		goto N
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = a0
O:
	if E != 109 {
		goto c
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Z
	bK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	aa = 4693871695105097728
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	a2 = Fn10130(m, b+464, b+448)
	a = m.M
	if a2 != 0 {
		goto j
	}
	goto c
B:
	if k != 195 {
		goto P
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = aW
Q:
	switch D&65535 + -102 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		goto c
	}
D:
	if k != 195 {
		goto T
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = aT
U:
	if C != 112 {
		goto c
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	bE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bF
	U = 4693805724407431168
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	aV = Fn10130(m, b+368, b+352)
	a = m.M
	if aV == 0 {
		goto c
	}
	i = float64(282008)
	goto d
C:
	if k != 195 {
		goto V
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = aP
W:
	B = A & 65535
	if B == 99 {
		goto X
	}
	if B != 109 {
		goto c
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = P
	bA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	Q = 4693790262525165568
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	aR = Fn10130(m, b+304, b+288)
	a = m.M
	if aR != 0 {
		goto h
	}
	goto c
V:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = aQ
	goto W
X:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = R
	bC = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	S = 4688265903790358528
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	aS = Fn10130(m, b+336, b+320)
	a = m.M
	if aS != 0 {
		goto h
	}
	goto c
T:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = aU
	goto U
P:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = aX
	goto Q
S:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = X
	bI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bJ
	Y = 4685274407529086976
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	aZ = Fn10130(m, b+432, b+416)
	a = m.M
	if aZ == 0 {
		goto c
	}
	i = float64(889048)
	goto d
R:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	bG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	W = 4693790881000456192
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	aY = Fn10130(m, b+400, b+384)
	a = m.M
	if aY == 0 {
		goto c
	}
	goto j
N:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = a1
	goto O
F:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bQ
	Fn9072(m, b+3088, b+272)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto G
z:
	ap = float64(657752)
	goto A
y:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	Fn9072(m, b+3088, b+80)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn6782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ax, b, ay, az, G, H, s, d, aA, I, aB, aC, e, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM int32
	var f, J, aN, aO, aP, aQ, t, aR, aS, K, aT, aU, aV, aW, aX, L int64
	var aY, N, O, aZ, u, a0, o, P, Q, R, a1, v, g, S, T, U int64
	var a2, w, V, W, X, a3, x, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var y, bd, p, Y, Z, aa, be, z, ab, ac, ad, bf, A, ae, af, ag int64
	var ah, bg, B, bh, bi, bj, bk, bl, bm, bn, bo, bp, C, bq, q, ai int64
	var aj, ak, br, D, al, am, an, bs, E, ao, ap, aq, ar, bt, F, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, as, at, r, au, av, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, aw, h, bQ, bR, bS, bT, bU, i, c, bV, j, k, bW, l, n float64
	var bX float64
	ax = m.G0
	b = ax - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ay-(b+752)) < 131073 {
		goto k
	}
	Fn8678(m, b+752)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l7)+8)))
	if J == f {
		goto u
	}
	bP = *(*float64)(unsafe.Add(a, uint32(l7)))
	G = base.I32_wrap_i64(J)
	aw = bP
v:
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aQ
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = 5
	Fn9120(m, b+688, H)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	d = s + base.I32_trunc_sat_f64_u(bQ)
	bR = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bR
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = h
	aA = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681498409721397248
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(t)
	aR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aR)
	bS = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bS
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(G)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(H)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = aw
	I = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	if I != 0 {
		goto w
	}
	aB = Fn10115(m, 183008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aB)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	Fn9394(m, b+640, b+376, 2169384, b+360)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
x:
	e = s + l1
	bT = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bT
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aX
	L = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	Fn10157(m, b+704, b+344, 98400, 2781816)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = O
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aZ
	bU = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	Fn10157(m, b+640, b+328, 127160, 2781888)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	i = *(*float64)(unsafe.Add(a, uint32(b)+704))
	P = u + -1
	if 3 < uint64(P) {
		goto b
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto y
	}
	Q = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Q) {
		goto z
	}
	R = Q
A:
	v = R
l:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	c = *(*float64)(unsafe.Add(a, uint32(b)+736))
	g = *(*int64)(unsafe.Add(a, uint32(b)+744))
	S = g + -1
	if 3 < uint64(S) {
		goto c
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto B
	}
	T = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(T) {
		goto C
	}
	U = T
D:
	w = U
m:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -536561674227528
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	V = t + -1
	if 3 < uint64(V) {
		goto d
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto E
	}
	W = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(W) {
		goto F
	}
	X = W
G:
	x = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	Fn9895(m, b+640, b+312, b+296, b+280, 5, b+568)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ba
	bV = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bV
	bb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	Fn10157(m, b+640, b+264, 131176, 2781960)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bd
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+704))
	Y = y + -1
	if 3 < uint64(Y) {
		goto e
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	Z = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Z) {
		goto I
	}
	aa = Z
J:
	z = aa
o:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	ab = g + -1
	if 3 < uint64(ab) {
		goto f
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto K
	}
	ac = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ac) {
		goto L
	}
	ad = ac
M:
	A = ad
p:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = -536561674223512
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	k = *(*float64)(unsafe.Add(a, uint32(l5)))
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	af = ae + -1
	if 3 < uint64(af) {
		goto g
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto N
	}
	ag = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ag) {
		goto O
	}
	ah = ag
P:
	B = ah
q:
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	bh = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	Fn9895(m, b+640, b+248, b+232, b+216, 5, b+496)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bn
	bW = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bW
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	Fn10157(m, b+640, b+200, 127048, 2782032)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = C
	bq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bq
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	l = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ai = C + -1
	if 3 < uint64(ai) {
		goto h
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto Q
	}
	aj = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(aj) {
		goto R
	}
	ak = aj
S:
	D = ak
r:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	al = g + -1
	if 3 < uint64(al) {
		goto i
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto T
	}
	am = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(am) {
		goto U
	}
	an = am
V:
	E = an
s:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	n = *(*float64)(unsafe.Add(a, uint32(l6)))
	ao = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ap = ao + -1
	if 3 < uint64(ap) {
		goto j
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto W
	}
	aq = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aq) {
		goto X
	}
	ar = aq
Y:
	F = ar
t:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	bu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	Fn9895(m, b+640, b+184, b+168, b+152, 5, b+424)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bA
	bX = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bX
	bB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bC
	Fn10157(m, b+640, b+136, 123504, 2782104)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = at
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	av = 4683223543465377792
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	bD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	bF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	bH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	Fn9924(m, b+640, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aM == 0 {
		goto Z
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	Fn10004(m, l0, b+24, b+8)
	a = m.M
aa:
	m.G0 = b + 2800
	return
a:
	return
u:
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	G = 2
	aw = float64(0)
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(I)
	goto x
b:
	v = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
y:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
ab:
	a1 = Fn9997(m, i)
	a = m.M
	v = a1
	goto l
z:
	R = 9221120237041090560
	goto A
c:
	w = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
B:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ac:
	a2 = Fn9997(m, c)
	a = m.M
	w = a2
	goto m
C:
	U = 9221120237041090560
	goto D
d:
	x = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
E:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
ad:
	a3 = Fn9997(m, h)
	a = m.M
	x = a3
	goto n
F:
	X = 9221120237041090560
	goto G
e:
	z = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
H:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
ae:
	be = Fn9997(m, j)
	a = m.M
	z = be
	goto o
I:
	aa = 9221120237041090560
	goto J
f:
	A = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
K:
	if base.F64_ge(c, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
af:
	bf = Fn9997(m, c)
	a = m.M
	A = bf
	goto p
L:
	ad = 9221120237041090560
	goto M
g:
	B = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto q
N:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
ag:
	bg = Fn9997(m, k)
	a = m.M
	B = bg
	goto q
O:
	ah = 9221120237041090560
	goto P
h:
	D = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
Q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
ah:
	br = Fn9997(m, l)
	a = m.M
	D = br
	goto r
R:
	ak = 9221120237041090560
	goto S
i:
	E = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
T:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ai:
	bs = Fn9997(m, c)
	a = m.M
	E = bs
	goto s
U:
	an = 9221120237041090560
	goto V
j:
	F = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
W:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto j
	}
aj:
	bt = Fn9997(m, n)
	a = m.M
	F = bt
	goto t
X:
	ar = 9221120237041090560
	goto Y
Z:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	goto aa
}
func Fn6825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, I, J, K, e, h, c, L, N, O, i, P, Q int32
	var R, j, S, T, U, V, k, W, X, l, Y, Z, aa int32
	var d, n, ab, ac, o, p, ad, ae, af, ag, q, ah, ai, r, s, aj int64
	var ak, t, u, al, am, v, w, an, ao, x, y, z, ap, aq, A, B int64
	var ar, f, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var C, D, aG, aH, g, E, aI float64
	F = m.G0
	b = F - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(n+-1) {
		goto g
	}
	C = *(*float64)(unsafe.Add(a, uint32(l4)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto e
	}
h:
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	Fn10157(m, b+496, b+304, 97528, 2636664)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if e|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+496))
	c = h + base.I32_trunc_sat_f64_u(aG)
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	switch L + -16 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	}
a:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto l
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2560
	return
c:
	return
e:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto m
	}
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
g:
	if n == 0 {
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	I = Fn10003(m, b+320)
	a = m.M
	if I != 0 {
		goto h
	}
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(A == 0) == 0 {
		goto n
	}
	g = float64(1)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = g
	E = float64(0)
	if base.F64_gt(g, E)|base.F64_lt(g, E) != 0 {
		goto p
	}
	l = h + l1
	aI = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aI
	B = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	Fn10157(m, b+464, b+160, 6328, 2636736)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn9876(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto q
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
k:
	if e != 195 {
		goto r
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = U
s:
	if k != 69 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	x = 4681688625233002496
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	W = Fn10130(m, b+288, b+272)
	a = m.M
	if W != 0 {
		goto d
	}
	goto a
i:
	if e != 195 {
		goto t
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = Q
u:
	if j != 69 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	t = 4681691374012071936
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	S = Fn10130(m, b+256, b+240)
	a = m.M
	if S != 0 {
		goto d
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	v = 4681693023279513600
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	T = Fn10130(m, b+224, b+208)
	a = m.M
	if T == 0 {
		goto a
	}
	goto d
j:
	if e != 195 {
		goto v
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = N
w:
	if i != 69 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	r = 4681683127674863616
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	P = Fn10130(m, b+192, b+176)
	a = m.M
	if P != 0 {
		goto d
	}
	goto a
v:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = O
	goto w
t:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = R
	goto u
r:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = V
	goto s
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
n:
	aH = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(A == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aH) == 0))
	goto o
q:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto b
}
func Fn8270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, b, aj, ak, w, d, l, al, n, q, am, x, y, z, an, ao int32
	var ap, aq, ar, as, A, B, C, f, at, D, au, av, E, e, aw, F int32
	var ax, ay, G, o, az, p, r, aA, H, I, J, aB, aC, aD, aE, K int32
	var aF, aG, aH, L, s, aI, aJ, k, t, aK, N, g, aL, aM, O, aN int32
	var aO, P, h, aP, aQ, Q, aR, aS, aT int32
	var c, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, R, a6, a7 int64
	var a8, S, T, U, V, i, W, X, Y, j, Z, a9, ba, bb, bc, bd int64
	var aa, be, bf, bg, bh, bi, bj, bk, bl, ab, ac, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, ad, bF int64
	var bG, u, bH, bI, bJ, bK, ae, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, af, bW, bX, bY, bZ, b0, ag, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, v float64
	var ah, cr, cs, ct float64
	ai = m.G0
	b = ai - 2992
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aj-(b+928)) < 131073 {
		goto c
	}
	Fn8678(m, b+928)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU == 7 {
		goto g
	}
	l = w
h:
	if l == 0 {
		n = w
		goto i
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = al
i:
	if n == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[61])))
	if int32(uint32(q)>>16) != n {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	x = d + am
	y = q & 65535
	z = y << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aV
	cd = *(*float64)(unsafe.Add(a, uint32(x+z+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = cd
j:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	Fn10157(m, b+896, b+560, 111736, 6121680)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a5
	Fn9900(m, l0, b+544, b+528)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = R
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a6
	if base.I32_wrap_i64(R) != 0 {
		goto e
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(ce) != 0 {
		goto e
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	Fn10157(m, b+2976, b+240, 111736, 6121752)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = T
	U = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = U
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = V
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	W = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	Fn9121(m, b+864, b+224, b+208, b+192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	X = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = X
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	Fn9121(m, b+2976, b+176, b+160, b+144)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bb
	cg = *(*float64)(unsafe.Add(a, uint32(l4)))
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 0
	B = Fn10106(m, A, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+B))) = A
	C = 3
	Fn9120(m, b+816, C)
	a = m.M
	ch = *(*float64)(unsafe.Add(a, uint32(b)+816))
	f = d + base.I32_trunc_sat_f64_u(ch)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bc)
	bd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bd)
	at = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(at)
	ci = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ci
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cg
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(B)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	if D != 0 {
		goto k
	}
	au = Fn10115(m, 895560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(au)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	be = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	Fn9394(m, b+2976, b+128, 2613768, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
l:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bi
	E = 6
	Fn9120(m, b+784, E)
	a = m.M
	cj = *(*float64)(unsafe.Add(a, uint32(b)+784))
	e = d + base.I32_trunc_sat_f64_u(cj)
	ck = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ck
	bj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bj)
	cl = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cl
	bk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(a9)
	bl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bl)
	aw = 1794
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(aw)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cf
	cm = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cm
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = ab
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	if F != 0 {
		goto m
	}
	ax = Fn10115(m, 895624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(ax)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	bm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	Fn9394(m, b+2976, b+96, 2613840, b+80)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
n:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	G = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if br == 7 {
		goto o
	}
	o = G
p:
	if o == 0 {
		p = G
		goto q
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = az
q:
	if p == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[64])))
	if int32(uint32(r)>>16) != p {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	H = d + aA
	I = r & 65535
	J = I << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bs
	co = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = co
r:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	Fn10157(m, b+880, b+48, 111736, 6121896)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn9901(m, b+2976, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
s:
	m.G0 = b + 2992
	return
a:
	return
g:
	l = base.I32_trunc_sat_f64_u(cc)
	goto h
d:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aX
	Fn9162(m, b+2976, b+576, 895544, 6121608)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto j
e:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	aE = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	K = d + aE
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(K)+1120)))
	cp = *(*float64)(unsafe.Add(a, uint32(K)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ad
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	Fn10157(m, b+2976, b+512, 487464, 6121968)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bG
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cq
	v = *(*float64)(unsafe.Add(a, uint32(l4)))
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bI
	Fn10157(m, b+832, b+496, 682528, 6122040)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	Fn10157(m, b+816, b+480, 593160, 6122112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	ae = *(*int64)(unsafe.Add(a, uint32(b)+824))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if u != 1 {
		goto t
	}
	k = base.B2i32(ae == 1) & base.F64_eq(v, ah)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(k)
	t = Fn10106(m, 0, 2)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bU
	Fn10157(m, b+784, b+400, 128032, 6122184)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	N = 3
	Fn9120(m, b+768, N)
	a = m.M
	cs = *(*float64)(unsafe.Add(a, uint32(b)+768))
	g = d + base.I32_trunc_sat_f64_u(cs)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bV)
	aL = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aL)
	aM = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cr
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	if O != 0 {
		goto u
	}
	aN = Fn10115(m, 895816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aN)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	bW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	Fn9394(m, b+2976, b+384, 2613912, b+368)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
v:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b0
	Fn10112(m, t, 0, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+t))) = 1
	P = 3
	Fn9120(m, b+752, P)
	a = m.M
	ct = *(*float64)(unsafe.Add(a, uint32(b)+752))
	h = d + base.I32_trunc_sat_f64_u(ct)
	aP = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aP)
	aQ = 18439
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(aQ)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4695941113427525632
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(t)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	if Q != 0 {
		goto w
	}
	aR = Fn10115(m, 895856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aR)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b3
	Fn9394(m, b+2976, b+336, 2613984, b+320)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
x:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cb
	Fn9876(m, b+2976, b+304, b+288, b+272, b+256)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto s
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(D)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(F)
	goto n
o:
	o = base.I32_trunc_sat_f64_u(cn)
	goto p
f:
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	Fn9162(m, b+2976, b+64, 895544, 6121824)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto r
t:
	L = base.I32_wrap_i64(ae)
	s = base.I32_wrap_i64(u)
	if s&-129 != 67 {
		goto y
	}
	if L&-129 == 67 {
		bL = *(*int64)(unsafe.Add(a, uint32(b)+2984))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = bL
		bM = *(*int64)(unsafe.Add(a, uint32(b)+2976))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = bM
		bN = *(*int64)(unsafe.Add(a, uint32(b)+816))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = bN
		bO = *(*int64)(unsafe.Add(a, uint32(b)+824))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = bO
		aI = Fn10130(m, b+432, b+416)
		a = m.M
		k = aI
		goto b
	}
y:
	if s != L {
		k = 0
		goto b
	}
	if s == 4 {
		bP = *(*int64)(unsafe.Add(a, uint32(b)+2984))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
		bQ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = bQ
		bR = *(*int64)(unsafe.Add(a, uint32(b)+816))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = bR
		bS = *(*int64)(unsafe.Add(a, uint32(b)+824))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = bS
		aJ = Fn10146(m, b+464, b+448)
		a = m.M
		k = base.B2i32(aJ == 0)
		goto b
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(v) == base.I32_trunc_sat_f64_u(ah))
	goto b
u:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(O)
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(Q)
	goto x
}
func Fn8605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, ax, ay, C, c, f, az, g, t, aA, D, E, F, aB, aC int32
	var aD, aE, u, G, aF, aG, H, h, aH, i, v, aI, I, J, K, aJ int32
	var L, j, aK, k, w, aL, N, O, P, aM, aN, aO, aP, Q, l, aQ int32
	var n, x, aR, R, S, T, aS, aT, aU, aV, aW, U, V, o, aX, p int32
	var y, aY, W, X, Y, aZ, a0, a1, a2, a3, a4, q, r, Z, aa, a5 int32
	var a6, a7, a8, a9, ba int32
	var d, bb, bc, bd, be, ab, ac, ad, ae, bf, bg, af, bh, bi, bj, bk int64
	var ag, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ah, ai, bx int64
	var by, bz, bA, aj, ak, al, am, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, an, ao, bN, bO, bP, bQ, bR, bS, bT, bU, e, ap, bV int64
	var bW, bX, bY, bZ, b0, z, A, aq, ar, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, as, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp int64
	var cq, cr, B, at, au, av, cs, ct, cu, cv, cw, cx, cy, cz, cA, s float64
	aw = m.G0
	b = aw - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ax-(b+832)) < 131073 {
		goto d
	}
	Fn8678(m, b+832)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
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
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto m
	}
	f = C
n:
	if f == 0 {
		g = C
		goto o
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = az
o:
	if g == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[67])))
	if int32(uint32(t)>>16) != g {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	D = c + aA
	E = t & 65535
	F = E << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bc
	cr = *(*float64)(unsafe.Add(a, uint32(D+F+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cr
p:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	ae = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bf
	Fn9870(m, b+640, b+560, b+544, b+528)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(af+-1) {
		goto q
	}
	B = float64(0)
	at = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_gt(at, B)|base.F64_lt(at, B) == 1 {
		goto f
	}
	s = B
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2880
	return
a:
	return
m:
	f = base.I32_trunc_sat_f64_u(cq)
	goto n
e:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = be
	Fn9162(m, b+656, b+576, 267832, 3451416)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto p
g:
	Fn10017(m, 42, 97192)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bk
	Fn10157(m, b+800, b+496, 146936, 3451488)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if ag == 0 {
		goto h
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if ag != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(av) == 0 {
		goto h
	}
t:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = av
u:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bs
	H = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt == 7 {
		goto v
	}
	h = H
w:
	if h == 0 {
		i = H
		goto x
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aH
x:
	if i == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[68])))
	if int32(uint32(v)>>16) != i {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	I = c + aI
	J = v & 65535
	K = J << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	ct = *(*float64)(unsafe.Add(a, uint32(I+K+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ct
y:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ah
	L = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l1)))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bx == 7 {
		goto z
	}
	j = L
A:
	if j == 0 {
		k = L
		goto B
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aK
B:
	if k == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[69])))
	if int32(uint32(w)>>16) != k {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	N = c + aL
	O = w & 65535
	P = O << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = by
	cv = *(*float64)(unsafe.Add(a, uint32(N+P+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cv
C:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aj
	Fn10157(m, b+656, b+416, 245552, 3451776)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = am
	bB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	Fn9870(m, b+720, b+400, b+384, b+368)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bG
	Fn9907(m, b+656, b+352)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bI
	Q = 0
	cw = *(*float64)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bJ == 7 {
		goto D
	}
	l = Q
E:
	if l == 0 {
		n = Q
		goto F
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aQ
F:
	if n == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[70])))
	if int32(uint32(x)>>16) != n {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	R = c + aR
	S = x & 65535
	T = S << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bK
	cx = *(*float64)(unsafe.Add(a, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cx
G:
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	Fn9881(m, b+768, b+320, b+304)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if aU == 0 {
		goto r
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	Fn9166(m, b+752, b+288, 136600, b+272, 3451920, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	Fn10157(m, b+656, b+256, 146936, 3451992)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	ap = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ap
	if e == 0 {
		goto g
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+784))
	U = base.I32_trunc_sat_f64_u(cy)
	if e != 7 {
		goto H
	}
	if U == 0 {
		goto g
	}
H:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bW
	V = 0
	cz = *(*float64)(unsafe.Add(a, uint32(l1)))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bX == 7 {
		goto I
	}
	o = V
J:
	if o == 0 {
		p = V
		goto K
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aX
K:
	if p == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[71])))
	if int32(uint32(y)>>16) != p {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	W = c + aY
	X = y & 65535
	Y = X << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bY
	cA = *(*float64)(unsafe.Add(a, uint32(W+Y+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cA
L:
	z = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = A
	aq = 4681721610581835776
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	Fn9876(m, b+704, b+224, b+208, b+192, b+176)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if base.I32_wrap_i64(e) != 72 {
		goto M
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	if a1 == 0 {
		goto N
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b6
	Fn10157(m, b+688, b+96, 111680, 3452136)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	Fn9870(m, b+656, b+80, b+64, b+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	s = float64(1)
	goto b
q:
	au = float64(0)
	if af == 0 {
		s = au
		goto b
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bi
	aD = Fn10003(m, b+512)
	a = m.M
	if aD == 0 {
		s = au
		goto b
	}
	goto f
h:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bm
	u = 0
	G = Fn10106(m, u, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+G))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(G)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if aF == u {
		goto s
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	Fn9166(m, b+736, b+480, 146936, b+464, 3451560, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto u
v:
	h = base.I32_trunc_sat_f64_u(cs)
	goto w
i:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	Fn9162(m, b+656, b+448, 269176, 3451632)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto y
z:
	j = base.I32_trunc_sat_f64_u(cu)
	goto A
j:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bA
	Fn9162(m, b+656, b+432, 245536, 3451704)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto C
D:
	l = base.I32_trunc_sat_f64_u(cw)
	goto E
k:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bM
	Fn9162(m, b+656, b+336, 295712, 3451848)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto G
I:
	o = base.I32_trunc_sat_f64_u(cz)
	goto J
l:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b0
	Fn9162(m, b+656, b+240, 245008, 3452064)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto L
M:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	Fn10157(m, b+672, b+160, 111680, 6206208)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cp
	Fn9870(m, b+656, b+144, b+128, b+112)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto c
N:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	q = Fn10049(m, a4, 72)
	a = m.M
	r = c + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	Z = 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + Z
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	cd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	Fn10109(m, q, aa, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(q)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	Fn9301(m, b+656, b+Z, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, ao, ap, aq, ar, g, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, I, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, J, p, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, q, K, bM, bN, bO int64
	var bP, bQ, bR, bS, L, N, bT, bU, O, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, P, Q, b7, b8 int64
	var b9, b, B, R, ca, S, cb, T, cc, cd, r, s, U, ce, t, u int32
	var j, V, W, k, C, X, Y, D, Z, aa, ab, E, cf, cg, ch, v int32
	var ac, ci, w, x, l, ad, ae, n, F, af, ag, G, ah, ai, aj, y int32
	var cj, ck, cl, ak, al, o, cm, cn, co, cp, cq, cr, cs, am, ct, cu int32
	var cv, cw, cx int32
	var cy, H, cz, z, h, c, cA, A, i, d, cB, e, an, cC float64
	f = 0
	b9 = m.G0
	b = b9 - 880
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B&-129 == 67 {
		goto b
	}
	if B < 6 {
		goto b
	}
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = 0
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cy) != R) == R {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	Fn8791(m, b+864, b+720, b+704)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if g == 1 {
		goto e
	}
	if base.I32_wrap_i64(g) != 6 {
		goto s
	}
	S = base.I32_trunc_sat_f64_u(H)
	if S != 94640 {
		T = S
		goto j
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn9601(m, l0, b+96, b+80, b+64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
f:
	m.G0 = b + 880
	return
b:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aF&4294967167 == 67 {
		goto t
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG&4294967167 != 67 {
		goto u
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aI
v:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aM
t:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	cz = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = r + base.I32_trunc_sat_f64_u(cz)
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if U != -1 {
		E = U
		goto k
	}
	z = float64(0)
	ce = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(r+(ce-t)+-4)))
	if u < 0 {
		c = z
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= j {
		goto w
	}
	k = 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < C {
		goto x
	}
	if u < t {
		c = z
		goto c
	}
	h = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(k)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto l
	}
	D = base.I32_trunc_sat_f64_s(h)
y:
	if D < 0 {
		c = z
		goto c
	}
	Z = D
z:
	c = base.F64_convert_i32_u(Z)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	E = base.I32_trunc_sat_f64_s(c)
k:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aN&4294967167 != 67 {
		goto A
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aP
B:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aT
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cg == 6 {
		goto C
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aU&4294967167 != 67 {
		goto D
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aW
E:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a0
C:
	cA = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = r + base.I32_trunc_sat_f64_u(cA)
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac != -1 {
		y = ac
		goto n
	}
	A = float64(0)
	ci = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(r+(ci-w)+-4)))
	if x < 0 {
		d = A
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= l {
		goto F
	}
	n = 1
h:
	F = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < F {
		goto G
	}
	if x < w {
		d = A
		goto d
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(n)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto o
	}
	G = base.I32_trunc_sat_f64_s(i)
H:
	if G < 0 {
		d = A
		goto d
	}
	ah = G
I:
	d = base.F64_convert_i32_u(ah)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	y = base.I32_trunc_sat_f64_s(d)
n:
	if y != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
	e = float64(0)
K:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_s(e)
L:
	if o != -1 {
		goto M
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto f
a:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	ay = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto f
j:
	if g != 7 {
		goto e
	}
	if T == 0 {
		goto b
	}
	goto e
s:
	if g == 0 {
		goto b
	}
	T = base.I32_trunc_sat_f64_u(H)
	goto j
u:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aK
	Fn9072(m, b+864, b+688)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto v
w:
	if !(85 <= uint32(j)) {
		k = 2
		goto g
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto g
	}
	if j == 90 {
		goto N
	}
	V = 8
O:
	if j == 89 {
		goto P
	}
	W = V
Q:
	k = W
	goto g
N:
	V = 4
	goto O
P:
	W = 2
	goto Q
l:
	if base.F64_lt(h, float64(0)) != 0 {
		goto R
	}
	X = 2147483647
S:
	if base.F64_ne(h, h) != 0 {
		goto T
	}
	Y = X
U:
	D = Y
	goto y
x:
	if C*k+t <= u {
		Z = C
		goto z
	}
	c = z
	goto c
R:
	X = -2147483648
	goto S
T:
	Y = 0
	goto U
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto V
	}
	aa = 2147483647
W:
	if base.F64_ne(c, c) != 0 {
		goto X
	}
	ab = aa
Y:
	E = ab
	goto k
V:
	aa = -2147483648
	goto W
X:
	ab = 0
	goto Y
A:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aR
	Fn9072(m, b+864, b+672)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto B
D:
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aY
	Fn9072(m, b+864, b+656)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto E
F:
	if !(85 <= uint32(l)) {
		n = 2
		goto h
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto h
	}
	if l == 90 {
		goto Z
	}
	ad = 8
aa:
	if l == 89 {
		goto ab
	}
	ae = ad
ac:
	n = ae
	goto h
Z:
	ad = 4
	goto aa
ab:
	ae = 2
	goto ac
o:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ad
	}
	af = 2147483647
ae:
	if base.F64_ne(i, i) != 0 {
		goto af
	}
	ag = af
ag:
	G = ag
	goto H
G:
	if F*n+w <= x {
		ah = F
		goto I
	}
	d = A
	goto d
ad:
	af = -2147483648
	goto ae
af:
	ag = 0
	goto ag
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ah
	}
	ai = 2147483647
ai:
	if base.F64_ne(d, d) != 0 {
		goto aj
	}
	aj = ai
ak:
	y = aj
	goto n
ah:
	ai = -2147483648
	goto ai
aj:
	aj = 0
	goto ak
J:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cj != 195 {
		goto al
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	Fn9200(m, b+848, b+592, b+576, b+560)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
am:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = be
	cB = *(*float64)(unsafe.Add(a, uint32(b)+800))
	e = cB
	goto K
al:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bc
	Fn9230(m, b+848, b+640, b+624, b+608)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto am
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto an
	}
	ak = 2147483647
ao:
	if base.F64_ne(e, e) != 0 {
		goto ap
	}
	al = ak
aq:
	o = al
	goto L
an:
	ak = -2147483648
	goto ao
ap:
	al = 0
	goto aq
M:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	an = base.F64_convert_i32_s(o)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = an
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cm != 195 {
		goto ar
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bm
	Fn9531(m, b+832, b+496, b+480, b+464)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
as:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = an
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = J
	if cp != 6 {
		goto at
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = p
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bC
	Fn9933(m, b+864, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bD&4294967167 != 67 {
		goto au
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bF
i:
	L = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = N
	bT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	Fn9234(m, b+784, b+256, b+240)
	a = m.M
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(o + y)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(E)
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cv != 195 {
		goto av
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b0
	Fn9531(m, b+832, b+176, b+160, b+144)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
r:
	P = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn9234(m, l0, b+128, b+112)
	a = m.M
	goto f
ar:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bs
	Fn9566(m, b+832, b+544, b+528, b+512)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto as
at:
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bJ
	Fn9226(m, b+848, b+448, 36)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_ne(cC, float64(0)) != 0 {
		goto aw
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bL
	goto i
au:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bH
	Fn9072(m, b+736, b+272)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto i
aw:
	am = 0
	ct = Fn10106(m, am, am)
	a = m.M
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ct)
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bO
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bS
	Fn9262(m, b+736, b+432, b+416, o, b+400, b+384, b+368)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto i
av:
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b6
	Fn9566(m, b+832, b+224, b+208, b+192)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn9659(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ad, a, ae, af, ag, A, e, B, ah, ai, aj, ak, al, am, an, ao int32
	var C, D, f, E, p, ap, aq, ar, F, as, at, au, av, G, H, g int32
	var I, q, aw, ax, ay, J, az, aA, aB, aC, K, r, aD, aE, aF, L int32
	var N, h, O, s, aG, aH, aI, P, aJ, aK, aL, aM, aN, aO int32
	var c, aP, aQ, aR, aS, aT, aU, Q, R, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, i, a3, t, S, a4, a5, u, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, j, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, T, v, bB, U, bC, bD, V, n int64
	var W, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, k, bQ, w int64
	var X, bR, bS, x, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var d, cf, Y, Z, cg, ch, aa, ci, y, l, cj, ck, cl, o, ab, cm float64
	var cn, ac, co, z float64
	ad = m.G0
	a = ad - 2912
	m.G0 = a
	if 33030144 <= uint32(a+832) {
		goto l
	}
	ae = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ae-(a+832)) < 131073 {
		goto l
	}
	Fn8678(m, a+832)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	aP = *(*int64)(unsafe.Add(b, _consts[74]))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aP
	aQ = *(*int64)(unsafe.Add(b, _consts[75]))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	Fn9881(m, a+816, a+576, a+560)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = 0
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	B = Fn10106(m, A, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+B))) = A
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(B)
	d = float64(0)
v:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aS
	Fn10157(m, a+784, a+544, 1140656, 6345240)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(a)+792))
	if ai != 72 {
		goto w
	}
	cf = *(*float64)(unsafe.Add(b, uint32(a)+784))
	aj = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(cf))))
	Z = base.F64_convert_i32_u(aj)
x:
	if base.F64_lt(d, Z) != 0 {
		goto m
	}
y:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ce
	Fn9766(m, l0, a+480)
	b = m.M
	aO = m.ExcPending
	if aO == 0 {
		m.G0 = a + 2912
		return
	}
a:
	return
m:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a0
	Fn10157(m, a+768, a+464, 1110304, 6345312)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = a2
	Fn10157(m, a+752, a+448, 1140656, 6345384)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = d
	C = *(*int32)(unsafe.Add(b, uint32(a)+760))
	if C != 72 {
		goto z
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto n
	}
	f = base.I32_trunc_sat_f64_u(d)
A:
	if 2147483646 < uint32(f) {
		goto o
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto o
	}
	cg = *(*float64)(unsafe.Add(b, uint32(a)+752))
	E = base.I32_trunc_sat_f64_u(cg)
	p = e + E
	ap = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(ap) <= uint32(f) {
		goto c
	}
	aq = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(aq) <= uint32(f) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(b, uint32(p)+4))
	i = *(*int64)(unsafe.Add(b, uint32(e+ar+f<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto B
	}
	y = base.F64_reinterpret_i64(i)
	u = 1
p:
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = y
f:
	G = *(*int32)(unsafe.Add(b, uint32(a)+776))
	if G != 72 {
		goto C
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if bm != 1 {
		goto g
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+720))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto q
	}
	g = base.I32_trunc_sat_f64_u(l)
D:
	if 2147483646 < uint32(g) {
		goto r
	}
	if base.F64_ne(l, base.F64_convert_i32_u(g)) != 0 {
		goto r
	}
	cj = *(*float64)(unsafe.Add(b, uint32(a)+768))
	I = base.I32_trunc_sat_f64_u(cj)
	q = e + I
	aw = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(aw) <= uint32(g) {
		goto h
	}
	ax = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(ax) <= uint32(g) {
		goto h
	}
	ay = *(*int32)(unsafe.Add(b, uint32(q)+4))
	j = *(*int64)(unsafe.Add(b, uint32(e+ay+g<<3)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = j
i:
	v = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = v
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bB
	if base.I32_wrap_i64(v) != 0 {
		V = v
		goto F
	}
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(I)
	U = 72
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = U
	bC = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bC
	Fn9424(m, a+704, a+224, g)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+712))
	V = bD
F:
	cl = *(*float64)(unsafe.Add(b, uint32(a)+704))
	o = cl
	n = V
G:
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = n
	W = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	ab = *(*float64)(unsafe.Add(b, uint32(l1)))
	if n != 1 {
		goto H
	}
	if W != 1 {
		goto b
	}
	if base.F64_eq(o, ab) != 0 {
		goto d
	}
b:
	d = base.F64_add(d, float64(1))
	goto v
I:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aY
	al = Fn10149(m, a+512, a+496)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != -1 {
		goto y
	}
	goto m
w:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aU
	Fn9872(m, a+2896, a+528)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = Q
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = Y
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = R
	if Q != R {
		goto I
	}
	Z = Y
	goto x
z:
	if C&-129 != 67 {
		goto J
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bd
	Fn9060(m, a+2896, a+400, a+384)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bf
	goto f
n:
	if base.F64_gt(d, float64(0)) != 0 {
		goto K
	}
	D = 0
L:
	f = D
	goto A
K:
	D = -1
	goto L
o:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a9
	Fn9878(m, a+720, a+368, a+352)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto f
c:
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = base.F64_convert_i32_u(E)
	S = 72
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = S
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a4
	Fn9424(m, a+2896, a+336, f)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	ci = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	y = ci
	u = a5
	goto p
B:
	if i&4398046511104 == 0 {
		goto M
	}
	F = a + 2896
	*(*int64)(unsafe.Add(b, uint32(F)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	ch = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	aa = ch
	t = a3
N:
	if base.I32_wrap_i64(t) != 0 {
		y = aa
		u = t
		goto p
	}
	goto c
M:
	aa = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	t = int64(uint64(i)>>43) & 255
	goto N
J:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bj
	Fn9878(m, a+2896, a+432, a+416)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bl
	goto f
h:
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = T
	goto i
j:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	ck = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	o = ck
	n = bA
	goto G
g:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bz
	Fn9878(m, a+2896, a+288, a+272)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
C:
	if G&-129 != 67 {
		goto g
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if br != 1 {
		goto g
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bv
	Fn9060(m, a+2896, a+320, a+304)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto j
q:
	if base.F64_gt(l, float64(0)) != 0 {
		goto O
	}
	H = 0
P:
	g = H
	goto D
O:
	H = -1
	goto P
r:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bq
	Fn9878(m, a+2896, a+256, a+240)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto j
E:
	if j&4398046511104 != 0 {
		J = a + 2896
		*(*int64)(unsafe.Add(b, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
d:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bP
	Fn10157(m, a+688, a+144, 1140656, 6345456)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = d
	L = *(*int32)(unsafe.Add(b, uint32(a)+696))
	if L != 72 {
		goto Q
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto s
	}
	h = base.I32_trunc_sat_f64_u(d)
R:
	if 2147483646 < uint32(h) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto t
	}
	cm = *(*float64)(unsafe.Add(b, uint32(a)+688))
	O = base.I32_trunc_sat_f64_u(cm)
	s = e + O
	aG = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(aG) <= uint32(h) {
		goto e
	}
	aH = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(aH) <= uint32(h) {
		goto e
	}
	aI = *(*int32)(unsafe.Add(b, uint32(s)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+aI+h<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto S
	}
	z = base.F64_reinterpret_i64(k)
	x = 1
u:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = x
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = z
k:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a))) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cc
	Fn9643(m, a+2896, a+16, a)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
H:
	K = base.I32_wrap_i64(W)
	r = base.I32_wrap_i64(n)
	if r&-129 != 67 {
		goto T
	}
	if K&-129 == 67 {
		goto U
	}
T:
	if r != K {
		goto b
	}
	if r != 4 {
		goto V
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bH
	aD = Fn10146(m, a+208, a+192)
	b = m.M
	if aD == 0 {
		goto d
	}
	goto b
U:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bL
	aE = Fn10130(m, a+176, a+160)
	b = m.M
	if aE == 0 {
		goto b
	}
	goto d
V:
	if base.I32_trunc_sat_f64_u(o) == base.I32_trunc_sat_f64_u(ab) {
		goto d
	}
	goto b
Q:
	if L&-129 != 67 {
		goto W
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = b0
	Fn9060(m, a+2896, a+96, a+80)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = b2
	goto k
s:
	if base.F64_gt(d, float64(0)) != 0 {
		goto X
	}
	N = 0
Y:
	h = N
	goto R
X:
	N = -1
	goto Y
t:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bW
	Fn9878(m, a+656, a+64, a+48)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto k
e:
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(O)
	X = 72
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = X
	bR = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bR
	Fn9424(m, a+2896, a+32, h)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	co = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	z = co
	x = bS
	goto u
S:
	if k&4398046511104 == 0 {
		goto Z
	}
	P = a + 2896
	*(*int64)(unsafe.Add(b, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	cn = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	ac = cn
	w = bQ
aa:
	if base.I32_wrap_i64(w) != 0 {
		z = ac
		x = w
		goto u
	}
	goto e
Z:
	ac = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	w = int64(uint64(k)>>43) & 255
	goto aa
W:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b6
	Fn9878(m, a+2896, a+128, a+112)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = b8
	goto k
}
