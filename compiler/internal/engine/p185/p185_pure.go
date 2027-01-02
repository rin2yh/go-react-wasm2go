package p185

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p184"
	"unsafe"
)

func Fn1226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, b, ar, as, v, d, h, at, i, n, au, w, x, y, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, z, aG, A, aH, aI, aJ, aK int32
	var aL, aM, j, aN, k, o, aO, B, C, D, aP, aQ, aR, aS, E, aT int32
	var F, f, aU, G, aV, aW, H, p, I, g, aX, J, aY, aZ, a0, a1 int32
	var a2 int32
	var c, a3, a4, a5, a6, K, L, N, a7, a8, a9, ba, bb, bc, bd, be int64
	var e, O, bf, bg, P, Q, bh, bi, R, bj, bk, bl, bm, S, bn, bo int64
	var T, bp, bq, U, V, W, X, Y, Z, br, bs, aa, ab, bt, bu, bv int64
	var bw, q, bx, by, bz, ac, ad, bA, bB, bC, bD, ae, af, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, r, s, bO, bP, bQ, bR, bS, bT, t int64
	var bU, bV, bW, ag, ah, ai, aj, bX, l, bY, bZ, b0, b1, b2, b3, b4 int64
	var ak, b5, b6, b7, b8, al, b9, ca, cb, cc, cd, ce, cf, cg, ch, am int64
	var ci, cj, ck, u, cl, an, ao, cm, cn, co, cp, cq, cr, cs, ap, ct float64
	_ = ay
	aq = m.G0
	b = aq - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ar-(b+848)) < 131073 {
		goto e
	}
	Fn8678(m, b+848)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	v = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = *(*float64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 7 {
		goto m
	}
	h = v
n:
	if h == 0 {
		i = v
		goto o
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = at
o:
	if i == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[2])))
	if int32(uint32(n)>>16) != i {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	w = d + au
	x = n & 65535
	y = x << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a4
	cj = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cj
p:
	K = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if N == 0 {
		goto g
	}
	if N != 7 {
		goto q
	}
	ck = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ck) == 0 {
		goto g
	}
q:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a8
	Fn10157(m, b+816, b+560, 594632, 6169344)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	Fn10157(m, b+768, b+544, 3152, 6169416)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = be
	u = *(*float64)(unsafe.Add(a, uint32(b)+800))
	e = *(*int64)(unsafe.Add(a, uint32(b)+808))
	ay = base.B2i32(e == 0)
	if e == 0 {
		goto r
	}
	if e != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto h
	}
r:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
s:
	R = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if R == 0 {
		goto b
	}
	if R != 7 {
		goto t
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(cl) == 0 {
		goto b
	}
t:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bm
	Fn9886(m, b+640, b+496, b+480)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(S+-1) {
		goto u
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto b
	}
c:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	m.G0 = b + 2896
	return
a:
	return
m:
	h = base.I32_trunc_sat_f64_u(ci)
	goto n
f:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a6
	Fn9162(m, b+656, b+576, 624552, 6169272)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto p
i:
	Fn10017(m, 42, 97192)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96968)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bg
	Fn10157(m, b+656, b+528, 183536, 6169488)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	Fn10157(m, b+752, b+512, 111736, 6169560)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bi
	goto s
b:
	if e == 0 {
		goto v
	}
	if e != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto j
	}
v:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = T
w:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if Y == 0 {
		goto x
	}
	if Y != 7 {
		goto k
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(cm) != 0 {
		goto k
	}
x:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Z
y:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bu
	z = 0
	aG = Fn10129(m, b+400, 469880, 5)
	a = m.M
	A = base.I32_trunc_sat_f64_u(u)
	if base.B2i32(base.I32_wrap_i64(e) != 7)|base.B2i32(A != z) != 1 {
		goto d
	}
	if aG == 0 {
		goto d
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	Fn10157(m, b+656, b+384, 694592, 6169848)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bx
	if q == 0 {
		goto d
	}
	if q != 7 {
		goto z
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(cn) == 0 {
		goto d
	}
z:
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bz
	Fn10157(m, b+656, b+368, 694592, 6169920)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	Fn10157(m, b+656, b+352, 899360, 6169992)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	Fn10157(m, b+656, b+336, 183536, 6170064)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	Fn10157(m, b+736, b+320, 593888, 6170136)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bH
	Fn9887(m, b+656, b+304, b+288)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
d:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bJ
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bK == 7 {
		goto A
	}
	j = 0
B:
	if j == 0 {
		k = z
		goto C
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aN
C:
	if k == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[3])))
	if int32(uint32(o)>>16) != k {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	B = d + aO
	C = o & 65535
	D = C << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bL
	cp = *(*float64)(unsafe.Add(a, uint32(B+D+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cp
D:
	r = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bO
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bT
	Fn9876(m, b+656, b+256, b+240, b+224, b+208)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	if e != 7 {
		goto E
	}
	if A == 0 {
		goto c
	}
E:
	t = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = t
	bU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bU
	if t == 0 {
		goto i
	}
	if t != 7 {
		goto F
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(cq) == 0 {
		goto i
	}
F:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	Fn10157(m, b+656, b+192, 183536, 6170280)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	Fn10157(m, b+656, b+176, 111736, 6170352)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ai
	E = d + l1
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(E)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bX
	cr = *(*float64)(unsafe.Add(a, uint32(E)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cr
	Fn9120(m, b+704, 2)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	bY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b3
	Fn9876(m, b+656, b+160, b+144, b+128, b+112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+656))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	F = 2
	Fn9120(m, b+688, F)
	a = m.M
	ap = *(*float64)(unsafe.Add(a, uint32(b)+688))
	f = d + base.I32_trunc_sat_f64_u(ap)
	aU = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(b4)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cs
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693644371076055040
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if G != 0 {
		goto G
	}
	aV = Fn10115(m, 899464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aV)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	Fn9394(m, b+656, b+96, 2617296, b+80)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
H:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	H = 0
	p = 2
	I = Fn10106(m, H, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+I))) = H
	Fn9120(m, b+672, p)
	a = m.M
	ct = *(*float64)(unsafe.Add(a, uint32(b)+672))
	g = d + base.I32_trunc_sat_f64_u(ct)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(b8)
	aX = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aX)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = ap
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(p)
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if J != 0 {
		goto I
	}
	aY = Fn10115(m, 899496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aY)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cb
	Fn9394(m, b+656, b+64, 2617368, b+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
J:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	Fn9901(m, b+656, b+32, b+16, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
u:
	if S == 0 {
		goto b
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	aC = Fn10003(m, b+464)
	a = m.M
	if aC != 0 {
		goto c
	}
	goto b
j:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bq
	Fn10157(m, b+656, b+448, 183536, 6169632)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	Fn10157(m, b+656, b+432, 368, 6169704)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	goto w
k:
	br = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bs
	Fn10157(m, b+656, b+416, 139696, 6169776)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aa
	goto y
A:
	j = base.I32_trunc_sat_f64_u(co)
	goto B
l:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	Fn9162(m, b+656, b+272, 899336, 6170208)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto D
G:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(G)
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(J)
	goto J
}
func Fn1590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aG, b, aH, aI, aJ, aK, c, aL, p, q, aM, d, C, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var e, D, bf, bg, E, r, F, bh, bi, bj, bk, bl, bm, G, bn, bo int64
	var bp, bq, br, H, bs, bt, bu, bv, bw, bx, by, bz, I, J, bA, bB int64
	var s, bC, bD, bE, bF, bG, bH, bI, bJ, K, L, f, N, bK, bL, t int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, O, P, g, Q, R, S int64
	var u, bW, bX, bY, bZ, b0, b1, b2, b3, T, U, h, V, W, X, v int64
	var b4, b5, b6, b7, b8, b9, ca, cb, Y, Z, i, aa, ab, ac, w, cc int64
	var cd, ce, cf, cg, ch, ci, cj, ad, ae, j, af, ag, ah, x, ck, cl int64
	var cm, cn, co, cp, cq, cr, ai, aj, k, ak, al, am, y, cs, ct, cu int64
	var cv, cw, cx, an, l, ao, ap, cy, cz, cA, cB, cC, cD, aq, ar, n int64
	var as, at, au, z, cE, cF, cG, cH, cI, cJ, cK, cL, av, aw, o, ax int64
	var ay, az, A, cM, cN, cO, cP, cQ, cR, aA, B, aB, cS, cT, cU, cV int64
	var cW, cX, cY, cZ int64
	var aC, aD, c0, c1, c2, c3, c4, c5, aE, aF, c6, c7, c8, c9, da, db float64
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp float64
	aG = m.G0
	b = aG - 4288
	m.G0 = b
	if 33030144 <= uint32(b+2240) {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aH-(b+2240)) < 131073 {
		goto c
	}
	Fn8678(m, b+2240)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(D+-1) {
		goto h
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 901856)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aK + l1
	c0 = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = c0
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = E
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = r
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = F
	c1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = r
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = F
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bk
	Fn9876(m, b+2192, b+1448, b+1432, b+1416, b+1400)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	c3 = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	c4 = *(*float64)(unsafe.Add(a, uint32(c)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = c2
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = G
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bn
	p = b + 2080
	q = b + 1384
	aM = m.G0
	d = aM - 48
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if C == 6 {
		goto i
	}
	if C != 33 {
		goto j
	}
	bo = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bp
	Fn8721(m, d+32, d+16)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = br
	Fn8779(m, p, d)
	a = m.M
f:
	m.G0 = d + 48
	H = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(H+-1) {
		goto k
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto b
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if D == 0 {
		goto e
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bg
	aJ = Fn10003(m, b+1464)
	a = m.M
	if aJ == 0 {
		goto e
	}
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = *(*float64)(unsafe.Add(a, uint32(q)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+base.I32_trunc_sat_f64_u(c5))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(int32(uint32(aP)>>4) & 1)
	goto f
j:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto f
b:
	Fn9120(m, b+2144, 4)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bv
	Fn10157(m, b+2128, b+1352, 376, 6184536)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bz
	Fn9306(m, b+2064, b+1336, b+1320)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = -2251799813685248
	I = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = J
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = J
	Fn9895(m, b+2112, b+1304, b+1288, b+1272, 0, b+2056)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = s
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bE
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bJ
	Fn9933(m, b+2064, b+1256, b+1240, b+1224, b+1208, b+1192)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	K = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = K
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = L
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = f
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bK
	c6 = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = c6
	c7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	Fn9121(m, b+2176, b+1176, b+1160, b+1144)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = t
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bO
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bT
	Fn9933(m, b+2064, b+1128, b+1112, b+1096, b+1080, b+1064)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bU
	c8 = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = c8
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bV
	c9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = c9
	O = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = O
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = P
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = g
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	Fn9121(m, b+2064, b+1048, b+1032, b+1016)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = S
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = u
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = S
	Fn9933(m, b+2064, b+1000, b+984, b+968, b+952, b+936)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = b2
	da = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = da
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = b3
	db = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = db
	T = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = T
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = U
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = h
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	Fn9121(m, b+2064, b+920, b+904, b+888)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = X
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = X
	Fn9933(m, b+2064, b+872, b+856, b+840, b+824, b+808)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ca
	dc = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = dc
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cb
	dd = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = dd
	Y = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Y
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = Z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = i
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
	Fn9121(m, b+2064, b+792, b+776, b+760)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ac
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	Fn9933(m, b+2064, b+744, b+728, b+712, b+696, b+680)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ci
	de = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = de
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cj
	df = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = df
	ad = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ad
	ae = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ae
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = j
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	Fn8869(m, b+2064, b+664, b+648, b+632)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ah
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	Fn9933(m, b+2064, b+616, b+600, b+584, b+568, b+552)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cq
	dg = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = dg
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cr
	dh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = dh
	ai = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ai
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aj
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = k
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	Fn9121(m, b+2064, b+536, b+520, b+504)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = am
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am
	Fn9933(m, b+2064, b+488, b+472, b+456, b+440, b+424)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	di = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = di
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = an
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = l
	ao = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = l
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ap
	dj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	Fn9933(m, b+2064, b+408, b+392, b+376, b+360, b+344)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cC
	dk = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = dk
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cD
	dl = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = dl
	aq = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aq
	ar = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ar
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = n
	as = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	Fn9121(m, b+2064, b+328, b+312, b+296)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = au
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	Fn9933(m, b+2064, b+280, b+264, b+248, b+232, b+216)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cK
	dm = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = dm
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cL
	dn = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = dn
	av = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = av
	aw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aw
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = o
	ax = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	Fn9121(m, b+2064, b+200, b+184, b+168)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = az
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	Fn9933(m, b+2064, b+152, b+136, b+120, b+104, b+88)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	do = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = do
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aA
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = B
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aB
	dp = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cX
	Fn9933(m, b+2064, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cZ
	m.G0 = b + 4288
	return
k:
	if H == 0 {
		goto g
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bt
	aQ = Fn10003(m, b+1368)
	a = m.M
	if aQ == 0 {
		goto g
	}
	goto b
	goto b
}
func Fn2368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, aW, aX, aY, n, f, aZ, g, c, G, a0, H, r, a1, I int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, J, K, be, x int32
	var L, N, bf, O, P, bg, bh, bi, bj, bk, Q, e, R, bl, bm, bn int32
	var bo, bp, S, s, T, U, y, o, z, V, bq, br, W, bs, X, i int32
	var bt, bu, bv, Y, bw, bx, by, bz, bA, bB, bC, bD, bE, A, bF, bG int32
	var bH, Z, aa, B, bI, bJ, p, ab, ac, bK, bL, bM, ad, ae, af, ag int32
	var ah, bN, ai, aj, bO, ak, al, bP, bQ, bR, bS int32
	var d, am, bT, bU, bV, an, ao, bW, bX, bY, bZ, ap, b0, t, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, aq, b9, ca, cb, cc, cd, ar, ce, cf, cg int64
	var as, ch, ci, cj, at, u, ck, au, av, v, cl, aw, w, cm, ax, ay int64
	var cn, co, C, cp, cq, cr, D, cs, ct, cu, az, cv, cw, aA, cx, cy int64
	var cz, cA, aB, aC, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, j int64
	var cM, E, aD, cN, cO, q, k, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, aE, aF, c7, aG, c8, c9, da int64
	var db, dc, dd, de, aH, aI, df, dg, aJ, dh, di, dj, dk, aK, aL, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, aM, aN, dy, dz int64
	var dA, dB, aO int64
	var dC, dD, dE, aP, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, aQ float64
	var dQ, h, aR, aS, dR, dS, dT, l, dU, dV, aT, F, aU float64
	_ = aY
	aV = m.G0
	b = aV - 3248
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aW-(b+1200)) < 131073 {
		goto h
	}
	Fn8678(m, b+1200)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
h:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	aY = 0
	n = *(*int32)(unsafe.Add(a, _consts[29]))
	f = Fn10114(m, l1, 8)
	a = m.M
	aZ = Fn10113(m, n+3346, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + g
	G = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(aZ)
	Fn10056(m, f)
	a = m.M
	a0 = Fn10113(m, n+3344, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(a0)
	Fn10056(m, f)
	a = m.M
	H = 2
	Fn9120(m, b+1168, H)
	a = m.M
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	r = g + base.I32_trunc_sat_f64_u(dC)
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4607182418800017408
	a1 = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(a1)
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	if I != 0 {
		goto n
	}
	a2 = Fn10115(m, 449696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(a2)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = am
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bV
	Fn9394(m, b+1184, b+800, 2265360, b+784)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
o:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = an
	ao = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ao
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bZ
	Fn9304(m, b+1184, b+768, b+752, b+736)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ap
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b0
	if base.I32_wrap_i64(ap) == 0 {
		goto p
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = t
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = t
	Fn9166(m, b+960, b+720, 442360, b+704, 3982920, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b4
	a6 = Fn10113(m, n+3345, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 == 0 {
		goto q
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b8
	Fn9166(m, b+1184, b+688, 449720, b+672, 3982992, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn10113(m, n+3338, f)
	a = m.M
	aq = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(a9)
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aq
	Fn9166(m, b+960, b+656, 442616, b+640, 3983280, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cd
	bb = Fn10113(m, n+3347, f)
	a = m.M
	ar = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(bb)
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ar
	Fn9166(m, b+960, b+624, 449744, b+608, 3983424, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	as = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = as
	dD = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dD
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	Fn9166(m, b+960, b+592, 449760, b+576, 3985584, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(J)
	K = g + J
	at = int64(*(*uint8)(unsafe.Add(a, uint32(K)+2272)))
	dE = *(*float64)(unsafe.Add(a, uint32(K)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dE
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ck
	Fn9881(m, b+1104, b+560, b+544)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aP
	au = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(au)
	x = base.I32_wrap_i64(au)
	if uint32(x) < 3 {
		goto r
	}
	Fn10056(m, f)
	a = m.M
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(L)
	N = g + L
	av = int64(*(*uint8)(unsafe.Add(a, uint32(N)+576)))
	dF = *(*float64)(unsafe.Add(a, uint32(N)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dF
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cl
	Fn9881(m, b+1088, b+528, b+512)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(O)
	P = g + O
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(P)+2288)))
	dG = *(*float64)(unsafe.Add(a, uint32(P)+2280))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dG
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cm
	Fn9881(m, b+1072, b+496, b+480)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = dH
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto s
	}
	Fn10056(m, f)
	a = m.M
s:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if ay == 0 {
		goto i
	}
	if ay != 7 {
		goto t
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(dI) == 0 {
		goto i
	}
t:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = co
	Fn10157(m, b+960, b+464, 128408, 3985656)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = C
	cp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cp
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = dJ
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto u
	}
	Fn10056(m, f)
	a = m.M
u:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cr
	Fn10157(m, b+960, b+448, 101728, 3985728)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = D
	cs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cs
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = dK
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto v
	}
	Fn10056(m, f)
	a = m.M
v:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cu
	Fn10157(m, b+960, b+432, 103784, 3985800)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+960))
	az = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = dL
	if uint32(base.I32_wrap_i64(az)) < 3 {
		goto w
	}
	Fn10056(m, f)
	a = m.M
w:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cw
	Fn10157(m, b+1056, b+416, 110024, 3985872)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = dM
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto x
	}
	Fn10056(m, f)
	a = m.M
x:
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cy
	Q = 12
	Fn9120(m, b+960, Q)
	a = m.M
	cz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cA
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	e = g + base.I32_trunc_sat_f64_u(dN)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 72340172838076673
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = 4634204016564240384
	aB = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = aB
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = aB
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = 4647714815446351872
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	if R != 0 {
		goto y
	}
	bl = Fn10115(m, 449832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(bl)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cD
	Fn9394(m, b+960, b+400, 2265432, b+384)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
z:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if bn == 0 {
		goto A
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cH
	Fn9166(m, b+960, b+368, 442360, b+352, 3985944, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cJ
	Fn9551(m, b+960, b+336)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cL
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	S = base.I32_trunc_sat_f64_u(dO)
	s = g + S
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if T < 1 {
		goto B
	}
	U = base.I32_trunc_sat_f64_u(aP)
	y = g + U
	o = 0
	z = g
	V = T
C:
	if uint32(V) <= uint32(o) {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(bq) <= uint32(o) {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = *(*int64)(unsafe.Add(a, uint32(z+br)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto D
	}
	q = 1
	h = base.F64_reinterpret_i64(j)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = h
	if x != 72 {
		goto E
	}
	if q != 1 {
		goto d
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto k
	}
	i = base.I32_trunc_sat_f64_u(h)
F:
	if 2147483646 < uint32(i) {
		goto l
	}
	if base.F64_ne(h, base.F64_convert_i32_u(i)) != 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bt) <= uint32(i) {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bu) <= uint32(i) {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+bv+i<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = k
f:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aF
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c7
	if base.I32_wrap_i64(aF) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(U)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c8
	Fn9424(m, b+1024, b+208, i)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
H:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = da
g:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = de
	Fn10157(m, b+960, b+192, 449600, 3986016)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	df = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dg
	Fn9886(m, b+832, b+176, b+160)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(aJ+-1) {
		goto I
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto m
	}
b:
	ak = o + 1
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak < al {
		o = ak
		z = z + 8
		V = al
		goto C
	}
B:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	m.G0 = b + 3248
	return
a:
	return
n:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(I)
	goto o
p:
	Fn10017(m, 42, 96824)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96968)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(R)
	goto z
A:
	Fn10017(m, 42, 96824)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(S)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	cN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cN
	Fn9424(m, b+960, b+320, o)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+960))
	q = cO
	h = dQ
	goto j
D:
	if j&4398046511104 == 0 {
		goto J
	}
	W = b + 960
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+960))
	E = cM
	aQ = dP
K:
	if base.I32_wrap_i64(E) != 0 {
		q = E
		h = aQ
		goto j
	}
	goto c
J:
	E = int64(uint64(j)>>43) & 255
	aQ = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto K
e:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aE
	goto f
d:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c4
	Fn9878(m, b+960, b+272, b+256)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c6
	goto g
E:
	if x&-129 != 67 {
		goto d
	}
	if q != 1 {
		goto d
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cY
	Fn9060(m, b+960, b+304, b+288)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c0
	goto g
k:
	if base.F64_gt(h, float64(0)) != 0 {
		goto L
	}
	X = 0
M:
	i = X
	goto F
L:
	X = -1
	goto M
l:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cS
	Fn9878(m, b+960, b+240, b+224)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cU
	goto g
G:
	if k&4398046511104 != 0 {
		Y = b + 960
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
m:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dk
	Fn10157(m, b+960, b+128, 449600, 3986088)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	Fn9900(m, b+1008, b+112, b+96)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if A == 72 {
		goto N
	}
	if A == 81 {
		goto O
	}
	if A != 0 {
		goto P
	}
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
	if aJ == 0 {
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	bC = Fn10003(m, b+144)
	a = m.M
	if bC == 0 {
		goto b
	}
	goto m
P:
	aM = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aM
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aN
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dB
	Fn9292(m, b+960, b+32, b+16, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
O:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if dp != 1 {
		goto Q
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	l = dS
R:
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	Z = g + base.I32_trunc_sat_f64_u(dU)
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != -1 {
		ah = aa
		goto S
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	B = b + 64
	bI = 0
	bJ = m.G0
	p = bJ - 16
	m.G0 = p
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	dV = *(*float64)(unsafe.Add(a, uint32(B)))
	ac = ab + base.I32_trunc_sat_f64_u(dV)
	bK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(bK-bL+ab)))
	if bM&2147483647 == 2147483646 {
		ag = bI
		goto T
	}
	dw = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dx
	ad = Fn9061(m, p)
	a = m.M
	ae = 0
	if ae < ad {
		goto U
	}
	af = ae
V:
	ag = af
T:
	m.G0 = p + 16
	ah = ag
S:
	if uint32(ah) < 3 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
X:
	*(*uint8)(unsafe.Add(a, uint32(g+bN+6))) = uint8(aj)
	goto b
N:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	Fn10112(m, base.I32_trunc_sat_f64_u(dR), 2, b+48)
	a = m.M
	goto b
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if bG != 1 {
		goto Y
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dr
Z:
	dT = *(*float64)(unsafe.Add(a, uint32(b)+960))
	l = dT
	goto R
Y:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	Fn9062(m, b+960, b+80)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto Z
U:
	af = ad
	goto V
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ai = 0
		goto aa
	}
	aT = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aT)), l)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ab
	}
	aU = F
ac:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
aa:
	aj = ai
	goto X
ab:
	aU = base.F64_add(F, aT)
	goto ac
}
func Fn2562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aA, b, aB, aC, aD, aE, x, i, aF, y, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, f, c, aP, aQ, aR, aS, aT, aU, aV, z, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, A int32
	var j, be, k, q, bf, B, C, D, bg, bh, bi, bj, bk, bl, bm int32
	var d, E, bn, bo, bp, bq, br, F, bs, bt, bu, bv, bw, G, bx, by int64
	var bz, bA, bB, bC, r, bD, bE, bF, bG, bH, H, bI, bJ, bK, I, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, s, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, t, b8, b9, ca, cb, cc, u, cd, ce int64
	var cf, J, cg, v, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, l, K int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, w, cB, cC, cD, cE, cF int64
	var L, cG, cH, cI, cJ, cK, cL, n, N, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, cY, O, P, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, o, Q, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int64
	var p, R, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, S, T int64
	var dx, dy, dz, dA, U, g, V, W, X, Y, dB, dC, Z, h, aa, ab int64
	var ac, ad, dD, dE int64
	var ae, af, dF, dG, ag, ah, ai, aj, dH, e, dI, ak, al, dJ, am, an float64
	var dK, dL, ao, dM, ap, dN, aq, ar, as, at, dO, au, av, dP, dQ, aw float64
	var ax, dR, ay, az, dS, dT float64
	aA = m.G0
	b = aA - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aB-(b+1216)) < 131073 {
		goto k
	}
	Fn8678(m, b+1216)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
k:
	d = 0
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
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(E+-1) {
		goto z
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto l
	}
m:
	Fn10017(m, 42, 488720)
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
l:
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aE != 1 {
		goto A
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bq
	Fn9120(m, b+1184, 2)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	i = x + base.I32_trunc_sat_f64_u(dF)
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = dG
	br = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(br)
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aF)
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
	if y != 0 {
		goto B
	}
	aG = Fn10115(m, 488432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aG)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = F
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bu
	Fn9394(m, b+3264, b+928, 2298696, b+912)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
C:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bw
A:
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(G+-1) {
		goto D
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l4)))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto c
	}
n:
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bC
	Fn10157(m, b+3264, b+880, 56576, 4365168)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = r
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bD
	if 1 < uint64(r+-1) {
		goto E
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto o
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bR
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bU
	Fn10157(m, b+1152, b+704, 56576, 4365384)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = s
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bV
	if 1 < uint64(s+-1) {
		goto F
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto d
	}
p:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b3
	Fn9873(m, b+3264, b+672, b+656, b+640)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aS != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	dJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	aT = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(dJ))))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(aT)
H:
	t = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = t
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b8
	if 1 < uint64(t+-1) {
		goto I
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = e
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	z = c + 24
	u = cc
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	dK = *(*float64)(unsafe.Add(a, uint32(z)))
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = e
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	dL = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dL
	J = u & 4294967295
	if J != 6 {
		goto K
	}
	ao = float64(0)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 2
	if J == 6 {
		v = u
		ap = dK
		goto M
	}
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	dM = *(*float64)(unsafe.Add(a, uint32(c)+24))
	v = cg
	ap = dM
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ap
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	Fn9873(m, b+3264, b+592, b+576, b+560)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = e
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cn
	co = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	dN = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cq
	Fn10157(m, b+3264, b+544, 488496, 4365456)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = l
	if 1 < uint64(l+-1) {
		goto N
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto e
	}
s:
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cy
	Fn9873(m, b+3264, b+512, b+496, b+480)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cA
	Fn10157(m, b+3264, b+464, 488352, 4365528)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = w
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cB
	if 1 < uint64(w+-1) {
		goto O
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto t
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = e
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cI
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	dO = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cL
	Fn10157(m, b+3264, b+336, 488352, 4365672)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = n
	N = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = n
	if 1 < uint64(n+-1) {
		goto P
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto g
	}
u:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	Fn9873(m, b+3264, b+304, b+288, b+272)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = e
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cV
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	dP = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cY
	Fn10157(m, b+3264, b+256, 426912, 4365744)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = P
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	Fn9873(m, b+3264, b+240, b+224, b+208)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = e
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c4
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	dQ = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c7
	Fn10157(m, b+3264, b+192, 488368, 4365816)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = o
	if 1 < uint64(o+-1) {
		goto Q
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		goto h
	}
v:
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = df
	Fn9873(m, b+3264, b+160, b+144, b+128)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = e
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dh
	di = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	dR = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dk
	Fn10157(m, b+3264, b+112, 488408, 4365888)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = p
	if 1 < uint64(p+-1) {
		goto R
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) != 1 {
		goto i
	}
w:
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ds
	Fn9873(m, b+3264, b+80, b+64, b+48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	A = 0
	dS = *(*float64)(unsafe.Add(a, uint32(l3)))
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dt == 7 {
		goto S
	}
	j = A
T:
	if j == 0 {
		k = A
		goto U
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(f+j)+6)))
	k = be
U:
	if k == 0 {
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+k<<2&28)+uint32(_consts[33])))
	if int32(uint32(q)>>16) != k {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f+j)+12))
	B = f + bf
	C = q & 65535
	D = C << 3
	du = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = du
	dT = *(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = dT
y:
	S = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dy
	Fn9881(m, b+3264, b+16, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dA
	m.G0 = b + 3280
	return
z:
	if E == 0 {
		goto m
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bo
	aD = Fn10003(m, b+944)
	a = m.M
	if aD == 0 {
		goto m
	}
	goto l
B:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(y)
	goto C
c:
	Fn9120(m, b+1200, 2)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bA
	goto n
D:
	if G == 0 {
		goto c
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = by
	aI = Fn10003(m, b+896)
	a = m.M
	if aI != 0 {
		goto n
	}
	goto c
j:
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aa
	ab = 4692135222647455744
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	ad = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	Fn9125(m, b+1104, b+784, b+768, b+752, b+736)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dE
	Fn10015(m, b+720)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bH
	Fn10157(m, b+3264, b+848, 56576, 4365240)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = H
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bI
	if base.I32_wrap_i64(H) != 1 {
		goto j
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bK
	Fn10157(m, b+1168, b+832, 56576, 4365312)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = 0
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = I
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if bL != I {
		goto V
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.F64_lt(dH, float64(0)) == 0 {
		goto b
	}
	goto j
E:
	if r == 0 {
		goto b
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bF
	aK = Fn10003(m, b+864)
	a = m.M
	if aK == 0 {
		goto b
	}
	goto o
V:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bP
	aN = Fn10149(m, b+816, b+800)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == -1 {
		goto j
	}
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 9218868437227405312
	goto p
F:
	if s == 0 {
		goto d
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bX
	aQ = Fn10003(m, b+688)
	a = m.M
	if aQ != 0 {
		goto p
	}
	goto d
G:
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b5
	Fn9872(m, b+3264, b+624)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b7
	goto H
q:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	z = b + 1184
	u = cb
	goto J
I:
	if t == 0 {
		goto r
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ca
	aV = Fn10003(m, b+608)
	a = m.M
	if aV == 0 {
		goto r
	}
	goto q
K:
	ao = float64(1)
	goto L
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 0
	goto s
N:
	if l == 0 {
		goto e
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cs
	aY = Fn10003(m, b+528)
	a = m.M
	if aY != 0 {
		goto s
	}
	goto e
W:
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = U
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = V
	W = 4692136184720130048
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g
	Y = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	Fn9125(m, b+1024, b+416, b+400, b+384, b+368)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dC
	Fn10015(m, b+352)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cF
	Fn10157(m, b+3264, b+432, 488352, 4365600)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = L
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cG
	if base.I32_wrap_i64(L) != 1 {
		goto W
	}
	goto f
O:
	if w == 0 {
		goto f
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cD
	a1 = Fn10003(m, b+448)
	a = m.M
	if a1 == 0 {
		goto f
	}
	goto t
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 0
	goto u
P:
	if n == 0 {
		goto g
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cN
	a4 = Fn10003(m, b+320)
	a = m.M
	if a4 != 0 {
		goto u
	}
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 0
	goto v
Q:
	if o == 0 {
		goto h
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c9
	a9 = Fn10003(m, b+176)
	a = m.M
	if a9 != 0 {
		goto v
	}
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 0
	goto w
R:
	if p == 0 {
		goto i
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	bc = Fn10003(m, b+96)
	a = m.M
	if bc != 0 {
		goto w
	}
	goto i
S:
	j = base.I32_trunc_sat_f64_u(dS)
	goto T
x:
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	Fn9162(m, b+3264, b+32, 313664, 4365960)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto y
	goto y
}
func Fn4035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bs, b, bt, bu, bv, ae, bw, bx, af, by, d, ag, f, bz, g, C int32
	var bA, ah, ai, aj, bB, bC, ak, h, bD, i, D, bE, al, am, an, bF int32
	var bG, c, ao, j, bH, k, E, bI, ap, aq, ar, bJ, bK, as, l, bL int32
	var n, F, bM, at, au, av, bN, bO, aw, o, bP, p, G, bQ, ax, ay int32
	var az, bR, bS, bT, aA, q, bU, r, H, bV, aB, aC, aD, bW, bX, aE int32
	var s, bY, t, I, bZ, aF, aG, aH, b0, b1, b2, b3, aI, u, b4, v int32
	var J, b5, aJ, aK, aL, b6, b7, b8, b9, aM, w, ca, x, K, cb, aN int32
	var aO, aP, cc, cd, aQ, y, ce, z, L, cf, aR, aS, aT, cg, ch, aU int32
	var A, ci, B, N, cj, aV, aW, aX, ck, cl, cm, cn int32
	var e, co, cp, aY, cq, cr, cs, ct, cu, cv, cw, cx, O, P, aZ, a0 int64
	var cy, cz, cA, cB, cC, cD, a1, a2, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var Q, R, a3, a4, cM, cN, cO, cP, cQ, cR, cS, cT, S, T, a5, a6 int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, a7, a8, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd, de, df, U, V, a9, ba, dg, dh, di, dj int64
	var dk, dl, dm, dn, W, X, bb, bc, do, dp, dq, dr, Y, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, Z, aa, bd, be, dB, dC, dD, dE, ab, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, ac, ad, bf, bg, dO, dP, dQ, dR int64
	var dS, dT, bh, bi, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var bj, bk, d6, d7, d8, d9, ea, eb, bl int64
	var bm, bn, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep float64
	var bo, bp, eq, er, bq, br, es, et, eu, ev, ew, ex float64
	bs = m.G0
	b = bs - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bt-(b+992)) < 131073 {
		goto e
	}
	Fn8678(m, b+992)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cp
	Fn10157(m, b+976, b+784, 124360, 3944112)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(aY+-1) {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		d = ae
		goto f
	}
	c = ae
b:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cH
	ao = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l2)))
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cI == 7 {
		goto u
	}
	j = ao
v:
	if j == 0 {
		k = ao
		goto w
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bH
w:
	if k == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[34])))
	if int32(uint32(E)>>16) != k {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ap = c + bI
	aq = E & 65535
	ar = aq << 3
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cJ
	eh = *(*float64)(unsafe.Add(a, uint32(ap+ar+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = eh
x:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Q
	a3 = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a3
	Fn9870(m, b+912, b+624, b+608, b+592)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cP
	as = 0
	ei = *(*float64)(unsafe.Add(a, uint32(l2)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cQ == 7 {
		goto y
	}
	l = as
z:
	if l == 0 {
		n = as
		goto A
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bL
A:
	if n == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[35])))
	if int32(uint32(F)>>16) != n {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	at = c + bM
	au = F & 65535
	av = au << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cR
	ej = *(*float64)(unsafe.Add(a, uint32(at+av+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ej
B:
	S = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = S
	a5 = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a5
	Fn9870(m, b+912, b+560, b+544, b+528)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cX
	aw = 0
	ek = *(*float64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cY == 7 {
		goto C
	}
	o = aw
D:
	if o == 0 {
		p = aw
		goto E
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bP
E:
	if p == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[36])))
	if int32(uint32(G)>>16) != p {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ax = c + bQ
	ay = G & 65535
	az = ay << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cZ
	el = *(*float64)(unsafe.Add(a, uint32(ax+az+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = el
F:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a7
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c3
	Fn10157(m, b+928, b+496, 111736, 3944544)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c6
	Fn9870(m, b+912, b+480, b+464, b+448)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = db
	aA = 0
	em = *(*float64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dc == 7 {
		goto G
	}
	q = aA
H:
	if q == 0 {
		r = aA
		goto I
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bU
I:
	if r == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[37])))
	if int32(uint32(H)>>16) != r {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aB = c + bV
	aC = H & 65535
	aD = aC << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dd
	en = *(*float64)(unsafe.Add(a, uint32(aB+aD+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = en
J:
	U = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = U
	a9 = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a9
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	Fn9870(m, b+912, b+416, b+400, b+384)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dj
	aE = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l2)))
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dk == 7 {
		goto K
	}
	s = aE
L:
	if s == 0 {
		t = aE
		goto M
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bY
M:
	if t == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[38])))
	if int32(uint32(I)>>16) != t {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aF = c + bZ
	aG = I & 65535
	aH = aG << 3
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dl
	ep = *(*float64)(unsafe.Add(a, uint32(aF+aH+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ep
N:
	W = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = W
	bb = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bb
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = X
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	Fn9870(m, b+912, b+352, b+336, b+320)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dr
	Fn10157(m, b+912, b+304, 128088, 3944760)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Y
	ds = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ds
	if 1 < uint64(Y+-1) {
		goto O
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto l
	}
c:
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dE
	Fn10157(m, b+912, b+208, 139872, 3944904)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ab
	dF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dF
	if 1 < uint64(ab+-1) {
		goto P
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+976))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) != 1 {
		goto d
	}
m:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dX
	aU = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l2)))
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dY == 7 {
		goto Q
	}
	A = aU
R:
	if A == 0 {
		B = aU
		goto S
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = ci
S:
	if B == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[39])))
	if int32(uint32(N)>>16) != B {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aV = c + cj
	aW = N & 65535
	aX = aW << 3
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dZ
	ex = *(*float64)(unsafe.Add(a, uint32(aV+aX+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ex
T:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d5
	Fn10157(m, b+912, b+48, 3152, 3945192)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bk
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d8
	Fn9870(m, b+912, b+32, b+16, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cn == 0 {
		goto U
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eb
V:
	m.G0 = b + 3040
	return
a:
	return
f:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ct
	ag = 0
	ec = *(*float64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cu == 7 {
		goto W
	}
	f = ag
X:
	if f == 0 {
		g = ag
		goto Y
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = bz
Y:
	if g == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[40])))
	if int32(uint32(C)>>16) != g {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	ah = d + bA
	ai = C & 65535
	aj = ai << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cv
	ed = *(*float64)(unsafe.Add(a, uint32(ah+aj+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ed
Z:
	O = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = O
	aZ = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = P
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aZ
	Fn9870(m, b+912, b+736, b+720, b+704)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ak = 0
	ee = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cA == 7 {
		goto aa
	}
	h = ak
ab:
	if h == 0 {
		i = ak
		goto ac
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = bD
ac:
	if i == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[41])))
	if int32(uint32(D)>>16) != i {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	al = d + bE
	am = D & 65535
	an = am << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cB
	ef = *(*float64)(unsafe.Add(a, uint32(al+an+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ef
ad:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a1
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cF
	Fn9881(m, b+912, b+672, b+656)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c = d
	goto b
t:
	if aY == 0 {
		bw = *(*int32)(unsafe.Add(a, _consts[0]))
		c = bw
		goto b
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cr
	bx = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	by = Fn10003(m, b+768)
	a = m.M
	if by == bx {
		c = af
		goto b
	}
	d = af
	goto f
W:
	f = base.I32_trunc_sat_f64_u(ec)
	goto X
o:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cx
	Fn9162(m, b+912, b+752, 444072, 3944184)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto Z
aa:
	h = base.I32_trunc_sat_f64_u(ee)
	goto ab
p:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cD
	Fn9162(m, b+912, b+688, 444040, 3944256)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto ad
u:
	j = base.I32_trunc_sat_f64_u(eg)
	goto v
g:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cL
	Fn9162(m, b+912, b+640, 444056, 3944328)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto x
y:
	l = base.I32_trunc_sat_f64_u(ei)
	goto z
h:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cT
	Fn9162(m, b+912, b+576, 444056, 3944400)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto B
C:
	o = base.I32_trunc_sat_f64_u(ek)
	goto D
i:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c1
	Fn9162(m, b+912, b+512, 443768, 3944472)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto F
G:
	q = base.I32_trunc_sat_f64_u(em)
	goto H
j:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = df
	Fn9162(m, b+912, b+432, 444056, 3944616)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto J
K:
	s = base.I32_trunc_sat_f64_u(eo)
	goto L
k:
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dn
	Fn9162(m, b+912, b+368, 444056, 3944688)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto N
l:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dw
	aI = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l2)))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dx == 7 {
		goto ae
	}
	u = aI
af:
	if u == 0 {
		v = aI
		goto ag
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = b4
ag:
	if v == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[42])))
	if int32(uint32(J)>>16) != v {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aJ = c + b5
	aK = J & 65535
	aL = aK << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dy
	er = *(*float64)(unsafe.Add(a, uint32(aJ+aL+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = er
ah:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	bd = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bd
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	Fn9870(m, b+912, b+256, b+240, b+224)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
O:
	if Y == 0 {
		goto c
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = du
	b3 = Fn10003(m, b+288)
	a = m.M
	if b3 == 0 {
		goto c
	}
	goto l
ae:
	u = base.I32_trunc_sat_f64_u(eq)
	goto af
q:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dA
	Fn9162(m, b+912, b+272, 444056, 3944832)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ah
d:
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dJ
	aM = 0
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dK == 7 {
		goto ai
	}
	w = aM
aj:
	if w == 0 {
		x = aM
		goto ak
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = ca
ak:
	if x == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[43])))
	if int32(uint32(K)>>16) != x {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aN = c + cb
	aO = K & 65535
	aP = aO << 3
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dL
	et = *(*float64)(unsafe.Add(a, uint32(aN+aP+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = et
al:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ac
	bf = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bf
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	Fn9870(m, b+912, b+160, b+144, b+128)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aQ = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l2)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dQ == 7 {
		goto am
	}
	y = aQ
an:
	if y == 0 {
		z = aQ
		goto ao
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = ce
ao:
	if z == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[44])))
	if int32(uint32(L)>>16) != z {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aR = c + cf
	aS = L & 65535
	aT = aS << 3
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dR
	ev = *(*float64)(unsafe.Add(a, uint32(aR+aT+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ev
ap:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dV
	Fn9881(m, b+912, b+96, b+80)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto m
P:
	if ab == 0 {
		goto d
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dH
	b9 = Fn10003(m, b+192)
	a = m.M
	if b9 != 0 {
		goto m
	}
	goto d
ai:
	w = base.I32_trunc_sat_f64_u(es)
	goto aj
r:
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dN
	Fn9162(m, b+912, b+176, 444056, 3944976)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto al
am:
	y = base.I32_trunc_sat_f64_u(eu)
	goto an
s:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dT
	Fn9162(m, b+912, b+112, 444040, 3945048)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ap
Q:
	A = base.I32_trunc_sat_f64_u(ew)
	goto R
n:
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	Fn9162(m, b+912, b+64, 443768, 3945120)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto T
U:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto V
}
func Fn4249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, aq, ar, as, at, i, au, av, aw, v, ax, w, f int32
	var ay, x, az, aA, aB, aC, y, aD, z, g, aE, A, aF, aG, aH, l int32
	var n, B, aI, aJ, aK, r, C, aL, D, h, aM, E, aN, aO, aP, j int32
	var e, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, F, a8, a9, ba, bb, bc, bd, be, bf, G, d, bg, H int32
	var bh, bi, bj, bk, bl, bm, o, p, I, J, bn, bo, bp, bq int32
	var c, br, bs, bt, bu, bv, K, L, bw, bx, by, bz, N, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, O, bM, bN, bO, bP, bQ, P int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, Q, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, R, ca, cb, cc, S, cd, ce, T, U, cf, V, W int64
	var X, cg, ch, ci, Y, cj, ck, Z, aa, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, ab, cP, cQ, cR, cS, q, cT, cU, ac int64
	var cV, ad, cW, k, cX, s, ae, cY, cZ, c0, c1, c2, c3, c4, c5, af int64
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, ag, dj, dk int64
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, ah, ai, dJ float64
	var dK, aj, ak, al, am, dL, dM, dN, t, u, dO, dP, dQ float64
	an = m.G0
	b = an - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1440) {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+1440)) < 131073 {
		goto d
	}
	Fn8678(m, b+1440)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bs
	Fn10157(m, b+1152, b+1008, 3152, 5642520)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if bt&4294967167 == 67 {
		goto i
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bv
	Fn10157(m, b+1424, b+992, 710344, 5642592)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if as != 72 {
		goto j
	}
	at = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	au = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(dw))+12))
	if au == at {
		goto k
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	Fn10157(m, b+1152, b+864, 111680, 5642664)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bw
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = dx
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = by
	Fn10157(m, b+1152, b+848, 3152, 5642736)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	v = i + l1
	dz = *(*float64)(unsafe.Add(a, uint32(v)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = 4
	Fn9120(m, b+1312, w)
	a = m.M
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	f = i + base.I32_trunc_sat_f64_u(dA)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ax)
	ay = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(ay)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dz
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = dy
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4694487765214035968
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4694676056580292608
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	if x != 0 {
		goto l
	}
	az = Fn10115(m, 757960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(az)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bC
	Fn9394(m, b+1152, b+832, 2504112, b+816)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
m:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bI
	Fn9870(m, b+1392, b+800, b+784, b+768)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
	m.G0 = b + 3488
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	e = j + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	dH = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ca
	Fn10157(m, b+1408, b+656, 721928, 5642952)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cc
	Fn10157(m, b+1392, b+640, 137896, 5643024)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+1400))
	if aS == 0 {
		goto n
	}
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = S
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ce
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	Fn9166(m, b+1376, b+624, 304, b+608, 5643096, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	U = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	dI = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cf
	Fn10157(m, b+1152, b+592, 721928, 5643168)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	Fn10157(m, b+1152, b+576, 137896, 5643240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = X
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cg
	if base.I32_wrap_i64(X) != 9 {
		goto o
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ci
	Fn8778(m, b+1056, b+480)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(Y+-1) {
		goto p
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto f
	}
g:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cJ
	Fn10157(m, b+1360, b+368, 3152, 5643456)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cN
	Fn8800(m, b+1152, b+352, b+336)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
q:
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cO
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dK
r:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(ab+-1) {
		goto s
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto c
	}
	goto b
j:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bV
	Fn10157(m, b+1328, b+976, 111680, 6310752)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bX
	Fn10157(m, b+1312, b+960, 3152, 6310824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bZ
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	C = r + l1
	dE = *(*float64)(unsafe.Add(a, uint32(C)+8))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	D = 4
	Fn9120(m, b+1264, D)
	a = m.M
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	h = r + base.I32_trunc_sat_f64_u(dF)
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(aL)
	aM = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(aM)
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dG
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = dE
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4694487765214035968
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4694676056580292608
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	if E != 0 {
		goto t
	}
	aN = Fn10115(m, 909088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(aN)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Q
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b3
	Fn9394(m, b+1152, b+944, 5642880, b+928)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
u:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b9
	Fn9870(m, b+1408, b+912, b+896, b+880)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
k:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bK
	Fn10157(m, b+1376, b+752, 3152, 5642808)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	y = i + l1
	dB = *(*float64)(unsafe.Add(a, uint32(y)+8))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	z = 4
	Fn9120(m, b+1344, z)
	a = m.M
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	g = i + base.I32_trunc_sat_f64_u(dD)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aD)
	aE = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(aE)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = dB
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dC
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4694487765214035968
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4694676056580292608
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	if A != 0 {
		goto v
	}
	aF = Fn10115(m, 758008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aF)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = O
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bO
	Fn9394(m, b+1152, b+736, 2504184, b+720)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
w:
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	l = Fn10049(m, aH, 72)
	a = m.M
	n = i + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	B = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bQ
	Fn10109(m, l, B, b+704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(l)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bT
	Fn9301(m, b+1392, b+688, b+672)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(x)
	goto m
v:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(A)
	goto w
t:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(E)
	goto u
n:
	Fn10017(m, 42, 96824)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cv
	Fn10157(m, b+1312, b+560, 97168, 6310896)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cz
	Fn10157(m, b+1280, b+544, 3152, 6310968)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cF
	Fn9870(m, b+1152, b+528, b+512, b+496)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cH
	goto r
f:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	Fn10157(m, b+1152, b+448, 97168, 5643312)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cl
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = dJ
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cn
	Fn10157(m, b+1328, b+432, 3152, 5643384)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ct
	Fn9870(m, b+1152, b+416, b+400, b+384)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto q
p:
	if Y == 0 {
		goto g
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ck
	aW = Fn10003(m, b+464)
	a = m.M
	if aW == 0 {
		goto g
	}
	goto f
c:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cS
	Fn10157(m, b+1152, b+304, 710344, 5643528)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = q
	al = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = al
	if q == 0 {
		goto e
	}
	F = base.I32_trunc_sat_f64_u(al)
	if q != 7 {
		goto x
	}
	if F == 0 {
		goto e
	}
x:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cU
	Fn10157(m, b+1152, b+288, 3152, 5643600)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ac = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ac
	am = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = am
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	dM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ac
	dN = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dN
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cW
	Fn10157(m, b+1152, b+272, 444352, 5643672)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = k
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cX
	if k == 0 {
		goto y
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if k != 7 {
		s = k
		u = t
		goto h
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		s = k
		u = t
		goto h
	}
y:
	s = 195
	u = float64(726496)
h:
	dO = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dO
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cY
	Fn10157(m, b+1232, b+256, 721928, 5643744)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c0
	Fn10157(m, b+1216, b+240, 137896, 5643816)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if bd != 9 {
		goto z
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c2
	Fn8799(m, b+1152, b+208)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
A:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	G = 5
	Fn9120(m, b+1200, G)
	a = m.M
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	d = j + base.I32_trunc_sat_f64_u(dQ)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(a9)
	bg = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = dM
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = dL
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = u
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = dP
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	if H != 0 {
		goto B
	}
	bh = Fn10115(m, 758056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(bh)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c8
	Fn9394(m, b+1152, b+192, 2504256, b+176)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
C:
	if base.I32_wrap_i64(q) != 72 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+F)+12))
	if bj == 0 {
		goto E
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = da
	Fn10157(m, b+1184, b+96, 111680, 5643960)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	Fn9870(m, b+1152, b+80, b+64, b+48)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
s:
	if ab == 0 {
		goto c
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cQ
	a6 = Fn10003(m, b+320)
	a = m.M
	if a6 != 0 {
		goto b
	}
	goto c
z:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c4
	Fn10157(m, b+1152, b+224, 46288, 5643888)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(H)
	goto C
D:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dn
	Fn10157(m, b+1168, b+160, 111680, 6311040)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dt
	Fn9870(m, b+1152, b+144, b+128, b+112)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
E:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	o = Fn10049(m, bm, 72)
	a = m.M
	p = j + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	I = 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + I
	J = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = di
	Fn10109(m, o, J, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(o)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b))) = dl
	Fn9301(m, b+1152, b+I, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bP, b, bQ, bR, bS, T, U, V, W, bT, bU, bV, X, Y, Z, bW int32
	var bX, bY, bZ, b0, b1, b2, aa, ab, ac, b3, b4, ad, ae, af, ag, o int32
	var p, b5, q, y, b6, ah, ai, aj, b7, ak, b8, b9, ca, cb, al, am int32
	var an, cc, cd, ao, ap, aq, ar, ce, cf, cg, ch, ci, as, at, au, av int32
	var cj, aw, z, ck, cl, cm, d, cn, ax, r, s, co, t, A, cp, ay int32
	var az, aA, cq, aB, cr, cs, ct, cu, aC, aD, aE int32
	var c, u, aF, cv, cw, aG, aH, cx, cy, aI, aJ, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, aK, aL, cN, cO, aM, cP, cQ int64
	var cR, cS, aN, aO, cT, cU, cV, cW, cX, cY, n, v, aP, aQ, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, B, dc, dd, de, df int64
	var dg, aR, dh, di, aS, aT, dj, dk, dl, dm, dn, do, aU, aV, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, aW, aX, dB, dC, aY, dD int64
	var dE, dF, dG, aZ, a0, dH, dI, dJ, dK, dL, dM, dN, dO, a1, dP, dQ int64
	var C, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, D, d1, d2, d3, d4 int64
	var d5, a2, d6, d7, a3, a4, d8, d9, ea, eb, ec, ed int64
	var e, a5, E, a6, a7, a8, ee, f, a9, F, ba, bb, G, bc, bd, be float64
	var ef, g, bf, H, bg, bh, I, bi, eg, h, bj, J, bk, bl, bm, bn float64
	var w, bo, eh, ei, K, bp, ej, i, bq, L, br, bs, bt, bu, N, ek float64
	var j, bv, O, bw, bx, by, bz, bA, el, k, bB, P, bC, bD, x, bE float64
	var bF, bG, bH, bI, em, en, Q, bJ, eo, l, bK, R, bL, bM, bN, bO float64
	var S float64
	bP = m.G0
	b = bP - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bQ-(b+1056)) < 131073 {
		goto h
	}
	Fn8678(m, b+1056)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
h:
	c = 0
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
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aF = u & 4294967295
	if aF == 4 {
		goto p
	}
	if u == 1 {
		T = l4
		goto q
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cw
	Fn9067(m, b+3104, b+784)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	T = b + 3104
q:
	e = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	W = V & 1
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(W)
	if W != 0 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 3120
	return
a:
	return
i:
	bc = float64(0)
	if base.F64_gt(G, bc)|base.F64_lt(G, bc) != 1 {
		goto v
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	Fn10157(m, b+1024, b+688, 261248, 2985864)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cK
	Fn9886(m, l0, b+672, b+656)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto c
t:
	if u == 1 {
		X = l4
		goto w
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cE
	Fn9067(m, b+3104, b+768)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	X = b + 3104
w:
	f = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	bb = base.F64_convert_i32_u(Z & 8)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bb
	G = bb
	goto i
p:
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aG
	aH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aH
	cx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aG
	Fn9070(m, b+1040, 6, b+752, b+736)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		goto u
	}
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aI
	aJ = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aJ
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cz
	Fn9070(m, b+3104, 6, b+720, b+704)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cC
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	G = ee
	goto i
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		U = 0
		goto z
	}
	a5 = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), a5)), e)
	if base.F64_lt(E, float64(0)) != 0 {
		goto A
	}
	a6 = E
B:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a6))
z:
	V = U
	goto s
A:
	a6 = base.F64_add(E, a5)
	goto B
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		Y = 0
		goto C
	}
	a9 = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), a9)), f)
	if base.F64_lt(F, float64(0)) != 0 {
		goto D
	}
	ba = F
E:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ba))
C:
	Z = Y
	goto y
D:
	ba = base.F64_add(F, a9)
	goto E
v:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cM
	Fn10157(m, b+3104, b+640, 261248, 2985936)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aK
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cO
	Fn9900(m, b+1024, b+624, b+608)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(aM+-1) {
		goto F
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		goto d
	}
j:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cS
	if aF != 4 {
		goto G
	}
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aN
	aO = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aO
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cT
	Fn9070(m, b+3104, 6, b+560, b+544)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cW
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	I = ef
H:
	n = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	v = n & 4294967295
	bi = float64(0)
	if base.F64_gt(I, bi)|base.F64_lt(I, bi) != 1 {
		goto I
	}
	if v != 4 {
		goto J
	}
	aP = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aQ
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aQ
	Fn9070(m, b+3104, 6, b+512, b+496)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c2
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bm = eg
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	bn = float64(0)
	if base.F64_gt(bm, bn) != 0 {
		goto L
	}
	w = bn
M:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = w
	bo = float64(0)
	if base.F64_gt(w, bo)|base.F64_lt(w, bo) != 0 {
		goto N
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c6
	ag = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	eh = *(*float64)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c7 == 7 {
		goto O
	}
	p = ag
P:
	if p == 0 {
		q = ag
		goto Q
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(o+p)+6)))
	q = b5
Q:
	if q == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+q<<2&28)+uint32(_consts[50])))
	if int32(uint32(y)>>16) != q {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o+p)+12))
	ah = o + b6
	ai = y & 65535
	aj = ai << 3
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	ak = ah + aj + y&65528 + 8
	B = c8
R:
	ei = *(*float64)(unsafe.Add(a, uint32(ak)))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	dc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dg
	Fn9870(m, b+880, b+464, b+448, b+432)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(aR+-1) {
		goto S
	}
	K = float64(0)
	bp = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_gt(bp, K)|base.F64_lt(bp, K) != 1 {
		goto e
	}
	N = K
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = N
N:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = do
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 0
	goto j
F:
	if aM == 0 {
		goto d
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cQ
	b0 = Fn10003(m, b+592)
	a = m.M
	if b0 != 0 {
		goto j
	}
	goto d
G:
	if u == 1 {
		aa = l4
		goto T
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cY
	Fn9067(m, b+3104, b+576)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aa = b + 3104
T:
	g = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	bh = base.F64_convert_i32_u(ac & 16)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bh
	I = bh
	goto H
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		ab = 0
		goto W
	}
	bf = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bf)), g)
	if base.F64_lt(H, float64(0)) != 0 {
		goto X
	}
	bg = H
Y:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bg))
W:
	ac = ab
	goto V
X:
	bg = base.F64_add(H, bf)
	goto Y
I:
	if v != 4 {
		goto Z
	}
	aU = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aV
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	Fn9070(m, b+3104, 6, b+336, b+320)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ds
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	by = ek
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	bz = float64(0)
	ar = base.F64_gt(by, bz)
	if ar != 0 {
		goto ab
	}
	bA = bz
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bA
	if ar == 0 {
		goto ad
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ce != 9 {
		goto ae
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dw
	Fn8798(m, b+992, b+288)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
af:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if base.I32_wrap_i64(aW) != 4 {
		goto ag
	}
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aX
	dB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dC
	aY = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	Fn9070(m, b+976, 6, b+256, b+240)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+976))
	x = el
ah:
	av = 1
	bE = float64(0)
	if base.F64_gt(x, bE)|base.F64_lt(x, bE) != av {
		goto ai
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dG
	Fn10157(m, b+960, b+224, 261264, 2986152)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bF = *(*float64)(unsafe.Add(a, uint32(l3)))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if a0 != 1 {
		goto aj
	}
	d = base.B2i32(aZ != 1) | base.F64_ne(bG, bF)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(d)
ad:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = C
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dR
	if 1 < uint64(C+-1) {
		goto ak
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) != 1 {
		goto f
	}
m:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ed
	goto c
J:
	if n == 1 {
		ad = b + 1008
		goto al
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c4
	Fn9067(m, b+3104, b+528)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ad = b + 3104
al:
	h = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto am
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
an:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	bl = base.F64_convert_i32_u(af & 2)
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bl
	bm = bl
	goto K
am:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		ae = 0
		goto ao
	}
	bj = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bj)), h)
	if base.F64_lt(J, float64(0)) != 0 {
		goto ap
	}
	bk = J
aq:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bk))
ao:
	af = ae
	goto an
ap:
	bk = base.F64_add(J, bj)
	goto aq
L:
	w = float64(1)
	goto M
O:
	p = base.I32_trunc_sat_f64_u(eh)
	goto P
k:
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = da
	Fn9162(m, b+3104, b+480, 261712, 2986008)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	ak = b + 3104
	B = db
	goto R
e:
	if v != 4 {
		goto ar
	}
	aS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aT
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	Fn9070(m, b+3104, 6, b+384, b+368)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bs = ej
as:
	bt = float64(0)
	if base.F64_gt(bs, bt) != 0 {
		goto at
	}
	bu = bt
au:
	N = bu
	goto l
S:
	if aR == 0 {
		goto e
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = di
	b9 = Fn10003(m, b+416)
	a = m.M
	if b9 != 0 {
		N = float64(0)
		goto l
	}
	goto e
ar:
	if n == 1 {
		al = b + 1008
		goto av
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dm
	Fn9067(m, b+3104, b+400)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	al = b + 3104
av:
	i = *(*float64)(unsafe.Add(a, uint32(al)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
ax:
	bs = base.F64_convert_i32_u(an & 1)
	goto as
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		am = 0
		goto ay
	}
	bq = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bq)), i)
	if base.F64_lt(L, float64(0)) != 0 {
		goto az
	}
	br = L
aA:
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(br))
ay:
	an = am
	goto ax
az:
	br = base.F64_add(L, bq)
	goto aA
at:
	bu = float64(1)
	goto au
Z:
	if n == 1 {
		ao = b + 1008
		goto aB
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = du
	Fn9067(m, b+3104, b+352)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ao = b + 3104
aB:
	j = *(*float64)(unsafe.Add(a, uint32(ao)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto aC
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	bx = base.F64_convert_i32_u(aq & 2)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bx
	by = bx
	goto aa
aC:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ap = 0
		goto aE
	}
	bv = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bv)), j)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aF
	}
	bw = O
aG:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bw))
aE:
	aq = ap
	goto aD
aF:
	bw = base.F64_add(O, bv)
	goto aG
ab:
	bA = float64(1)
	goto ac
ae:
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dy
	Fn10157(m, b+3104, b+304, 46304, 2986080)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dA
	goto af
ag:
	if aW == 1 {
		as = b + 992
		goto aH
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dE
	Fn9067(m, b+3104, b+272)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	as = b + 3104
aH:
	k = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto aI
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	bD = base.F64_convert_i32_u(au & 8)
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bD
	x = bD
	goto ah
aI:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		at = 0
		goto aK
	}
	bB = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bB)), k)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aL
	}
	bC = P
aM:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bC))
aK:
	au = at
	goto aJ
aL:
	bC = base.F64_add(P, bB)
	goto aM
ai:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = x
	if uint64(a1) < 3 {
		d = av
		goto b
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dQ
	cm = Fn10003(m, b+144)
	a = m.M
	d = base.B2i32(cm == 0)
	goto b
aj:
	aw = base.I32_wrap_i64(aZ)
	z = base.I32_wrap_i64(a0)
	if z&-129 != 67 {
		goto aN
	}
	if aw&-129 == 67 {
		dH = *(*int64)(unsafe.Add(a, uint32(b)+968))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = dH
		dI = *(*int64)(unsafe.Add(a, uint32(b)+960))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = dI
		dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = dJ
		dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = dK
		ck = Fn10130(m, b+176, b+160)
		a = m.M
		d = base.B2i32(ck == 0)
		goto b
	}
aN:
	if z != aw {
		d = 1
		goto b
	}
	if z == 4 {
		dL = *(*int64)(unsafe.Add(a, uint32(b)+968))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = dL
		dM = *(*int64)(unsafe.Add(a, uint32(b)+960))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = dM
		dN = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = dN
		dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = dO
		cl = Fn10146(m, b+208, b+192)
		a = m.M
		d = base.B2i32(cl != 0)
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(bG) != base.I32_trunc_sat_f64_u(bF))
	goto b
f:
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dV
	ax = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	em = *(*float64)(unsafe.Add(a, uint32(l1)))
	dW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dW == 7 {
		goto aO
	}
	s = ax
aP:
	if s == 0 {
		t = ax
		goto aQ
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(r+s)+6)))
	t = co
aQ:
	if t == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(r+t<<2&28)+uint32(_consts[51])))
	if int32(uint32(A)>>16) != t {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r+s)+12))
	ay = r + cp
	az = A & 65535
	aA = az << 3
	dX = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	aB = ay + aA + A&65528 + 8
	D = dX
