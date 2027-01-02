package p122

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p121"
	"unsafe"
)

func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aF, b, aG, aH, aI, aJ, aK, aL, z, e, f, aM, g, t, aN, A int32
	var B, C, aO, D, h, aP, i, u, aQ, E, F, G, aR, aS, aT, aU int32
	var H, c, j, aV, k, v, aW, I, J, K, aX, aY, aZ, L, l, a0 int32
	var n, w, a1, N, O, P, a2, a3, a4, a5, a6, Q, o, a7, p, x int32
	var a8, R, S, T, a9, ba, U, bb, bc, V, q, bd, r, y, be, W int32
	var X, Y, bf, bg, bh, bi, bj, bk int32
	var d, Z, aa, bl, bm, ab, bn, bo, ac, ad, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, ae, af, s, ag, ah, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ai, aj, ak int64
	var al, bT, bU, am, bV, bW, bX, bY, bZ, b0, an, ao, b1, b2, ap, b3 int64
	var b4, aq, ar, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, as, cf, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, at, au, cu int64
	var cv, cw, cx, cy, cz, av, aw, ax, ay, cA, cB, cC, cD, cE, cF int64
	var az, aA, cG, cH, cI, cJ, cK, cL, aB, aC, cM, cN, aD, aE, cO, cP float64
	var cQ, cR, cS float64
	aF = m.G0
	b = aF - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aG-(b+1024)) < 131073 {
		goto d
	}
	Fn8678(m, b+1024)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Z
	aa = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aa
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aa
	Fn9906(m, b+880, b+672, b+656)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(ab+-1) {
		goto p
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto e
	}
f:
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*float64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bP == 7 {
		goto q
	}
	j = H
r:
	if j == 0 {
		k = H
		goto s
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aV
s:
	if k == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[2])))
	if int32(uint32(v)>>16) != k {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	I = c + aW
	J = v & 65535
	K = J << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bQ
	cL = *(*float64)(unsafe.Add(a, uint32(I+K+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cL
t:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak
	al = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ai
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	Fn9870(m, b+784, b+400, b+384, b+368)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(am+-1) {
		goto u
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto h
	}
i:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	Fn10155(m, b+992, b+80, 227976, 3621048, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aw
	ax = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ay
	cA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	Fn9876(m, b+720, b+64, b+48, b+32, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = cF
	Fn10015(m, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 3072
	return
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK == 0 {
		goto v
	}
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ac
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ad
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	Fn9166(m, b+1008, b+624, 146256, b+608, 3620400, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bs
	z = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bt == 7 {
		goto w
	}
	f = z
x:
	if f == 0 {
		g = z
		goto y
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = aM
y:
	if g == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[3])))
	if int32(uint32(t)>>16) != g {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	A = e + aN
	B = t & 65535
	C = B << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bu
	cH = *(*float64)(unsafe.Add(a, uint32(A+C+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cH
z:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = by
	D = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bz == 7 {
		goto A
	}
	h = D
B:
	if h == 0 {
		i = D
		goto C
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = aP
C:
	if i == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[4])))
	if int32(uint32(u)>>16) != i {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	E = e + aQ
	F = u & 65535
	G = F << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bA
	cJ = *(*float64)(unsafe.Add(a, uint32(E+G+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cJ
D:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ah
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ah
	Fn9933(m, b+928, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bO
	Fn9876(m, l0, b+480, b+464, b+448, b+432)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
p:
	if ab == 0 {
		goto f
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bo
	aJ = Fn10003(m, b+640)
	a = m.M
	if aJ == 0 {
		goto f
	}
	goto e
v:
	Fn10017(m, 42, 96824)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	f = base.I32_trunc_sat_f64_u(cG)
	goto x
j:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bw
	Fn9162(m, b+832, b+592, 291152, 3620472)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto z
A:
	h = base.I32_trunc_sat_f64_u(cI)
	goto B
k:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	Fn9162(m, b+832, b+576, 291136, 3620544)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto D
q:
	j = base.I32_trunc_sat_f64_u(cK)
	goto r
g:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	Fn9162(m, b+832, b+416, 267832, 3620616)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto t
h:
	L = 0
	cM = *(*float64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bX == 7 {
		goto E
	}
	l = L
F:
	if l == 0 {
		n = L
		goto G
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a0
G:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[5])))
	if int32(uint32(w)>>16) != n {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + a1
	O = w & 65535
	P = O << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bY
	cN = *(*float64)(unsafe.Add(a, uint32(N+P+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cN
H:
	an = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	Fn9881(m, b+752, b+320, b+304)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ap+-1) {
		goto I
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) != 1 {
		goto c
	}
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
u:
	if am == 0 {
		goto i
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bW
	aZ = Fn10003(m, b+352)
	a = m.M
	if aZ == 0 {
		goto i
	}
	goto h
E:
	l = base.I32_trunc_sat_f64_u(cM)
	goto F
l:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b0
	Fn9162(m, b+832, b+336, 268008, 3620688)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto H
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 == 0 {
		goto K
	}
	aq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aq
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ar
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	Fn9166(m, b+960, b+272, 146256, b+256, 3620760, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b8
	Q = 0
	cO = *(*float64)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 7 {
		goto L
	}
	o = Q
M:
	if o == 0 {
		p = Q
		goto N
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a7
N:
	if p == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[6])))
	if int32(uint32(x)>>16) != p {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	R = c + a8
	S = x & 65535
	T = S << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ca
	cP = *(*float64)(unsafe.Add(a, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cP
O:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ce
	ba = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	U = c + ba
	cQ = *(*float64)(unsafe.Add(a, uint32(U)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cQ
	as = int64(*(*uint8)(unsafe.Add(a, uint32(U)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	cf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cf
	Fn10157(m, b+896, b+224, 302464, 3620904)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ci
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cn
	Fn9876(m, b+832, b+208, b+192, b+176, b+160)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cp
	V = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cq == 7 {
		goto P
	}
	q = V
Q:
	if q == 0 {
		r = V
		goto R
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bd
R:
	if r == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[7])))
	if int32(uint32(y)>>16) != r {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	W = c + be
	X = y & 65535
	Y = X << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cr
	cS = *(*float64)(unsafe.Add(a, uint32(W+Y+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cS
o:
	at = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	Fn9870(m, l0, b+128, b+112, b+96)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
I:
	if ap == 0 {
		goto c
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b4
	a4 = Fn10003(m, b+288)
	a = m.M
	if a4 != 0 {
		goto J
	}
	goto c
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	o = base.I32_trunc_sat_f64_u(cO)
	goto M
m:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	Fn9162(m, b+832, b+240, 245448, 3620832)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto O
P:
	q = base.I32_trunc_sat_f64_u(cR)
	goto Q
n:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	Fn9162(m, b+832, b+144, 307800, 3620976)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn1211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ch, b, ci, cj, ao, d, t, ck, ap, cl, cm, cn, z, A, B, aq int32
	var co, cp, u, C, ar, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var as, cB, at, D, v, au, cC, cD, cE, cF, w, E, av, cG, cH, cI int32
	var aw, cJ, cK, ax, cL, ay, cM, n, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, az, aA, h, aB, V, cZ, c0, c1, c2, c3, c4, c5 int32
	var aC, aD, W, F, c6, c7, c8, c9, o, aE, da, G, aF, X, db, dc int32
	var dd, de, df, aG, aH, i, aI, Y, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, aJ, aK, Z, H, ds, dt, du, dv, p, aL, dw, I int32
	var aM, aa, dx, dy, dz, dA, dB, dC, dD, dE, aN, aO, ab, J, dF, dG int32
	var dH, dI, q, aP, dJ, K, dK, dL, aQ, dM, dN, aR, dO, dP, dQ, dR int32
	var aS, ac, dS, dT, dU, aT, aU, ad, L, dV, dW, dX, dY, r, aV, dZ int32
	var N, d0, d1, aW, d2, aX, aY, d3, d4, d5, d6, d7, aZ, a0, ae, O int32
	var d8, d9, ea, eb, s, a1, ec, P, a2, ed, ee, ef, eg, eh, a3, f int32
	var a4, ei, ej int32
	var c, a5, ek, el, em, en, eo, ep, eq, er, es, a6, et, eu, ev, a7 int64
	var a8, ew, ex, ey, ez, eA, eB, eC, eD, a9, eE, eF, eG, af, eH, eI int64
	var eJ, eK, eL, ba, eM, eN, Q, bb, bc, ag, eO, eP, R, bd, be, ah int64
	var eQ, eR, bf, bg, eS, eT, bh, bi, eU, eV, bj, bk, eW, eX, bl, bm int64
	var eY, eZ, bn, bo, bp, e0, e1, bq, e2, ai, br, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, bs, ff, bt, aj, fg, fh, fi, fj, fk int64
	var fl, ak, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, bu, fw, al, fx int64
	var S, am, fy, fz, fA, fB, fC, fD, fE, an, fF, fG, fH, fI, bv, fJ int64
	var fK, fL, fM, fN, bw, g, bx, by, fO, fP, T, fQ, fR, fS, fT, bz int64
	var fU, fV, fW, fX, bA, fY, fZ, bB, bC, f0, f1, f2, f3, f4, f5, bD int64
	var bE, f6, f7, f8, f9, ga, gb, bF, bG, bH, gc, gd, ge, gf, gg, gh int64
	var bI, j, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, bJ, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, bK, k, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl, hm, bL, hn, ho, bM, hp, hq, hr, hs, ht int64
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, bN, bO, hU, bP, hV, hW int64
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, bQ, h8, h9, bR, ia int64
	var ib, ic, id, ie, ig, ih, ii, bS, ij, bT, ik, il, bU, im, in, io int64
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, bV, bW, iA, iB, iC int64
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, bX, bY, iM, iN, iO, iP, iQ int64
	var iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6 int64
	var i7, i8, i9, bZ, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int64
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, b0, b1, jw, jx, jy, jz int64
	var b2, b3, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, b4, jM int64
	var jN, jO int64
	var jP, b5, b6, jQ, jR, jS, jT, jU, jV, b7, jW, jX, jY, jZ, U, j0 float64
	var j1, j2, j3, j4, b8, l, b9, e, j5, ca, cb, j6, x, j7, j8, y float64
	var j9, ka, kb, kc, kd, cc, ke, kf, cd, ce, kg, kh, cf, cg, ki, kj float64
	var kk float64
	_, _, _ = cN, cO, cP
	ch = m.G0
	b = ch - 4656
	m.G0 = b
	if 33030144 <= uint32(b+2576) {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ci-(b+2576)) < 131073 {
		goto p
	}
	Fn8678(m, b+2576)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
p:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	ao = 2
	Fn9120(m, b+2544, ao)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	jP = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	t = d + base.I32_trunc_sat_f64_u(jP)
	ck = 257
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(ck)
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = c
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if ap != 0 {
		goto K
	}
	cl = Fn10115(m, 553528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(cl)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a5
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = em
	Fn9394(m, b+4640, b+2080, 2333832, b+2064)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
L:
	en = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eq
	Fn10157(m, b+2512, b+2048, 128016, 4484832)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	A = Fn10049(m, z, 72)
	a = m.M
	B = d + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = es
	Fn10109(m, A, aq, b+2032)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(A)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a6
	et = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ev
	Fn9309(m, b+2560, b+2016, b+2000)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn9120(m, b+4640, 2)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a7
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ez
	Fn10157(m, l0, b+1984, 128040, 4484904)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	u = Fn10049(m, z, 72)
	a = m.M
	C = d + u
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = u + 16
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eB
	Fn10109(m, u, ar, b+1968)
	a = m.M
	eC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eD
	Fn10109(m, u, 1, b+1952)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(u)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a9
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eG
	Fn9309(m, b+2496, b+1936, b+1920)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = af
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eH
	if 1 < uint64(af+-1) {
		goto M
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) != 1 {
		goto f
	}
q:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if ba == 0 {
		goto r
	}
	if ba != 7 {
		goto N
	}
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.I32_trunc_sat_f64_u(jQ) == 0 {
		goto r
	}
N:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eN
	Fn10157(m, b+4640, b+1888, 316128, 4484976)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Q
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bb
	if Q != 0 {
		ag = Q
		goto s
	}
	jR = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.I32_trunc_sat_f64_u(jR) != 0 {
		ag = 0
		goto s
	}
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 4611686018427387904
	ag = bc
s:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eP
	Fn10157(m, b+4640, b+1872, 316144, 4485048)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = R
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bd
	if R != 0 {
		ah = R
		goto t
	}
	jS = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.I32_trunc_sat_f64_u(jS) != 0 {
		ah = 0
		goto t
	}
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4613937818241073152
	ah = be
t:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eR
	Fn10157(m, b+4640, b+1856, 222232, 4485120)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bf
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eT
	Fn10157(m, b+4640, b+1840, 222240, 4485192)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bh
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eV
	Fn10157(m, b+4640, b+1824, 222232, 4485264)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bj
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eX
	Fn10157(m, b+4640, b+1808, 222240, 4485336)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bm
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eZ
	bn = 1
	if ag != bn {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	jT = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_add(jT, float64(1))
	ai = bn
P:
	br = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if base.I32_wrap_i64(br) == 4 {
		goto Q
	}
	if ai&4294967295 != 4 {
		goto R
	}
Q:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e6
	Fn9070(m, b+4640, 1, b+1728, b+1712)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e8
S:
	D = Fn10049(m, z, 72)
	a = m.M
	v = d + D
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = D + 16
	au = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fe
	Fn10109(m, D, au, b+1696)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = -2243003720663040
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(D)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bs
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ff
	Fn8761(m, b+4640, b+1680)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aj != 72 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	jW = *(*float64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jW))))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(cD)
U:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fl
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if ak != 1 {
		goto u
	}
	if ah != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	jX = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	jY = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_add(jX, jY)
V:
	w = Fn10049(m, z, 72)
	a = m.M
	E = d + w
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = w + 16
	av = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ft
	Fn10109(m, w, av, b+1616)
	a = m.M
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fv
	Fn10109(m, w, 1, b+1600)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(w)
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bu
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fw
	Fn8762(m, b+2384, b+1584)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = al
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fx
	if al == 1 {
		goto W
	}
	if base.I32_wrap_i64(al) == 1 {
		goto v
	}
	S = bt
	U = b7
w:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = am
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fy
	if am == 1 {
		goto X
	}
	if base.I32_wrap_i64(am) == 1 {
		goto x
	}
y:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	aw = base.I32_wrap_i64(an)
	if base.I32_wrap_i64(ak) == 4 {
		goto Y
	}
	if aw != 4 {
		goto Z
	}
Y:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fI
	Fn9070(m, b+4640, 1, b+1520, b+1504)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bv
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fJ
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	g = bv
	l = j2
aa:
	Fn9120(m, b+4640, 2)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	if 1 < uint64(g+-1) {
		goto ab
	}
	b9 = float64(0)
	if base.F64_gt(l, b9)|base.F64_lt(l, b9) == 1 {
		goto z
	}
A:
	cd = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if bW != 1 {
		goto ac
	}
	if bV != 1 {
		goto d
	}
	if base.F64_eq(cd, ce) != 0 {
		goto e
	}
d:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iJ
	dU = 2
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[12]))))
	ad = aT * 12
	L = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[13])))
	dV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	if uint32(dV) <= uint32(L) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[13]))) = L + aU
	dW = *(*int32)(unsafe.Add(a, _consts[15]))
	dX = 72
	*(*uint8)(unsafe.Add(a, uint32(dW+int32(uint32(L)>>4)))) = uint8(dX)
	r = L
ae:
	aV = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[0]))
	N = dZ + r
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = aV
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iL
	Fn10109(m, r, 0, b+208)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if base.I32_wrap_i64(bX) == 4 {
		goto af
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if bY&4294967295 != 4 {
		goto ag
	}
af:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iP
	Fn9070(m, b+4640, 1, b+160, b+144)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iR
ah:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iX
	aY = 1
	Fn10112(m, r, aY, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if d3 != aY {
		goto ai
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i3
	Fn9292(m, b+4640, b+64, b+48, b+32)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = U
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jH
	a3 = 3
	Fn9120(m, b+4640, a3)
	a = m.M
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jJ
	ki = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = d + base.I32_trunc_sat_f64_u(ki)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = U
	kj = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = kj
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(jK)
	kk = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = kk
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(jL)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	if a4 != 0 {
		goto aj
	}
	ei = Fn10115(m, 553560)
	a = m.M
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(ei)
	jM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b))) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	Fn9394(m, b+4640, b+16, 2333904, b)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
ak:
	m.G0 = b + 4656
	return
a:
	return
K:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(ap)
	goto L
f:
	Fn9120(m, b+2528, 2)
	a = m.M
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eL
	goto q
M:
	if af == 0 {
		goto f
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eJ
	cr = Fn10003(m, b+1904)
	a = m.M
	if cr != 0 {
		goto q
	}
	goto f
r:
	Fn10017(m, 42, 96968)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bo = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bo
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bp
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bp
	Fn9558(m, b+4640, b+1792, b+1776)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bq
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = e2
	ai = bq
	goto P
R:
	if br == 1 {
		as = b + 2544
		goto al
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fa
	Fn9067(m, b+4640, b+1760)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	as = b + 4640
al:
	jU = *(*float64)(unsafe.Add(a, uint32(as)))
	if ai == 1 {
		at = b + 2528
		goto am
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fc
	Fn9067(m, b+4624, b+1744)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	at = b + 4624
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	jV = *(*float64)(unsafe.Add(a, uint32(at)))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_sub(jU, jV)
	goto S
T:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fh
	Fn9872(m, b+4640, b+1664)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fj
	goto U
u:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fp
	Fn9558(m, b+4640, b+1648, b+1632)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fr
	goto V
v:
	S = 1
	U = float64(0)
	goto w
W:
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.F64_ne(jZ, float64(-1)) != 0 {
		S = bt
		U = b7
		goto w
	}
	goto v
x:
	if aj != 72 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	j1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cH = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(j1))))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(cH)
ao:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fE
	goto y
X:
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.F64_ne(j0, float64(-1)) != 0 {
		goto y
	}
	goto x
an:
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fA
	Fn9872(m, b+4640, b+1568)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fC
	goto ao
Z:
	if ak == 1 {
		ax = b + 2416
		goto ap
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fL
	Fn9067(m, b+4640, b+1552)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ax = b + 4640
ap:
	j3 = *(*float64)(unsafe.Add(a, uint32(ax)))
	if an == 1 {
		ay = b + 2448
		goto aq
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fN
	Fn9067(m, b+4624, b+1536)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ay = b + 4624
aq:
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bw
	j4 = *(*float64)(unsafe.Add(a, uint32(ay)))
	b8 = base.F64_sub(j3, j4)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = b8
	g = bw
	l = b8
	goto aa
z:
	n = base.I32_wrap_i64(aj)
	cN = base.B2i32(n != 72)
	cO = base.B2i32(n&-129 != 67)
	e = float64(0)
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = l
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	cP = base.B2i32(g != T)
	if g != T {
		goto as
	}
	if base.F64_le(e, l) != 0 {
		goto B
	}
	goto b
ab:
	if g == 0 {
		goto A
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fP
	cM = Fn10003(m, b+1488)
	a = m.M
	if cM == 0 {
		goto A
	}
	goto z
B:
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = e
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bz
	if an != bz {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_add(e, j5)
au:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(bA+-1) {
		goto av
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) != 1 {
		goto g
	}
aw:
	if base.F64_ne(e, float64(0)) != 0 {
		goto ax
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if base.I32_wrap_i64(bF) != 4 {
		goto ay
	}
	bG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bG
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bH
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bH
	Fn9070(m, b+4640, 1, b+976, b+960)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gf
az:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if n != 72 {
		goto aA
	}
	if bI != 1 {
		goto h
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto C
	}
	h = base.I32_trunc_sat_f64_u(x)
aB:
	if 2147483646 < uint32(h) {
		goto D
	}
	if base.F64_ne(x, base.F64_convert_i32_u(h)) != 0 {
		goto D
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = base.I32_trunc_sat_f64_u(j7)
	V = d + aB
	cZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(cZ) <= uint32(h) {
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(c0) <= uint32(h) {
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+c1+h<<3)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j
j:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bO
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hU
	if base.I32_wrap_i64(bO) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(aB)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bP
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hV
	Fn9424(m, b+4640, b+848, h)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hX
aD:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hZ
k:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if dB != 72 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	dC = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(kb))))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(dC)
aF:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h7
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	dE = 2
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[12]))))
	ab = aN * 12
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[13])))
	dF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	if uint32(dF) <= uint32(J) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[13]))) = J + aO
	dG = *(*int32)(unsafe.Add(a, _consts[15]))
	dH = 72
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(J)>>4)))) = uint8(dH)
	q = J
aH:
	aP = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	K = dJ + q
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = aP
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h9
	Fn10109(m, q, 0, b+816)
	a = m.M
	if base.I32_wrap_i64(bQ) == 4 {
		goto E
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if bR&4294967295 == 4 {
		goto E
	}
	if bQ == 1 {
		cc = kc
		goto aI
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ib
	Fn9067(m, b+4640, b+800)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	kd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	cc = kd
aI:
	if bR == 1 {
		aQ = b + 2432
		goto aJ
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = id
	Fn9067(m, b+4624, b+784)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aQ = b + 4624
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	ke = *(*float64)(unsafe.Add(a, uint32(aQ)))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_sub(cc, ke)
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	kf = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_add(kf, float64(1))
aL:
	im = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = in
	aR = 1
	Fn10112(m, q, aR, b+704)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	dO = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if dO != aR {
		goto aM
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = it
	Fn9292(m, b+4640, b+640, b+624, b+608)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
c:
	e = base.F64_add(e, float64(1))
	goto ar
as:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fT
	cQ = Fn10149(m, b+1472, b+1456)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if 0 < cQ {
		goto b
	}
	goto B
at:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fX
	Fn9558(m, b+2352, b+1440, b+1424)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto au
g:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if cU != 1 {
		goto aN
	}
	bB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bB
	bC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bC
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bC
	Fn9292(m, b+4640, b+544, b+528, b+512)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f5
	goto c
av:
	if bA == 0 {
		goto g
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fZ
	cT = Fn10003(m, b+1408)
	a = m.M
	if cT != 0 {
		goto aw
	}
	goto g
aN:
	bD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bD
	bE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bE
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	Fn9292(m, b+4640, b+592, b+576, b+560)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gb
	goto c
i:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bN
	goto j
ax:
	if g != T {
		goto F
	}
	if base.F64_ne(e, l) != 0 {
		goto F
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gE
	c5 = 2
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[12]))))
	W = aC * 12
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	c6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	if uint32(c6) <= uint32(F) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[13]))) = F + aD
	c7 = *(*int32)(unsafe.Add(a, _consts[15]))
	c8 = 72
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(F)>>4)))) = uint8(c8)
	o = F