aR:
	en = *(*float64)(unsafe.Add(a, uint32(aB)))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	Fn9870(m, b+816, b+96, b+80, b+64)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(a2+-1) {
		goto aS
	}
	Q = float64(0)
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_gt(bJ, Q)|base.F64_lt(bJ, Q) != 1 {
		goto g
	}
	S = Q
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = S
	goto m
ak:
	if C == 0 {
		goto f
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dT
	cn = Fn10003(m, b+128)
	a = m.M
	if cn != 0 {
		goto m
	}
	goto f
aO:
	s = base.I32_trunc_sat_f64_u(em)
	goto aP
n:
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dZ
	Fn9162(m, b+3104, b+112, 261712, 2986224)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	aB = b + 3104
	D = d0
	goto aR
g:
	if v != 4 {
		goto aT
	}
	a3 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a4
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d9
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn9070(m, b+3104, 6, b+16, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bM = eo
aU:
	bN = float64(0)
	if base.F64_gt(bM, bN) != 0 {
		goto aV
	}
	bO = bN
aW:
	S = bO
	goto o
aS:
	if a2 == 0 {
		goto g
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d7
	cs = Fn10003(m, b+48)
	a = m.M
	if cs != 0 {
		S = float64(0)
		goto o
	}
	goto g
aT:
	if n == 1 {
		aC = b + 1008
		goto aX
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eb
	Fn9067(m, b+3104, b+32)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aC = b + 3104
aX:
	l = *(*float64)(unsafe.Add(a, uint32(aC)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aY
	}
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
aZ:
	bM = base.F64_convert_i32_u(aE & 4)
	goto aU
aY:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aD = 0
		goto a0
	}
	bK = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bK)), l)
	if base.F64_lt(R, float64(0)) != 0 {
		goto a1
	}
	bL = R
a2:
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bL))
a0:
	aE = aD
	goto aZ