aP:
	aE = 0
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	G = da + o
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = aE
	aF = d + o
	X = 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = X
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = -2243003720663040
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gG
	Fn10109(m, o, X, b+1392)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(o)
	db = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if db != X {
		goto aQ
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gM
	Fn9292(m, b+4640, b+1328, b+1312, b+1296)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gO
	goto c
ay:
	if bF == 1 {
		az = b + 2352
		goto aR
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gh
	Fn9067(m, b+4640, b+992)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	az = b + 4640
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	j6 = *(*float64)(unsafe.Add(a, uint32(az)))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_add(j6, float64(-1))
	goto az
h:
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gy
	Fn9878(m, b+4640, b+912, b+896)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gA
	goto k
aA:
	if n&-129 != 67 {
		goto h
	}
	if bI != 1 {
		goto h
	}
	gp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gs
	Fn9060(m, b+4640, b+944, b+928)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gu
	goto k
C:
	if base.F64_gt(x, float64(0)) != 0 {
		goto aS
	}
	aA = 0
aT:
	h = aA
	goto aB
aS:
	aA = -1
	goto aT
D:
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gl
	Fn9878(m, b+4640, b+880, b+864)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gn
	goto k
aC:
	if j&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = e
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if base.I32_wrap_i64(bJ) != 4 {
		goto aU
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g0
	Fn9070(m, b+4640, 1, b+1264, b+1248)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = g2
aV:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if n != 72 {
		goto aW
	}
	if bK != 1 {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto G
	}
	i = base.I32_trunc_sat_f64_u(y)
aX:
	if 2147483646 < uint32(i) {
		goto H
	}
	if base.F64_ne(y, base.F64_convert_i32_u(i)) != 0 {
		goto H
	}
	j9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aI = base.I32_trunc_sat_f64_u(j9)
	Y = d + aI
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(dg) <= uint32(i) {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(dh) <= uint32(i) {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+di+i<<3)))
	if k == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(k) {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
n:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ho
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dm != 0 {
		goto aZ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(aI)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bM
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hp
	Fn9424(m, b+4640, b+1136, i)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hr
aZ:
	hs = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ht
o:
	do = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if do != 72 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	dp = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ka))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(dp)
a1:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hB
	dr = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[12]))))
	Z = aJ * 12
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[13])))
	ds = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[14])))
	if uint32(ds) <= uint32(H) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[13]))) = H + aK
	dt = *(*int32)(unsafe.Add(a, _consts[15]))
	du = 72
	*(*uint8)(unsafe.Add(a, uint32(dt+int32(uint32(H)>>4)))) = uint8(du)
	p = H
a3:
	aL = 0
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	I = dw + p
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = aL
	aM = d + p
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aa
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = -2243003720663040
	hC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hD
	Fn10109(m, p, aa, b+1104)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(p)
	dx = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if dx != aa {
		goto a4
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hJ
	Fn9292(m, b+4640, b+1040, b+1024, b+1008)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hL
	goto c
aO:
	c9 = Fn10019(m, aD, 72)
	a = m.M
	o = c9
	goto aP
aQ:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gU
	Fn9292(m, b+4640, b+1376, b+1360, b+1344)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gW
	goto c
aU:
	if bJ == 1 {
		aG = b + 2352
		goto a5
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = g4
	Fn9067(m, b+4640, b+1280)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aG = b + 4640
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	j8 = *(*float64)(unsafe.Add(a, uint32(aG)))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_sub(j8, e)
	goto aV
m:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bL
	goto n
l:
	hh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hk
	Fn9878(m, b+4640, b+1200, b+1184)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hm
	goto o
aW:
	if n&-129 != 67 {
		goto l
	}
	if bK != 1 {
		goto l
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = he
	Fn9060(m, b+4640, b+1232, b+1216)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hg
	goto o
G:
	if base.F64_gt(y, float64(0)) != 0 {
		goto a6
	}
	aH = 0
a7:
	i = aH
	goto aX
a6:
	aH = -1
	goto a7
H:
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = g8
	Fn9878(m, b+4640, b+1168, b+1152)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ha
	goto o
aY:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto n
a0:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hv
	Fn9872(m, b+4640, b+1120)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hx
	goto a1
a2:
	dv = Fn10019(m, aK, 72)
	a = m.M
	p = dv
	goto a3
a4:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hR
	Fn9292(m, b+4640, b+1088, b+1072, b+1056)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hT
	goto c
aE:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h1
	Fn9872(m, b+4640, b+832)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h3
	goto aF
aG:
	dI = Fn10019(m, aO, 72)
	a = m.M
	q = dI
	goto aH
a8:
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bT
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = il
	bU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bT
	Fn9558(m, b+2176, b+736, b+720)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto aL
E:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ii
	Fn9070(m, b+4640, 1, b+768, b+752)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bS
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ij
	if bS != 1 {
		goto a8
	}
	goto aK
aM:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = iz
	Fn9292(m, b+4640, b+688, b+672, b+656)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto c
e:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(bZ+-1) {
		goto a9
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) == 1 {
		goto I
	}
J:
	if aw != 1 {
		goto ba
	}
	b0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = b0
	b1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b1
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	Fn9292(m, b+4640, b+256, b+240, b+224)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto b
ac:
	aS = base.I32_wrap_i64(bV)
	ac = base.I32_wrap_i64(bW)
	if ac&-129 != 67 {
		goto bb
	}
	if aS&-129 == 67 {
		goto bc
	}
bb:
	if ac != aS {
		goto d
	}
	if ac != 4 {
		goto bd
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iD
	dS = Fn10146(m, b+496, b+480)
	a = m.M
	if dS == 0 {
		goto e
	}
	goto d
bd:
	if base.I32_trunc_sat_f64_u(cd) == base.I32_trunc_sat_f64_u(ce) {
		goto e
	}
	goto d
bc:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iH
	dT = Fn10130(m, b+464, b+448)
	a = m.M
	if dT == 0 {
		goto d
	}
	goto e
ad:
	dY = Fn10019(m, aU, 72)
	a = m.M
	r = dY
	goto ae
ag:
	if bX == 1 {
		aW = b + 2400
		goto be
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iT
	Fn9067(m, b+4640, b+192)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	aW = b + 4640
be:
	kg = *(*float64)(unsafe.Add(a, uint32(aW)))
	if bY == 1 {
		aX = b + 2432
		goto bf
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iV
	Fn9067(m, b+4624, b+176)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aX = b + 4624
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	kh = *(*float64)(unsafe.Add(a, uint32(aX)))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_sub(kg, kh)
	goto ah
ai:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i9
	Fn9292(m, b+4640, b+112, b+96, b+80)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto b
I:
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jd
	d7 = 2
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[12]))))
	ae = aZ * 12
	O = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	if uint32(d8) <= uint32(O) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[13]))) = O + a0
	d9 = *(*int32)(unsafe.Add(a, _consts[15]))
	ea = 72
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(O)>>4)))) = uint8(ea)
	s = O
bh:
	a1 = 0
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	P = ec + s
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = a1
	je = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jf
	Fn10109(m, s, 0, b+416)
	a = m.M
	a2 = d + s
	*(*int64)(unsafe.Add(a, uint32(a2)+24)) = -2243003720663040
	*(*int32)(unsafe.Add(a, uint32(a2))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 72
	ed = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if ed != 1 {
		goto bi
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jl
	Fn9292(m, b+4640, b+352, b+336, b+320)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jn
	goto b
a9:
	if bZ == 0 {
		goto J
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jb
	d6 = Fn10003(m, b+432)
	a = m.M
	if d6 == 0 {
		goto J
	}
	goto I
bg:
	eb = Fn10019(m, a0, 72)
	a = m.M
	s = eb
	goto bh
bi:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jt
	Fn9292(m, b+4640, b+400, b+384, b+368)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jv
	goto b
ba:
	b2 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = b2
	b3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = b3
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b3
	Fn9292(m, b+4640, b+304, b+288, b+272)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto b
aj:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(a4)
	goto ak
}
func Fn3043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var cO, a, cP, cQ, cR, cS, cT, cU, d, W, X, G, cV, f, Y, cW int32
	var cX, cY, cZ, H, c0, c1, c2, Z, c3, k, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, aa, ab, dj, ac, ad, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, z, A, ae, af, dt, du, dv, dw, ag int32
	var B, dx, C, I, dy, ah, ai, aj, dz, dA, dB, ak, J, e, al, dC int32
	var dD, dE, K, dF, dG, dH, am, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, L, dT, an, i, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ao, N, g, ap, ea, eb, ec, O, ed, ee int32
	var ef, aq, ar, eg, eh, ei, w, l, ej, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu int32
	var c, as, at, au, ev, ew, av, v, aw, ax, ay, az, ex, aA, ey, ez int64
	var eA, eB, o, eC, P, aB, eD, eE, Q, eF, eG, R, p, aC, aD, eH int64
	var eI, q, S, aE, D, eJ, aF, eK, eL, eM, eN, aG, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, aH, e2, e3, aI, aJ, aK int64
	var aL, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aM int64
	var fi, fj, fk, fl, aN, fm, fn, aO, aP, aQ, aR, fo, fp, aS, fq, fr int64
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, aT, fB, fC, fD, fE, fF, fG int64
	var fH, fI, fJ, aU, fK, fL, aV, aW, aX, aY, aZ, a0, fM, fN, fO, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, a1, a2, a3, a4, fY, fZ, f0, f1 int64
	var f2, f3, f4, f5, a5, f6, f7, f8, f9, ga, gb, gc, a6, a7, a8, a9 int64
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, ba, bb, bc int64
	var bd, be, gr, bf, bg, gs, gt, gu, gv, j, r, gw, gx, s, bh, bi int64
	var gy, gz, gA, gB, gC, gD, gE, gF, bj, bk, gG, gH, gI, bl, bm, bn int64
	var n, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, bo, T, gU, bp int64
	var gV, gW, bq, E, br, bs, bt, gX, gY, bu, gZ, g0, g1, g2, bv, bw int64
	var bx, g3, g4, g5, g6, x, by, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, bz, bA, hi, hj, bB, hk, hl, bC, bD, bE, bF, bG, bH, hm int64
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, bI, hy, hz, bJ, bK int64
	var hA, hB, bL, bM, t, hC, hD, hE, hF, u, bN, bO, hG, hH, hI, hJ int64
	var hK, bP, bQ, hL, bR, hM, hN, hO, bS, bT, hP, hQ, bU, hR, hS, bV int64
	var bW, bX, bY, bZ, b0, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int64
	var h4, b1, h5, h6, h7, h8, b2, b3, h9, ia, b4, ib, ic, id, ie, b5 int64
	var ig, ih, b6, b7, b8, b9, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv int64
	var iw, ix, ca, iy, U, V, iz, cb, cc, F, iA, cd, ce, cf, cg, ch float64
	var ci, cj, ck, cl, cm, cn, co, iB, iC, iD, iE, iF, h, iG, cp, cq float64
	var iH, cr, cs, ct, cu, cv, iI, cw, cx, cy, cz, y, cA, cB, cC, cD float64
	var iJ, iK, cE, cF, iL, cG, cH, cI, cJ, cK, cL, cM, cN float64
	cO = m.G0
	a = cO - 4992
	m.G0 = a
	if 33030144 <= uint32(a+2928) {
		goto z
	}
	cP = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(cP-(a+2928)) < 131073 {
		goto z
	}
	Fn8678(m, a+2928)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
z:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = as
	at = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = at
	au = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	ev = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ew
	Fn8869(m, a+2912, a+2096, a+2080, a+2064)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	av = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = av
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = v
	aw = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = v
	ax = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = v
	Fn9121(m, a+2896, a+2048, a+2032, a+2016)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ay = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = az
	ex = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = ex
	aA = az & 4294967295
	if aA == 72 {
		goto P
	}
	ey = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ez
	Fn9115(m, a+2864, a+2000)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = eB
	Fn10116(m, a+1984)
	b = m.M
P:
	cU = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	W = d + l1
	iw = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	X = base.I32_trunc_sat_f64_u(iw)
	G = d + X
	cV = int32(*(*uint8)(unsafe.Add(b, _consts[9])))
	f = cU
c:
	if aA != 72 {
		goto Q
	}
	Y = *(*int32)(unsafe.Add(b, uint32(G)))
	if Y <= f {
		goto f
	}
	if uint32(Y) <= uint32(f) {
		goto e
	}
	cW = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(cW) <= uint32(f) {
		goto e
	}
	cX = *(*int32)(unsafe.Add(b, uint32(G)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+cX+f<<3)))
	if o == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto R
	}
	Q = 1
	U = base.F64_reinterpret_i64(o)
A:
	k = f + 1
	q = Q
	F = U
g:
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = q
	S = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = S
	aE = int64(*(*uint8)(unsafe.Add(b, uint32(W)+96)))
	iA = *(*float64)(unsafe.Add(b, uint32(W)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = iA
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = q
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = aE
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = q
	Fn9870(m, a+2496, a+784, a+768, a+752)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if 1 < uint64(aF+-1) {
		goto S
	}
	cd = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) != 1 {
		f = k
		goto c
	}
T:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = eN
	Fn3038(m, a+4976, a+720)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if 1 < uint64(aG+-1) {
		goto U
	}
	cf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) != 1 {
		f = k
		goto c
	}
V:
	c8 = *(*int32)(unsafe.Add(b, uint32(a)+2824))
	if c8 != 9 {
		goto W
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = eR
	Fn8799(m, a+2768, a+672)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
X:
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = eX
	Fn10157(m, a+2752, a+656, 3152, 4259760)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = e1
	Fn8778(m, a+2464, a+640)
	b = m.M
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	if 1 < uint64(aH+-1) {
		goto Y
	}
	ch = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) == 1 {
		goto B
	}
C:
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ff
	Fn8758(m, a+4976, a+528, a+512)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = fh
Z:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	if 1 < uint64(aM+-1) {
		goto aa
	}
	cj = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		goto h
	}
i:
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fJ
	Fn8778(m, a+2400, a+304)
	b = m.M
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if 1 < uint64(aU+-1) {
		goto ab
	}
	cn = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto D
	}
E:
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fV
	Fn8757(m, a+4976, a+192, a+176)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = fX
ac:
	dp = *(*int32)(unsafe.Add(b, uint32(a)+2776))
	if dp != 72 {
		goto ad
	}
	iB = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	dq = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(iB))+12))
	if dq == 0 {
		goto ae
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a1
	Fn10157(m, a+2704, a+96, 111680, 4259832)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a3
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f1
	Fn9870(m, a+4976, a+80, a+64, a+48)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = f3
af:
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = gc
	f = k
	goto c
a:
	return
f:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	if gj != 0 {
		goto ag
	}
	iC = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	if base.I32_trunc_sat_f64_u(iC) == 0 {
		goto ah
	}
ag:
	Fn10117(m)
	b = m.M
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = gl
	Fn9116(m, a+4976, a+1936)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
ah:
	ag = 0
	iD = *(*float64)(unsafe.Add(b, uint32(l2)))
	gm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if gm == 7 {
		goto ai
	}
	B = ag
aj:
	if B == 0 {
		C = ag
		goto ak
	}
	dx = int32(*(*uint16)(unsafe.Add(b, uint32(d+B)+6)))
	C = dx
ak:
	if C == 0 {
		goto F
	}
	I = *(*int32)(unsafe.Add(b, uint32(d+C<<2&28)+uint32(_consts[21])))
	if int32(uint32(I)>>16) != C {
		goto F
	}
	dy = *(*int32)(unsafe.Add(b, uint32(d+B)+12))
	ah = d + dy
	ai = I & 65535
	aj = ai << 3
	gn = int64(*(*uint8)(unsafe.Add(b, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = gn
	iE = *(*float64)(unsafe.Add(b, uint32(ah+aj+I&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = iE
al:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bb
	bc = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = bc
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bd
	Fn9900(m, a+4976, a+1904, a+1888)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = be
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = gr
	bf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bf
	bg = be & 4294967295
	if bg == 72 {
		goto am
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = gt
	Fn9115(m, a+2848, a+1872)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = gv
	Fn10116(m, a+1856)
	b = m.M
am:
	iF = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	ak = base.I32_trunc_sat_f64_u(iF)
	J = d + ak
	e = 0
	h = float64(0)
	j = 7
b:
	if bg != 72 {
		goto an
	}
	al = *(*int32)(unsafe.Add(b, uint32(J)))
	if al <= e {
		goto j
	}
	if uint32(al) <= uint32(e) {
		goto k
	}
	dC = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if uint32(dC) <= uint32(e) {
		goto k
	}
	dD = *(*int32)(unsafe.Add(b, uint32(J)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+dD+e<<3)))
	if r == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(r) {
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = r
l:
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = T
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = gU
	if base.I32_wrap_i64(T) != 0 {
		bq = T
		goto ap
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_convert_i32_u(ak)
	bp = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bp
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = gV
	Fn9424(m, a+2800, a+1616, e)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	bq = gW
ap:
	an = a + 2800
	E = bq
	i = e + 1
aq:
	iI = *(*float64)(unsafe.Add(b, uint32(an)))
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = iI
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = E
	br = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = br
	Fn10157(m, a+4976, a+1600, 104480, 4259976)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bs
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = gY
	Fn9881(m, a+2304, a+1584, a+1568)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	if 1 < uint64(bu+-1) {
		goto ar
	}
	cw = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) != 1 {
		e = i
		goto b
	}
as:
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = g2
	Fn10157(m, a+4976, a+1536, 214592, 4260048)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bv
	Fn3038(m, a+4976, a+1520)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if 1 < uint64(bx+-1) {
		goto at
	}
	cy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		e = i
		goto b
	}
au:
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = g6
	x = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	y = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	Fn10157(m, a+4976, a+1488, 214592, 4260120)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = by
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = g7
	if base.I32_wrap_i64(by) != 9 {
		goto av
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = g9
	Fn8799(m, a+4976, a+1456)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = hb
aw:
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = hh
	Fn10157(m, a+4976, a+1440, 3152, 4260264)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bz
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = hj
	Fn8778(m, a+2288, a+1424)
	b = m.M
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	if 1 < uint64(bB+-1) {
		goto ax
	}
	cA = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto G
	}
H:
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = hv
	Fn8757(m, a+4976, a+1312, a+1296)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = hx
ay:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	if 1 < uint64(bI+-1) {
		goto az
	}
	cC = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) != 1 {
		e = i
		h = y
		j = x
		goto b
	}
aA:
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bJ
	bK = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2776)))
	if bK == 72 {
		goto aB
	}
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = hB
	Fn9115(m, a+4976, a+1264)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bL
	Fn10116(m, a+1248)
	b = m.M
aB:
	iJ = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	ao = base.I32_trunc_sat_f64_u(iJ)
	N = d + ao
	g = 0
d:
	if bK != 72 {
		goto aC
	}
	ap = *(*int32)(unsafe.Add(b, uint32(N)))
	if ap <= g {
		goto m
	}
	if uint32(ap) <= uint32(g) {
		goto n
	}
	ea = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if uint32(ea) <= uint32(g) {
		goto n
	}
	eb = *(*int32)(unsafe.Add(b, uint32(N)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+eb+g<<3)))
	if t == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(t) {
		goto aD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = t
o:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bQ
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hL
	if base.I32_wrap_i64(bQ) != 0 {
		goto aE
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(ao)
	bR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bR
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = hM
	Fn9424(m, a+4976, a+1184, g)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hO
aE:
	w = a + 2704
	l = g + 1
p:
	bS = *(*int64)(unsafe.Add(b, uint32(w)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(w)))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bS
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = hQ
	Fn8778(m, a+2224, a+1168)
	b = m.M
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	if 1 < uint64(bU+-1) {
		goto aF
	}
	cG = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto I
	}
J:
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = h2
	Fn8803(m, a+4976, a+1056, a+1040)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = h4
aG:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	if 1 < uint64(b1+-1) {
		goto aH
	}
	cI = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) != 1 {
		g = l
		goto d
	}
aI:
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = h8
	Fn10157(m, a+4976, a+1008, 214592, 4260336)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b2
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ia
	Fn3039(m, a+4976, l1, a+992, a+976)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if 1 < uint64(b4+-1) {
		goto aJ
	}
	cK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) != 1 {
		g = l
		goto d
	}
aK:
	id = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ie
	Fn8778(m, a+2192, a+944)
	b = m.M
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	if 1 < uint64(b5+-1) {
		goto aL
	}
	cM = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) == 1 {
		goto q
	}
K:
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = it
	Fn8801(m, a+4976, a+832, a+816)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = iv
	g = l
	goto d
Q:
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = eG
	Fn9207(m, a+4976, a+1968)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	V = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	iz = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	H = d + base.I32_trunc_sat_f64_u(iz)
	c0 = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(c0) < 3 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(c1) <= 2 {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(H)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+c2)+16))
	if p == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(p) {
		goto aM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = p
s:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	if 1 < uint64(aD+-1) {
		goto aN
	}
	cb = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) != 1 {
		k = f
		q = R
		F = V
		goto g
	}
	goto f
e:
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(X)
	aB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aB
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eD
	Fn9424(m, a+4976, a+800, f)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	iy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	Q = eE
	U = iy
	goto A
R:
	if o&4398046511104 == 0 {
		goto aO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	ix = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	P = eC
	ca = ix
aP:
	if base.I32_wrap_i64(P) != 0 {
		Q = P
		U = ca
		goto A
	}
	goto e
aO:
	P = int64(uint64(o)>>43) & 255
	ca = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto aP
r:
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aC
	goto s
aM:
	if p&4398046511104 != 0 {
		Z = a + 2512
		*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto s
aN:
	if aD == 0 {
		k = f
		q = R
		F = V
		goto g
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = eI
	c3 = Fn10003(m, a+1952)
	b = m.M
	if c3 != 0 {
		goto f
	}
	k = f
	q = R
	F = V
	goto g
S:
	if aF == 0 {
		f = k
		goto c
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = eL
	c5 = Fn10003(m, a+736)
	b = m.M
	if c5 == 0 {
		f = k
		goto c
	}
	goto T
U:
	if aG == 0 {
		f = k
		goto c
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = eP
	c7 = Fn10003(m, a+704)
	b = m.M
	if c7 == 0 {
		f = k
		goto c
	}
	goto V
W:
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = eT
	Fn10157(m, a+4976, a+688, 46288, 4259688)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = eV
	goto X
B:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aJ
	aK = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aL
	Fn9303(m, a+2736, a+608, a+592, -1535856657)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e9
	Fn9870(m, a+4976, a+576, a+560, a+544)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = fb
	goto Z
Y:
	if aH == 0 {
		goto C
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = e3
	dc = Fn10003(m, a+624)
	b = m.M
	if dc == 0 {
		goto C
	}
	goto B
h:
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fl
	Fn8778(m, a+2432, a+480)
	b = m.M
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	if 1 < uint64(aN+-1) {
		goto aQ
	}
	cl = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto L
	}
M:
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = fA
	ac = 0
	ad = Fn10106(m, ac, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ad))) = ac
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(ad)
	aT = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aT
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fF
	Fn8759(m, a+4976, a+352, a+336, a+320)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = fH
	goto i
aa:
	if aM == 0 {
		goto h
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fj
	dg = Fn10003(m, a+496)
	b = m.M
	if dg != 0 {
		goto i
	}
	goto h
L:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = aP
	aQ = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aR
	Fn9303(m, a+2720, a+448, a+432, 1512546099)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = fp
	aa = 0
	ab = Fn10106(m, aa, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ab))) = aa
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = base.F64_convert_i32_u(ab)
	aS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aS
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = fw
	Fn9876(m, a+4976, a+416, a+400, a+384, a+368)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = fy
	goto i
aQ:
	if aN == 0 {
		goto M
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fn
	dh = Fn10003(m, a+464)
	b = m.M
	if dh == 0 {
		goto M
	}
	goto L
D:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aW
	aX = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aY
	Fn9303(m, a+4976, a+272, a+256, -1892672149)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aZ
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fP
	Fn9870(m, a+4976, a+240, a+224, a+208)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = fR
	goto ac
ab:
	if aU == 0 {
		goto E
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fL
	dl = Fn10003(m, a+288)
	b = m.M
	if dl == 0 {
		goto E
	}
	goto D
ad:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a6
	Fn10157(m, a+2640, a+160, 111680, 6241992)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a8
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gg
	Fn9870(m, a+4976, a+144, a+128, a+112)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = gi
	f = k
	goto c
ae:
	z = Fn10049(m, cV, 72)
	b = m.M
	A = d + z
	*(*int64)(unsafe.Add(b, uint32(A)+8)) = 2
	ae = 16
	*(*int32)(unsafe.Add(b, uint32(A)+4)) = z + ae
	af = 0
	*(*int32)(unsafe.Add(b, uint32(A))) = af
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f5
	Fn10109(m, z, af, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(A))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = base.F64_convert_i32_u(z)
	a5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a))) = f8
	Fn9301(m, a+4976, a+ae, a)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ga
	goto af
ai:
	B = base.I32_trunc_sat_f64_u(iD)
	goto aj
F:
	gp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = gq
	Fn9162(m, a+4976, a+1920, 470560, 4259904)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto al
k:
	bo = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bo
	goto l
j:
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	if gB != 0 {
		goto aR
	}
	iH = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	if base.I32_trunc_sat_f64_u(iH) == 0 {
		goto aS
	}
aR:
	Fn10117(m)
	b = m.M
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = gD
	Fn9116(m, a+4976, a+1808)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
aS:
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = gF
	Fn8796(m, a+2160, a+1792)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if bj != 1 {
		goto aT
	}
	if base.F64_ne(cr, float64(0)) != 0 {
		goto t
	}
aU:
	cv = float64(1)
aV:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = cv
	m.G0 = a + 4992
	return
an:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = gx
	Fn9207(m, a+2688, a+1840)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	iG = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	K = d + base.I32_trunc_sat_f64_u(iG)
	dF = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(dF) < 3 {
		goto u
	}
	dG = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(dG) <= 2 {
		goto u
	}
	dH = *(*int32)(unsafe.Add(b, uint32(K)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+dH)+16))
	if s == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(s) {
		goto aW
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = s
v:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	if 1 < uint64(bi+-1) {
		goto aX
	}
	cp = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) != 1 {
		goto w
	}
	goto j
ao:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto l
u:
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bh
	goto v