a1:
	bL = base.F64_add(R, bK)
	goto a2
aV:
	bO = float64(1)
	goto aW
}
func Fn4972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, b, au, av, aw, e, d, ax, g, c, h, ay, az, aA, aB, aC int32
	var t, i, aD, u, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, v, w, aV, x, y, aW, z, A, aX, B, C int32
	var aY, D, E, aZ, F, G, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, H, bg, bh, bi, bj, bk, bl, bm, bn int32
	var f, bo, bp, I, bq, br, bs, J, K, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, L, bE, bF, bG, bH, bI, N, bJ, bK, bL, bM, bN int64
	var O, bO, bP, bQ, bR, bS, P, bT, bU, bV, Q, bW, bX, bY, bZ, b0 int64
	var R, b1, b2, b3, b4, b5, S, b6, b7, b8, b9, ca, T, cb, cc, cd int64
	var ce, cf, U, j, cg, V, W, k, ch, X, Y, l, ci, Z, aa, n int64
	var cj, ab, ac, o, ck, ad, p, cl, ae, q, cm, cn, co, r, cp, cq int64
	var cr, s, cs, ct, cu, af, cv, cw, ag, cx, cy, ah, cz, cA, ai, cB int64
	var cC, aj, cD, cE, ak, cF, cG, al, cH, cI, am, cJ, cK, an, cL, cM int64
	var ao, cN, cO, ap, cP, cQ, aq, cR, cS, ar, cT, cU, cV, cW, cX, cY int64
	var as int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de float64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du float64
	var dv float64
	_ = aw
	at = m.G0
	b = at - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+1104)) < 131073 {
		goto b
	}
	Fn8678(m, b+1104)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	aw = 0
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	d = Fn10114(m, l1, 27)
	a = m.M
	ax = Fn10113(m, e+3519, d)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + g
	h = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(ax)
	Fn10056(m, d)
	a = m.M
	ay = Fn10113(m, e+3527, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(ay)
	Fn10056(m, d)
	a = m.M
	az = Fn10113(m, e+3526, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(az)
	Fn10056(m, d)
	a = m.M
	aA = Fn10113(m, e+3518, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = base.F64_convert_i32_u(aA)
	Fn10056(m, d)
	a = m.M
	aB = Fn10113(m, e+3520, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+376)) = base.F64_convert_i32_u(aB)
	Fn10056(m, d)
	a = m.M
	aC = Fn10113(m, e+3522, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = base.F64_convert_i32_u(aC)
	Fn10056(m, d)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bp
	t = 2
	Fn9120(m, b+1072, t)
	a = m.M
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	i = g + base.I32_trunc_sat_f64_u(cZ)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aD)
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	if u != 0 {
		goto d
	}
	aE = Fn10115(m, 455656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(aE)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bs
	Fn9394(m, b+944, b+816, 2270112, b+800)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	K = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = K
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bw
	Fn9304(m, b+944, b+784, b+768, b+752)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bx
	c0 = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c0
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH == 0 {
		goto f
	}
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bB
	Fn9166(m, b+944, b+736, 455680, b+720, 4070904, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bD
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = L
	c1 = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c1
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	Fn9166(m, b+944, b+704, 455808, b+688, 4071192, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bI
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = N
	c2 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c2
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	Fn9166(m, b+944, b+672, 455840, b+656, 4071480, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bN
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = O
	c3 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c3
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	Fn9166(m, b+944, b+640, 455872, b+624, 4071696, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bS
	aM = Fn10113(m, e+3524, d)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aM)
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	Fn9166(m, b+1088, b+608, 455472, b+592, 4076304, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn10113(m, e+3517, d)
	a = m.M
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aO)
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	Fn9166(m, b+944, b+576, 455488, b+560, 4078320, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b0
	aQ = Fn10113(m, e+3529, d)
	a = m.M
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(aQ)
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	Fn9166(m, b+944, b+544, 434760, b+528, 4079040, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b5
	aS = Fn10113(m, e+3528, d)
	a = m.M
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aS)
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	Fn9166(m, b+944, b+512, 434816, b+496, 4079760, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ca
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = T
	c4 = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c4
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	Fn9166(m, b+944, b+480, 454952, b+464, 4079832, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(v)
	w = g + v
	U = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1888)))
	c5 = *(*float64)(unsafe.Add(a, uint32(w)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = U
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	Fn9881(m, b+944, b+448, b+432)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	V = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+392)) = c6
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(x)
	y = g + x
	W = int64(*(*uint8)(unsafe.Add(a, uint32(y)+2432)))
	c7 = *(*float64)(unsafe.Add(a, uint32(y)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ch
	Fn9881(m, b+944, b+416, b+400)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	X = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+408)) = c8
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(z)
	A = g + z
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(A)+1776)))
	c9 = *(*float64)(unsafe.Add(a, uint32(A)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Y
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ci
	Fn9881(m, b+944, b+384, b+368)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+944))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = da
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(B)
	C = g + B
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(C)+2464)))
	db = *(*float64)(unsafe.Add(a, uint32(C)+2456))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aa
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cj
	Fn9881(m, b+944, b+352, b+336)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = dc
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(D)
	E = g + D
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(E)+576)))
	dd = *(*float64)(unsafe.Add(a, uint32(E)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dd
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ck
	Fn9881(m, b+992, b+320, b+304)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(F)
	G = g + F
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(G)+2480)))
	de = *(*float64)(unsafe.Add(a, uint32(G)+2472))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ad
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cl
	Fn9881(m, b+944, b+288, b+272)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = df
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	q = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q
	cm = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cm
	if q == 0 {
		goto c
	}
	if q != 7 {
		goto l
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(dg) == 0 {
		goto c
	}
l:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = co
	Fn10157(m, b+944, b+256, 178760, 4079904)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = r
	cp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cp
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = dh
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cr
	Fn10157(m, b+944, b+240, 199712, 4079976)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = s
	cs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cs
	di = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = di
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cu
	Fn10157(m, b+944, b+224, 178848, 4080048)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+944))
	af = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = dj
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cw
	Fn10157(m, b+944, b+208, 179232, 4080120)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = dk
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cy
	Fn10157(m, b+944, b+192, 179528, 4080192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = dl
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cA
	Fn10157(m, b+944, b+176, 216848, 4080264)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = dm
	if uint32(base.I32_wrap_i64(ai)) < 3 {
		goto r
	}
	Fn10056(m, d)
	a = m.M
r:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cC
	Fn10157(m, b+944, b+160, 182800, 4080336)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = dn
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cE
	Fn10157(m, b+944, b+144, 97880, 4080408)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = do
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cG
	Fn10157(m, b+944, b+128, 98880, 4080480)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+944))
	al = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = dp
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cI
	Fn10157(m, b+944, b+112, 101584, 4080552)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+944))
	am = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = dq
	if uint32(base.I32_wrap_i64(am)) < 3 {
		goto v
	}
	Fn10056(m, d)
	a = m.M
v:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cK
	Fn10157(m, b+944, b+96, 101728, 4080624)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+944))
	an = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = dr
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto w
	}
	Fn10056(m, d)
	a = m.M
w:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	Fn10157(m, b+944, b+80, 104176, 4080696)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = ds
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto x
	}
	Fn10056(m, d)
	a = m.M
x:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cO
	Fn10157(m, b+944, b+64, 107080, 4080768)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = dt
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto y
	}
	Fn10056(m, d)
	a = m.M
y:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	Fn10157(m, b+944, b+48, 107536, 4080840)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = du
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto z
	}
	Fn10056(m, d)
	a = m.M
z:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	Fn10157(m, b+944, b+32, 189192, 4080912)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = dv
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto A
	}
	Fn10056(m, d)
	a = m.M
A:
	H = 0
	bg = Fn10113(m, e+3521, H)
	a = m.M
	bh = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(bh)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = base.F64_convert_i32_u(bg)
	Fn10056(m, d)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cU
	bi = Fn10113(m, e+3530, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if bj == H {
		goto B
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cY
	Fn9166(m, b+944, b+16, 456464, b, 4081272, 1)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		as = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
		*(*int64)(unsafe.Add(a, uint32(l0))) = as
		m.G0 = b + 3152
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(u)
	goto e
B:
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
func Fn5216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a7, b, a8, a9, ba, c, x, Q, bb, bc, R, e, bd, f, y, be int32
	var S, T, U, bf, bg, bh, bi, bj, V, g, bk, h, z, bl, W, X int32
	var Y, bm, bn, bo, bp, Z, i, bq, j, A, br, aa, ab, ac, bs, bt int32
	var bu, bv, bw, ad, k, bx, l, B, by, ae, af, ag, bz, bA, bB, bC int32
	var ah, n, bD, o, C, bE, ai, aj, ak, bF, bG, al, p, bH, q, D int32
	var bI, am, an, ao, bJ, bK, bL, bM, bN, bO, bP, r, bQ, s, E, bR int32
	var ap, aq, ar, bS, bT, bU, as, t, bV, u, F, bW, at, au, av, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, aw, v, b5, w, G, b6, ax, ay, az int32
	var b7, b8, b9, ca int32
	var d, aA, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, H, I, aB, aC int64
	var cl, cm, aD, aE, cn, co, cp, cq, aF, cr, cs, ct, cu, cv, cw, aG int64
	var aH, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, J, K, aI int64
	var aJ, cJ, cK, aK, aL, cL, cM, cN, cO, aM, cP, cQ, cR, cS, cT, cU int64
	var aN, aO, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, L, N, aP, aQ, db, dc, dd, de, df, dg, dh, di, dj, dk int64
	var aR, aS, aT, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int64
	var aU, aV, aW, aX, dy, dz, dA, dB, dC, dD, aY, aZ, a0, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, O, P, a1, a2, d3, d4, d5, d6 int64
	var d7, d8, d9, a3, a4, ea, eb, ec, ed, a5, a6, ee, ef, eg, eh, ei float64
	var ej, ek, el, em, en, eo, ep, eq float64
	a7 = m.G0
	b = a7 - 3168
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a8-(b+1120)) < 131073 {
		goto b
	}
	Fn8678(m, b+1120)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
b:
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
	ba = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	x = Fn10114(m, ba, 1)
	a = m.M
	Q = c + x
	d7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(Q)+8)) = d7
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(aA)
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto q
	}
	Fn10056(m, x)
	a = m.M
q:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bb == 0 {
		goto r
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ce
	Fn9166(m, b+1104, b+848, 127168, b+832, 3417072, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cg
	R = 0
	d8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ch == 7 {
		goto s
	}
	e = R
t:
	if e == 0 {
		f = R
		goto u
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bd
u:
	if f == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[53])))
	if int32(uint32(y)>>16) != f {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	S = c + be
	T = y & 65535
	U = T << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ci
	d9 = *(*float64)(unsafe.Add(a, uint32(S+U+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d9
v:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = H
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aB
	aC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = I
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
	Fn9870(m, b+992, b+800, b+784, b+768)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aD
	aE = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aE
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aD
	Fn9906(m, b+960, b+752, b+736)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aF+-1) {
		goto w
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto d
	}
e:
	V = 0
	ea = *(*float64)(unsafe.Add(a, uint32(l1)))
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ct == 7 {
		goto x
	}
	g = V
y:
	if g == 0 {
		h = V
		goto z
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bk
z:
	if h == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[54])))
	if int32(uint32(z)>>16) != h {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	W = c + bl
	X = z & 65535
	Y = X << 3
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cu
	eb = *(*float64)(unsafe.Add(a, uint32(W+Y+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = eb
A:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cy
	Fn9881(m, b+1088, b+688, b+672)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
B:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if bo == 0 {
		goto C
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cC
	Fn9166(m, b+1072, b+656, 97168, b+640, 3417288, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cE
	Z = 0
	ec = *(*float64)(unsafe.Add(a, uint32(l1)))
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cF == 7 {
		goto D
	}
	i = Z
E:
	if i == 0 {
		j = Z
		goto F
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bq
F:
	if j == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[55])))
	if int32(uint32(A)>>16) != j {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aa = c + br
	ab = A & 65535
	ac = ab << 3
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cG
	ed = *(*float64)(unsafe.Add(a, uint32(aa+ac+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ed
G:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = J
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aI
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aI
	Fn9870(m, b+992, b+608, b+592, b+576)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aK
	aL = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aL
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	Fn9906(m, b+912, b+560, b+544)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(aM+-1) {
		goto H
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto h
	}
i:
	ad = 0
	ee = *(*float64)(unsafe.Add(a, uint32(l1)))
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cR == 7 {
		goto I
	}
	k = ad
J:
	if k == 0 {
		l = ad
		goto K
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bx
K:
	if l == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[56])))
	if int32(uint32(B)>>16) != l {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ae = c + by
	af = B & 65535
	ag = af << 3
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cS
	ef = *(*float64)(unsafe.Add(a, uint32(ae+ag+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ef
L:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	cV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cW
	Fn9881(m, b+992, b+496, b+480)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cY
M:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if bB == 0 {
		goto N
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c2
	Fn9166(m, b+992, b+464, 134776, b+448, 3417504, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c6
	ah = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c7 == 7 {
		goto O
	}
	n = ah
P:
	if n == 0 {
		o = ah
		goto Q
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bD
Q:
	if o == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[57])))
	if int32(uint32(C)>>16) != o {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ai = c + bE
	aj = C & 65535
	ak = aj << 3
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c8
	eh = *(*float64)(unsafe.Add(a, uint32(ai+ak+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = eh
R:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = L
	aP = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = N
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	Fn9870(m, b+992, b+416, b+400, b+384)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dg
	al = 0
	ei = *(*float64)(unsafe.Add(a, uint32(l1)))
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dh == 7 {
		goto S
	}
	p = al
T:
	if p == 0 {
		q = al
		goto U
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bH
U:
	if q == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[58])))
	if int32(uint32(D)>>16) != q {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	am = c + bI
	an = D & 65535
	ao = an << 3
	di = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = di
	ej = *(*float64)(unsafe.Add(a, uint32(am+ao+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ej
V:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aR
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[29]))
	bM = Fn10113(m, bL+2111, x)
	a = m.M
	aT = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aT
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dl
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(bM)
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dn
	Fn9870(m, b+1024, b+352, b+336, b+320)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if bO == 0 {
		goto W
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dt
	Fn9166(m, b+992, b+304, 127048, b+288, 3417792, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ek = *(*float64)(unsafe.Add(a, uint32(l1)))
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if du == 7 {
		goto X
	}
	r = 0
Y:
	if r == 0 {
		s = bK
		goto Z
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bQ
Z:
	if s == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[59])))
	if int32(uint32(E)>>16) != s {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ap = c + bR
	aq = E & 65535
	ar = aq << 3
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dv
	el = *(*float64)(unsafe.Add(a, uint32(ap+ar+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = el
aa:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	Fn10157(m, b+992, b+256, 214584, 3417936)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dz
	Fn9881(m, b+992, b+240, b+224)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	as = 0
	em = *(*float64)(unsafe.Add(a, uint32(l1)))
	dA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dA == 7 {
		goto ab
	}
	t = as
ac:
	if t == 0 {
		u = as
		goto ad
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bV
ad:
	if u == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[60])))
	if int32(uint32(F)>>16) != u {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	at = c + bW
	au = F & 65535
	av = au << 3
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dB
	en = *(*float64)(unsafe.Add(a, uint32(at+av+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = en
ae:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	Fn10157(m, b+992, b+192, 263216, 3418080)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a0
	dE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dE
	if base.I32_wrap_i64(a0) != 72 {
		goto af
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bZ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(eo))+12))
	if bZ == 0 {
		goto ag
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	Fn10157(m, b+1040, b+128, 212544, 3418152)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	Fn9881(m, b+1056, b+112, b+96)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
ah:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dO
ai:
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dY
	aw = 0
	ep = *(*float64)(unsafe.Add(a, uint32(l1)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dZ == 7 {
		goto aj
	}
	v = aw
ak:
	if v == 0 {
		w = aw
		goto al
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = b5
al:
	if w == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[61])))
	if int32(uint32(G)>>16) != w {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ax = c + b6
	ay = G & 65535
	az = ay << 3
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d0
	eq = *(*float64)(unsafe.Add(a, uint32(ax+az+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = eq
p:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = P
	a1 = 4681505006791163904
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	b8 = m.ExcPending
	if b8 == 0 {
		m.G0 = b + 3168
		return
	}
a:
	return
r:
	Fn10017(m, 42, 96824)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e = base.I32_trunc_sat_f64_u(d8)
	goto t
c:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ck
	Fn9162(m, b+992, b+816, 268064, 3417144)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto v
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
	goto B
w:
	if aF == 0 {
		goto e
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cs
	bi = Fn10003(m, b+720)
	a = m.M
	if bi == 0 {
		goto e
	}
	goto d
x:
	g = base.I32_trunc_sat_f64_u(ea)
	goto y
f:
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cw
	Fn9162(m, b+992, b+704, 277096, 3417216)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto A
C:
	Fn10017(m, 42, 96824)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	i = base.I32_trunc_sat_f64_u(ec)
	goto E
g:
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cI
	Fn9162(m, b+992, b+624, 268064, 3417360)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto G
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
	goto M
H:
	if aM == 0 {
		goto i
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cQ
	bv = Fn10003(m, b+528)
	a = m.M
	if bv == 0 {
		goto i
	}
	goto h
I:
	k = base.I32_trunc_sat_f64_u(ee)
	goto J
j:
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cU
	Fn9162(m, b+992, b+512, 277096, 3417432)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto L
W:
	Fn10017(m, 42, 96824)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn10017(m, 42, 96824)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	n = base.I32_trunc_sat_f64_u(eg)
	goto P
k:
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = da
	Fn9162(m, b+992, b+432, 268080, 3417576)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto R
S:
	p = base.I32_trunc_sat_f64_u(ei)
	goto T
l:
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dk
	Fn9162(m, b+992, b+368, 292560, 3417648)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto V
X:
	r = base.I32_trunc_sat_f64_u(ek)
	goto Y
m:
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dx
	Fn9162(m, b+992, b+272, 268120, 3417864)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto aa
ab:
	t = base.I32_trunc_sat_f64_u(em)
	goto ac
n:
	dC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dD
	Fn9162(m, b+992, b+208, 245536, 3418008)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto ae
af:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dQ
	Fn10157(m, b+1008, b+176, 212544, 6205488)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dU
	Fn9881(m, b+992, b+160, b+144)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dW
	goto ai
ag:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	Fn8734(m, b+1056, b+80)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto ah
aj:
	v = base.I32_trunc_sat_f64_u(ep)
	goto ak
o:
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d2
	Fn9162(m, b+992, b+64, 245008, 3418224)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn7584(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aZ, a, a0, a1, c, h, d, i, a2, a3, a4, a5, j, a6, a7, a8 int32
	var a9, f, g, ba, e, k, bb, bc, bd, be, bf, l, n, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7 int32
	var o, p, b8, q, b9, ca, r, s, cb, cc, cd, ce, cf, cg, ch, ci int64
	var t, cj, ck, cl, cm, cn, co, u, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, v, w, cz, cA, cB, cC, x, y, z, cD, cE, cF, A, B int64
	var C, cG, cH, cI, D, E, F, cJ, cK, cL, G, H, I, cM, cN, cO int64
	var J, K, L, cP, cQ, cR, N, O, P, cS, cT, cU, Q, R, S, cV int64
	var cW, cX, T, U, V, cY, cZ, c0, W, X, Y, c1, c2, c3, Z, aa int64
	var ab, c4, c5, c6, ac, ad, ae, c7, c8, c9, af, ag, ah, da, db, dc int64
	var ai, aj, ak, dd, de, df, al, am, an, dg, dh, di, ao, ap, aq, dj int64
	var dk, dl, ar, as, at, dm, dn, do, au, av, aw, dp, dq, dr, ax, ay int64
	var az, ds, dt, du, aA, aB, aC, dv, dw, dx, aD, aE, aF, dy, dz, dA int64
	var aG, aH, aI, dB, dC, dD, aJ, aK, aL, dE, dF, dG, aM, aN, aO, dH int64
	var dI, dJ, aP, aQ, aR, dK, dL, dM int64
	var aS, aT, aU, dN, aV, aW, aX, aY float64
	_ = a2
	aZ = m.G0
	a = aZ - 4336
	m.G0 = a
	if 33030144 <= uint32(a+2288) {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(a0-(a+2288)) < 131073 {
		goto e
	}
	Fn8678(m, a+2288)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
e:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = o
	c = Fn10114(m, l1, 1)
	b = m.M
	h = 0
	d = *(*int32)(unsafe.Add(b, _consts[29]))
	i = d + 8628
	a2 = Fn10113(m, i, h)
	b = m.M
	a3 = Fn10113(m, i, h)
	b = m.M
	p = 6
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = p
	aS = base.F64_convert_i32_u(a3)
	*(*float64)(unsafe.Add(b, uint32(l0))) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = p
	b8 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = b8
	Fn10157(m, a+2272, a+1392, 376, 3634872)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(b, _consts[0]))
	j = c + a5
	a6 = 6
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(a6)
	*(*float64)(unsafe.Add(b, uint32(j)+8)) = aS
	Fn10056(m, c)
	b = m.M
	a7 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if a7 != 7 {
		goto f
	}
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(q+-1) {
		goto k
	}
	aT = *(*float64)(unsafe.Add(b, uint32(l2)))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto b
	}
f:
	cd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ce
	f = a + 2208
	g = a + 1360
	ba = m.G0
	e = ba - 48
	m.G0 = e
	k = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if k == 6 {
		goto l
	}
	if k != 33 {
		goto m
	}
	cf = *(*int64)(unsafe.Add(b, uint32(g)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = cg
	Fn8721(m, e+32, e+16)
	b = m.M
	ch = *(*int64)(unsafe.Add(b, uint32(e)+40))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(e)+32))
	*(*int64)(unsafe.Add(b, uint32(e))) = ci
	Fn8779(m, f, e)
	b = m.M
g:
	m.G0 = e + 48
	t = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	if 1 < uint64(t+-1) {
		goto n
	}
	aV = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243928)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Fn10017(m, 42, 243984)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = v
	w = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = w
	cz = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = v
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cC
	Fn9136(m, a+2224, a+1184, a+1168, a+1152, 0)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn10113(m, d+2465, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(bk)
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = x
	y = 4689074732031541248
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = z
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cF
	Fn9430(m, a+2224, a+1136, a+1120, a+1104)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn10113(m, d+2466, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = base.F64_convert_i32_u(bm)
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = A
	B = 4689075556665262080
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = C
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cI
	Fn9430(m, a+2224, a+1088, a+1072, a+1056)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn10113(m, d+2467, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(bo)
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = D
	E = 4688296415238029312
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = F
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cL
	Fn9430(m, a+2224, a+1040, a+1024, a+1008)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn10113(m, d+2468, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_convert_i32_u(bq)
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = G
	H = 4688513293906608128
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = H
	I = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = I
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cO
	Fn9430(m, a+2224, a+992, a+976, a+960)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn10113(m, d+2469, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_convert_i32_u(bs)
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = J
	K = 4688377366781624320
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = L
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cR
	Fn9430(m, a+2224, a+944, a+928, a+912)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn10113(m, d+2470, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_convert_i32_u(bu)
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = N
	O = 4688567857171136512
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = P
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cU
	Fn9430(m, a+2224, a+896, a+880, a+864)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn10113(m, d+2471, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(bw)
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = Q
	R = 4687682063116009472
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = S
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cX
	Fn9430(m, a+2224, a+848, a+832, a+816)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn10113(m, d+2472, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = base.F64_convert_i32_u(by)
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = T
	U = 4687682887749730304
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = U
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = V
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c0
	Fn9430(m, a+2224, a+800, a+784, a+768)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn10113(m, d+2473, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = base.F64_convert_i32_u(bA)
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = W
	X = 4688375717514182656
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Y
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c3
	Fn9430(m, a+2224, a+752, a+736, a+720)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn10113(m, d+2474, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = base.F64_convert_i32_u(bC)
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = Z
	aa = 4687669143854383104
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ab
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c6
	Fn9430(m, a+2224, a+704, a+688, a+672)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn10113(m, d+2475, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_u(bE)
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ac
	ad = 4687670243366010880
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ae
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c9
	Fn9430(m, a+2224, a+656, a+640, a+624)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn10113(m, d+2476, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_u(bG)
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = af
	ag = 4688786385107156992
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ag
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ah
	da = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dc
	Fn9430(m, a+2224, a+608, a+592, a+576)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn10113(m, d+2477, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = base.F64_convert_i32_u(bI)
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ai
	aj = 4688803564976340992
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ak
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = df
	Fn9430(m, a+2224, a+560, a+544, a+528)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn10113(m, d+2478, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = base.F64_convert_i32_u(bK)
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = al
	am = 4688547791083929600
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = am
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = an
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = di
	Fn9430(m, a+2224, a+512, a+496, a+480)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn10113(m, d+2479, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(bM)
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ao
	ap = 4688754361830998016
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aq
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dl
	Fn9430(m, a+2224, a+464, a+448, a+432)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn10113(m, d+2480, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(bO)
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ar
	as = 4688812361069363200
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = as
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = at
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = do
	Fn9430(m, a+2224, a+416, a+400, a+384)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn10113(m, d+2481, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = base.F64_convert_i32_u(bQ)
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = au
	av = 4688745290860068864
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = av
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aw
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dr
	Fn9430(m, a+2224, a+368, a+352, a+336)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn10113(m, d+2482, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_convert_i32_u(bS)
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ax
	ay = 4687676015802056704
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ay
	az = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = az
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = du
	Fn9430(m, a+2224, a+320, a+304, a+288)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn10113(m, d+2483, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(bU)
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aA
	aB = 4681712814488813568
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aC
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dx
	Fn9430(m, a+2224, a+272, a+256, a+240)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn10113(m, d+2484, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(bW)
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aD
	aE = 4688821294601338880
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aE
	aF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aF
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dA
	Fn9430(m, a+2224, a+224, a+208, a+192)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn10113(m, d+2485, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(bY)
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aG
	aH = 4688823218746687488
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aH
	aI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aI
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dD
	Fn9430(m, a+2224, a+176, a+160, a+144)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn10113(m, d+2487, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(b0)
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aJ
	aK = 4688513706223468544
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aK
	aL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aL
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dG
	Fn9430(m, a+2224, a+128, a+112, a+96)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn10113(m, d+2488, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(b2)
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aM
	aN = 4688825417769943040
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aO
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dJ
	Fn9430(m, a+2224, a+80, a+64, a+48)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn10113(m, d+2489, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(b4)
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aP
	aQ = 4689075144348401664
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aQ
	aR = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aR
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a))) = dM
	Fn9430(m, a+2224, a+32, a+16, a)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.G0 = a + 4336
	return
b:
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = r
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = s
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = r
	Fn9306(m, a+2224, a+1216, a+1200)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto j
k:
	if q == 0 {
		goto b
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ca
	a8 = Fn10003(m, a+1376)
	b = m.M
	if a8 != 0 {
		goto f
	}
	goto b
l:
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 2
	bb = *(*int32)(unsafe.Add(b, _consts[0]))
	dN = *(*float64)(unsafe.Add(b, uint32(g)))
	bc = *(*int32)(unsafe.Add(b, uint32(bb+base.I32_trunc_sat_f64_u(dN))))
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(bc)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(b, uint32(f))) = base.F64_convert_i32_u(int32(uint32(bd)>>4) & 1)
	goto g
m:
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(f))) = 0
	goto g
h:
	cl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cm
	Fn10157(m, a+2256, a+1328, 376, 3634944)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = co
	l = a + 2192
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 2
	n = *(*int32)(unsafe.Add(b, uint32(a+1312)+8))
	*(*float64)(unsafe.Add(b, uint32(l))) = base.F64_convert_i32_u(base.B2i32(5 < n) & base.B2i32(n&-129 != 67))
	u = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	if 1 < uint64(u+-1) {
		goto o
	}
	aX = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto d
	}
	goto c
n:
	if t == 0 {
		goto i
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ck
	be = Fn10003(m, a+1344)
	b = m.M
	if be == 0 {
		goto i
	}
	goto h
d:
	cr = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cu
	Fn9306(m, a+2224, a+1280, a+1264)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cy
	Fn9306(m, a+2224, a+1248, a+1232)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto j
o:
	if u == 0 {
		goto c
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cq
	bg = Fn10003(m, a+1296)
	b = m.M
	if bg == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn7722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bp, b, bq, br, S, c, f, bs, g, B, bt, T, U, V, bu, bv int32
	var bw, W, h, bx, i, C, by, X, Y, Z, bz, bA, bB, aa, j, bC int32
	var k, D, bD, ab, ac, ad, bE, bF, bG, bH, bI, ae, l, bJ, n, E int32
	var bK, af, ag, ah, bL, bM, bN, ai, o, bO, p, F, bP, aj, ak, al int32
	var bQ, bR, am, q, bS, r, G, bT, an, ao, ap, bU, bV, bW, aq, s int32
	var bX, t, H, bY, ar, as, at, bZ, b0, b1, au, u, b2, v, I, b3 int32
	var av, aw, ax, b4, b5, ay, b6, b7, b8, b9, az, w, ca, x, J, cb int32
	var aA, aB, aC, cc, aD, y, cd, z, K, ce, aE, aF, aG, cf, cg, ch int32
	var ci, aH, e, cj, A, L, ck, aI, aJ, aK, cl, cm, cn int32
	var d, co, cp, cq, cr, aL, aM, aN, cs, ct, cu, cv, cw, cx, cy, cz int64
	var N, O, aO, aP, cA, cB, aQ, cC, cD, cE, cF, cG, cH, aR, aS, cI int64
	var cJ, cK, cL, cM, cN, aT, cO, cP, cQ, cR, cS, cT, aU, aV, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, aW, aX, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, P, Q, aY, aZ, dc, dd, a0, de, df, dg, dh, di, dj, a1 int64
	var a2, dk, dl, dm, dn, do, dp, dq, dr, a3, a4, ds, dt, du, dv, a5 int64
	var dw, a6, a7, a8, a9, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, R, ba, dL, dM, dN, dO, dP, dQ, bb, bc, dR, dS, dT int64
	var dU, bd, dV, dW, be, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, bf, bg, d6, d7, bh, bi, d8, d9, bj, bk, ea, eb, ec, ed float64
	var ee, ef, bl, bm, eg, eh, ei, ej, ek, el, em, en, eo, ep, bn, bo float64
	var eq float64
	bp = m.G0
	b = bp - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bq-(b+1104)) < 131073 {
		goto f
	}
	Fn8678(m, b+1104)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
f:
	d = 0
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
	S = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if co == 7 {
		goto u
	}
	f = S
v:
	if f == 0 {
		g = S
		goto w
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = bs
w:
	if g == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[62])))
	if int32(uint32(B)>>16) != g {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	T = c + bt
	U = B & 65535
	V = U << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cp
	d5 = *(*float64)(unsafe.Add(a, uint32(T+V+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = d5
x:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aL
	Fn10157(m, b+1072, b+784, 124552, 3182136)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(aN+-1) {
		goto y
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto h
	}
d:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c7
	am = 0
	ee = *(*float64)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c8 == 7 {
		goto z
	}
	q = am
A:
	if q == 0 {
		r = am
		goto B
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bS
B:
	if r == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[63])))
	if int32(uint32(G)>>16) != r {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	an = c + bT
	ao = G & 65535
	ap = ao << 3
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c9
	ef = *(*float64)(unsafe.Add(a, uint32(an+ap+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = ef
C:
	P = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = P
	aY = 4638637247447433216
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aY
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = P
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dc
	Fn9870(m, b+880, b+432, b+416, b+400)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(a0+-1) {
		goto D
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto b
	}
E:
	aq = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l2)))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dg == 7 {
		goto F
	}
	s = aq
G:
	if s == 0 {
		t = aq
		goto H
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bX
H:
	if t == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[64])))
	if int32(uint32(H)>>16) != t {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ar = c + bY
	as = H & 65535
	at = as << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dh
	eh = *(*float64)(unsafe.Add(a, uint32(ar+at+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eh
I:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a1
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dl
	Fn9881(m, b+960, b+352, b+336)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dn
	Fn9907(m, b+3168, b+320)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	au = 0
	ei = *(*float64)(unsafe.Add(a, uint32(l2)))
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if do == 7 {
		goto J
	}
	u = au
K:
	if u == 0 {
		v = au
		goto L
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = b2
L:
	if v == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[65])))
	if int32(uint32(I)>>16) != v {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	av = c + b3
	aw = I & 65535
	ax = aw << 3
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dp
	ej = *(*float64)(unsafe.Add(a, uint32(av+ax+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = ej
M:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	du = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ds
	Fn9870(m, l0, b+288, b+272, b+256)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
l:
	m.G0 = b + 3184
	return
a:
	return
u:
	f = base.I32_trunc_sat_f64_u(d4)
	goto v
g:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cr
	Fn9162(m, b+3168, b+800, 245536, 3182064)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto x
N:
	Fn10017(m, 42, 96824)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ay = c + l1
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	ek = *(*float64)(unsafe.Add(a, uint32(ay)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dw
	Fn10157(m, b+3168, b+240, 376, 3182784)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	Fn8763(m, b+848, b+224)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a8
	a9 = 4688546829011255296
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	dx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dA
	Fn9218(m, b+1040, b+208, b+192, b+176)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dG
	Fn9870(m, b+928, b+160, b+144, b+128)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	az = 0
	el = *(*float64)(unsafe.Add(a, uint32(l2)))
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dH == 7 {
		goto O
	}
	w = az
P:
	if w == 0 {
		x = az
		goto Q
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = ca
Q:
	if x == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[66])))
	if int32(uint32(J)>>16) != x {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aA = c + cb
	aB = J & 65535
	aC = aB << 3
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dI
	em = *(*float64)(unsafe.Add(a, uint32(aA+aC+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = em
R:
	R = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = R
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = R
	if base.I32_wrap_i64(R) != 0 {
		goto c
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(en) != 0 {
		goto c
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dM
	aD = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l2)))
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dN == 7 {
		goto S
	}
	y = aD
T:
	if y == 0 {
		z = aD
		goto U
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cd
U:
	if z == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[67])))
	if int32(uint32(K)>>16) != z {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aE = c + ce
	aF = K & 65535
	aG = aF << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dO
	ep = *(*float64)(unsafe.Add(a, uint32(aE+aG+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = ep
V:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	dT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dR
	Fn9870(m, b+816, b+80, b+64, b+48)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(bd+-1) {
		goto W
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) != 1 {
		goto e
	}
c:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d3
	goto l
h:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cv
	W = 0
	d6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cw == 7 {
		goto X
	}
	h = W
Y:
	if h == 0 {
		i = W
		goto Z
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bx
Z:
	if i == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[68])))
	if int32(uint32(C)>>16) != i {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	X = c + by
	Y = C & 65535
	Z = Y << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cx
	d7 = *(*float64)(unsafe.Add(a, uint32(X+Z+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = d7
aa:
	N = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = N
	aO = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = N
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cA
	Fn9870(m, b+912, b+736, b+720, b+704)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(aQ+-1) {
		goto ab
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		goto d
	}
ac:
	aa = 0
	d8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cE == 7 {
		goto ad
	}
	j = aa
ae:
	if j == 0 {
		k = aa
		goto af
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bC
af:
	if k == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[69])))
	if int32(uint32(D)>>16) != k {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ab = c + bD
	ac = D & 65535
	ad = ac << 3
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cF
	d9 = *(*float64)(unsafe.Add(a, uint32(ab+ad+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = d9
ag:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aR
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cJ
	Fn9881(m, b+1008, b+656, b+640)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cL
	Fn10157(m, b+1056, b+624, 97528, 3182352)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cN
	Fn7715(m, b+3168, b+608)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(aT+-1) {
		goto ah
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto q
	}
	goto b
y:
	if aN == 0 {
		goto d
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ct
	bw = Fn10003(m, b+768)
	a = m.M
	if bw == 0 {
		goto d
	}
	goto h
X:
	h = base.I32_trunc_sat_f64_u(d6)
	goto Y
o:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cz
	Fn9162(m, b+3168, b+752, 267832, 3182208)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto aa
ab:
	if aQ == 0 {
		goto d
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cD
	bB = Fn10003(m, b+688)
	a = m.M
	if bB == 0 {
		goto d
	}
	goto ac
ad:
	j = base.I32_trunc_sat_f64_u(d8)
	goto ae
p:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cH
	Fn9162(m, b+3168, b+672, 264728, 3182280)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto ag
q:
	ae = 0
	ea = *(*float64)(unsafe.Add(a, uint32(l2)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cQ == 7 {
		goto ai
	}
	l = ae
aj:
	if l == 0 {
		n = ae
		goto ak
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bJ
ak:
	if n == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[70])))
	if int32(uint32(E)>>16) != n {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	af = c + bK
	ag = E & 65535
	ah = ag << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cR
	eb = *(*float64)(unsafe.Add(a, uint32(af+ah+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eb
al:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aU
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cV
	Fn9881(m, b+992, b+560, b+544)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cX
	Fn9907(m, b+3168, b+528)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ai = 0
	ec = *(*float64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cY == 7 {
		goto am
	}
	o = ai
an:
	if o == 0 {
		p = ai
		goto ao
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bO
ao:
	if p == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[71])))
	if int32(uint32(F)>>16) != p {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aj = c + bP
	ak = F & 65535
	al = ak << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cZ
	ed = *(*float64)(unsafe.Add(a, uint32(aj+al+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = ed
ap:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c2
	Fn9870(m, l0, b+496, b+480, b+464)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto l
ah:
	if aT == 0 {
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cP
	bI = Fn10003(m, b+592)
	a = m.M
	if bI == 0 {
		goto b
	}
	goto q
ai:
	l = base.I32_trunc_sat_f64_u(ea)
	goto aj
r:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cT
	Fn9162(m, b+3168, b+576, 244960, 3182424)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto al
am:
	o = base.I32_trunc_sat_f64_u(ec)
	goto an
s:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c1
	Fn9162(m, b+3168, b+512, 278096, 3182496)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ap
z:
	q = base.I32_trunc_sat_f64_u(ee)
	goto A
i:
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = db
	Fn9162(m, b+3168, b+448, 267832, 3182568)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto C
D:
	if a0 == 0 {
		goto b
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = df
	bW = Fn10003(m, b+384)
	a = m.M
	if bW == 0 {
		goto b
	}
	goto E
F:
	s = base.I32_trunc_sat_f64_u(eg)
	goto G
j:
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dj
	Fn9162(m, b+3168, b+368, 244960, 3182640)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto I
J:
	u = base.I32_trunc_sat_f64_u(ei)
	goto K
k:
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dr
	Fn9162(m, b+3168, b+304, 279608, 3182712)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto M
O:
	w = base.I32_trunc_sat_f64_u(el)
	goto P
m:
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dK
	Fn9162(m, b+3168, b+112, 276920, 3182856)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto R
S:
	y = base.I32_trunc_sat_f64_u(eo)
	goto T
n:
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dQ
	Fn9162(m, b+3168, b+96, 244664, 3182928)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto V
e:
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ci == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	be = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = be
	aH = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l2)))
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dX == be {
		goto aq
	}
	e = aH
ar:
	if e == 0 {
		A = aH
		goto as
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	A = cj
as:
	if A == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[72])))
	if int32(uint32(L)>>16) != A {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	aI = c + ck
	aJ = L & 65535
	aK = aJ << 3
	*(*int64)(unsafe.Add(a, uint32(aI+aK+L&65528)+8)) = 0
	cl = 7
	*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))) = uint8(cl)
	Fn10056(m, e)
	a = m.M
	goto c
W:
	if bd == 0 {
		goto e
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dW
	ch = Fn10003(m, b+32)
	a = m.M
	if ch != 0 {
		goto c
	}
	goto e
aq:
	e = base.I32_trunc_sat_f64_u(eq)
	goto ar
t:
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d1
	Fn9166(m, b+3168, b+16, 276920, b, 3183000, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aR, a, aS, aT, aU, aV, aW, aX, aY, aZ, a0, q, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, C, r, a9, ba, bb, D, s, bc, bd, t, be, bf int32
	var bg, bh, bi, bj, bk, g, bl, E, bm, bn, bo, h, bp, F, bq, br int32
	var i, bs, G, bt, j, bu, H, bv int32
	var c, I, bw, bx, by, bz, J, bA, bB, bC, bD, bE, K, bF, bG, bH int64
	var bI, bJ, L, bK, bL, u, bM, bN, bO, v, bP, N, bQ, bR, e, bS int64
	var bT, O, P, bU, bV, w, Q, bW, bX, bY, bZ, R, S, b0, b1, T int64
	var b2, b3, b4, b5, b6, b7, b8, b9, x, U, V, ca, cb, cc, cd, ce int64
	var cf, W, X, cg, ch, ci, cj, ck, cl, Y, cm, cn, y, Z, aa, co int64
	var cp, cq, cr, cs, ct, ab, ac, cu, cv, ad, cw, ae, af, cx, cy, cz int64
	var cA, cB, cC, ag, cD, cE, ah, ai, aj, d, ak, cF, cG, cH, cI, al int64
	var am, cJ, cK, cL, cM, cN, cO, an, k, ao, ap, aq, ar, as, cP, cQ int64
	var z, cR, at, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, au, av, l, aw, ax, ay, az, aA, c6, c7, aB, c8, c9, da, db int64
	var n, aC, o, dc, dd, de, A, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var aD, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, B, aE, aF, f, dz, aG, aH, aI, dA, aJ, aK float64
	var dB, dC, dD, dE, aL, aM, aN, p, aO, aP, aQ float64
	aR = m.G0
	a = aR - 3440
	m.G0 = a
	if 33030144 <= uint32(a+1376) {
		goto k
	}
	aS = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aS-(a+1376)) < 131073 {
		goto k
	}
	Fn8678(m, a+1376)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
k:
	c = 0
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
	I = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if I == c {
		goto l
	}
	if I != 7 {
		goto A
	}
	du = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(du) == 0 {
		goto l
	}
A:
	bw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bx
	Fn10157(m, a+1360, a+912, 222304, 4303752)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bz
	Fn10157(m, a+1328, a+896, 475360, 4303824)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = J
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = bA
	if J != 0 {
		goto m
	}
	dv = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	if base.I32_trunc_sat_f64_u(dv) != 0 {
		goto m
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = bC
m:
	bD = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bE
	Fn10157(m, a+1296, a+880, 437960, 4303896)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = K
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bF
	if K != 0 {
		goto n
	}
	dw = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	if base.I32_trunc_sat_f64_u(dw) != 0 {
		goto n
	}
	bG = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bH
	Fn10157(m, a+1280, a+864, 475384, 4303968)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bJ
n:
	L = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if L == 0 {
		goto o
	}
	if L != 7 {
		goto B
	}
	dx = *(*float64)(unsafe.Add(b, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dx) == 0 {
		goto o
	}
B:
	bK = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bL
	Fn10157(m, a+3424, a+848, 475400, 4304040)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = u
	bM = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bM
	dy = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	bN = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bO
	Fn10157(m, a+3424, a+832, 475416, 4304112)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = v
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bP
	B = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	if v != 0 {
		e = v
		f = B
		goto p
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		e = 0
		f = B
		goto p
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if 1 < uint64(N+-1) {
		goto C
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	aF = float64(0)
	q = base.F64_gt(aE, aF) | base.F64_lt(aE, aF)
q:
	e = 2
	f = base.F64_convert_i32_s(q)
p:
	bS = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bT
	Fn10157(m, a+3424, a+800, 475432, 4304184)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = O
	bU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bV
	Fn10157(m, a+3424, a+784, 475384, 4304256)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = w
	Q = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = Q
	if w != 0 {
		goto r
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	if base.I32_trunc_sat_f64_u(dz) != 0 {
		goto r
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bX
r:
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = e
	if 1 < uint64(e+-1) {
		goto D
	}
	aG = float64(0)
	if base.F64_gt(f, aG)|base.F64_lt(f, aG) != 1 {
		goto d
	}
E:
	if u == 0 {
		goto c
	}
	if u != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(dy) == 0 {
		goto c
	}
F:
	T = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if 1 < uint64(T+-1) {
		goto G
	}
	aH = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto c
	}
s:
	a8 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if a8 == 0 {
		goto H
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = b7
	Fn10004(m, l0, a+736, a+720)
	b = m.M
b:
	m.G0 = a + 3440
	return
a:
	return
o:
	Fn10017(m, 42, 96968)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96968)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if base.B2i32(N == 0) != 0 {
		q = 0
		goto q
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bR
	a0 = Fn10003(m, a+816)
	b = m.M
	q = a0
	goto q
d:
	a4 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if a4 == 0 {
		goto I
	}
	R = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = R
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = R
	b0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b1
	Fn10004(m, l0, a+16, a)
	b = m.M
	goto b
D:
	if e == 0 {
		goto d
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bZ
	a3 = Fn10003(m, a+768)
	b = m.M
	if a3 != 0 {
		goto E
	}
	goto d
I:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
c:
	x = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if x == 0 {
		goto t
	}
	dA = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	C = base.I32_trunc_sat_f64_u(dA)
	if x != 7 {
		goto J
	}
	if C == 0 {
		goto t
	}
J:
	r = base.I32_wrap_i64(x)
	if r < 6 {
		goto e
	}
	if base.B2i32(C == 0)&base.B2i32(r == 7) != 0 {
		goto e
	}
	if r|128 == 195 {
		goto e
	}
	U = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = V
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = V
	Fn9293(m, a+3424, a+704, a+688)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cd
K:
	W = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = X
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = X
	Fn9233(m, a+3424, a+672, a+656)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cj
L:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cl
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if 1 < uint64(Y+-1) {
		goto M
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto u
	}
f:
	aL = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	au = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if au&-129 != 67 {
		goto N
	}
	g = -32
O:
	bl = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[73])))
	if bl != base.I32_trunc_sat_f64_u(aL) {
		goto P
	}
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[74]))) = 0
P:
	E = g + 4
	if E != 0 {
		g = E
		goto O
	}
N:
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = au
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = aL
	av = 4691318835263832064
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = av
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = l
	aw = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	Fn9329(m, a+3424, a+240, a+224)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ay
	az = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aA
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ax
	Fn9898(m, a+1232, a+208, a+192, a+176)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if 1 < uint64(aB+-1) {
		goto Q
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto v
	}
w:
	aQ = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if aD&-129 != 67 {
		goto R
	}
	j = -32
S:
	bu = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[73])))
	if bu != base.I32_trunc_sat_f64_u(aQ) {
		goto T
	}
	*(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[74]))) = 0
T:
	H = j + 4
	if H != 0 {
		j = H
		goto S
	}
R:
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aD
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = aQ
	bv = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if bv == 0 {
		goto U
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dr
	Fn10004(m, l0, a+48, a+32)
	b = m.M
	goto b
G:
	if T == 0 {
		goto s
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = b3
	a7 = Fn10003(m, a+752)
	b = m.M
	if a7 != 0 {
		goto c
	}
	goto s
H:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b9
	goto b
t:
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = 0
	goto L
e:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cf
	goto K
u:
	y = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if y == 0 {
		goto x
	}
	dB = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	D = base.I32_trunc_sat_f64_u(dB)
	if y != 7 {
		goto V
	}
	if D == 0 {
		goto x
	}
V:
	s = base.I32_wrap_i64(y)
	if s < 6 {
		goto g
	}
	if base.B2i32(D == 0)&base.B2i32(s == 7) != 0 {
		goto g
	}
	if s|128 == 195 {
		goto g
	}
	Z = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aa
	co = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aa
	Fn9293(m, a+3424, a+624, a+608)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cr
W:
	ab = 4683509416488599552
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ac
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cv
	Fn9233(m, a+3424, a+592, a+576)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ad
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cw
	t = base.I32_wrap_i64(ad)
	if t < 6 {
		goto h
	}
	dC = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dC) == 0) != 0 {
		goto h
	}
	if t|128 == 195 {
		goto h
	}
	ae = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = af
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = af
	Fn9293(m, a+3424, a+560, a+544)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cA
X:
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ag
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cE
	ah = 4691911746909110272
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ag
	Fn9233(m, a+1216, a+528, a+512)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ai = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aj
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = d
	ak = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cG
	Fn9511(m, a+3424, a+496, a+480, a+464, a+448)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cI
Y:
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = am
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = am
	Fn9898(m, a+3424, a+432, a+416, a+400)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cO
	an = 4691911884348063744
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = an
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = k
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = k
	Fn9329(m, a+3424, a+384, a+368)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aq
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = as
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ap
	Fn9898(m, a+3424, a+352, a+336, a+320)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = z
	cR = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cR
	at = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if at&4294967167 != 67 {
		goto Z
	}
	if z&4294967167 != 67 {
		goto i
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cV
	Fn10122(m, a+3424, a+272, a+256)
	b = m.M
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cX
y:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c5
	goto f
M:
	if Y == 0 {
		goto f
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cn
	bb = Fn10003(m, a+640)
	b = m.M
	if bb == 0 {
		goto f
	}
	goto u
x:
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = 0
	goto Y
g:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ct
	goto W
h:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cC
	goto X
i:
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c1
	Fn9559(m, a+3424, a+304, a+288)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c3
	goto y
Z:
	if at != 1 {
		goto i
	}
	if z != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 1
	dD = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	dE = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_add(dD, dE)
	goto y
v:
	da = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = db
	p = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	n = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	aC = n & -129
	if aC != 67 {
		goto aa
	}
	h = -32
ab:
	bp = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[73])))
	if bp != base.I32_trunc_sat_f64_u(p) {
		goto ac
	}
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[74]))) = 0
ac:
	F = h + 4
	if F != 0 {
		h = F
		goto ab
	}
aa:
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = n
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = o
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	de = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = de
	Fn9870(m, a+3424, a+144, a+128, a+112)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = A
	df = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = df
	if 1 < uint64(A+-1) {
		goto ad
	}
	aO = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		goto j
	}
z:
	bt = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if bt == 0 {
		goto ae
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dl
	Fn10004(m, l0, a+80, a+64)
	b = m.M
	goto b
Q:
	if aB == 0 {
		goto w
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c9
	bo = Fn10003(m, a+160)
	b = m.M
	if bo == 0 {
		goto w
	}
	goto v
j:
	if aC != 67 {
		goto af
	}
	i = -32
ag:
	bs = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[73])))
	if bs != base.I32_trunc_sat_f64_u(p) {
		goto ah
	}
	*(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[74]))) = 0
ah:
	G = i + 4
	if G != 0 {
		i = G
		goto ag
	}
af:
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = p
	goto z
ad:
	if A == 0 {
		goto j
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dh
	br = Fn10003(m, a+96)
	b = m.M
	if br != 0 {
		goto z
	}
	goto j
ae:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dn
	goto b
U:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dt
	goto b
}
func Fn8281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bn, b, bo, bp, W, c, e, bq, f, B, br, X, Y, Z, bs, bt int32
	var bu, bv, aa, g, bw, h, C, bx, ab, ac, ad, by, bz, ae, i, bA int32
	var j, D, bB, af, ag, ah, bC, bD, bE, ai, k, bF, l, E, bG, aj int32
	var ak, al, bH, bI, am, n, bJ, o, F, bK, an, ao, ap, bL, bM, aq int32
	var p, bN, q, G, bO, ar, as, at, bP, bQ, bR, bS, bT, bU, au, r int32
	var bV, s, H, bW, av, aw, ax, bX, bY, ay, t, bZ, u, I, b0, az int32
	var aA, aB, b1, b2, aC, v, b3, w, J, b4, aD, aE, aF, b5, b6, b7 int32
	var b8, aG, x, b9, y, K, ca, aH, aI, aJ, cb, cc, aK, z, cd, A int32
	var L, ce, aL, aM, aN, cf, cg, ch int32
	var d, ci, cj, ck, cl, cm, cn, N, O, aO, aP, co, cp, cq, cr, aQ int64
	var cs, ct, cu, cv, cw, cx, P, Q, aR, aS, cy, cz, cA, cB, cC, cD int64
	var cE, cF, aT, aU, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, R, S, aV, aW, cU, cV, cW, cX, cY, cZ, c0, c1, aX, aY int64
	var aZ, a0, c2, c3, c4, c5, c6, c7, c8, c9, a1, a2, da, db, dc, dd int64
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, T, do, dp, dq, dr, ds int64
	var dt, du, U, V, a3, a4, dv, dw, dx, dy, dz, dA, a5, a6, dB, dC int64
	var dD, dE, dF, dG, dH, dI, a7, a8, dJ, dK, a9, ba, dL, dM, dN, dO int64
	var bb, dP, dQ, dR, dS, dT, dU, dV, dW, bc, bd, be, bf, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, bg, bh, d5, d6, d7, d8, d9, ea, bi int64
	var eb, ec, bj, bk, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo float64
	var ep, eq, er, es, et, bl, bm, eu, ev, ew, ex float64
	bn = m.G0
	b = bn - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bo-(b+1024)) < 131073 {
		goto d
	}
	Fn8678(m, b+1024)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cj
	W = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eb = *(*float64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ck == 7 {
		goto s
	}
	e = W
t:
	if e == 0 {
		f = W
		goto u
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bq
u:
	if f == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[75])))
	if int32(uint32(B)>>16) != f {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	X = c + br
	Y = B & 65535
	Z = Y << 3
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cl
	ec = *(*float64)(unsafe.Add(a, uint32(X+Z+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ec
v:
	N = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = N
	aO = 4683249381988630528
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = O
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aO
	Fn9870(m, b+912, b+784, b+768, b+752)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cr
	Fn10157(m, b+1008, b+736, 148520, 3898032)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aQ+-1) {
		goto w
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto f
	}
b:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cP
	ai = 0
	eh = *(*float64)(unsafe.Add(a, uint32(l2)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cQ == 7 {
		goto x
	}
	k = ai
y:
	if k == 0 {
		l = ai
		goto z
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bF
z:
	if l == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[76])))
	if int32(uint32(E)>>16) != l {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aj = c + bG
	ak = E & 65535
	al = ak << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cR
	ei = *(*float64)(unsafe.Add(a, uint32(aj+al+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ei
A:
	R = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = R
	aV = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	Fn9870(m, b+912, b+544, b+528, b+512)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cX
	am = 0
	ej = *(*float64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cY == 7 {
		goto B
	}
	n = am
C:
	if n == 0 {
		o = am
		goto D
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bJ
D:
	if o == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[77])))
	if int32(uint32(F)>>16) != o {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	an = c + bK
	ao = F & 65535
	ap = ao << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cZ
	ek = *(*float64)(unsafe.Add(a, uint32(an+ap+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ek
E:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	a0 = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c2
	Fn9870(m, b+928, b+480, b+464, b+448)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c5
	aq = 0
	el = *(*float64)(unsafe.Add(a, uint32(l2)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c6 == 7 {
		goto F
	}
	p = aq
G:
	if p == 0 {
		q = aq
		goto H
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bN
H:
	if q == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[78])))
	if int32(uint32(G)>>16) != q {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ar = c + bO
	as = G & 65535
	at = as << 3
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c7
	em = *(*float64)(unsafe.Add(a, uint32(ar+at+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = em
I:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a1
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bQ != 9 {
		goto J
	}
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = db
	Fn8799(m, b+960, b+400)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
K:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	dk = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = di
	Fn9870(m, b+912, b+384, b+368, b+352)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dn
	Fn10157(m, b+912, b+336, 149184, 3898608)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = T
	do = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = do
	if T == 0 {
		goto j
	}
	if T != 7 {
		goto L
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.I32_trunc_sat_f64_u(en) == 0 {
		goto j
	}
L:
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dq
	au = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l2)))
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dr == 7 {
		goto M
	}
	r = au
N:
	if r == 0 {
		s = au
		goto O
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bV
O:
	if s == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[79])))
	if int32(uint32(H)>>16) != s {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	av = c + bW
	aw = H & 65535
	ax = aw << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ds
	ep = *(*float64)(unsafe.Add(a, uint32(av+ax+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ep
P:
	U = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U
	a3 = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a3
	Fn9870(m, b+912, b+304, b+288, b+272)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ay = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l2)))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dx == 7 {
		goto Q
	}
	t = ay
R:
	if t == 0 {
		u = ay
		goto S
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bZ
S:
	if u == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[80])))
	if int32(uint32(I)>>16) != u {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	az = c + b0
	aA = I & 65535
	aB = aA << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dy
	er = *(*float64)(unsafe.Add(a, uint32(az+aB+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = er
T:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dC
	Fn9881(m, b+912, b+240, b+224)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dE
	aC = 0
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dF == 7 {
		goto U
	}
	v = aC
V:
	if v == 0 {
		w = aC
		goto W
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = b3
W:
	if w == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[81])))
	if int32(uint32(J)>>16) != w {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aD = c + b4
	aE = J & 65535
	aF = aE << 3
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dG
	et = *(*float64)(unsafe.Add(a, uint32(aD+aF+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = et
X:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a7
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dK
	Fn10157(m, b+912, b+192, 149184, 3898896)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ba
	dL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dN
	Fn9870(m, b+912, b+176, b+160, b+144)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
j:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(bb+-1) {
		goto Y
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto n
	}
c:
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d0
	aK = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l2)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d1 == 7 {
		goto Z
	}
	z = aK
aa:
	if z == 0 {
		A = aK
		goto ab
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cd
ab:
	if A == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[82])))
	if int32(uint32(L)>>16) != A {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aL = c + ce
	aM = L & 65535
	aN = aM << 3
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d2
	ex = *(*float64)(unsafe.Add(a, uint32(aL+aN+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ex
ac:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d8
	Fn9870(m, b+912, b+32, b+16, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ch == 0 {
		goto ad
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ea
ae:
	m.G0 = b + 3072
	return
a:
	return
s:
	e = base.I32_trunc_sat_f64_u(eb)
	goto t
e:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cn
	Fn9162(m, b+912, b+800, 444072, 3897960)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto v
f:
	aa = 0
	ed = *(*float64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cu == 7 {
		goto af
	}
	g = aa
ag:
	if g == 0 {
		h = aa
		goto ah
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bw
ah:
	if h == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[83])))
	if int32(uint32(C)>>16) != h {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ab = c + bx
	ac = C & 65535
	ad = ac << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cv
	ee = *(*float64)(unsafe.Add(a, uint32(ab+ad+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ee
ai:
	P = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = P
	aR = 4631670741773844480
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Q
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aR
	Fn9870(m, b+912, b+688, b+672, b+656)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cB
	ae = 0
	ef = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto aj
	}
	i = ae
ak:
	if i == 0 {
		j = ae
		goto al
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bA
al:
	if j == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[84])))
	if int32(uint32(D)>>16) != j {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	af = c + bB
	ag = D & 65535
	ah = ag << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cD
	eg = *(*float64)(unsafe.Add(a, uint32(af+ah+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = eg
am:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aT
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cH
	Fn10157(m, b+944, b+624, 148520, 3898248)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cK
	Fn9870(m, b+912, b+608, b+592, b+576)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
w:
	if aQ == 0 {
		goto b
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ct
	bv = Fn10003(m, b+720)
	a = m.M
	if bv == 0 {
		goto b
	}
	goto f
af:
	g = base.I32_trunc_sat_f64_u(ed)
	goto ag
p:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cx
	Fn9162(m, b+912, b+704, 444056, 3898104)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto ai
aj:
	i = base.I32_trunc_sat_f64_u(ef)
	goto ak
q:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cF
	Fn9162(m, b+912, b+640, 444072, 3898176)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto am
x:
	k = base.I32_trunc_sat_f64_u(eh)
	goto y
g:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cT
	Fn9162(m, b+912, b+560, 444056, 3898320)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto A
B:
	n = base.I32_trunc_sat_f64_u(ej)
	goto C
h:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c1
	Fn9162(m, b+912, b+496, 444136, 3898392)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto E
F:
	p = base.I32_trunc_sat_f64_u(el)
	goto G
i:
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c9
	Fn9162(m, b+912, b+432, 443768, 3898464)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto I
J:
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dd
	Fn10157(m, b+912, b+416, 46288, 3898536)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = df
	goto K
M:
	r = base.I32_trunc_sat_f64_u(eo)
	goto N
k:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = du
	Fn9162(m, b+912, b+320, 444056, 3898680)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto P
Q:
	t = base.I32_trunc_sat_f64_u(eq)
	goto R
l:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dA
	Fn9162(m, b+912, b+256, 444040, 3898752)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto T
U:
	v = base.I32_trunc_sat_f64_u(es)
	goto V
m:
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dI
	Fn9162(m, b+912, b+208, 443768, 3898824)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto X
n:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dS
	aG = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l2)))
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dT == 7 {
		goto an
	}
	x = aG
ao:
	if x == 0 {
		y = aG
		goto ap
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = b9
ap:
	if y == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[85])))
	if int32(uint32(K)>>16) != y {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aH = c + ca
	aI = K & 65535
	aJ = aI << 3
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dU
	ev = *(*float64)(unsafe.Add(a, uint32(aH+aJ+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ev
aq:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bd
	be = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = be
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dX
	Fn9870(m, b+912, b+96, b+80, b+64)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto c
Y:
	if bb == 0 {
		goto c
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dQ
	b8 = Fn10003(m, b+128)
	a = m.M
	if b8 == 0 {
		goto c
	}
	goto n
an:
	x = base.I32_trunc_sat_f64_u(eu)
	goto ao
r:
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dW
	Fn9162(m, b+912, b+112, 444056, 3898968)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto aq
Z:
	z = base.I32_trunc_sat_f64_u(ew)
	goto aa
o:
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d4
	Fn9162(m, b+912, b+48, 444200, 3899040)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto ac
ad:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto ae
}
func Fn9220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, aa, aR, aS, cX, cY, cZ, u, c0, c1, c2, c3, f, c4, ab, c5 int64
	var aT, ac, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, aU, dl, dm, aV, dn, do, aW, dp, dq, aX, dr, ds, dt, du, dv int64
	var ad, aY, dw, dx, dy, dz, dA, dB, ae, dC, G, dD, dE, dF, dG, aZ int64
	var dH, dI, a0, dJ, dK, dL, a1, a2, a3, a4, a5, a6, dM, H, a7, a8 int64
	var a9, dN, dO, dP, dQ, dR, dS, dT, dU, dV, af, ba, bb, dW, dX, dY int64
	var dZ, d0, d1, d2, d3 int64
	var d4, b, d5, bc, d6, bd, ag, be, k, I, ah, bf, bg, bh, bi, ai int32
	var v, bj, aj, bk, bl, bm, bn, J, ak, w, bo, bp, bq, al, am, br int32
	var bs, bt, bu, bv, an, bw, K, bx, d7, by, ao, L, d8, bz, ap, bA int32
	var bB, x, bC, bD, h, l, bE, bF, c, bG, bH, d9, ea, eb, ec, bI int32
	var d, y, aq, ar, n, bJ, N, bK, ed, ee, bL, bM, z, as, ef, bN int32
	var eg, bO, at, au, O, bP, bQ, bR, P, av, Q, eh, bS, A, bT, bU int32
	var ei, bV, bW, ej, bX, aw, ek, el, bY, ax, bZ, b0, B, b1, em, en int32
	var ay, az, aA, eo, b2, ep, o, eq, b3, er, es, et, R, aB, eu, ev int32
	var b4, b5, b6, b7, b8, p, ew, aC, aD, ex, b9, q, aE, ca, cb, S int32
	var T, aF, ey, cc, U, aG, r, ez, eA, eB, eC, eD, C, cd, V, aH int32
	var eE, ce, cf, cg, ch, eF, aI, ci, cj, ck, cl, cm, cn, co, eG, cp int32
	var cq, cr, aJ, eH, W, cs, eI, ct, cu, eJ, cv, cw, aK, aL, eK, D int32
	var cx, cy, cz, cA, cB, eL, eM, cC, cD, eN, cE, cF, cG, eO, cH, eP int32
	var eQ, eR, cI, eS, eT, aM, cJ, aN, eU, eV, eW, eX, eY, E, eZ, aO int32
	var s, cK, cL, cM, cN, cO, cP, e0, e1, e2, i, e3, e4, aP, e, e5 int32
	var e6, cQ, cR, cS, cT, e7, e8, e9 int32
	var aQ, fa, X, fb, Y, fc, cU, fd, cV, j, t, fe, ff, cW, fg, Z float64
	var fh, fi, fj, fk, fl, F, fm float64
	g = 0
	d4 = m.G0
	b = d4 - 752
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aa) != 7 {
		X = aQ
		u = aa
		goto k
	}
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		X = aQ
		u = aa
		goto k
	}
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aR
	aS = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aR
	Fn9293(m, b+720, b+560, b+544)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+720))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	X = fa
	u = cZ
k:
	bc = base.I32_wrap_i64(u)
	if bc != 5 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = X
l:
	f = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l2))) = c4
	bd = base.I32_wrap_i64(f)
	if bd == 5 {
		h = 0
		goto m
	}
	fb = *(*float64)(unsafe.Add(a, uint32(l2)))
	ag = base.I32_trunc_sat_f64_u(fb)
	be = 2147483647
	if uint32(ag) < uint32(be) {
		goto B
	}
	k = be
C:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(I+ag)))
	if bd != 67 {
		goto D
	}
	bf = 1
	bg = ah << (uint(bf) % 32)
	if bf <= bg {
		goto E
	}
	x = 374761393
f:
	bC = (int32(uint32(x)>>15) ^ x) * -2048144777
	bD = (int32(uint32(bC)>>13) ^ bC) * -1028477379
	h = int32(uint32(bD)>>16) ^ bD
m:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c5
	if ab == 0 {
		goto e
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = base.I32_trunc_sat_f64_u(Y)
	bE = 2147483647
	if uint32(l) < uint32(bE) {
		goto F
	}
	bF = bE
G:
	aT = f & 4294967295
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	fc = *(*float64)(unsafe.Add(a, uint32(b)+704))
	cU = fc
	ac = ab
H:
	bG = base.I32_trunc_sat_f64_u(cU)
	if ac != 7 {
		goto I
	}
	if bG == 0 {
		goto e
	}
I:
	bH = base.I32_wrap_i64(ac)
	switch bH + -33 {
	case 0:
		goto J
	default:
	case 3:
		goto K
	}
L:
	di = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dj
	Fn9295(m, b+736, b+416)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+736))
	bI = base.I32_trunc_sat_f64_u(cV)
	if bI == 0 {
		goto b
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+744))
	d = c + bI
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if y != 0 {
		goto M
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = aq * 20
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bJ = ar + n
	if aT != 5 {
		goto N
	}
	if ar < 1 {
		goto b
	}
	N = n
O:
	bK = c + N
	ed = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	if ed != bF {
		goto P
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bK+18))))
	if ee&255 == 5 {
		o = N
		goto d
	}
P:
	bL = N + 20
	if bL < bJ {
		N = bL
		goto O
	}
b:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	aY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aY
	cH = base.I32_wrap_i64(ad)
	if cH == 7 {
		goto n
	}
	if cH != 33 {
		goto Q
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dx
	Fn9297(m, b+720, b+256)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+728))
	fe = *(*float64)(unsafe.Add(a, uint32(b)+720))
	cW = fe
	ae = dy
R:
	if base.I32_wrap_i64(ae) != 0 {
		Z = cW
		G = ae
		goto S
	}
T:
	Fn9435(m, b+736, bH)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	fg = *(*float64)(unsafe.Add(a, uint32(b)+736))
	Z = fg
	G = dC
S:
	if base.I32_trunc_sat_f64_u(Z) == bG {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	if G != 0 {
		cU = Z
		ac = G
		goto H
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aM&-129 == 67 {
		goto o
	}
	if aM < 6 {
		goto o
	}
	fh = *(*float64)(unsafe.Add(a, uint32(l4)))
	cJ = 0
	if base.B2i32(aM == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fh) == cJ) == cJ {
		goto U
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 752
	return
a:
	return
A:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = X
	if bc&-129 == 67 {
		c0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
		*(*int64)(unsafe.Add(a, uint32(b)+728)) = c0
		c1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
		*(*int64)(unsafe.Add(a, uint32(b)+720)) = c1
		goto l
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c3
	Fn9072(m, b+720, b+528)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto l
B:
	k = ag
	goto C
D:
	an = k + ah
	if ah < 4 {
		ao = 374761393
		L = k
		goto V
	}
	bw = 374761393
	K = k
W:
	bx = K + 4
	d7 = *(*int32)(unsafe.Add(a, uint32(I+4+K)))
	by = base.I32_rotl(d7*-1028477379+bw, int32(17)) * 668265263
	if K+8 <= an {
		bw = by
		K = bx
		goto W
	}
	ao = by
	L = bx
V:
	if an == L {
		ap = ao
		goto X
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(I+L)+4))
	bz = -1
	ap = base.I32_rotl(d8&int32(int64(bz<<(uint((an-L)<<3)%32))^int64(bz))*-1028477379+ao, int32(17)) * 668265263
X:
	bA = (int32(uint32(ap)>>15) ^ ap) * -2048144777
	bB = (int32(uint32(bA)>>13) ^ bA) * -1028477379
	h = int32(uint32(bB)>>16) ^ bB
	goto m
E:
	bh = bg + k
	bi = 0
	ai = bi
	v = k + 2
	bj = bi
	aj = 374761393
Y:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(I+v+2))))
	bl = int32(int64(bk&255<<(uint(ai)%32)) | int64(bj))
	bm = ai + 8
	if bm != 32 {
		J = bm
		ak = bl
		w = aj
		goto Z
	}
	bn = 0
	J = bn
	ak = bn
	w = base.I32_rotl(bl*-1028477379+aj, int32(17)) * 668265263
Z:
	bo = int32(uint32(bk) >> 8)
	if bo == 0 {
		al = J
		am = ak
		goto aa
	}
	bp = int32(int64(bo<<(uint(J)%32)) | int64(ak))
	bq = J + 8
	if bq == 32 {
		goto ab
	}
	al = bq
	am = bp
aa:
	if bh <= v {
		goto ac
	}
	bt = al
	bu = am
	bv = w
ad:
	ai = bt
	v = v + 2
	bj = bu
	aj = bv
	goto Y
ac:
	if al == 0 {
		x = w
		goto f
	}
	x = base.I32_rotl(am*-1028477379+w, int32(17)) * 668265263
	goto f
ab:
	br = base.I32_rotl(bp*-1028477379+w, int32(17)) * 668265263
	bs = 0
	if v < bh {
		bt = bs
		bu = bs
		bv = br
		goto ad
	}
	x = br
	goto f
g:
	Fn10017(m, 42, 58360)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bF = l
	goto G
K:
	de = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dh
	Fn9343(m, b+640, b+512, b+496)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if eb != 0 {
		goto ae
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(fd) == 0 {
		goto L
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
J:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dd
	Fn9298(m, l0, b+480, b+464, b+448, b+432)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dk
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cV
	cy = cx & 65535
	if cy != 0 {
		goto af
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cA = D * 20
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c+cz+cA+16))))
	if cB&1 == 0 {
		cD = cB
		goto q
	}
	cE = cA + 8
	cF = cz
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(c+cE+cF)+4))
	if cG != 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
h:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	D = aL + -1
	cx = eK
	goto p
r:
	if aK == 0 {
		goto b
	}
	aL = aK
	goto h
s:
	if base.F64_lt(t, float64(0)) != 0 {
		goto ai
	}
	cv = 2147483647
aj:
	if base.F64_ne(t, t) != 0 {
		goto ak
	}
	cw = cv
al:
	aK = cw
	goto r
M:
	if aT != 5 {
		goto am
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if b3 == 0 {
		goto b
	}
	er = 0
	es = *(*int32)(unsafe.Add(a, _consts[86]))
	et = *(*int32)(unsafe.Add(a, uint32(c+es+y*24)+8))
	R = c + 17 + et
	aB = er
an:
	eu = *(*int32)(unsafe.Add(a, uint32(R+-5)))
	if eu != l {
		goto ao
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ev&255 == 5 {
		D = aB
		cx = y
		goto p
	}
ao:
	b4 = aB + 1
	if b3 != b4 {
		R = R + 12
		aB = b4
		goto an
	}
	goto b
d:
	if o == 0 {
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = base.F64_add(base.F64_div(base.F64_convert_i32_s(o-eq), float64(20)), float64(1))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aK = base.I32_trunc_sat_f64_s(t)
	goto r
N:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bM&8 != 0 {
		goto ap
	}
	if ar < 1 {
		goto b
	}
	z = n
aq:
	as = c + z
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if ef != h {
		goto ar
	}
	bN = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if bN == l {
		o = z
		goto d
	}
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(as+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(bN)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aU
	dl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dm
	eg = Fn10130(m, b+336, b+320)
	a = m.M
	if eg != 0 {
		o = z
		goto d
	}
ar:
	bO = z + 20
	if bO < bJ {
		z = bO
		goto aq
	}
	goto b
ap:
	if bM&32 == 0 {
		goto as
	}
	at = c + n
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+19)))
	O = au & 31
	bP = int32(1) << (uint(au) % 32)
	if bP < 16 {
		P = 0
		goto t
	}
	if 15 < uint32(O) {
		goto at
	}
	j = base.F64_convert_i32_u(int32(5) << (uint(O) % 32))
au:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto u
	}
	P = base.I32_trunc_sat_f64_s(j)
t:
	av = int32(int64(at) + int64(int32(20)<<(uint(au)%32)))
	if P == 0 {
		goto av
	}
	base.MemoryFill(m, av, int32(0), P)
av:
	if aq < 1 {
		goto aw
	}
	Q = 0
ax:
	eh = *(*int32)(unsafe.Add(a, uint32(at+Q*20)))
	bS = eh
ay:
	A = bS & int32(int64(int32(2)<<(uint(O)%32))+int64(int32(-1)))
	if bP < 32769 {
		goto az
	}
	bT = 2
	bU = av + int32(uint32(A)>>(uint(bT)%32))*20 + A<<(uint(bT)%32)&12
	ei = *(*int32)(unsafe.Add(a, uint32(bU)))
	if ei != 0 {
		goto v
	}
	bV = Q + 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	aw = bV
aA:
	if aw != aq {
		Q = aw
		goto ax
	}
aw:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	el = ek & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(el)
as:
	bY = c + n
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+19)))
	bZ = int32(int64(bY) + int64(int32(20)<<(uint(ax)%32)))
	b0 = h
aB:
	B = b0 & int32(int64(int32(2)<<(uint(ax)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ax)%32) < 32769 {
		goto aC
	}
	b1 = 2
	em = *(*int32)(unsafe.Add(a, uint32(bZ+int32(uint32(B)>>(uint(b1)%32))*20+B<<(uint(b1)%32)&12)))
	ay = em
aD:
	if ay == 0 {
		goto b
	}
	az = n + -20 + ay*20
	aA = c + az
	eo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if eo != h {
		goto aE
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if b2 == l {
		o = az
		goto d
	}
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(b2)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aV
	dn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = do
	ep = Fn10130(m, b+368, b+352)
	a = m.M
	if ep != 0 {
		o = az
		goto d
	}
aE:
	b0 = B + 1
	goto aB
u:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aF
	}
	bQ = 2147483647
aG:
	if base.F64_ne(j, j) != 0 {
		goto aH
	}
	bR = bQ
aI:
	P = bR
	goto t
at:
	j = base.F64_convert_i32_s(int32(10) << (uint(O) % 32))
	goto au
aF:
	bQ = -2147483648
	goto aG
aH:
	bR = 0
	goto aI
aJ:
	bX = Q + 1
	*(*uint16)(unsafe.Add(a, uint32(bW))) = uint16(bX)
	aw = bX
	goto aA
v:
	bS = A + 1
	goto ay
az:
	bW = av + A>>3*20 + A<<1&14
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if ej == 0 {
		goto aJ
	}
	goto v
aC:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+B>>3*20+B<<1&14))))
	ay = en
	goto aD
am:
	if y == 1 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[86]))
	b6 = y * 24
	b7 = b5 + b6
	b8 = c + b7
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+6)))
	if 11 < uint32(p) {
		goto aK
	}
	if p == 0 {
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	aC = c + ew + 8
	aD = 0
aL:
	ex = *(*int32)(unsafe.Add(a, uint32(aC)))
	if ex == h {
		goto aM
	}
	b9 = aD + 1
	if p != b9 {
		aC = aC + 12
		aD = b9
		goto aL
	}
	goto b
w:
	eI = *(*int32)(unsafe.Add(a, uint32(c+cs+b6)+8))
	ct = c + eI + W*12
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if cu == l {
		aL = W
		goto h
	}
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(ct+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(cu)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aW
	dp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dq
	eJ = Fn10130(m, b+400, b+384)
	a = m.M
	if eJ == 0 {
		goto b
	}
	aL = W
	goto h
aM:
	W = aD + 1
	cs = b5
	goto w
aK:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = q + b7
	ca = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	S = 32
aN:
	T = S << 1
	if S < p<<1 {
		S = T
		goto aN
	}
	aF = S + -1
	if ca != 0 {
		ci = ca
		goto aO
	}
	if uint32(T) < 8193 {
		goto aP
	}
	ey = Fn10019(m, T, 0)
	a = m.M
	C = ey
i:
	cd = 2147483647
	if uint32(C) < uint32(cd) {
		goto aQ
	}
	V = cd
aR:
	if p < 1 {
		goto aS
	}
	aH = 0
aT:
	eE = *(*int32)(unsafe.Add(a, uint32(q+cb+8+aH*12)))
	ce = eE
aU:
	cf = ce & aF
	cg = 1
	ch = q + V + cf<<(uint(cg)%32)
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	if eF != 0 {
		ce = cf + cg
		goto aU
	}
	aI = aH + 1
	*(*uint16)(unsafe.Add(a, uint32(ch))) = uint16(aI)
	if aI < p {
		aH = aI
		goto aT
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = V
	ci = V
aO:
	cj = q + ci
	ck = h & aF
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(cj+ck<<1))))
	if cl == 0 {
		goto x
	}
	cm = cl
	cn = ck
aV:
	co = cm & 65535
	eG = *(*int32)(unsafe.Add(a, uint32(q+cb+-4+co*12)))
	if eG == h {
		goto aW
	}
	cp = 1
	cq = (cn + cp) & aF
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(cj+cq<<(uint(cp)%32)))))
	if cr == 0 {
		goto x
	}
	cm = cr
	cn = cq
	goto aV
y:
	if aJ == 0 {
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, _consts[86]))
	W = aJ
	cs = eH
	goto w
aP:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T)>>3))+uint32(_consts[87]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<1)+uint32(_consts[88]))))
	aG = cc * 12
	r = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[89])))
	ez = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[90])))
	if uint32(ez) <= uint32(r) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[89]))) = r + U
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[91]))
	eC = 254
	*(*uint8)(unsafe.Add(a, uint32(eB+int32(uint32(r)>>4)))) = uint8(eC)
	if U == eA {
		C = r
		goto i
	}
	base.MemoryFill(m, q+r, int32(0), U)
	C = r
	goto i
aX:
	eD = Fn10019(m, U, 0)
	a = m.M
	C = eD
	goto i
aQ:
	V = C
	goto aR
x:
	aJ = 0
	goto y
aW:
	aJ = co
	goto y
ai:
	cv = -2147483648
	goto aj
ak:
	cw = 0
	goto al
aY:
	eN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cE = D<<3 + D&-8 + 8
	cF = eN
	goto ag
q:
	if cD&8 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
af:
	eL = *(*int32)(unsafe.Add(a, _consts[86]))
	eM = *(*int32)(unsafe.Add(a, uint32(c+eL+cy*24)+8))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c+eM+D*12+16))))
	if cC&1 != 0 {
		goto aY
	}
	cD = cC
	goto q
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(cG)
	aX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	dr = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dv
	Fn9870(m, b+736, b+304, b+288, b+272)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
n:
	ff = *(*float64)(unsafe.Add(a, uint32(b)+736))
	cI = c + base.I32_trunc_sat_f64_u(ff)
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(cI)+5)))
	eS = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	cW = base.F64_convert_i32_s(eS)
	ae = dB
	goto R
Q:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dA
	Fn9295(m, b+736, b+240)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if eR != 7 {
		goto T
	}
	goto n
U:
	aN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aN&-129 == 67 {
		goto g
	}
	if aN < 6 {
		goto g
	}
	fi = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(aN == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fi) == 0) != 0 {
		goto g
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dG
	Fn9305(m, b+672, b+224, b+208)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if eV != 0 {
		goto aZ
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(fj) == 0 {
		goto a0
	}
aZ:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aZ
	dH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dI
	a0 = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	Fn9303(m, b+688, b+192, b+176, 1217607948)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if eX != 2 {
		goto a1
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(fk) == 1 {
		goto a2
	}
a1:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
a0:
	fm = *(*float64)(unsafe.Add(a, uint32(l3)))
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e2 = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e3 = 7
	e4 = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	aP = Fn10049(m, e4, e3)
	a = m.M
	e = i + aP
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e2
	*(*int64)(unsafe.Add(a, uint32(e))) = 281474976972804
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(dV)
	e5 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(e5)
	e6 = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(e6)
	cQ = aP + 16
	cR = 2147483647
	if uint32(cQ) < uint32(cR) {
		goto a3
	}
	cS = cR
a4:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cS
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = fm
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aP)
	cT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	if cT != 0 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[94]))) = -536561674351640
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[95]))) = -536561674351584
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[96]))) = -536561674351552
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[97]))) = -536561674351536
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98]))) = 4
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[99]))) = 9011150624653316
	ba = 4701759952300015616
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	dW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dX
	Fn9394(m, b+736, b+64, 2097952, b+48)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