aW:
	if s&4398046511104 != 0 {
		am = a + 2320
		*(*int64)(unsafe.Add(b, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto v
w:
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	an = a + 2688
	E = gA
	i = e
	goto aq
aX:
	if bi == 0 {
		goto w
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = gz
	dI = Fn10003(m, a+1824)
	b = m.M
	if dI != 0 {
		goto j
	}
	goto w
t:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = j
	bk = j + -1
	if 1 < uint64(bk) {
		goto aY
	}
	cs = float64(0)
	if base.F64_gt(h, cs)|base.F64_lt(h, cs) == 0 {
		goto aZ
	}
a0:
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = j
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = gI
	Fn10157(m, a+4976, a+1760, 455472, 4260408)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bl
	dN = *(*int32)(unsafe.Add(b, _consts[22]))
	if dN != 0 {
		ct = float64(87744)
		goto a1
	}
	dO = Fn9340(m)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	ct = base.F64_convert_i32_u(dO)
a1:
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = ct
	bn = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bn
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = bn
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = n
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gL
	Fn9128(m, a+2832, a+1744, a+1728, a+1712, a+1696)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = gR
	Fn9870(m, a+4976, a+1680, a+1664, a+1648)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = j
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = h
	if 1 < uint64(bk) {
		goto N
	}
aZ:
	cu = float64(0)
	L = base.F64_gt(h, cu) | base.F64_lt(h, cu)
O:
	cv = base.F64_convert_i32_s(L)
	goto aV
aT:
	if base.I32_wrap_i64(bj) != 1 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(cr) == 0 {
		goto aU
	}
	goto t
N:
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = gT
	dS = Fn10003(m, a+1632)
	b = m.M
	L = dS
	goto O
aY:
	if j == 0 {
		L = 0
		goto O
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = gH
	dL = Fn10003(m, a+1776)
	b = m.M
	if dL != 0 {
		goto a0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = j
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = h
	goto N
ar:
	if bu == 0 {
		e = i
		goto b
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = g0
	dW = Fn10003(m, a+1552)
	b = m.M
	if dW == 0 {
		e = i
		goto b
	}
	goto as
at:
	if bx == 0 {
		e = i
		goto b
	}
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = g4
	dZ = Fn10003(m, a+1504)
	b = m.M
	if dZ == 0 {
		e = i
		goto b
	}
	goto au
av:
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = hd
	Fn10157(m, a+4976, a+1472, 46288, 4260192)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = hf
	goto aw
G:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bD
	bE = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bE
	bF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = bF
	Fn9303(m, a+4976, a+1392, a+1376, -1892672149)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bG
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = hp
	Fn9870(m, a+4976, a+1360, a+1344, a+1328)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = hr
	goto ay
ax:
	if bB == 0 {
		goto H
	}
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = hl
	d4 = Fn10003(m, a+1408)
	b = m.M
	if d4 == 0 {
		goto H
	}
	goto G
az:
	if bI == 0 {
		e = i
		h = y
		j = x
		goto b
	}
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = hz
	d8 = Fn10003(m, a+1280)
	b = m.M
	if d8 == 0 {
		e = i
		h = y
		j = x
		goto b
	}
	goto aA
n:
	bP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bP
	goto o
m:
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if hI != 0 {
		goto a2
	}
	iL = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	if base.I32_trunc_sat_f64_u(iL) == 0 {
		e = i
		h = y
		j = x
		goto b
	}
a2:
	Fn10117(m)
	b = m.M
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = hK
	Fn9116(m, a+4976, a+1200)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	e = i
	h = y
	j = x
	goto b
aC:
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = hD
	Fn9207(m, a+4976, a+1232)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = hF
	iK = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	O = d + base.I32_trunc_sat_f64_u(iK)
	ed = *(*int32)(unsafe.Add(b, uint32(O)))
	if uint32(ed) < 3 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(b, uint32(O)+8))
	if uint32(ee) <= 2 {
		goto x
	}
	ef = *(*int32)(unsafe.Add(b, uint32(O)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+ef)+16))
	if u == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(u) {
		goto a3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = u
y:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	if 1 < uint64(bO+-1) {
		goto a4
	}
	cE = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) != 1 {
		w = a + 2688
		l = g
		goto p
	}
	goto m
aD:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto o
x:
	bN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bN
	goto y
a3:
	if u&4398046511104 != 0 {
		aq = a + 2240
		*(*int64)(unsafe.Add(b, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto y
a4:
	ar = a + 2688
	if bO == 0 {
		w = ar
		l = g
		goto p
	}
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = hH
	eg = Fn10003(m, a+1216)
	b = m.M
	if eg == 0 {
		w = ar
		l = g
		goto p
	}
	goto m
I:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bW
	bX = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bX
	bY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bY
	Fn9303(m, a+4976, a+1136, a+1120, -1535856657)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bZ
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = hW
	Fn9870(m, a+4976, a+1104, a+1088, a+1072)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hY
	goto aG
aF:
	if bU == 0 {
		goto J
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = hS
	ej = Fn10003(m, a+1152)
	b = m.M
	if ej == 0 {
		goto J
	}
	goto I
aH:
	if b1 == 0 {
		g = l
		goto d
	}
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = h6
	en = Fn10003(m, a+1024)
	b = m.M
	if en == 0 {
		g = l
		goto d
	}
	goto aI
aJ:
	if b4 == 0 {
		g = l
		goto d
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ic
	eq = Fn10003(m, a+960)
	b = m.M
	if eq == 0 {
		g = l
		goto d
	}
	goto aK
q:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = b7
	b8 = 4683253780035141632
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = b8
	b9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = b9
	Fn9303(m, a+2624, a+912, a+896, 310556291)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = in
	Fn9870(m, a+4976, a+880, a+864, a+848)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = ip
	g = l
	goto d
aL:
	if b5 == 0 {
		goto K
	}
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ih
	er = Fn10003(m, a+928)
	b = m.M
	if er == 0 {
		goto K
	}
	goto q
	goto q
}
func Fn4315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cm, b, cn, co, aE, aF, aG, aa, cp, cq, G, cr, cs, ct, aH, ab int32
	var cu, cv, d, j, cw, cx, cy, cz, cA, cB, cC, cD, cE, aI, S, aJ int32
	var aK, B, cF, cG, cH, aL, aM, n, aN, ac, cI, cJ, cK, cL, cM, cN int32
	var cO, H, aO, aP, o, aQ, ad, cP, cQ, cR, cS, cT, cU, cV, f, g int32
	var aR, cW, cX, cY, ae, k, C, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, aS, af, c9, da, db, aT, dc, dd, de, aU, T, aV, ag, ah, I int32
	var ai, aW, df, dg, dh, aX, p, di, dj, dk, dl, dm, dn, aY, q, do int32
	var dp, dq, dr, ds, dt, du, aZ, aj, dv, dw, dx, a0, a1, dy, dz, dA int32
	var ak, al, a2, a3, dB, dC, dD, dE, a4, r, dF, dG, dH, dI, dJ, dK int32
	var dL, a5, s, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, a6, a7, dW int32
	var dX int32
	var c, am, an, a8, a9, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ao, ee, ef, ba, eg, eh, ei, ej, ek, el, em int64
	var en, bb, eo, ep, eq, er, es, et, eu, ev, ew, bc, ex, ey, ez, eA int64
	var eB, eC, eD, bd, eE, eF, eG, eH, eI, be, bf, eJ, eK, t, bg, bh int64
	var eL, bi, eM, eN, eO, bj, bk, bl, u, eP, eQ, eR, eS, eT, eU, ap int64
	var eV, eW, eX, eY, eZ, e0, aq, e1, e2, e3, e4, e5, e6, bm, bn, e7 int64
	var bo, e8, e9, fa, fb, fc, fd, fe, v, ff, fg, fh, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, bp, bq, fx, br, fy int64
	var fz, fA, fB, fC, fD, fE, D, bs, fF, J, bt, fG, fH, fI, fJ, bu int64
	var bv, fK, fL, bw, bx, fM, fN, fO, fP, fQ, fR, by, bz, fS, fT, fU int64
	var fV, fW, fX, fY, fZ, f0, f1, f2, U, bA, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, bB, bC, gb, gc, bD, gd, ge, gf, gg, bE, gh, gi, gj, gk int64
	var gl, gm, w, bF, ar, gn, bG, gp, gq, K, x, gr, as, bH, gs, gt int64
	var gu, gv, gw, gx, at, gy, gz, gA, gB, au, gC, L, V, y, gD, gE int64
	var gF, gG, gH, gI, N, gJ, gK, gL, gM, gN, gO, av, gP, gQ, gR, gS int64
	var gT, gU, bI, bJ, gV, bK, gW, gX, gY, E, bL, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, bM, bN, g7, g8, bO, W, g9, ha, hb, hc, hd, bP, he int64
	var hf, bQ, bR, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int64
	var z, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, bS, aw int64
	var hG, bT, hH, hI, bU, bV, A, hJ, ax, bW, hK, hL, ay, hM, hN, hO int64
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, X, h2, h3 int64
	var h4, h5, h6, h7, bX, h8, h9, bY, bZ, ia, ib, b0, b1, ic, id, b2 int64
	var b3, ie, ig int64
	var ih, ii, b4, b5, az, b6, ij, b7, b8, ik, il, im, O, in, P, io float64
	var b9, l, i, ip, aA, iq, ir, is, it, iu, Y, ca, iv, cb, cc, iw float64
	var h, ix, cd, iy, aB, ce, Q, Z, R, aC, F, cf, iz, cg, ch, e float64
	var iA, iB, iC, iD, iE, ci, iF, cj, iG, aD, ck, cl float64
	_, _, _ = cY, c3, c6
	cm = m.G0
	b = cm - 4464
	m.G0 = b
	if 33030144 <= uint32(b+2400) {
		goto O
	}
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cn-(b+2400)) < 131073 {
		goto O
	}
	Fn8678(m, b+2400)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
O:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aE = base.I32_wrap_i64(am)
	if uint32(aE&-5) < 3 {
		goto d
	}
	if aE&-129 == 67 {
		goto d
	}
	if am == 0 {
		goto d
	}
	an = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aF = base.I32_wrap_i64(an)
	if uint32(aF&-5) < 3 {
		goto d
	}
	if aF&-129 == 67 {
		goto d
	}
	ih = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(am == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ih) == 0) != 0 {
		goto d
	}
	if an == 0 {
		goto d
	}
	if an != 7 {
		goto P
	}
	ii = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(ii) != 0 {
		goto P
	}
d:
	b4 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	b5 = *(*float64)(unsafe.Add(a, uint32(l6)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if a9 != 1 {
		goto aq
	}
	G = base.B2i32(a8 == 1) & base.F64_eq(b4, b5)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_s(G)
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cr == 0 {
		goto ar
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 4464
	return
a:
	return
P:
	ec = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ed
	Fn10157(m, b+4448, b+1808, 97528, 2937912)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ao
	az = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = az
	ee = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ef
	Fn10157(m, b+2368, b+1792, 97528, 2937984)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if ao != 1 {
		goto as
	}
	if ba != 1 {
		goto g
	}
	if base.F64_ne(az, b6) != 0 {
		goto g
	}
q:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = d + l2
	ij = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = ij
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bb
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eo
	Fn10157(m, b+4448, b+1712, 128488, 2938056)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = es
	Fn10157(m, b+2352, b+1696, 97528, 2938128)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ew
	Fn9878(m, b+2336, b+1680, b+1664)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if 1 < uint64(bc+-1) {
		goto at
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) != 1 {
		goto r
	}
Q:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eD
	Fn9551(m, b+4448, b+1616)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	il = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	im = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = im
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bd
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eE
	Fn10157(m, b+4448, b+1600, 128408, 2938272)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eI
	Fn10157(m, b+4448, b+1584, 97528, 2938344)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bf
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = be
	Fn9878(m, b+2320, b+1568, b+1552)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aI = base.I32_trunc_sat_f64_u(il)
	S = d + aI
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if aJ < 1 {
		goto R
	}
	aK = aJ
	B = 0
au:
	if uint32(aK) <= uint32(B) {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(cF) <= uint32(B) {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(S)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+cG+B<<3)))
	if t == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(t) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = t
t:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bh
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eL
	if base.I32_wrap_i64(bh) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(aI)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bi
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eM
	Fn9424(m, b+4448, b+1536, B)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eO
aw:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bj
	aL = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aL != 72 {
		goto ax
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if bl != 1 {
		aq = bl
		goto u
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_gt(O, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto S
	}
	n = base.I32_trunc_sat_f64_u(O)
ay:
	if 2147483646 < uint32(n) {
		goto T
	}
	if base.F64_ne(O, base.F64_convert_i32_u(n)) != 0 {
		goto T
	}
	in = *(*float64)(unsafe.Add(a, uint32(l5)))
	aN = base.I32_trunc_sat_f64_u(in)
	ac = d + aN
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(cI) <= uint32(n) {
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(cJ) <= uint32(n) {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+cK+n<<3)))
	if u == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(u) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = u
w:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bn
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = e7
	if base.I32_wrap_i64(bn) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(aN)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bo
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e8
	Fn9424(m, b+4448, b+1424, n)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fa
aA:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fc
	H = 1
x:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fe
	aO = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aO != 72 {
		goto aB
	}
	if H == 0 {
		goto U
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_gt(P, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto V
	}
	o = base.I32_trunc_sat_f64_u(P)
aC:
	if 2147483646 < uint32(o) {
		goto W
	}
	if base.F64_ne(P, base.F64_convert_i32_u(o)) != 0 {
		goto W
	}
	io = *(*float64)(unsafe.Add(a, uint32(l6)))
	aQ = base.I32_trunc_sat_f64_u(io)
	ad = d + aQ
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(cP) <= uint32(o) {
		goto y
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(cQ) <= uint32(o) {
		goto y
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+cR+o<<3)))
	if v == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(v) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = v
z:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bq
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fx
	if base.I32_wrap_i64(bq) != 0 {
		goto aE
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(aQ)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = br
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fy
	Fn9424(m, b+4448, b+1312, o)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fA
aE:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fC
A:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fE
	b9 = float64(216)
	D = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	f = base.I32_wrap_i64(D)
	switch f {
	case 0:
		goto aF
	case 1:
		l = b9
		goto e
	case 2:
		goto aG
	case 3:
		goto X
	case 4:
		goto aH
	case 5:
		goto aI
	case 6:
		goto aJ
	default:
	}
	if f == 67 {
		goto aK
	}
	if f != 195 {
		goto X
	}
aK:
	l = float64(2856)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = l
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bs
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fF
	J = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	g = base.I32_wrap_i64(J)
	switch g {
	case 0:
		goto aL
	case 1:
		i = b9
		goto f
	case 2:
		goto aM
	case 3:
		goto Y
	case 4:
		goto aN
	case 5:
		goto aO
	case 6:
		goto aP
	default:
	}
	if g == 67 {
		goto aQ
	}
	if g != 195 {
		goto Y
	}
aQ:
	i = float64(2856)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = i
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if bt == 1 {
		goto l
	}
	aR = base.I32_wrap_i64(bt)
	if aR&-129 == 67 {
		goto aR
	}
	if aR != 195 {
		goto l
	}
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.I32_trunc_sat_f64_u(ip) != base.I32_trunc_sat_f64_u(i) {
		goto l
	}
aS:
	aA = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	cY = base.B2i32(D == 0)
	if D == 0 {
		goto aT
	}
	ae = base.I32_trunc_sat_f64_u(aA)
	if D != 7 {
		k = ae
		goto Z
	}
	if ae != 0 {
		k = ae
		goto Z
	}
aT:
	if J == 0 {
		goto c
	}
	if J != 7 {
		goto aU
	}
	iq = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	if base.I32_trunc_sat_f64_u(iq) == 0 {
		goto c
	}
aU:
	if D == 0 {
		goto B
	}
	k = base.I32_trunc_sat_f64_u(aA)
Z:
	if base.B2i32(D == 7)&base.B2i32(k == 0) != 0 {
		goto B
	}
	if J == 0 {
		goto B
	}
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	C = base.I32_trunc_sat_f64_u(ir)
	if J != 7 {
		goto aa
	}
	if C != 0 {
		goto aa
	}
B:
	cZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cZ == 0 {
		goto aV
	}
	bw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bw
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	fM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fN
	Fn10004(m, l0, b+208, b+192)
	a = m.M
	goto b
aq:
	aG = base.I32_wrap_i64(a8)
	aa = base.I32_wrap_i64(a9)
	if aa&-129 != 67 {
		goto aW
	}
	if aG&-129 == 67 {
		dY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = dY
		dZ = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = dZ
		d0 = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d0
		d1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = d1
		cp = Fn10130(m, b+48, b+32)
		a = m.M
		G = cp
		goto k
	}
aW:
	if aa != aG {
		G = 0
		goto k
	}
	if aa == 4 {
		d2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = d2
		d3 = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = d3
		d4 = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = d4
		d5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
		cq = Fn10146(m, b+80, b+64)
		a = m.M
		G = base.B2i32(cq == 0)
		goto k
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(b4) == base.I32_trunc_sat_f64_u(b5))
	goto k
ar:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eb
	goto b
g:
	dX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dX == 0 {
		goto aX
	}
	b2 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = b2
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	ie = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ig
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
as:
	aH = base.I32_wrap_i64(ba)
	ab = base.I32_wrap_i64(ao)
	if ab&-129 != 67 {
		goto aY
	}
	if aH&-129 == 67 {
		goto aZ
	}
aY:
	if ab != aH {
		goto g
	}
	if ab != 4 {
		goto a0
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ej
	cu = Fn10146(m, b+1776, b+1760)
	a = m.M
	if cu != 0 {
		goto g
	}
	goto q
a0:
	if base.I32_trunc_sat_f64_u(az) != base.I32_trunc_sat_f64_u(b6) {
		goto g
	}
	goto q
aZ:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = en
	cv = Fn10130(m, b+1744, b+1728)
	a = m.M
	if cv != 0 {
		goto q
	}
	goto g
r:
	ez = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eA
	Fn10157(m, b+4448, b+1632, 97528, 2938200)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = eB
	ik = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = ik
	goto Q
at:
	if bc == 0 {
		goto r
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ey
	cz = Fn10003(m, b+1648)
	a = m.M
	if cz != 0 {
		goto Q
	}
	goto r
R:
	dW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dW == 0 {
		goto a1
	}
	b0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = b0
	b1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b0
	ic = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = id
	Fn10004(m, l0, b+176, b+160)
	a = m.M
	goto b
s:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bg
	goto t
av:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto t
v:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bm
	goto w
u:
	e1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e4
	Fn9878(m, b+4448, b+1488, b+1472)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = e6
	H = base.B2i32(aq == 1)
	goto x
ax:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if aL&-129 != 67 {
		aq = ap
		goto u
	}
	if ap != 1 {
		aq = ap
		goto u
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eY
	Fn9060(m, b+4448, b+1520, b+1504)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = e0
	H = 1
	goto x
S:
	if base.F64_gt(O, float64(0)) != 0 {
		goto a2
	}
	aM = 0
a3:
	n = aM
	goto ay
a2:
	aM = -1
	goto a3
T:
	eP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eS
	Fn9878(m, b+4448, b+1456, b+1440)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eU
	H = 1
	goto x
az:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto w
y:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bp
	goto z
U:
	fr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fu
	Fn9878(m, b+4448, b+1376, b+1360)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fw
	goto A
aB:
	if base.B2i32(aO&-129 == 67)&H != 1 {
		goto U
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fo
	Fn9060(m, b+4448, b+1408, b+1392)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fq
	goto A
V:
	if base.F64_gt(P, float64(0)) != 0 {
		goto a4
	}
	aP = 0
a5:
	o = aP
	goto aC
a4:
	aP = -1
	goto a5
W:
	ff = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fi
	Fn9878(m, b+4448, b+1344, b+1328)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fk
	goto A
aD:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto z
aG:
	l = float64(96584)
	goto e
X:
	l = float64(111656)
	goto e
aH:
	l = float64(96632)
	goto e
aI:
	l = float64(96616)
	goto e
aJ:
	l = float64(96600)
	goto e
aF:
	l = float64(536)
	goto e
aM:
	i = float64(96584)
	goto f
Y:
	i = float64(111656)
	goto f
aN:
	i = float64(96632)
	goto f
aO:
	i = float64(96616)
	goto f
aP:
	i = float64(96600)
	goto f
aL:
	i = float64(536)
	goto f
l:
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cX == 0 {
		goto a6
	}
	bu = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bu
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bu
	fK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fL
	Fn10004(m, l0, b+144, b+128)
	a = m.M
	goto b
aR:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fJ
	cW = Fn10130(m, b+1296, b+1280)
	a = m.M
	if cW != 0 {
		goto aS
	}
	goto l
a6:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
c:
	a6 = B + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a6 < a7 {
		aK = a7
		B = a6
		goto au
	}
	goto R
aa:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fP
	Fn8719(m, b+4448, b+1264)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	is = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.F64_eq(is, float64(0)) != 0 {
		goto a7
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fR
	Fn8719(m, b+4448, b+768)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	it = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.F64_ne(it, float64(0)) != 0 {
		goto a8
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c2 == 0 {
		goto a9
	}
	by = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = by
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	fS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fT
	Fn10004(m, l0, b+240, b+224)
	a = m.M
	goto b
aV:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
m:
	ak = d + C
	al = d + k
	a2 = -129
	a3 = 67
	e = float64(0)
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = e
	if f != 72 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	dB = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aA))))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(dB)
bc:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if hm != 1 {
		goto ab
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if hn != 1 {
		goto ab
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.F64_lt(iA, iB) == 0 {
		goto c
	}
bd:
	hs = int64(*(*uint8)(unsafe.Add(a, uint32(j)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hs
	iC = *(*float64)(unsafe.Add(a, uint32(j)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = e
	if f != 72 {
		goto be
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	r = base.I32_trunc_sat_f64_u(e)
bf:
	if 2147483646 < uint32(r) {
		goto ad
	}
	if base.F64_ne(e, base.F64_convert_i32_u(r)) != 0 {
		goto ad
	}
	dF = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(dF) <= uint32(r) {
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(dG) <= uint32(r) {
		goto C
	}
	dH = *(*int32)(unsafe.Add(a, uint32(al)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+dH+r<<3)))
	if z == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(z) {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = z
D:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aw
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hG
	if base.I32_wrap_i64(aw) != 0 {
		bU = aw
		goto bh
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(k)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bT
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hH
	Fn9424(m, b+2224, b+512, r)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	bU = hI
bh:
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	bV = bU
	ci = iE
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	if g != 72 {
		goto bj
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	s = base.I32_trunc_sat_f64_u(e)
bk:
	if 2147483646 < uint32(s) {
		goto af
	}
	if base.F64_ne(e, base.F64_convert_i32_u(s)) != 0 {
		goto af
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(dM) <= uint32(s) {
		goto n
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(dN) <= uint32(s) {
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+dO+s<<3)))
	if A == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(A) {
		goto bl
	}
	ay = 1
	aD = base.F64_reinterpret_i64(A)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = aD
E:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = X
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h7
	Fn9876(m, b+2000, b+384, b+368, b+352, b+336)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(bX+-1) {
		goto bm
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) != 1 {
		goto F
	}
bn:
	e = base.F64_add(e, float64(1))
	goto ba
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 2
	aT = base.B2i32(2 < uint32(f&-5)) & base.B2i32(f&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(aT)
	if aT == 0 {
		goto ah
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if bD == 0 {
		goto h
	}
	if bD != 7 {
		goto bo
	}
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.I32_trunc_sat_f64_u(iv) == 0 {
		goto h
	}
bo:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gg
	Fn9889(m, b+1952, b+1248, b+1232)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(bE+-1) {
		goto bp
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) != 1 {
		goto h
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(l2)
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(j)+32)))
	iz = *(*float64)(unsafe.Add(a, uint32(j)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = iz
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = W
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hd
	Fn9876(m, b+1872, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(bP+-1) {
		goto bq
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto c
	}
ai:
	dA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dA == 0 {
		goto br
	}
	bQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bQ
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bQ
	hg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hh
	Fn10004(m, l0, b+1120, b+1104)
	a = m.M
	goto b
a8:
	c3 = base.B2i32(f != 72)
	if f != 72 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	c4 = *(*int32)(unsafe.Add(a, uint32(d+k)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(c4)
bt:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fZ
	c6 = base.B2i32(g != 72)
	if g != 72 {
		goto bu
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d+C)))
	U = 1
	Y = base.F64_convert_i32_u(c7)
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Y
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if bA != 1 {
		goto bw
	}
	if U != 1 {
		goto i
	}
	if base.F64_eq(ca, Y) != 0 {
		goto m
	}
i:
	db = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if db == 0 {
		goto bx
	}
	bB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bB
	gb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gc
	Fn10004(m, l0, b+272, b+256)
	a = m.M
	goto b
a9:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bs:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fV
	Fn9872(m, b+4448, b+752)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fX
	goto bt
bu:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f1
	Fn9872(m, b+4448, b+736)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	iu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	U = f2
	Y = iu
	goto bv
bw:
	aS = base.I32_wrap_i64(U)
	af = base.I32_wrap_i64(bA)
	if af&-129 != 67 {
		goto by
	}
	if aS&-129 == 67 {
		goto bz
	}
by:
	if af != aS {
		goto i
	}
	if af != 4 {
		goto bA
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f6
	c9 = Fn10146(m, b+720, b+704)
	a = m.M
	if c9 == 0 {
		goto m
	}
	goto i
bA:
	if base.I32_trunc_sat_f64_u(ca) == base.I32_trunc_sat_f64_u(Y) {
		goto m
	}
	goto i
bz:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ga
	da = Fn10130(m, b+688, b+672)
	a = m.M
	if da == 0 {
		goto i
	}
	goto m
bx:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gk
	Fn9551(m, b+4448, b+1088)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gm
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	aU = base.I32_trunc_sat_f64_u(iw)
	T = d + aU
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if aV < 1 {
		goto c
	}
	ag = d + C
	ah = d + k
	I = 0
	ai = d
	aW = aV
bB:
	if uint32(aW) <= uint32(I) {
		goto G
	}
	df = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(df) <= uint32(I) {
		goto G
	}
	dg = *(*int32)(unsafe.Add(a, uint32(T)+4))
	w = *(*int64)(unsafe.Add(a, uint32(ai+dg)))
	if w == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(w) {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = w
H:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ar
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gn
	if base.I32_wrap_i64(ar) != 0 {
		K = ar
		goto bD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(aU)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bG
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gp
	Fn9424(m, b+2256, b+1072, I)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	K = gq
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = K
	h = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = h
	if f != 72 {
		goto aj
	}
	if K != 1 {
		goto aj
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto ak
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto ak
	}
	p = base.I32_trunc_sat_f64_u(h)
bE:
	if 2147483646 < uint32(p) {
		goto al
	}
	if base.F64_ne(h, base.F64_convert_i32_u(p)) != 0 {
		goto al
	}
	di = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(di) <= uint32(p) {
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(dj) <= uint32(p) {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+dk+p<<3)))
	if x == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(x) {
		goto bF
	}
	L = 1
	Q = base.F64_reinterpret_i64(x)
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = Q
	if g != 72 {
		N = L
		R = Q
		goto I
	}
	V = L
	Z = Q
an:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto ao
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto ao
	}
	q = base.I32_trunc_sat_f64_u(h)
bG:
	if 2147483646 < uint32(q) {
		goto ap
	}
	if base.F64_ne(h, base.F64_convert_i32_u(q)) != 0 {
		goto ap
	}
	do = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(do) <= uint32(q) {
		goto J
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(dp) <= uint32(q) {
		goto J
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+dq+q<<3)))
	if y == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(y) {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = y
K:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bJ
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gV
	if base.I32_wrap_i64(bJ) != 0 {
		goto bI
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(C)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bK
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gW
	Fn9424(m, b+2208, b+880, q)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
bI:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gY
	E = V
	F = Z
L:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	if E != 1 {
		goto bJ
	}
	if bL != 1 {
		goto j
	}
	if base.F64_eq(F, cf) != 0 {
		goto p
	}
j:
	dx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dx == 0 {
		goto bK
	}
	bM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bM
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bM
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g8
	Fn10004(m, l0, b+800, b+784)
	a = m.M
	goto b
bp:
	if bE == 0 {
		goto h
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gi
	dd = Fn10003(m, b+1216)
	a = m.M
	if dd != 0 {
		goto ah
	}
	goto h
G:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bF
	goto H
bC:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto H
J:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bI
	goto K
M:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gS
	Fn9878(m, b+4448, b+976, b+960)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gU
	E = av
	F = aC
	goto L
I:
	if g&-129 != 67 {
		av = N
		aC = R
		goto M
	}
	if K != 1 {
		av = N
		aC = R
		goto M
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gM
	Fn9060(m, b+4448, b+944, b+928)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gO
	E = N
	F = R
	goto L
al:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gB
	Fn9878(m, b+4448, b+1024, b+1008)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = au
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gC
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if g == 72 {
		V = au
		Z = ce
		goto an
	}
	N = au
	R = ce
	goto I
aj:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gx
	Fn9878(m, b+2240, b+1056, b+1040)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	at = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if g != 72 {
		N = at
		R = aB
		goto I
	}
	if K != 1 {
		av = at
		aC = aB
		goto M
	}
	V = at
	Z = aB
	goto an
ak:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bL
	}
	aX = 0
bM:
	p = aX
	goto bE
bL:
	aX = -1
	goto bM
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(k)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bH
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gs
	Fn9424(m, b+4448, b+992, p)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	iy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	L = gt
	Q = iy
	goto am
bF:
	if x&4398046511104 == 0 {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	ix = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	as = gr
	cd = ix
bO:
	if base.I32_wrap_i64(as) != 0 {
		L = as
		Q = cd
		goto am
	}
	goto o
bN:
	as = int64(uint64(x)>>43) & 255
	cd = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto bO
ao:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bP
	}
	aY = 0
bQ:
	q = aY
	goto bG
bP:
	aY = -1
	goto bQ
ap:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gG
	Fn9878(m, b+4448, b+912, b+896)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gI
	E = V
	F = Z
	goto L
bH:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto K
p:
	a0 = I + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a1 <= a0 {
		goto c
	}
	I = a0
	ai = ai + 8
	aW = a1
	goto bB
bJ:
	aZ = base.I32_wrap_i64(bL)
	aj = base.I32_wrap_i64(E)
	if aj&-129 != 67 {
		goto bR
	}
	if aZ&-129 == 67 {
		goto bS
	}
bR:
	if aj != aZ {
		goto j
	}
	if aj != 4 {
		goto bT
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g2
	dv = Fn10146(m, b+864, b+848)
	a = m.M
	if dv == 0 {
		goto p
	}
	goto j
bT:
	if base.I32_trunc_sat_f64_u(F) == base.I32_trunc_sat_f64_u(cf) {
		goto p
	}
	goto j
bS:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g6
	dw = Fn10130(m, b+832, b+816)
	a = m.M
	if dw == 0 {
		goto j
	}
	goto p
bK:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bq:
	if bP == 0 {
		goto ai
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hf
	dz = Fn10003(m, b+1136)
	a = m.M
	if dz != 0 {
		goto c
	}
	goto ai
br:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bb:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hj
	Fn9872(m, b+4448, b+656)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hl
	goto bc
ab:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hr
	dD = Fn10149(m, b+640, b+624)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD != -1 {
		goto c
	}
	goto bd
C:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bS
	goto D
N:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	iD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	bV = hF
	ci = iD
	goto bi
be:
	if f&a2 != a3 {
		goto bU
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hA
	Fn9060(m, b+4448, b+576, b+560)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto N
ac:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bV
	}
	a4 = 0
bW:
	r = a4
	goto bf
bV:
	a4 = -1
	goto bW
ad:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hw
	Fn9878(m, b+4448, b+544, b+528)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto N
bg:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto D
bU:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hE
	Fn9878(m, b+4448, b+608, b+592)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto N
bj:
	if g&a2 != a3 {
		goto bX
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hT
	Fn9060(m, b+4448, b+464, b+448)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hV
	goto E
ae:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bY
	}
	a5 = 0
bZ:
	s = a5
	goto bk
bY:
	a5 = -1
	goto bZ
af:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hP
	Fn9878(m, b+2192, b+432, b+416)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto E
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(C)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hK
	Fn9424(m, b+4448, b+400, s)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	iG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	ay = hL
	aD = iG
	goto ag
bl:
	if A&4398046511104 == 0 {
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	iF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	ax = hJ
	cj = iF
b1:
	if base.I32_wrap_i64(ax) != 0 {
		ay = ax
		aD = cj
		goto ag
	}
	goto n
b0:
	ax = int64(uint64(A)>>43) & 255
	cj = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto b1
bX:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hZ
	Fn9878(m, b+4448, b+496, b+480)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = h1
	goto E
F:
	dV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dV == 0 {
		goto b2
	}
	bY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bY
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bY
	ia = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ib
	Fn10004(m, l0, b+304, b+288)
	a = m.M
	goto b
bm:
	if bX == 0 {
		goto F
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h9
	dU = Fn10003(m, b+320)
	a = m.M
	if dU != 0 {
		goto bn
	}
	goto F
b2:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
a1:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
aX:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn6112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var bP, a, bQ, bR, V, bS, bT, W, bU, bV, bW, d, X, t, Y, e int32
	var p, Z, D, bX, bY, bZ, j, b0, aa, ab, E, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, ac, F, b9, ca, cb, cc, cd, ce, ad, cf, cg, ch, ci int32
	var q, f, G, cj, ck, cl, ae, cm, cn, co, cp, cq, cr, af, ag, cs int32
	var ct, cu, cv, cw, cx, ah, cy, cz, cA, cB, ai, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, aj, g, cL, cM, ak, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, al, h, di, dj, am, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, an, ao, i, dy, dz int32
	var ap, dA, dB, dC, aq, ar, u, as, dD, dE, dF int32
	var c, H, dG, dH, dI, dJ, dK, dL, dM, at, o, dN, dO, k, dP, I int64
	var au, dQ, dR, v, J, av, dS, dT, dU, dV, K, aw, w, l, ax, ay int64
	var az, dW, dX, aA, aB, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, aC int64
	var L, d8, aD, d9, ea, aE, N, aF, eb, n, aG, aH, ec, ed, ee, ef int64
	var aI, aJ, eg, eh, ei, ej, aK, aL, ek, aM, el, em, en, eo, O, aN int64
	var ep, eq, er, es, et, eu, ev, ew, aO, ex, ey, aP, ez, eA, aQ, eB int64
	var eC, eD, eE, aR, aS, eF, eG, aT, aU, eH, eI, aV, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, aW, eX, eY, aX, aY, aZ int64
	var a0, eZ, e0, e1, e2, e3, e4, a1, e5, e6, a2, a3, e7, P, Q, e8 int64
	var e9, fa, fb, fc, fd, R, fe, ff, fg, a4, fh, fi, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, fs, a5, a6, ft, fu, fv, fw, fx, fy, fz, fA int64
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int64
	var f7, f8, f9, a7, a8, ga, gb, gc, gd, ge, gf, a9, gg, S, T, gh int64
	var gi, gj, gk, gl, gm, U, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, ba, hf, hg, bb, hh int64
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, bc int64
	var hx, bd, be, hy, hz, bf, bg, x, bh, hA, hB, hC, hD, hE, bi, y int64
	var hF, hG, hH, hI, bj, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, bk, bl int64
	var bm, hS, hT, hU, hV, hW, hX, bn, bo, hY, hZ, h0, h1, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int64
	var im, in, io, ip, iq, bp, ir, bq, br, is, it, bs, bt, z, bu, iu int64
	var iv, iw, ix, iy, bv, A, iz, iA, iB, iC, iD, iE, bw, iF, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, bx, by, bz, bA, B, iO, iP, iQ, bB, bC int64
	var C, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2 int64
	var i3, i4, i5, r, i6, bD, i7, s, i8, i9, ja, jb, bE, jc, bF, bG float64
	var bH, jd, bI, bJ, je, jf, bK, bL, jg, jh, ji, jj, bM, bN, jk, jl float64
	var jm, jn, jo, jp, jq, jr, js, bO, jt float64
	bP = m.G0
	a = bP - 5200
	m.G0 = a
	if 33030144 <= uint32(a+3136) {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bQ-(a+3136)) < 131073 {
		goto m
	}
	Fn8678(m, a+3136)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = c
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if H == c {
		goto f
	}
	if H != 7 {
		goto z
	}
	i3 = *(*float64)(unsafe.Add(b, uint32(l4)))
	if base.I32_trunc_sat_f64_u(i3) == 0 {
		goto f
	}
z:
	V = base.I32_wrap_i64(H)
	if uint32(V&-5) < 3 {
		goto f
	}
	if V&-129 != 67 {
		goto A
	}
f:
	bS = 0
	bT = *(*int32)(unsafe.Add(b, _consts[0]))
	W = bT + l1
	dG = int64(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = dG
	i4 = *(*float64)(unsafe.Add(b, uint32(W)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = i4
	bU = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if bU == bS {
		goto B
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dK
	Fn10004(m, l0, a+16, a)
	b = m.M
g:
	m.G0 = a + 5200
	return
a:
	return
A:
	at = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = at
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = o
	Fn9311(m, a+3104, a+2320, a+2304)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = dO
	Fn9550(m, a+5184, a+2288)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	i5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	X = base.I32_trunc_sat_f64_u(i5)
	t = d + X
	Y = *(*int32)(unsafe.Add(b, uint32(t)))
	if Y < 1 {
		goto C
	}
	e = d + l1
	r = base.F64_convert_i32_u(l1)
	p = 0
	Z = Y
	D = d
D:
	if uint32(Z) <= uint32(p) {
		goto d
	}
	bX = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if uint32(bX) <= uint32(p) {
		goto d
	}
	bY = *(*int32)(unsafe.Add(b, uint32(t)+4))
	k = *(*int64)(unsafe.Add(b, uint32(D+bY)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto E
	}
	v = 1
	s = base.F64_reinterpret_i64(k)
n:
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = s
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = v
	j = base.I32_wrap_i64(v)
	if uint32(j+-80) < 12 {
		ax = J
		goto o
	}
	av = 0
	if j == 72 {
		w = av
		goto p
	}
	if j == 195 {
		w = av
		goto p
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = dT
	Fn9115(m, a+3088, a+2256)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = dV
	Fn10116(m, a+2240)
	b = m.M
	i8 = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	aa = base.I32_trunc_sat_f64_u(i8)
	K = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	aw = K & 4294967295
	if aw != 0 {
		goto q
	}
	if aa != 0 {
		goto q
	}
	w = K
p:
	if j != 72 {
		ax = w
		goto o
	}
	ab = base.I32_trunc_sat_f64_u(s)
	E = d + ab
	b1 = *(*int32)(unsafe.Add(b, uint32(E)))
	if b1 == 0 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if b2 == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(E)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+b3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = l
i:
	L = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = L
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = d8
	if base.I32_wrap_i64(L) != 0 {
		aE = L
		goto G
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = base.F64_convert_i32_u(ab)
	aD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aD
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = d9
	Fn9424(m, a+3040, a+2224, 0)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	aE = ea
G:
	jb = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	N = aE
	aF = w
	bE = jb
H:
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = N
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = eb
	if j != 72 {
		goto I
	}
	ac = base.I32_trunc_sat_f64_u(s)
	F = d + ac
	b9 = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(b9) < 2 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(ca) <= 1 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(b, uint32(F)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+cb)+8))
	if n == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(n) {
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = n
k:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aL
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = ek
	if base.I32_wrap_i64(aL) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = base.F64_convert_i32_u(ac)
	aM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aM
	el = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = el
	Fn9424(m, a+3008, a+2048, 1)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
K:
	em = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = en
r:
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	jc = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	O = eo
	ad = 0
	aN = aF
	bF = jc
L:
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = O
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = bF
	if aN != 0 {
		goto M
	}
	if ad == 0 {
		goto N
	}
M:
	Fn10117(m)
	b = m.M
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = eq
	Fn9116(m, a+5184, a+2032)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
N:
	if O&4294967167 != 67 {
		goto O
	}
	er = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = es
	Fn9919(m, a+5184, a+2016)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = eu
O:
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ew
	Fn6113(m, a+5184, l1, a+2000)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	if 1 < uint64(aO+-1) {
		goto P
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto s
	}
b:
	aq = p + 1
	ar = *(*int32)(unsafe.Add(b, uint32(t)))
	if aq < ar {
		p = aq
		Z = ar
		D = D + 8
		goto D
	}
C:
	u = d + l1
	bx = int64(*(*uint8)(unsafe.Add(b, uint32(u)+1616)))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bx
	bO = *(*float64)(unsafe.Add(b, uint32(u)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bx
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = bO
	as = a + 5184
	Fn9120(m, as, 2)
	b = m.M
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bz
	bA = int64(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bA
	jt = *(*float64)(unsafe.Add(b, uint32(u)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = jt
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = B
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = iP
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bA
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = iQ
	Fn9876(m, as, a+176, a+160, a+144, a+128)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bC
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = iS
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bC
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = iU
	Fn9876(m, a+5184, a+112, a+96, a+80, a+64)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = iW
	dF = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if dF == 0 {
		goto Q
	}
	iX = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i0
	Fn10004(m, l0, a+48, a+32)
	b = m.M
	goto g
B:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dM
	goto g
d:
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = base.F64_convert_i32_u(X)
	au = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = au
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = dQ
	Fn9424(m, a+5184, a+2272, p)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	i7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	v = dR
	s = i7
	goto n
E:
	if k&4398046511104 == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	i6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	I = dP
	bD = i6
S:
	if base.I32_wrap_i64(I) != 0 {
		v = I
		s = bD
		goto n
	}
	goto d
R:
	I = int64(uint64(k)>>43) & 255
	bD = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto S
h:
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = aC
	goto i
q:
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = d2
	Fn9207(m, a+3056, a+2208)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = d6
	Fn9207(m, a+5184, a+2192)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	ja = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	O = d7
	ad = base.B2i32(aw == 0) | base.B2i32(aa != 0)
	aN = K
	bF = ja
	goto L
o:
	if j&-129 != 67 {
		goto T
	}
	ay = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = ay
	az = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = az
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = az
	Fn9060(m, a+5184, a+2144, a+2128)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
U:
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	i9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	N = d0
	aF = ax
	bE = i9
	goto H
F:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
T:
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aA
	aB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aB
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aB
	Fn9878(m, a+5184, a+2176, a+2160)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto U
j:
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = aK
	goto k
I:
	if j&-129 != 67 {
		goto V
	}
	aG = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = aG
	aH = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = aH
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aH
	Fn9060(m, a+5184, a+2080, a+2064)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = ef
	goto r
J:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto k
V:
	aI = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = aI
	aJ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aJ
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aJ
	Fn9878(m, a+5184, a+2112, a+2096)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = ej
	goto r
s:
	q = *(*int32)(unsafe.Add(b, uint32(a)+3080))
	if q|128 != 195 {
		goto c
	}
	jd = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	f = d + base.I32_trunc_sat_f64_u(jd)
	G = *(*int32)(unsafe.Add(b, uint32(f)))
	switch G + -11 {
	case 0:
		goto W
	case 1:
		goto c
	case 2:
		goto X
	default:
	}
	if G == 6 {
		goto Y
	}
	if G != 22 {
		goto c
	}
	if q != 195 {
		goto Z
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	ai = cj
aa:
	if ai != 99 {
		goto c
	}
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = a1
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = e6
	a2 = 4694300642078883840
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = a1
	cC = Fn10130(m, a+1968, a+1952)
	b = m.M
	if cC == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = r
	a3 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[29]))))
	jf = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = jf
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = a3
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = e7
	Fn10157(m, a+5184, a+1936, 710216, 5440416)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = P
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fb
	Fn9870(m, a+2848, a+1920, a+1904, a+1888)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = fd
	Fn10157(m, a+5184, a+1872, 710232, 5440488)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = R
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = fe
	if 1 < uint64(R+-1) {
		goto ab
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = r
	bp = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1120)))
	jp = *(*float64)(unsafe.Add(b, uint32(e)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = jp
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = bp
	ir = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ir
	Fn10157(m, a+5184, a+1728, 710904, 5440632)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bq
	is = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = it
	Fn10157(m, a+5184, a+1712, 268376, 5440704)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bt
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bs
	Fn6105(m, a+5184, l1, a+1696, a+1680)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bu
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = iu
	if bu&4294967167 != 67 {
		goto ac
	}
	iv = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = iw
ad:
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bv
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = A
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = iz
	jq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = jq
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = A
	an = a + 5184
	Fn10143(m, an, 3, a+2384)
	b = m.M
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = iB
	ao = 4
	Fn9120(m, an, ao)
	b = m.M
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = iD
	jr = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	i = d + base.I32_trunc_sat_f64_u(jr)
	dy = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(dy)
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4694358366439342080
	js = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	*(*float64)(unsafe.Add(b, uint32(i)+32)) = js
	iE = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*uint8)(unsafe.Add(b, uint32(i)+17)) = uint8(iE)
	dz = 1799
	*(*uint16)(unsafe.Add(b, uint32(i)+18)) = uint16(dz)
	*(*int64)(unsafe.Add(b, uint32(i)+40)) = A
	*(*int64)(unsafe.Add(b, uint32(i)+48)) = A
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[31])))
	if ap != 0 {
		goto ae
	}
	dA = Fn10115(m, 711528)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = base.F64_convert_i32_u(dA)
	bw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bw
	iF = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = iH
	Fn9394(m, a+5184, a+1648, 2470488, a+1632)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
af:
	iI = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = iN
	Fn9870(m, a+5184, a+1616, a+1600, a+1584)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
P:
	if aO == 0 {
		goto b
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = ey
	ci = Fn10003(m, a+1984)
	b = m.M
	if ci == 0 {
		goto b
	}
	goto s
ag:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	if bk == 0 {
		goto ah
	}
	if bk != 7 {
		goto v
	}
	jo = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	if base.I32_trunc_sat_f64_u(jo) != 0 {
		goto v
	}
ah:
	dn = *(*int32)(unsafe.Add(b, uint32(a)+3080))
	if dn != 1 {
		goto ai
	}
	bl = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bl
	bm = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bm
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = hV
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bm
	Fn9292(m, a+5184, a+880, a+864, a+848)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = hX
	goto b
l:
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = r
	bc = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1120)))
	jk = *(*float64)(unsafe.Add(b, uint32(e)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = jk
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bc
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = hx
	Fn10157(m, a+5184, a+1328, 710904, 5440272)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bd
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = hz
	Fn10157(m, a+5184, a+1312, 268376, 5440344)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bg
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bf
	Fn6105(m, a+5184, l1, a+1296, a+1280)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bh
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = hA
	if bh&4294967167 != 67 {
		goto aj
	}
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = hC
ak:
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bi
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = y
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = hF
	jl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = jl
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = y
	Fn10143(m, a+5184, 3, a+2464)
	b = m.M
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = hH
	al = 4
	Fn9120(m, a+2864, al)
	b = m.M
	jm = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	h = d + base.I32_trunc_sat_f64_u(jm)
	di = 195
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(di)
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = 4694357198208237568
	jn = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	*(*float64)(unsafe.Add(b, uint32(h)+32)) = jn
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*uint8)(unsafe.Add(b, uint32(h)+17)) = uint8(hI)
	dj = 1799
	*(*uint16)(unsafe.Add(b, uint32(h)+18)) = uint16(dj)
	*(*int64)(unsafe.Add(b, uint32(h)+40)) = y
	*(*int64)(unsafe.Add(b, uint32(h)+48)) = y
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(al)
	am = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[32])))
	if am != 0 {
		goto al
	}
	dk = Fn10115(m, 711384)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(dk)
	bj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bj
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = hL
	Fn9394(m, a+5184, a+1248, 2470416, a+1232)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
am:
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = hR
	Fn9870(m, a+5184, a+1216, a+1200, a+1184)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto b
c:
	db = *(*int32)(unsafe.Add(b, uint32(a)+3080))
	if db != 1 {
		goto an
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = hm
	Fn9292(m, a+5184, a+224, a+208, a+192)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = ho
	goto b
ao:
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ba
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = hg
	bb = 4694285936110862336
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ba
	da = Fn10130(m, a+1072, a+1056)
	b = m.M
	if da != 0 {
		goto ag
	}
	goto c
t:
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = gW
	Fn10157(m, a+5184, a+1840, 433376, 5440560)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gY
	c7 = *(*int32)(unsafe.Add(b, uint32(a)+2984))
	if c7 != 1 {
		goto ap
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = g4
	Fn9292(m, a+5184, a+1776, a+1760, a+1744)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = g6
	goto b
ab:
	if R == 0 {
		goto u
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = gQ
	c5 = Fn10003(m, a+1856)
	b = m.M
	if c5 == 0 {
		goto u
	}
	goto t
w:
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = r
	a9 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[33]))))
	jj = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = jj
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = a9
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = gg
	Fn10157(m, a+5184, a+1536, 710216, 5440056)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = S
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = gk
	Fn9870(m, a+2880, a+1520, a+1504, a+1488)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = gm
	Fn10157(m, a+5184, a+1472, 710232, 5440128)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = U
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gn
	if 1 < uint64(U+-1) {
		goto aq
	}
	bM = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto x
	}
	goto l
ar:
	a7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = a7
	a8 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = a8
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = a8
	Fn9292(m, a+5184, a+1168, a+1152, a+1136)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gf
	goto b
as:
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = f7
	Fn9292(m, a+5184, a+784, a+768, a+752)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = f9
	goto b
e:
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = fH
	Fn10157(m, a+2976, a+416, 220952, 5439264)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fL
	Fn9881(m, a+5184, a+400, a+384)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = fN
	cS = *(*int32)(unsafe.Add(b, uint32(a)+3016))
	if cS != 1 {
		goto at
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fT
	Fn9292(m, a+2944, a+320, a+304, a+288)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
y:
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = r
	a4 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1120)))
	jg = *(*float64)(unsafe.Add(b, uint32(e)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = jg
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a4
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fh
	Fn10157(m, a+2960, a+576, 710904, 5439120)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fl
	Fn10157(m, a+2928, a+560, 596912, 5439192)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fp
	Fn9881(m, a+2912, a+544, a+528)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fr
	Fn9896(m, a+5184, a+512)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	jh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	aj = 4
	Fn9120(m, a+2896, aj)
	b = m.M
	ji = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	g = d + base.I32_trunc_sat_f64_u(ji)
	cL = 195
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(cL)
	*(*uint8)(unsafe.Add(b, uint32(g)+17)) = uint8(fs)
	cM = 1799
	*(*uint16)(unsafe.Add(b, uint32(g)+18)) = uint16(cM)
	*(*float64)(unsafe.Add(b, uint32(g)+32)) = jh
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = 4694354037112307712
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(g)+40)) = a5
	*(*int64)(unsafe.Add(b, uint32(g)+48)) = a5
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[35])))
	if ak != 0 {
		goto au
	}
	cN = Fn10115(m, 711040)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = base.F64_convert_i32_u(cN)
	a6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a6
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fv
	Fn9394(m, a+5184, a+496, 2470200, a+480)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
av:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fB
	Fn9870(m, a+5184, a+464, a+448, a+432)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto e
aw:
	if aT == 0 {
		goto e
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fg
	cG = Fn10003(m, a+592)
	b = m.M
	if cG == 0 {
		goto e
	}
	goto y
Z:
	cB = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	ai = cB
	goto aa
X:
	if q != 195 {
		goto ax
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	ah = cw
ay:
	if ah != 100 {
		goto c
	}
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eY
	aX = 4694302016468418560
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aW
	cy = Fn10130(m, a+1568, a+1552)
	b = m.M
	if cy == 0 {
		goto c
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	if aY == 0 {
		goto az
	}
	if aY != 7 {
		goto w
	}
	je = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	if base.I32_trunc_sat_f64_u(je) != 0 {
		goto w
	}
az:
	cz = *(*int32)(unsafe.Add(b, uint32(a)+3080))
	if cz != 1 {
		goto ar
	}
	aZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aZ
	a0 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = a0
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = e2
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = a0
	Fn9292(m, a+5184, a+1120, a+1104, a+1088)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = e4
	goto b
Y:
	if q != 195 {
		goto aA
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	af = cq
aB:
	ag = af & 65535
	if ag == 103 {
		goto ao
	}
	if ag != 116 {
		goto c
	}
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = aU
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = eI
	aV = 4684376381407100928
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aU
	cs = Fn10130(m, a+832, a+816)
	b = m.M
	if cs == 0 {
		goto c
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eO
	Fn6114(m, a+2976, l1, a+800)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(b, uint32(a)+3016))
	if cu != 1 {
		goto as
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eU
	Fn9292(m, a+5184, a+736, a+720, a+704)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = eW
	goto b
W:
	if q != 195 {
		goto aC
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	ae = ck
aD:
	if ae != 101 {
		goto c
	}
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = aP
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = eA
	aQ = 4693356711346438144
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aP
	cm = Fn10130(m, a+688, a+672)
	b = m.M
	if cm == 0 {
		goto c
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = eC
	Fn5619(m, a+2992, l1, a+656)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = eE
	Fn10157(m, a+5184, a+640, 596896, 5439048)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aR
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = eG
	Fn9881(m, a+2608, a+624, a+608)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	if 1 < uint64(aT+-1) {
		goto aw
	}
	bI = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto y
	}
	goto e
aC:
	cl = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	ae = cl
	goto aD
aA:
	cr = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	af = cr
	goto aB
ax:
	cx = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	ah = cx
	goto ay
au:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(ak)
	goto av
at:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fZ
	Fn9292(m, a+5184, a+368, a+352, a+336)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = f1
	goto b
x:
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = gw
	Fn10157(m, a+5184, a+1440, 433376, 5440200)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gy
	c2 = *(*int32)(unsafe.Add(b, uint32(a)+2984))
	if c2 != 1 {
		goto aE
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = gE
	Fn9292(m, a+5184, a+1376, a+1360, a+1344)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = gG
	goto b
aq:
	if U == 0 {
		goto l
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = gq
	c0 = Fn10003(m, a+1456)
	b = m.M
	if c0 == 0 {
		goto l
	}
	goto x
aE:
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = gM
	Fn9292(m, a+5184, a+1424, a+1408, a+1392)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = gO
	goto b
ap:
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = hc
	Fn9292(m, a+5184, a+1824, a+1808, a+1792)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = he
	goto b
an:
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = hu
	Fn9292(m, a+5184, a+272, a+256, a+240)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = hw
	goto b
aj:
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = hE
	Fn9072(m, a+5184, a+1264)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto ak
al:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(am)
	goto am
v:
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = h9
	Fn6110(m, a+2976, l1, a+1040)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(b, uint32(a)+3016))
	if dr != 1 {
		goto aF
	}
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ig
	Fn9292(m, a+5184, a+976, a+960, a+944)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = ii
	goto b
ai:
	bn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bn
	bo = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bo
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = h1
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bo
	Fn9292(m, a+5184, a+928, a+912, a+896)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = h3
	goto b
aF:
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = io
	Fn9292(m, a+5184, a+1024, a+1008, a+992)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = iq
	goto b
ac:
	ix = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = iy
	Fn9072(m, a+5184, a+1664)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto ad
ae:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(ap)
	goto af
Q:
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(l0))) = i2
	goto g
}
func Fn6775(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cJ, b, cK, cL, d, D, e, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var ax, P, ay, f, az, cV, cW, cX, Q, cY, cZ, c0, aA, c1, c2, x int32
	var c3, aB, aC, aD, aE, R, S, T, c4, c5, c6, E, U, aF, aG, c7 int32
	var aH, c8, c9, V, W, X, aI, aJ, da, aK, aL, Y, F, db, dc, dd int32
	var de, i, aM, df, G, Z, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, aN, j, dz, aO, dA, dB, dC int32
	var dD, aP, k, dE, aQ, dF, dG, dH, aR, l, dI, aS, dJ, dK, dL, aT int32
	var aU, dM, aa, dN, aV, aW, aX, g, dO, dP, aY, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, aZ, n, d2, a0, d3, d4, d5, d6, d7 int32
	var a1, y, d8, a2, d9, ea, a3, ab, eb, ec, ed, ee, ef, eg, a4, eh int32
	var ei, a5, ej, ac, ad, a6, ae, h, a7, ek, el, em, en, eo, ep, a8 int32
	var eq, er, es, et, z, H, a9, eu, ev, ew, ex, ba, ey, A, I, bb int32
	var bc, ez, eA, eB, eC int32
	var c, bd, eD, eE, be, bf, v, bg, af, ag, eF, bh, eG, eH, eI, eJ int64
	var eK, eL, eM, bi, bj, eN, bk, eO, eP, eQ, eR, o, eS, eT, eU, eV int64
	var p, bl, bm, eW, eX, eY, eZ, e0, e1, bn, e2, e3, e4, q, bo, e5 int64
	var e6, w, e7, e8, e9, fa, fb, fc, bp, r, fd, ah, bq, fe, ff, B int64
	var fg, br, bs, bt, fh, fi, bu, bv, ai, fj, J, fk, fl, bw, bx, by int64
	var bz, bA, fm, fn, bB, fo, fp, fq, fr, fs, ft, fu, fv, bC, bD, aj int64
	var fw, bE, fx, fy, fz, fA, ak, al, fB, fC, bF, fD, fE, bG, bH, fF int64
	var fG, bI, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, bJ int64
	var bK, fU, fV, bL, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int64
	var f8, f9, ga, bM, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int64
	var K, bN, gn, bO, bP, gp, gq, bQ, gr, gs, gt, gu, gv, gw, gx, bR int64
	var gy, gz, gA, gB, gC, gD, gE, gF, bS, bT, bU, gG, gH, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, bV, bW, gY int64
	var gZ, bX, g0, g1, g2, g3, g4, g5, g6, g7, C, g8, g9, ha, hb, hc int64
	var bY, hd, he, hf, bZ, b0, hg, hh, hi, hj, hk, hl, b1, am, hm, b2 int64
	var hn, ho, b3, an, ao, b4, hp, hq, b5, b6, ap, b7, hr, hs, ht, hu int64
	var hv, L, s, aq, b8, hw, hx, b9, ca, cb, hy, hz, hA, hB, cc, cd int64
	var hC, ce, hD, hE, hF, ar, hG, cf, cg, hH, hI, hJ, hK, as, ch, ci int64
	var cj, hL, hM, hN, hO, t, hP, hQ, hR, hS, u, ck, cl, hT, hU, hV int64
	var hW, hX, hY, hZ, h0, cm, cn, h1, h2, h3, h4, h5, h6, co, h7, cp int64
	var cq, h8, h9, cr, at, ia, cs, ib, ic, ct, au, id, ie, ig, ih, ii int64
	var ij, ik, cu, il, im, in int64
	var io, av, ip, iq, ir, cv, cw, is, cx, it, cy, iu, N, cz, cA, aw float64
	var iv, iw, ix, cB, iy, cC, cD, iz, iA, iB, iC, iD, iE, iF, iG, iH float64
	var iI, O, iJ, cE, iK, iL, iM, iN, iO, iP, iQ, cF, iR, iS, iT, cG float64
	var iU, iV, cH, cI, iW float64
	_ = do
	cJ = m.G0
	b = cJ - 4624
	m.G0 = b
	if 33030144 <= uint32(b+2560) {
		goto x
	}
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cK-(b+2560)) < 131073 {
		goto x
	}
	Fn8678(m, b+2560)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
x:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	D = Fn10114(m, l1, 2)
	a = m.M
	e = d + D
	io = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = io
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(bd)
	if uint32(base.I32_wrap_i64(bd)) < 3 {
		goto I
	}
	Fn10056(m, D)
	a = m.M
I:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eE
	Fn978(m, b+2544, cM, b+1616)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	be = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = be
	bf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bf
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = v
	bg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = v
	Fn9121(m, b+4608, b+1600, b+1584, b+1568)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = av
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto J
	}
	Fn10056(m, D)
	a = m.M
J:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ag
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eF
	if ag == 0 {
		goto y
	}
	if ag != 7 {
		goto K
	}
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(ip) == 0 {
		goto y
	}
K:
	cP = *(*int32)(unsafe.Add(a, _consts[38]))
	cQ = Fn10113(m, cP+7671, D)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(cQ)
	bh = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bh
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eI
	Fn9892(m, b+4608, b+1552, b+1536)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 0
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eK
	Fn10157(m, b+2528, b+1520, 127048, 4981344)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eM
	Fn10157(m, b+2512, b+1504, 622128, 4981416)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bj
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = eN
	bk = bj & 4294967295
	if bk == 72 {
		goto L
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eP
	Fn9115(m, b+2464, b+1488)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eR
	Fn10116(m, b+1472)
	a = m.M
L:
	iq = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	ax = base.I32_trunc_sat_f64_u(iq)
	P = d + ax
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	f = 0
M:
	if bk != 72 {
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	if az <= f {
		goto f
	}
	if uint32(az) <= uint32(f) {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(cV) <= uint32(f) {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+cW+f<<3)))
	if o == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(o) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = o
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = am
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hm
	if base.I32_wrap_i64(am) != 0 {
		b3 = am
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(ax)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b2
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hn
	Fn9424(m, b+2432, b+448, f)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	b3 = ho
P:
	an = b3
	a1 = f + 1
Q:
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = cF
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = an
	y = base.I32_wrap_i64(an)
	if uint32(y+-80) < 12 {
		aq = ao
		goto z
	}
	b4 = 0
	if y == 72 {
		L = b4
		goto i
	}
	if y == 195 {
		L = b4
		goto i
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hq
	Fn9115(m, b+4608, b+432)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b5
	Fn10116(m, b+416)
	a = m.M
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	a2 = base.I32_trunc_sat_f64_u(iR)
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	b7 = ap & 4294967295
	if b7 != 0 {
		goto R
	}
	if a2 == 0 {
		L = ap
		goto i
	}
R:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hs
	Fn8912(m, b+4608, b+384)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hu
	Fn9207(m, b+4608, b+368)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	iS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	a4 = base.B2i32(b7 == 0) | base.B2i32(a2 != 0)
	cf = hv
	cG = iS
	cg = ap
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cf
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = cG
	if cg != 0 {
		goto T
	}
	if a4 == 0 {
		goto U
	}
T:
	Fn10117(m)
	a = m.M
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hI
	Fn9116(m, b+4608, b+288)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
U:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hK
	Fn10157(m, b+4608, b+272, 622176, 4981488)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = as
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ch
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ch
	a5 = 0
	cj = as & 4294967295
	if cj == 72 {
		ac = a5
		goto V
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hM
	Fn9115(m, b+2368, b+256)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hO
	Fn10116(m, b+240)
	a = m.M
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	ac = base.I32_trunc_sat_f64_u(iU)
V:
	ad = d + ac
	iV = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	a6 = base.I32_trunc_sat_f64_u(iV)
	ae = d + a6
	h = a5
W:
	if cj != 72 {
		goto X
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a7 <= h {
		goto j
	}
	if uint32(a7) <= uint32(h) {
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(ek) <= uint32(h) {
		goto k
	}
	el = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+el+h<<3)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = t
l:
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = at
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ia
	if base.I32_wrap_i64(at) != 0 {
		ct = at
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(a6)
	cs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ib
	Fn9424(m, b+2336, b+80, h)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	ct = ic
Z:
	au = ct
	ba = h + 1
aa:
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	id = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = id
	Fn10157(m, b+4608, b+64, 111736, 4981560)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ig
	A = Fn10049(m, ay, 72)
	a = m.M
	I = d + A
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = A + bb
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ii
	Fn10109(m, A, bc, b+48)
	a = m.M
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ik
	Fn10109(m, A, 1, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(A)
	cu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	il = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = il
	Fn8761(m, b+2320, b+bb)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	im = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b))) = in
	Fn3492(m, b+2496, eA, b)
	a = m.M
	eB = m.ExcPending
	if eB == 0 {
		h = ba
		goto W
	}
a:
	return
y:
	Fn10017(m, 42, 97192)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = b1
	goto h
f:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if eZ != 0 {
		goto ab
	}
	is = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.I32_trunc_sat_f64_u(is) == 0 {
		goto ac
	}
ab:
	Fn10117(m)
	a = m.M
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e1
	Fn9116(m, b+4608, b+1424)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = av
	x = d + base.I32_trunc_sat_f64_u(av)
	c3 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aB = b + 1776
	aC = b + 1744
	aD = b + 1712
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	R = aE
	S = c3
	T = aE
ad:
	if R != T {
		goto ae
	}
	E = S
	U = R
af:
	aF = d + U
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG <= E {
		goto ag
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aH = E << 3
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(d+c8)+4))
	V = d + (c7 + aH)
	W = E
	X = d + (c9 + aH)
ah:
	q = *(*int64)(unsafe.Add(a, uint32(V)))
	if q != -1 {
		goto ai
	}
	aI = 8
	aJ = W + 1
	if aG != aJ {
		V = V + aI
		W = aJ
		X = X + aI
		goto ah
	}
ag:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	m.G0 = b + 4624
	return
N:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eT
	Fn9207(m, b+4608, b+1456)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = eV
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	Q = d + base.I32_trunc_sat_f64_u(ir)
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(cY) < 3 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cZ) <= 2 {
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+c0)+16))
	if p == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(p) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = p
n:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if 1 < uint64(bm+-1) {
		goto ak
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) != 1 {
		goto o
	}
	goto f
O:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto h
m:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bl
	goto n
aj:
	if p&4398046511104 != 0 {
		aA = b + 2096
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto n
o:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	an = eY
	a1 = f
	goto Q
ak:
	if bm == 0 {
		goto o
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eX
	c1 = Fn10003(m, b+1440)
	a = m.M
	if c1 != 0 {
		goto f
	}
	goto o
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_s(T)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bn
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bn
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e4
	c4 = Fn8894(m, b+1408, b+1392, S)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	E = c4
	U = c6
	goto af
ai:
	if 18444492273895866367 < uint64(q) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
A:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e6
	w = *(*int64)(unsafe.Add(a, uint32(X)))
	if 18444492273895866367 < uint64(w) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = w
B:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e8
	da = 2
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[12]))))
	Y = aK * 12
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13])))
	db = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	if uint32(db) <= uint32(F) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13]))) = F + aL
	dc = *(*int32)(unsafe.Add(a, _consts[15]))
	dd = 72
	*(*uint8)(unsafe.Add(a, uint32(dc+int32(uint32(F)>>4)))) = uint8(dd)
	i = F
ao:
	aM = 0
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	G = df + i
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fa
	Fn10109(m, i, 0, b+1376)
	a = m.M
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fc
	Fn10109(m, i, 1, b+1360)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 72
	cx = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = cx
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bp
	Z = d + i
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(dg) < 2 {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(dh) < 2 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+di)+8))
	if r == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(r) {
		goto ap
	}
	B = 1
	N = base.F64_reinterpret_i64(r)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = B
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fg
	Fn10157(m, b+4608, b+1328, 244576, 4981776)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = br
	Fn10157(m, b+4608, b+1312, 128016, 4981848)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if bt != 1 {
		goto aq
	}
	if base.F64_ne(cz, float64(0)) != 0 {
		goto p
	}
b:
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fv
	Fn10157(m, b+4608, b+1168, 316048, 4982208)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bC
	Fn10157(m, b+4608, b+1152, 592976, 4982280)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aj
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fw
	if aj == 0 {
		goto ar
	}
	if aj != 7 {
		goto D
	}
	ix = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(ix) != 0 {
		goto D
	}
ar:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bE
as:
	ak = 0
	cB = float64(0)
	al = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if al == ak {
		K = ak
		O = cB
		goto q
	}
	if al != 7 {
		goto at
	}
	iy = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(iy) == 0 {
		K = ak
		O = cB
		goto q
	}
at:
	if base.I32_wrap_i64(al) != 6 {
		goto au
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fC
	Fn8778(m, b+1904, b+1008)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(bF+-1) {
		goto av
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) == 1 {
		goto E
	}
F:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = f9
	iG = *(*float64)(unsafe.Add(a, uint32(l2)))
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aR = 3
	Fn9120(m, b+2288, aR)
	a = m.M
	iH = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	l = d + base.I32_trunc_sat_f64_u(iH)
	dI = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(dI)
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(ga)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4693590769884200960
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4693949210674855936
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = iG
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if aS != 0 {
		goto aw
	}
	dJ = Fn10115(m, 663888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(dJ)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bM
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gd
	Fn9394(m, b+4608, b+864, 2420664, b+848)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
ax:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gj
	Fn9870(m, b+4608, b+832, b+816, b+800)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gl
ay:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	iI = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	K = gm
	O = iI
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(aT)
	aU = d + aT
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+1120)))
	iJ = *(*float64)(unsafe.Add(a, uint32(aU)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bN
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gn
	Fn10157(m, b+4608, b+784, 487464, 4982568)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bO
	aa = Fn10106(m, 0, 2)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = d + dN
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[40]))))
	cE = *(*float64)(unsafe.Add(a, uint32(aV)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = base.I64_extend_i32_u(aW) & 255
	aX = 3
	Fn9120(m, b+4608, aX)
	a = m.M
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gq
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	g = d + base.I32_trunc_sat_f64_u(iK)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aW)
	dO = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(dO)
	dP = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(dP)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cE
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if aY != 0 {
		goto az
	}
	dQ = Fn10115(m, 663968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(dQ)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bQ
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gt
	Fn9394(m, b+4608, b+768, 2420736, b+752)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
aA:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gv
	Fn10112(m, aa, 0, b+736)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aa))) = 1
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gx
	Fn10157(m, b+4608, b+720, 111736, 4982640)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bR
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gy
	if bR&4294967167 != 67 {
		goto aB
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = gA
aC:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	iL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	Fn10157(m, b+4608, b+688, 244576, 4982712)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bS
	Fn10157(m, b+4608, b+672, 128016, 4982784)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = iM
	if bU&4294967167 != 67 {
		goto aD
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gH
aE:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gN
	Fn10157(m, b+2240, b+640, 244576, 4982856)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gP
	Fn10157(m, b+2224, b+624, 128040, 4982928)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if gQ&4294967167 != 67 {
		goto aF
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = gS
aG:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if gX != 1 {
		goto aH
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_add(iN, float64(1))
aI:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g3
	Fn9072(m, b+1824, b+560)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
aJ:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(aD))) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = g7
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = 4693951134820204544
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gF
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = 4693950997381251072
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = 4687607021447413760
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(aC))) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = 4693951272259158016
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(aB))) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 4672774884466622464
	Fn10143(m, b+4608, 9, b+1664)
	a = m.M
	iP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	aZ = 3
	Fn9120(m, b+2176, aZ)
	a = m.M
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	n = d + base.I32_trunc_sat_f64_u(iQ)
	d2 = 18627
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(d2)
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(hc)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4693950310186483712
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = base.F64_convert_i32_u(aa)
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = iP
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if a0 != 0 {
		goto aK
	}
	d3 = Fn10115(m, 664072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(d3)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bY
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hf
	Fn9394(m, b+4608, b+544, 2420808, b+528)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
aL:
	bZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bZ
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b0
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bZ
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hl
	Fn9876(m, b+4608, b+512, b+496, b+480, b+464)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
G:
	d6 = *(*int32)(unsafe.Add(a, uint32(x)))
	R = d6
	S = W + 1
	T = U
	goto ad
al:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto A
am:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto B
an:
	de = Fn10019(m, aL, 72)
	a = m.M
	i = de
	goto ao
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = cx
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bq
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fe
	Fn9424(m, b+4608, b+1344, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	iu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	B = ff
	N = iu
	goto C
ap:
	if r&4398046511104 == 0 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	it = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	ah = fd
	cy = it
aN:
	if base.I32_wrap_i64(ah) != 0 {
		B = ah
		N = cy
		goto C
	}
	goto c
aM:
	ah = int64(uint64(r)>>43) & 255
	cy = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto aN
p:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fi
	Fn10157(m, b+4608, b+1296, 244576, 4981920)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bu
	Fn10157(m, b+4608, b+1280, 128040, 4981992)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ai
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fj
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if ai != 1 {
		goto aO
	}
	if base.F64_ne(cA, float64(0)) != 0 {
		goto r
	}
	goto b
aq:
	if base.I32_wrap_i64(bt) != 1 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(cz) == 0 {
		goto b
	}
	goto p
r:
	aw = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	J = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	do = base.B2i32(J != 1)
	if J != 1 {
		goto aP
	}
	if base.F64_ne(aw, float64(0)) != 0 {
		goto s
	}
	goto b
aO:
	if base.I32_wrap_i64(ai) != 1 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(cA) == 0 {
		goto b
	}
	goto r
s:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fl
	Fn10157(m, b+4608, b+1264, 244576, 4982064)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bw
	Fn10157(m, b+4608, b+1248, 128040, 4982136)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = by
	if J != 1 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_add(aw, float64(1))
aR:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if fo != 1 {
		goto H
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if fp != 1 {
		goto H
	}
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	iw = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.F64_gt(iv, iw) != 0 {
		goto b
	}
	goto G
aP:
	if base.I32_wrap_i64(J) != 1 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		goto b
	}
	goto s
aQ:
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bA
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fn
	bB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bA
	Fn9558(m, b+1936, b+1232, b+1216)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aR
H:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ft
	ds = Fn10149(m, b+1200, b+1184)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds != 1 {
		goto G
	}
	goto b
D:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fy
	Fn10157(m, b+2352, b+1136, 592992, 4982352)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fA
	goto as
au:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bJ
	Fn10157(m, b+4608, b+1120, 96720, 6276768)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fU
	iC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = iC
	iD = *(*float64)(unsafe.Add(a, uint32(l2)))
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aP = 3
	Fn9120(m, b+2256, aP)
	a = m.M
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	k = d + base.I32_trunc_sat_f64_u(iE)
	dE = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(dE)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(fV)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4693590769884200960
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4693949210674855936
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = iD
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if aQ != 0 {
		goto aS
	}
	dF = Fn10115(m, 905776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(dF)
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bL
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fY
	Fn9394(m, b+4608, b+1104, 4982496, b+1088)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
aT:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f6
	Fn9876(m, b+4608, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	iF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	K = f7
	O = iF
	goto q
E:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bG
	Fn10157(m, b+4608, b+976, 96720, 4982424)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fF
	iz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = iz
	iA = *(*float64)(unsafe.Add(a, uint32(l2)))
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aN = 3
	Fn9120(m, b+2272, aN)
	a = m.M
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	j = d + base.I32_trunc_sat_f64_u(iB)
	dz = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(dz)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(fG)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693590769884200960
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4693949210674855936
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = iA
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if aO != 0 {
		goto aU
	}
	dA = Fn10115(m, 663848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(dA)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bI
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fJ
	Fn9394(m, b+4608, b+960, 2420592, b+944)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
aV:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fR
	Fn9876(m, b+4608, b+928, b+912, b+896, b+880)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fT
	goto ay
av:
	if bF == 0 {
		goto F
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fE
	dx = Fn10003(m, b+992)
	a = m.M
	if dx == 0 {
		goto F
	}
	goto E
aU:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aO)
	goto aV
aS:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aQ)
	goto aT
aw:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aS)
	goto ax
az:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aY)
	goto aA
aB:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gC
	Fn9072(m, b+4608, b+704)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto aC
aD:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gJ
	Fn9072(m, b+1824, b+656)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto aE
aF:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gU
	Fn9072(m, b+4608, b+608)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aG
aH:
	bV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bV
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bW
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bW
	Fn9558(m, b+4608, b+592, b+576)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	iO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = iO
	if bX&4294967167 != 67 {
		goto aI
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = g1
	goto aJ
aK:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(a0)
	goto aL
t:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	a4 = 0
	cf = hG
	cG = iT
	cg = ar
	goto S
d:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cd
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hC
	if base.I32_wrap_i64(cd) != 0 {
		goto aW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(a3)
	ce = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ce
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hD
	Fn9424(m, b+2384, b+400, 1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
aW:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hF
	ar = L
	goto t
u:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cc
	goto d
z:
	if y&-129 != 67 {
		goto aX
	}
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b8
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hx
	b9 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b8
	Fn9060(m, b+2400, b+320, b+304)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ar = aq
	goto t
i:
	if y != 72 {
		aq = L
		goto z
	}
	a3 = base.I32_trunc_sat_f64_u(cF)
	ab = d + a3
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(eb) < 2 {
		goto u
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(ec) <= 1 {
		goto u
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+ed)+8))
	if s == 0 {
		goto u
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = s
		goto d
	}
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto d
aX:
	ca = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ca
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cb
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cb
	Fn9878(m, b+4608, b+352, b+336)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hB
	ar = aq
	goto t
k:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cr
	goto l
j:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if hW != 0 {
		goto aY
	}
	if ac == 0 {
		goto aZ
	}
aY:
	Fn10117(m)
	a = m.M
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hY
	Fn9116(m, b+4608, b+192)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
aZ:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h0
	Fn10157(m, b+4608, b+176, 622144, 4981632)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cm
	Fn10157(m, b+4608, b+160, 111736, 4981704)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h2
	z = Fn10049(m, ay, 72)
	a = m.M
	H = d + z
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = z + 16
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h4
	Fn10109(m, z, a9, b+144)
	a = m.M
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h6
	Fn10109(m, z, 1, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(z)
	co = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h7
	Fn8761(m, b+4608, b+112)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cq
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cq
	Fn3492(m, b+4608, ev, b+96)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = h9
	f = a1
	goto M
X:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hQ
	Fn9207(m, b+4608, b+224)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hS
	en = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(en) < 3 {
		goto v
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(eo) <= 2 {
		goto v
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+ep)+16))
	if u == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(u) {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = u
w:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(cl+-1) {
		goto a1
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) != 1 {
		goto e
	}
	goto j
Y:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
v:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ck
	goto w
a0:
	if u&4398046511104 != 0 {
		a8 = b + 2016
		*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto w
e:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	au = hV
	ba = h
	goto aa
a1:
	if cl == 0 {
		goto e
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hU
	eq = Fn10003(m, b+208)
	a = m.M
	if eq != 0 {
		goto j
	}
	goto e
	goto e
}
func Fn7498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b0, b, aB, b1, b2, aC, c, aD, b3, b4, b5, b6, b7, g, b8, aE int32
	var b9, ca, cb, cc, cd, aF, V, ce, cf, aG, r, cg, ch, ci, cj, ck int32
	var W, cl, cm, cn, co, cp, aH, s, aI, ac, cq, cr, cs, ct, cu, cv int32
	var cw, ad, e, cx, aJ, t, aK, ae, cy, cz, cA, cB, cC, cD, cE, aL int32
	var J, cF, aM, cG, cH, cI, cJ, cK, af, aN, u, aO, ag, cL, cM, cN int32
	var cO, cP, cQ, cR, aP, aQ, v, aR, ah, cS, cT, cU, cV, cW, cX, cY int32
	var ai, aS, w, aT, aj, cZ, c0, c1, c2, c3, c4, c5, c6, ak, aU, x int32
	var aV, al, c7, c8, c9, da, db, dc, dd, aW, K, aX, de, df, dg, dh int32
	var di, am, aY, y, aZ, an, dj, dk, dl, dm, dn, do, dp, a0, a1, z int32
	var a2, ao, dq, dr, ds, dt, du, dv, dw, dx, dy, a3, h, a4, dz, dA int32
	var dB, a5, i, a6, dC, dD, X, Y, a7, dE, dF int32
	var d, a8, dG, dH, a9, dI, dJ, dK, dL, dM, dN, dO, ba, dP, dQ, bb int64
	var bc, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, A, d9, ea, eb, ec, ed, bd, ap, ee, be, ef, eg, bf int64
	var aq, bg, eh, ei, ej, ar, ek, el, em, en, eo, B, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, bh, bi, eF, bj int64
	var eG, eH, eI, bk, eJ, C, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, bl, bm, e0, bn, e1, e2, e3, e4, e5, e6 int64
	var bo, e7, e8, e9, fa, fb, fc, fd, as, fe, ff, fg, fh, fi, D, fj int64
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, bp, bq, fB, br, fC, fD, fE, fF, fG, fH, E, fI, fJ, fK, fL int64
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, bs int64
	var bt, f1, bu, f2, f3, f4, Z, F, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, bv, bw, gn, bx, gp, gq int64
	var gr, gs, gt, gu, by, bz, gv, gw, gx, gy, G, gz, at, bA, gA, gB int64
	var au, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int64
	var gR, gS, gT, bB, gU, gV, gW, aa, gX, gY, av, gZ, bC, g0, g1, g2 int64
	var g3, H, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var hi, hj, hk, hl, bD, bE, hm, bF, hn, ho, hp, hq, hr, hs, I, ht int64
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, bG, bH, hM, bI, hN, hO, hP, hQ, hR, hS, aw, k, l, n int64
	var bJ, bK, bL, bM, hT, hU, hV, hW, hX, hY, hZ, bN, h0, h1, h2, h3 int64
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, bO, ih, ii, ij int64
	var ik, il, bP, im, in, io, ip, iq, ir, is int64
	var it, iu, iv, R, f, bQ, iw, ix, iy, bR, ax, j, iz, iA, ay, iB float64
	var iC, L, iD, iE, iF, iG, bS, bT, bU, N, iH, S, iI, O, ab, iJ float64
	var iK, P, iL, iM, bV, iN, az, iO, T, iP, iQ, bW, bX, bY, bZ, Q float64
	var iR, U, iS, iT, aA, o, p, q, iU, iV, iW, iX, iY float64
	_, _ = cl, cx
	b0 = m.G0
	b = b0 - 6176
	m.G0 = b
	aB = 33030144
	if uint32(aB) <= uint32(b+2064) {
		goto K
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b1-(b+2064)) < 131073 {
		goto K
	}
	Fn8678(m, b+2064)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
K:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d
	aC = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = Fn10106(m, aC, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aD))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(aD)
	if uint32(aB) <= uint32(b+4112) {
		goto L
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b3-(b+4112)) < 131073 {
		goto L
	}
	Fn8678(m, b+4112)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
L:
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a8 == 0 {
		goto M
	}
	if a8 != 7 {
		goto am
	}
	it = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(it) == 0 {
		goto M
	}
am:
	dG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dH
	Fn10157(m, b+4112, b+1520, 439744, 3766200)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a9
	iu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = iu
	dI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dJ
	Fn10157(m, b+4112, b+1504, 439760, 3766272)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dK
	iv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = iv
	dL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dM
	Fn10157(m, b+1984, b+1488, 439800, 3766344)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dO
	g = c + l1
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	R = base.F64_convert_i32_u(l1)
	ba = a9
	f = float64(0)
an:
	aE = base.I32_wrap_i64(ba)
	if aE == 72 {
		goto ao
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dQ
	Fn9872(m, b+4112, b+1472)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bQ
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bc
	if bb != bc {
		goto ap
	}
	if base.F64_lt(f, bQ) != 0 {
		goto N
	}
O:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cf == 0 {
		goto aq
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d6
	Fn10004(m, l0, b+16, b)
	a = m.M
ar:
	m.G0 = b + 6176
	return
a:
	return
M:
	Fn10017(m, 42, 96968)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bR
	ax = base.F64_add(f, float64(1))
	bg = aq
	j = float64(0)
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = j
	W = base.I32_wrap_i64(bg)
	cl = base.B2i32(W != 72)
	if W != 72 {
		goto at
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	cm = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iz))))
	ar = 1
	ay = base.F64_convert_i32_u(cm)
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ay
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if ek != 1 {
		goto Q
	}
	if ar != 1 {
		goto Q
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.F64_lt(iB, ay) != 0 {
		goto R
	}
av:
	is = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	ba = is
	f = ax
	goto an
b:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ap
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ee
	if base.I32_wrap_i64(ap) != 0 {
		bf = ap
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(aF)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = be
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ef
	Fn9424(m, b+1952, b+1328, r)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	bf = eg
aw:
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	aq = bf
	bR = iy
	goto P
e:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bd
	goto b
f:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	ix = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	aq = ed
	bR = ix
	goto P
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto S
	}
	r = base.I32_trunc_sat_f64_u(f)
ay:
	if 2147483646 < uint32(r) {
		goto T
	}
	if base.F64_ne(f, base.F64_convert_i32_u(r)) != 0 {
		goto T
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(cg) <= uint32(r) {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(ch) <= uint32(r) {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(V)+4))
	A = *(*int64)(unsafe.Add(a, uint32(c+ci+r<<3)))
	if A == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(A) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = A
	goto b
ao:
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aF = base.I32_trunc_sat_f64_u(iw)
	V = c + aF
	ce = *(*int32)(unsafe.Add(a, uint32(V)))
	if base.F64_lt(f, base.F64_convert_i32_u(ce)) != 0 {
		goto ax
	}
	goto O
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = f
	if aE&-129 != 67 {
		goto aA
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dY
	Fn9060(m, b+4112, b+1392, b+1376)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto f
ap:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dU
	ca = Fn10149(m, b+1456, b+1440)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != -1 {
		goto O
	}
	goto N
aA:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d2
	Fn9878(m, b+4112, b+1424, b+1408)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto f
aq:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d8
	goto ar
S:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aB
	}
	aG = 0
aC:
	r = aG
	goto ay
aB:
	aG = -1
	goto aC
T:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ec
	Fn9878(m, b+4112, b+1360, b+1344)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto f
az:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto b
at:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ei
	Fn9872(m, b+4112, b+1312)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	iA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	ar = ej
	ay = iA
	goto au
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = j
	if W != 72 {
		goto aD
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto U
	}
	s = base.I32_trunc_sat_f64_u(j)
aE:
	if 2147483646 < uint32(s) {
		goto V
	}
	if base.F64_ne(j, base.F64_convert_i32_u(s)) != 0 {
		goto V
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	aI = base.I32_trunc_sat_f64_u(iC)
	ac = c + aI
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(cq) <= uint32(s) {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(cr) <= uint32(s) {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	B = *(*int64)(unsafe.Add(a, uint32(c+cs+s<<3)))
	if B == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(B) {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = B
h:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bi
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eF
	if base.I32_wrap_i64(bi) != 0 {
		goto aG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(aI)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bj
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eG
	Fn9424(m, b+1904, b+1168, s)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
aG:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eI
i:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = ax
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eJ
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+384)))
	L = *(*float64)(unsafe.Add(a, uint32(g)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = base.I64_extend_i32_u(ad) & 255
	e = base.I32_wrap_i64(bk)
	cx = base.B2i32(e != 72)
	if e != 72 {
		goto aH
	}
	if ad&255 != 1 {
		goto j
	}
	if base.F64_gt(L, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(L, float64(4.294967296e+09)) == 0 {
		goto W
	}
	t = base.I32_trunc_sat_f64_u(L)
aI:
	if 2147483646 < uint32(t) {
		goto X
	}
	if base.F64_ne(L, base.F64_convert_i32_u(t)) != 0 {
		goto X
	}
	iD = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	aK = base.I32_trunc_sat_f64_u(iD)
	ae = c + aK
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(cy) <= uint32(t) {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(cz) <= uint32(t) {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	C = *(*int64)(unsafe.Add(a, uint32(c+cA+t<<3)))
	if C == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(C) {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = C
l:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bm
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e0
	if base.I32_wrap_i64(bm) != 0 {
		goto aK
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(aK)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bn
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e1
	Fn9424(m, b+1856, b+1056, t)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
aK:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e3
m:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e5
	aL = 2
	Fn9120(m, b+1840, aL)
	a = m.M
	iE = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	J = c + base.I32_trunc_sat_f64_u(iE)
	cF = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(cF)
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = ax
	iF = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(J)+32)) = iF
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*uint8)(unsafe.Add(a, uint32(J)+17)) = uint8(e6)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if aM != 0 {
		goto aL
	}
	cG = Fn10115(m, 439832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(cG)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bo
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e9
	Fn9394(m, b+4112, b+1040, 2259384, b+1024)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
aM:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fb
	if e != 72 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	iG = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	cI = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iG))))
	bS = base.F64_convert_i32_u(cI)
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = bS
	bU = bS
aO:
	if base.F64_ne(bU, float64(1)) != 0 {
		goto n
	}
aP:
	aA = float64(0)
	aw = 0
	k = aw
	o = aA
	l = aw
	n = aw
	p = aA
	q = aA
c:
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	dx = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iU))+12))
	if dx == 0 {
		goto aQ
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bK
	bL = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bL
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bM
	Fn9303(m, b+4112, b+208, b+192, -378767545)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = o
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hW
	a3 = 4
	Fn9120(m, b+4112, a3)
	a = m.M
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hY
	iV = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	h = c + base.I32_trunc_sat_f64_u(iV)
	iW = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = iW
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(hZ)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = p
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = q
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = o
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if a4 != 0 {
		goto aR
	}
	dz = Fn10115(m, 439896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(dz)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h2
	Fn9394(m, b+4112, b+176, 2259528, b+160)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
aS:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h8
	Fn9870(m, b+4112, b+144, b+128, b+112)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ia
aT:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	bg = ir
	j = base.F64_add(j, float64(1))
	goto as
Q:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eo
	co = Fn10149(m, b+1296, b+1280)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != -1 {
		goto av
	}
	goto R
g:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bh
	goto h
aD:
	if W&-129 != 67 {
		goto aU
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ew
	Fn9060(m, b+4112, b+1232, b+1216)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ey
	goto i
U:
	if base.F64_gt(j, float64(0)) != 0 {
		goto aV
	}
	aH = 0
aW:
	s = aH
	goto aE
aV:
	aH = -1
	goto aW
V:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = es
	Fn9878(m, b+1920, b+1200, b+1184)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto i
aF:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto h
aU:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eC
	Fn9878(m, b+4112, b+1264, b+1248)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eE
	goto i
k:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bl
	goto l
j:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eX
	Fn9878(m, b+4112, b+1120, b+1104)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eZ
	goto m
aH:
	if e&-129 != 67 {
		goto j
	}
	if ad&255 != 1 {
		goto j
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eR
	Fn9060(m, b+4112, b+1152, b+1136)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eT
	goto m
W:
	if base.F64_gt(L, float64(0)) != 0 {
		goto aX
	}
	aJ = 0
aY:
	t = aJ
	goto aI
aX:
	aJ = -1
	goto aY
X:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eN
	Fn9878(m, b+1872, b+1088, b+1072)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto m
aJ:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto l
aL:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(aM)
	goto aM
n:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fg
	Fn10157(m, b+4112, b+992, 128576, 3766416)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = R
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+400)))
	N = *(*float64)(unsafe.Add(a, uint32(g)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = base.I64_extend_i32_u(af) & 255
	if e != 72 {
		goto aZ
	}
	if af&255 != 1 {
		goto o
	}
	if base.F64_gt(N, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(N, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	u = base.I32_trunc_sat_f64_u(N)
a0:
	if 2147483646 < uint32(u) {
		goto Z
	}
	if base.F64_ne(N, base.F64_convert_i32_u(u)) != 0 {
		goto Z
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	aO = base.I32_trunc_sat_f64_u(iH)
	ag = c + aO
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(cL) <= uint32(u) {
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(cM) <= uint32(u) {
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	D = *(*int64)(unsafe.Add(a, uint32(c+cN+u<<3)))
	if D == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(D) {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = D
q:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bq
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fB
	if base.I32_wrap_i64(bq) != 0 {
		goto a2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(aO)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = br
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fC
	Fn9424(m, b+4112, b+880, u)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fE
a2:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fG
r:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+1928))
	if aP != 72 {
		goto a3
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if fH != 1 {
		goto s
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.F64_gt(S, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(S, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	v = base.I32_trunc_sat_f64_u(S)
a4:
	if 2147483646 < uint32(v) {
		goto ab
	}
	if base.F64_ne(S, base.F64_convert_i32_u(v)) != 0 {
		goto ab
	}
	iI = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	aR = base.I32_trunc_sat_f64_u(iI)
	ah = c + aR
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(cS) <= uint32(v) {
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(cT) <= uint32(v) {
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	E = *(*int64)(unsafe.Add(a, uint32(c+cU+v<<3)))
	if E == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(E) {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
u:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bt
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f1
	if base.I32_wrap_i64(bt) != 0 {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(aR)
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bu
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f2
	Fn9424(m, b+1824, b+768, v)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
a6:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f4
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = R
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+416)))
	O = *(*float64)(unsafe.Add(a, uint32(g)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = base.I64_extend_i32_u(ai) & 255
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if e != 72 {
		goto a7
	}
	if ai&255 != 1 {
		goto w
	}
	if base.F64_gt(O, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	w = base.I32_trunc_sat_f64_u(O)
a8:
	if 2147483646 < uint32(w) {
		goto ad
	}
	if base.F64_ne(O, base.F64_convert_i32_u(w)) != 0 {
		goto ad
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	aT = base.I32_trunc_sat_f64_u(iJ)
	aj = c + aT
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(cZ) <= uint32(w) {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(c0) <= uint32(w) {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	F = *(*int64)(unsafe.Add(a, uint32(c+c1+w<<3)))
	if F == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(F) {
		goto a9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = F
y:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bw
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gn
	if base.I32_wrap_i64(bw) != 0 {
		goto ba
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(aT)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bx
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gp
	Fn9424(m, b+4112, b+656, w)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gr
ba:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gt
z:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if gu != 1 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	iK = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_add(iK, float64(1))
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = R
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+432)))
	P = *(*float64)(unsafe.Add(a, uint32(g)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = base.I64_extend_i32_u(ak) & 255
	if e != 72 {
		goto bd
	}
	if ak&255 != 1 {
		goto A
	}
	if base.F64_gt(P, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	x = base.I32_trunc_sat_f64_u(P)
be:
	if 2147483646 < uint32(x) {
		goto af
	}
	if base.F64_ne(P, base.F64_convert_i32_u(x)) != 0 {
		goto af
	}
	iL = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	aV = base.I32_trunc_sat_f64_u(iL)
	al = c + aV
	c7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(c7) <= uint32(x) {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(c8) <= uint32(x) {
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	G = *(*int64)(unsafe.Add(a, uint32(c+c9+x<<3)))
	if G == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(G) {
		goto bf
	}
	au = 1
	az = base.F64_reinterpret_i64(G)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = az
B:
	iO = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	aW = 2
	Fn9120(m, b+1792, aW)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	K = c + base.I32_trunc_sat_f64_u(T)
	iP = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(K)+24)) = iP
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*uint8)(unsafe.Add(a, uint32(K)+16)) = uint8(gT)
	*(*uint8)(unsafe.Add(a, uint32(K)+17)) = uint8(gS)
	*(*float64)(unsafe.Add(a, uint32(K)+32)) = iO
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if aX != 0 {
		goto bg
	}
	de = Fn10115(m, 439864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(de)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bB
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gW
	Fn9394(m, b+4112, b+496, 2259456, b+480)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
bh:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if e != 72 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	dg = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iQ))))
	bW = base.F64_convert_i32_u(dg)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = bW
	bY = bW
bj:
	if base.F64_eq(bY, float64(5)) != 0 {
		goto ah
	}
	k = 0
	o = float64(0)
	l = aa
	n = Z
	p = ab
	q = T
	goto c
bk:
	if base.I32_wrap_i64(as) != 1 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(bT) == 1 {
		goto aP
	}
	goto n
aN:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fd
	Fn9872(m, b+4112, b+1008)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = as
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fe
	bT = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if as != 1 {
		goto bk
	}
	bU = bT
	goto aO
p:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bp
	goto q
o:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fy
	Fn9878(m, b+4112, b+944, b+928)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fA
	goto r
aZ:
	if e&-129 != 67 {
		goto o
	}
	if af&255 != 1 {
		goto o
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fs
	Fn9060(m, b+4112, b+976, b+960)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fu
	goto r
Y:
	if base.F64_gt(N, float64(0)) != 0 {
		goto bl
	}
	aN = 0
bm:
	u = aN
	goto a0
bl:
	aN = -1
	goto bm
Z:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fm
	Fn9878(m, b+4112, b+912, b+896)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fo
	goto r
a1:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto q
t:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bs
	goto u
s:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fY
	Fn9878(m, b+4112, b+832, b+816)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f0
	goto v
a3:
	if aP&-129 != 67 {
		goto s
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if fO != 1 {
		goto s
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fS
	Fn9060(m, b+4112, b+864, b+848)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fU
	goto v
aa:
	if base.F64_gt(S, float64(0)) != 0 {
		goto bn
	}
	aQ = 0
bo:
	v = aQ
	goto a4
bn:
	aQ = -1
	goto bo
ab:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fL
	Fn9878(m, b+4112, b+800, b+784)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fN
	goto v
a5:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto u
x:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bv
	goto y
w:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gk
	Fn9878(m, b+4112, b+720, b+704)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gm
	goto z
a7:
	if e&-129 != 67 {
		goto w
	}
	if ai&255 != 1 {
		goto w
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ge
	Fn9060(m, b+4112, b+752, b+736)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gg
	goto z
ac:
	if base.F64_gt(O, float64(0)) != 0 {
		goto bp
	}
	aS = 0
bq:
	w = aS
	goto a8
bp:
	aS = -1
	goto bq
ad:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f8
	Fn9878(m, b+4112, b+688, b+672)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ga
	goto z
a9:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto y
bb:
	by = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = by
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bz
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bz
	Fn9558(m, b+4112, b+640, b+624)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gy
	goto bc
A:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gP
	Fn9878(m, b+4112, b+576, b+560)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gR
	goto B
bd:
	if e&-129 != 67 {
		goto A
	}
	if ak&255 != 1 {
		goto A
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gJ
	Fn9060(m, b+4112, b+608, b+592)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gL
	goto B
ae:
	if base.F64_gt(P, float64(0)) != 0 {
		goto br
	}
	aU = 0
bs:
	x = aU
	goto be
br:
	aU = -1
	goto bs
af:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gF
	Fn9878(m, b+1808, b+544, b+528)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto B
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(aV)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bA
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gA
	Fn9424(m, b+4112, b+512, x)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	iN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	au = gB
	az = iN
	goto ag
bf:
	if G&4398046511104 == 0 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	iM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	at = gz
	bV = iM
bu:
	if base.I32_wrap_i64(at) != 0 {
		au = at
		az = bV
		goto ag
	}
	goto d
bt:
	at = int64(uint64(G)>>43) & 255
	bV = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto bu
bg:
	*(*uint16)(unsafe.Add(a, uint32(K)+6)) = uint16(aX)
	goto bh
ah:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g1
	Fn10157(m, b+4112, b+448, 128576, 3766488)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = R
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+448)))
	Q = *(*float64)(unsafe.Add(a, uint32(g)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = base.I64_extend_i32_u(am) & 255
	if e != 72 {
		goto bv
	}
	if am&255 != 1 {
		goto C
	}
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto ai
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	y = base.I32_trunc_sat_f64_u(Q)
bw:
	if 2147483646 < uint32(y) {
		goto aj
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(y)) != 0 {
		goto aj
	}
	iR = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	aZ = base.I32_trunc_sat_f64_u(iR)
	an = c + aZ
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(dj) <= uint32(y) {
		goto D
	}
	dk = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(dk) <= uint32(y) {
		goto D
	}
	dl = *(*int32)(unsafe.Add(a, uint32(an)+4))
	H = *(*int64)(unsafe.Add(a, uint32(c+dl+y<<3)))
	if H == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(H) {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = H
E:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bE
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hm
	if base.I32_wrap_i64(bE) != 0 {
		goto by
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aZ)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bF
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hn
	Fn9424(m, b+4112, b+336, y)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hp
by:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hr
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if a0 != 72 {
		goto bz
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if hs != 1 {
		goto G
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.F64_gt(U, float64(-1)) == 0 {
		goto ak
	}
	if base.F64_lt(U, float64(4.294967296e+09)) == 0 {
		goto ak
	}
	z = base.I32_trunc_sat_f64_u(U)
bA:
	if 2147483646 < uint32(z) {
		goto al
	}
	if base.F64_ne(U, base.F64_convert_i32_u(z)) != 0 {
		goto al
	}
	iS = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	a2 = base.I32_trunc_sat_f64_u(iS)
	ao = c + a2
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(dq) <= uint32(z) {
		goto H
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(dr) <= uint32(z) {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	I = *(*int64)(unsafe.Add(a, uint32(c+ds+z<<3)))
	if I == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(I) {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = I
I:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bH
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hM
	if base.I32_wrap_i64(bH) != 0 {
		goto bC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(a2)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bI
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hN
	Fn9424(m, b+4112, b+224, z)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hP
bC:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hR
J:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	iT = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	k = hS
	o = iT
	l = aa
	n = Z
	p = ab
	q = T
	goto c
bD:
	bZ = float64(0)
	bC = 0
	if base.I32_wrap_i64(av) != 1 {
		k = bC
		o = bZ
		l = aa
		n = Z
		p = ab
		q = T
		goto c
	}
	if base.I32_trunc_sat_f64_u(bX) != 5 {
		k = bC
		o = bZ
		l = aa
		n = Z
		p = ab
		q = T
		goto c
	}
	goto ah
bi:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gY
	Fn9872(m, b+4112, b+464)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = av
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gZ
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if av != 1 {
		goto bD
	}
	bY = bX
	goto bj
D:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bD
	goto E
C:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hj
	Fn9878(m, b+4112, b+400, b+384)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hl
	goto F
bv:
	if e&-129 != 67 {
		goto C
	}
	if am&255 != 1 {
		goto C
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hd
	Fn9060(m, b+4112, b+432, b+416)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hf
	goto F
ai:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto bE
	}
	aY = 0
bF:
	y = aY
	goto bw
bE:
	aY = -1
	goto bF
aj:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g7
	Fn9878(m, b+4112, b+368, b+352)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g9
	goto F
bx:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto E
H:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bG
	goto I
G:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hJ
	Fn9878(m, b+4112, b+288, b+272)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hL
	goto J
bz:
	if a0&-129 != 67 {
		goto G
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if hz != 1 {
		goto G
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hD
	Fn9060(m, b+4112, b+320, b+304)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hF
	goto J
ak:
	if base.F64_gt(U, float64(0)) != 0 {
		goto bG
	}
	a1 = 0
bH:
	z = a1
	goto bA
bG:
	a1 = -1
	goto bH
al:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hw
	Fn9878(m, b+4112, b+256, b+240)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hy
	goto J
bB:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto I
aQ:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = o
	a5 = 4
	Fn9120(m, b+4112, a5)
	a = m.M
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ie
	iX = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	i = c + base.I32_trunc_sat_f64_u(iX)
	iY = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = iY
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ig)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = p
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = q
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = o
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if a6 != 0 {
		goto bI
	}
	dC = Fn10115(m, 439944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(dC)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ij
	Fn9394(m, b+4112, b+96, 2259600, b+80)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
bJ:
	X = Fn10049(m, b8, 72)
	a = m.M
	Y = c + X
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = X + 16
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = a7
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = il
	Fn10109(m, X, a7, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(X)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bP
	im = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = io
	Fn9301(m, b+4112, b+48, b+32)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iq
	goto aT
aR:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(a4)
	goto aS
bI:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(a6)
	goto bJ
}