a6:
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d3
	Fn8945(m, l0, b+32, b+16, b)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto c
a2:
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dK
	fl = *(*float64)(unsafe.Add(a, uint32(l3)))
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eY = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	eZ = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	aO = Fn10049(m, eZ, 7)
	a = m.M
	s = E + aO
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = eY
	*(*int64)(unsafe.Add(a, uint32(s))) = 281474976841729
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(dL)
	cK = aO + 16
	cL = 2147483647
	if uint32(cK) < uint32(cL) {
		goto a7
	}
	cM = cL
a8:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cM
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aO)
	cN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[101])))
	if cN != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[102]))) = 2
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[103]))) = 9011013185699840
	a1 = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	cO = b + 160
	F = *(*float64)(unsafe.Add(a, uint32(cO)))
	a3 = *(*int64)(unsafe.Add(a, uint32(cO)+8))
	a4 = a3 + -1
	if 3 < uint64(a4) {
		goto j
	}
	switch base.I32_wrap_i64(a4) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ba
	}
	a5 = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(a5) {
		goto bb
	}
	a6 = a5
bc:
	H = a6
z:
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[103]))) = 1
	if H == 0 {
		goto bd
	}
	a7 = H
be:
	*(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[104]))) = a7
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[103]))) = 1
	a8 = 4701759883580538880
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a8
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	dN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	Fn9394(m, b+736, b+144, 2097880, b+128)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
bf:
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dU
	Fn8945(m, l0, b+112, b+96, b+80)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto c
a7:
	cM = cK
	goto a8
a9:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(cN)
	goto bf
j:
	H = a3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto z
ba:
	if base.F64_ge(F, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto j
	}
bg:
	dM = Fn9997(m, F)
	a = m.M
	H = dM
	goto z
bb:
	a6 = 9221120237041090560
	goto bc
bd:
	a7 = -2243003720663040
	goto be
a3:
	cS = cQ
	goto a4
a5:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(cT)
	goto a6
}
